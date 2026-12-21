#!/usr/bin/env node
// End-to-end test of the desktop app's onboarding + workspace flow, driven
// over CDP against a real daemon and a real backend. This automates what was
// previously only verified interactively (docs/ROADMAP.md Phase B):
//
//   register (recovery key shown once) → log out → log back in →
//   create a workspace through the real UI form → sync a .env through
//   "Sync now" → a second machine (CLI) clones it and gets the file.
//
// Isolation: everything runs under a fake $HOME (fresh socket path, fresh
// Electron userData, fresh keystore), so it never touches the developer's
// real daemon, keychain cache, or production data.
//
// Usage (normally via `make e2e` / scripts/e2e-all.sh):
//   E2E_REMOTE=http://localhost:8787 SMUGGLE_BIN=../../bin/smuggle node scripts/e2e.mjs
//
// Requires: `npm run build` in apps/gui first (this drives the built app).
import { spawn, spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, openSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createConnection } from "node:net";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const GUI_ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const REMOTE = (process.env.E2E_REMOTE || "http://localhost:8787").replace(/\/$/, "");
const CLI_BIN = resolve(GUI_ROOT, process.env.SMUGGLE_BIN || "../../bin/smuggle");
const OVERALL_TIMEOUT_MS = 240_000;

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let failures = 0;
function ok(msg) {
  console.log(`  PASS: ${msg}`);
}
function fail(msg) {
  console.log(`  FAIL: ${msg}`);
  failures++;
}

// --- child processes -------------------------------------------------------

// Deliberately /tmp, NOT os.tmpdir(): on macOS tmpdir() is a long
// /var/folders/... path, and the daemon's unix socket lives at
// $HOME/Library/Application Support/smuggle/agent.sock — macOS caps unix
// socket paths at 104 bytes, so a fake $HOME under the default TMPDIR makes
// bind() fail with EINVAL and the daemon runs socketless. /tmp keeps the
// whole path (~85 bytes) under the cap.
const TMP = mkdtempSync("/tmp/smuggle-gui-e2e.XXXXXX");
const HOME = join(TMP, "home");
const KS = join(TMP, "ks"); // the daemon's keystore (the "first machine")
const KS_B = join(TMP, "ks-b"); // the second machine's keystore
const WS_DIR = join(TMP, "workspace");
const DEST_B = join(TMP, "machine-b");
for (const d of [HOME, KS, KS_B, WS_DIR]) {
  spawnSync("mkdir", ["-p", d]);
}

const children = [];
function logFile(name) {
  return join(TMP, `${name}.log`);
}

function startChild(name, bin, args, env) {
  const out = openSync(logFile(name), "w");
  // detached: each child leads its own process group, so stopAll can kill
  // the whole tree (the Go daemon catches SIGTERM for graceful shutdown,
  // which can hang on an in-flight sync — group-kill leaves no orphans).
  const child = spawn(bin, args, {
    cwd: GUI_ROOT,
    env: { ...process.env, ...env },
    stdio: ["ignore", out, out],
    detached: true,
  });
  children.push(child);
  let exited = false;
  child.on("exit", (code) => {
    exited = true;
    if (code !== 0 && code !== null && !SHUTTING_DOWN) {
      console.log(`  !! ${name} exited early (code ${code}); log tail:`);
      try {
        console.log(readFileSync(logFile(name), "utf8").split("\n").slice(-15).join("\n"));
      } catch {}
    }
  });
  return { child, name };
}
let SHUTTING_DOWN = false;

function killGroup(child, signal) {
  try {
    process.kill(-child.pid, signal); // negative pid = whole process group
  } catch {}
}

function stopAll() {
  SHUTTING_DOWN = true;
  for (const { child } of children) killGroup(child, "SIGTERM");
  // Ref'd (not unref'd) so this escalation always fires even if every other
  // handle has already closed — otherwise a child that ignores SIGTERM keeps
  // the process alive forever.
  setTimeout(() => {
    for (const { child } of children) killGroup(child, "SIGKILL");
  }, 2000);
}

function runCli(args, env) {
  const res = spawnSync(CLI_BIN, args, {
    encoding: "utf8",
    env: { ...process.env, ...env },
    timeout: 60_000,
    input: "",
  });
  if (res.status !== 0) {
    throw new Error(`smuggle ${args.join(" ")} failed (${res.status}): ${res.stderr || res.stdout}`);
  }
  return res.stdout;
}

// --- daemon -----------------------------------------------------------------

const SOCKET = join(HOME, "Library", "Application Support", "smuggle", "agent.sock");

async function waitForSocket(timeoutMs = 30_000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (existsSync(SOCKET)) {
      const up = await new Promise((r) => {
        const s = createConnection(SOCKET);
        s.setTimeout(1000);
        s.on("connect", () => {
          s.end();
          r(true);
        });
        s.on("error", () => r(false));
        s.on("timeout", () => {
          s.destroy();
          r(false);
        });
      });
      if (up) return;
    }
    await sleep(300);
  }
  throw new Error(`daemon socket never appeared at ${SOCKET}`);
}

// One newline-delimited JSON-RPC call, mirroring src/main/rpcClient.ts.
function daemonRpc(method, params) {
  return new Promise((res, rej) => {
    const sock = createConnection(SOCKET);
    const timer = setTimeout(() => {
      sock.destroy();
      rej(new Error(`daemon rpc ${method} timed out`));
    }, 15_000);
    let buf = "";
    sock.on("connect", () => sock.write(JSON.stringify({ jsonrpc: "2.0", id: 1, method, params }) + "\n"));
    sock.on("data", (d) => {
      buf += d.toString("utf8");
      const idx = buf.indexOf("\n");
      if (idx < 0) return;
      clearTimeout(timer);
      sock.end();
      try {
        const msg = JSON.parse(buf.slice(0, idx));
        if (msg.error) rej(new Error(msg.error.message));
        else res(msg.result);
      } catch (e) {
        rej(e);
      }
    });
    sock.on("error", (e) => {
      clearTimeout(timer);
      rej(e);
    });
  });
}

// --- CDP driver (raw protocol over Node's built-in WebSocket) ----------------

let ws = null;
let cdpId = 0;
const pendingCdp = new Map();

async function cdp(method, params = {}) {
  return new Promise((res, rej) => {
    const id = ++cdpId;
    pendingCdp.set(id, { res, rej });
    ws.send(JSON.stringify({ id, method, params }));
    setTimeout(() => {
      if (pendingCdp.delete(id)) rej(new Error(`CDP ${method} timed out`));
    }, 30_000);
  });
}

async function evaluate(expression) {
  const r = await cdp("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
  if (r.exceptionDetails) {
    throw new Error("page JS error: " + (r.exceptionDetails.exception?.description || r.exceptionDetails.text));
  }
  return r.result?.value;
}

async function waitFor(label, js, timeoutMs = 30_000) {
  const deadline = Date.now() + timeoutMs;
  let lastErr = "";
  while (Date.now() < deadline) {
    try {
      const v = await evaluate(js);
      if (v) return v;
    } catch (e) {
      lastErr = String(e); // page may be mid-navigation; keep polling
    }
    await sleep(400);
  }
  throw new Error(`timed out waiting for ${label}${lastErr ? ` (${lastErr})` : ""}`);
}

const hasText = (t) => `document.body.innerText.includes(${JSON.stringify(t)})`;
const fillByLabel = (labelText, value) => `(() => {
  const label = [...document.querySelectorAll("label")].find(
    (l) => l.textContent.trim().startsWith(${JSON.stringify(labelText)}),
  );
  if (!label) return "no-label";
  const input = label.querySelector("input");
  if (!input) return "no-input";
  const setter = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, "value").set;
  setter.call(input, ${JSON.stringify(value)});
  input.dispatchEvent(new Event("input", { bubbles: true }));
  return "ok";
})()`;
const clickByText = (text) => `(() => {
  const btn = [...document.querySelectorAll("button")].find((b) => b.textContent.trim() === ${JSON.stringify(text)});
  if (!btn) return "no-button";
  if (btn.disabled) return "disabled";
  btn.click();
  return "ok";
})()`;

async function click(label, timeoutMs = 10_000) {
  await waitFor(`button ${JSON.stringify(label)}`, `(() => {
    const btn = [...document.querySelectorAll("button")].find((b) => b.textContent.trim() === ${JSON.stringify(label)});
    return btn && !btn.disabled;
  })()`, timeoutMs);
  const r = await evaluate(clickByText(label));
  if (r !== "ok") throw new Error(`click ${JSON.stringify(label)}: ${r}`);
}

// --- the scenario -------------------------------------------------------------

const uniq = Math.random().toString(36).slice(2, 8);
const EMAIL = `gui-e2e-${uniq}@test.local`;
const USERNAME = `guie2e${uniq}`;
const PASSWORD = "password12345";
const WS_NAME = `guiproj${uniq}`;
const SECRET = `API_KEY=gui-e2e-secret-${uniq}`;

async function main() {
  if (!existsSync(CLI_BIN)) throw new Error(`CLI binary not found at ${CLI_BIN} (run make build-cli)`);
  if (!existsSync(join(GUI_ROOT, "out", "main", "index.js"))) {
    throw new Error(`${GUI_ROOT}/out is not built (run npm run build in apps/gui)`);
  }

  console.log("== GUI e2e: daemon + Electron under a fake HOME ==");

  // 1. Start the daemon against the test backend, isolated keystore + socket.
  startChild(
    "daemon",
    CLI_BIN,
    ["daemon", "--all"],
    { HOME, SMUGGLE_REMOTE: REMOTE, SMUGGLE_KEYSTORE_DIR: KS },
  );
  await waitForSocket();
  ok("daemon is up on the test backend");

  // 2. Start the built app with CDP exposed and the folder picker pre-seeded.
  const { child: electron } = startChild("electron", join(GUI_ROOT, "node_modules", ".bin", "electron"), ["."], {
    HOME,
    SMUGGLE_BIN: CLI_BIN,
    SMUGGLE_E2E_DEBUG_PORT: "0", // OS-assigned; parsed from the DevTools line below
    SMUGGLE_E2E_PICK_DIR: WS_DIR,
  });

  // Electron logs "DevTools listening on ws://127.0.0.1:PORT/..." when the
  // remote-debugging-port switch is active. Wait for it, then connect.
  const devtoolsUrl = await (async () => {
    const deadline = Date.now() + 60_000;
    while (Date.now() < deadline) {
      try {
        const log = readFileSync(logFile("electron"), "utf8");
        const m = log.match(/DevTools listening on (ws:\/\/\S+)/);
        if (m) return m[1];
      } catch {}
      await sleep(300);
    }
    throw new Error("Electron never printed its DevTools endpoint");
  })();
  // The /json endpoint gives us the page target's own websocket URL. Note the
  // scheme flip: the DevTools line is ws://, but /json is plain HTTP.
  const base = devtoolsUrl.replace(/^ws/, "http").replace(/\/devtools\/browser\/.*$/, "");
  const targets = await (await fetch(`${base}/json`)).json();
  const page = targets.find((t) => t.type === "page");
  if (!page) throw new Error(`no page target among ${targets.map((t) => t.type).join(", ")}`);

  ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((res, rej) => {
    ws.onopen = res;
    ws.onerror = rej;
  });
  ws.onmessage = (ev) => {
    const msg = JSON.parse(typeof ev.data === "string" ? ev.data : ev.data.toString());
    if (msg.id && pendingCdp.has(msg.id)) {
      const { res, rej } = pendingCdp.get(msg.id);
      pendingCdp.delete(msg.id);
      if (msg.error) rej(new Error(msg.error.message));
      else res(msg.result);
    }
  };
  await cdp("Runtime.enable");
  ok("CDP connected to the app window");

  // 3. Cold start lands on the login screen (logged out).
  await waitFor("the login screen", `!!document.querySelector('input[type=email]')`);
  ok("cold start shows the login screen");

  // 4. Register through the real form; the recovery key must be shown once.
  await click("Sign up");
  await waitFor("the register form", `!!document.querySelector('input[type=email]')`);
  for (const [label, value] of [
    ["Username", USERNAME],
    ["Email", EMAIL],
    ["Password", PASSWORD],
    ["Confirm password", PASSWORD],
  ]) {
    const r = await evaluate(fillByLabel(label, value));
    if (r !== "ok") throw new Error(`fill ${label}: ${r}`);
  }
  await click("Create account");
  const recoveryKey = await waitFor("the recovery key reveal", `document.querySelector(".recovery-key")?.textContent?.trim() || null`);
  if (!/^SMGG-/.test(recoveryKey || "")) throw new Error(`recovery key has unexpected shape: ${recoveryKey}`);
  ok(`recovery key shown once (${recoveryKey.slice(0, 9)}…)`);

  // 5. Confirm-saved checkbox gates Continue.
  const contDisabledBefore = await evaluate(
    `(() => { const b = [...document.querySelectorAll("button")].find((x) => x.textContent.trim() === "Continue"); return b?.disabled ?? null; })()`,
  );
  if (contDisabledBefore !== true) throw new Error("Continue should be disabled before confirming the key is saved");
  await evaluate(`document.querySelector('input[type=checkbox]').click()`);
  await click("Continue");
  await waitFor("the home screen", hasText("You’re all set"));
  ok("register → recovery key → home");

  // 6. Log out and back in (the returning-user path).
  await click("Log out");
  await waitFor("the login screen again", `!!document.querySelector('input[type=email]')`);
  for (const [label, value] of [
    ["Email", EMAIL],
    ["Password", PASSWORD],
  ]) {
    const r = await evaluate(fillByLabel(label, value));
    if (r !== "ok") throw new Error(`fill ${label}: ${r}`);
  }
  await click("Log in");
  // Logout removes the cached account key along with the token, so a re-login
  // lands on the unlock screen — type the recovery key like a returning user
  // on a device that lost its key cache would.
  let landedOnUnlock = false;
  {
    const deadline = Date.now() + 15_000;
    while (Date.now() < deadline) {
      if (await evaluate(`!!document.querySelector('input[placeholder^="SMGG"]')`)) {
        landedOnUnlock = true;
        break;
      }
      if (await evaluate(hasText("You’re all set"))) break;
      await sleep(400);
    }
  }
  if (landedOnUnlock) {
    const r = await evaluate(fillByLabel("Recovery key", recoveryKey));
    if (r !== "ok") throw new Error(`fill recovery key: ${r}`);
    await click("Unlock");
    ok("logout → login → unlock (key cache cleared with the token)");
  }
  await waitFor("home after re-login", hasText("You’re all set"));
  ok("logout → login → home");

  // 7. Create a workspace through the real UI form (folder via the picker seam).
  await click("New workspace");
  await waitFor("the create form", `!!document.querySelector('input[placeholder="my-project"]')`);
  const r = await evaluate(fillByLabel("Name", WS_NAME));
  if (r !== "ok") throw new Error(`fill Name: ${r}`);
  await click("Choose folder…");
  await waitFor("the folder to be set", `[...document.querySelectorAll("button")].some((b) => b.textContent.trim() === ${JSON.stringify(WS_DIR)})`);
  await click("Create workspace");
  await waitFor(
    "the workspace in the list",
    `[...document.querySelectorAll(".list-row .title")].some((e) => e.textContent.includes(${JSON.stringify(WS_NAME)}))`,
  );
  ok(`workspace "${WS_NAME}" created through the app`);

  // 8. Open it, seed a .env on disk, and sync through the "Sync now" button.
  await evaluate(`[...document.querySelectorAll(".list-row")].find((b) => b.textContent.includes(${JSON.stringify(WS_NAME)}))?.click()`);
  await waitFor("the workspace detail screen", hasText("Just you so far."));
  // Give the daemon's watcher a moment to finish registering: a write in the
  // same second as workspace creation can land inside the fsnotify setup
  // window and be missed (the poll cycle would normally recover it, but the
  // manual sync below makes the assertion deterministic either way).
  await sleep(1500);
  writeFileSync(join(WS_DIR, ".env"), SECRET);
  await click("Sync now");
  await waitFor("the sync to complete", hasText("Last synced"), 60_000);
  await waitFor("the upload counter", hasText("↑1"), 60_000);
  ok("Sync now pushed the .env (↑1) and the screen reflects it");

  // 9. A second machine (plain CLI, its own keystore) clones and gets the file.
  const workspaces = await daemonRpc("workspace.list", undefined);
  const wsInfo = workspaces.find((w) => w.dir === WS_DIR);
  if (!wsInfo?.workspaceId) throw new Error(`workspace not registered on the daemon: ${JSON.stringify(workspaces)}`);
  const envB = {
    HOME,
    SMUGGLE_REMOTE: REMOTE,
    SMUGGLE_KEYSTORE_DIR: KS_B,
    SMUGGLE_EMAIL: EMAIL,
    SMUGGLE_PASSWORD: PASSWORD,
    SMUGGLE_RECOVERY_KEY: recoveryKey,
  };
  runCli(["login"], envB);
  runCli(["unlock"], envB);
  runCli(["clone", wsInfo.workspaceId, DEST_B], envB);
  const clonedSecret = readFileSync(join(DEST_B, ".env"), "utf8");
  if (clonedSecret !== SECRET) throw new Error(`machine B got "${clonedSecret}", expected "${SECRET}"`);
  ok("second machine cloned the workspace and received the .env");

  // 10. Zero-knowledge spot check: the plaintext secret never touched storage
  //     (the test server's data dir is wherever the orchestrator put it).
  if (process.env.SERVER_DATA) {
    const grep = spawnSync("grep", ["-rls", "--", SECRET, process.env.SERVER_DATA], { encoding: "utf8" });
    if ((grep.stdout || "").trim()) fail(`plaintext secret found in server storage: ${grep.stdout.trim()}`);
    else ok("secret never appears in server storage");
  }
}

// --- runner -------------------------------------------------------------------

const overall = setTimeout(() => {
  console.log("  FAIL: overall timeout");
  failures++;
  stopAll();
  // Force-exit shortly after: child handles alone can keep the event loop
  // (and this process) alive past the point of usefulness.
  setTimeout(() => process.exit(1), 2500);
}, OVERALL_TIMEOUT_MS);
overall.unref();

// On failure, dump what the daemon itself thinks — the UI's status card and
// this script's assertions both read daemon state, so a mismatch here localizes
// the bug between daemon and renderer.
async function dumpDaemonState() {
  try {
    const [list, history] = await Promise.all([
      daemonRpc("workspace.list", undefined),
      daemonRpc("workspace.history", { dir: WS_DIR }),
    ]);
    console.log("  daemon workspace.list:", JSON.stringify(list));
    console.log("  daemon workspace.history:", JSON.stringify(history));
  } catch (err) {
    console.log("  daemon state dump failed:", err.message);
  }
}

main()
  .catch(async (err) => {
    fail(err.message);
    await dumpDaemonState();
  })
  .finally(async () => {
    clearTimeout(overall);
    stopAll();
    try {
      ws?.close();
    } catch {}
    await sleep(300);
    console.log(`\n== GUI E2E RESULT: ${failures === 0 ? "all checks passed" : `${failures} failure(s)`} ==`);
    if (failures > 0) {
      console.log(`logs: ${logFile("daemon")} / ${logFile("electron")}`);
    }
    if (!process.env.SMUGGLE_E2E_KEEP) rmSync(TMP, { recursive: true, force: true });
    else console.log(`(kept ${TMP} for inspection)`);
    // Force-exit even if a child somehow outlived its kill — the logs are
    // already on disk, and nothing else needs the event loop.
    process.exit(failures === 0 ? 0 : 1);
  });