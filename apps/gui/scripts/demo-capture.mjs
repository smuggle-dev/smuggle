#!/usr/bin/env node
// Captures a demo GIF of the desktop app by driving the real flow over CDP
// (the same harness shape as e2e.mjs) while Chromium screencasts the window,
// then assembles the frames with ffmpeg at their real wall-clock pacing.
//
// The story the GIF tells, in one loop: create an account and see the
// recovery key once → land on home → open a workspace → "Sync now" turns the
// status green with an upload counter. (The second machine is described in
// the README caption; two app windows in one frame would need window
// positioning the renderer can't drive over CDP.)
//
// Usage: E2E_REMOTE=http://localhost:8791 SMUGGLE_BIN=../../bin/smuggle \
//          node scripts/demo-capture.mjs
// Output: ../../branding/demo.gif (plus frames under $TMPDIR for inspection)
import { spawn, spawnSync, execFileSync } from "node:child_process";
import { existsSync, mkdtempSync, openSync, readFileSync, rmSync, writeFileSync, mkdirSync } from "node:fs";
import { createConnection } from "node:net";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const GUI_ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const REMOTE = (process.env.E2E_REMOTE || "http://localhost:8787").replace(/\/$/, "");
const CLI_BIN = resolve(GUI_ROOT, process.env.SMUGGLE_BIN || "../../bin/smuggle");
const OUT_GIF = resolve(GUI_ROOT, "../../branding/demo.gif");

const TMP = mkdtempSync("/tmp/smuggle-demo.XXXXXX");
const FRAMES = join(TMP, "frames");
mkdirSync(FRAMES);

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const children = [];
function startChild(name, bin, args, env) {
  const out = openSync(join(TMP, `${name}.log`), "w");
  const child = spawn(bin, args, { cwd: GUI_ROOT, env: { ...process.env, ...env }, stdio: ["ignore", out, out], detached: true });
  children.push(child);
  return child;
}
function stopAll() {
  for (const c of children) {
    try { process.kill(-c.pid, "SIGKILL"); } catch {}
  }
}

const SOCKET = join(TMP, "home", "Library", "Application Support", "smuggle", "agent.sock");
async function waitForSocket(timeoutMs = 30_000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (existsSync(SOCKET)) return;
    await sleep(300);
  }
  throw new Error("daemon socket never appeared");
}

// --- CDP --------------------------------------------------------------------
let ws = null;
let cdpId = 0;
const pendingCdp = new Map();
function cdp(method, params = {}) {
  return new Promise((res, rej) => {
    const id = ++cdpId;
    pendingCdp.set(id, { res, rej });
    ws.send(JSON.stringify({ id, method, params }));
    setTimeout(() => { if (pendingCdp.delete(id)) rej(new Error(`CDP ${method} timed out`)); }, 30_000);
  });
}
async function evaluate(expression) {
  const r = await cdp("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
  if (r.exceptionDetails) throw new Error("page JS error: " + (r.exceptionDetails.exception?.description || r.exceptionDetails.text));
  return r.result?.value;
}
async function waitFor(label, js, timeoutMs = 30_000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try { const v = await evaluate(js); if (v) return v; } catch {}
    await sleep(300);
  }
  throw new Error(`timed out waiting for ${label}`);
}
const hasText = (t) => `document.body.innerText.includes(${JSON.stringify(t)})`;
const click = (text) => `(() => { const b = [...document.querySelectorAll("button")].find((x) => x.textContent.trim() === ${JSON.stringify(text)} && !x.disabled); if (b) { b.click(); return "ok"; } return "no"; })()`;
const fill = (labelText, value) => `(() => { const l = [...document.querySelectorAll("label")].find((x) => x.textContent.trim().startsWith(${JSON.stringify(labelText)})); if (!l) return "no-label"; const i = l.querySelector("input"); const set = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, "value").set; set.call(i, ${JSON.stringify(value)}); i.dispatchEvent(new Event("input", { bubbles: true })); return "ok"; })()`;

// --- capture ----------------------------------------------------------------
const uniq = Math.random().toString(36).slice(2, 8);
const EMAIL = `demo-${uniq}@test.local`;
const USERNAME = `demo${uniq}`;
const WS_NAME = `demoproj${uniq}`;
const WS_DIR = join(TMP, "workspace");
mkdirSync(WS_DIR);

let frameCount = 0;
const durations = []; // seconds per frame, from screencast timestamps
let lastTs = null;

async function main() {
  startChild("daemon", CLI_BIN, ["daemon", "--all"], {
    HOME: join(TMP, "home"),
    SMUGGLE_REMOTE: REMOTE,
    SMUGGLE_KEYSTORE_DIR: join(TMP, "ks"),
  });
  await waitForSocket();

  const { child: electron } = (() => {
    const out = openSync(join(TMP, "electron.log"), "w");
    const c = spawn(join(GUI_ROOT, "node_modules", ".bin", "electron"), ["."], {
      cwd: GUI_ROOT,
      env: {
        ...process.env,
        HOME: join(TMP, "home"),
        SMUGGLE_BIN: CLI_BIN,
        SMUGGLE_E2E_DEBUG_PORT: "0",
        SMUGGLE_E2E_PICK_DIR: WS_DIR,
      },
      stdio: ["ignore", out, out],
      detached: true,
    });
    children.push(c);
    return { child: c };
  })();

  const devtoolsUrl = await (async () => {
    const deadline = Date.now() + 60_000;
    while (Date.now() < deadline) {
      const m = readFileSync(join(TMP, "electron.log"), "utf8").match(/DevTools listening on (ws:\/\/\S+)/);
      if (m) return m[1];
      await sleep(300);
    }
    throw new Error("no DevTools endpoint");
  })();
  const base = devtoolsUrl.replace(/^ws/, "http").replace(/\/devtools\/browser\/.*$/, "");
  const page = (await (await fetch(`${base}/json`)).json()).find((t) => t.type === "page");
  ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej; });
  ws.onmessage = (ev) => {
    const msg = JSON.parse(typeof ev.data === "string" ? ev.data : ev.data.toString());
    if (msg.id && pendingCdp.has(msg.id)) {
      const { res, rej } = pendingCdp.get(msg.id);
      pendingCdp.delete(msg.id);
      msg.error ? rej(new Error(msg.error.message)) : res(msg.result);
    } else if (msg.method === "Page.screencastFrame") {
      // Pace frames by their real timestamps, clamped so a stalled frame
      // doesn't become a two-second freeze in the loop.
      const ts = msg.params.metadata.timestamp * 1000;
      if (lastTs !== null) durations.push(Math.min(1.0, Math.max(0.06, (ts - lastTs) / 1000)));
      lastTs = ts;
      const n = String(++frameCount).padStart(4, "0");
      writeFileSync(join(FRAMES, `frame-${n}.jpg`), Buffer.from(msg.params.data, "base64"));
      cdp("Page.screencastFrameAck", { sessionId: msg.params.sessionId }).catch(() => {});
    }
  };
  await cdp("Runtime.enable");
  await cdp("Page.enable");
  await cdp("Page.startScreencast", { format: "jpeg", quality: 80, maxWidth: 840, maxHeight: 1600, maxFrameRate: 12 });

  // --- the flow ---------------------------------------------------------------
  await waitFor("login screen", `!!document.querySelector('input[type=email]')`);
  await sleep(600);
  await evaluate(click("Sign up"));
  await waitFor("register form", `!!document.querySelector('input[type=email]')`);
  for (const [label, value] of [["Username", USERNAME], ["Email", EMAIL], ["Password", "password12345"], ["Confirm password", "password12345"]]) {
    await evaluate(fill(label, value));
  }
  await sleep(400);
  await evaluate(click("Create account"));
  const rk = await waitFor("recovery key", `document.querySelector(".recovery-key")?.textContent?.trim() || null`);
  console.log("recovery key:", rk?.slice(0, 9) + "…");
  await sleep(2500); // let the recovery-key moment land
  await evaluate(`document.querySelector('input[type=checkbox]').click()`);
  await evaluate(click("Continue"));
  await waitFor("home", hasText("You’re all set"));
  await sleep(800);
  await evaluate(click("New workspace"));
  await waitFor("create form", `!!document.querySelector('input[placeholder="my-project"]')`);
  await evaluate(fill("Name", WS_NAME));
  await sleep(300);
  await evaluate(click("Choose folder…"));
  await evaluate(click("Create workspace"));
  await waitFor("workspace in list", `[...document.querySelectorAll(".list-row .title")].some((e) => e.textContent.includes(${JSON.stringify(WS_NAME)}))`);
  await sleep(600);
  await evaluate(`[...document.querySelectorAll(".list-row")].find((b) => b.textContent.includes(${JSON.stringify(WS_NAME)}))?.click()`);
  await waitFor("detail", hasText("Just you so far."));
  await sleep(700);
  writeFileSync(join(WS_DIR, ".env"), `API_KEY=demo-secret-${uniq}`);
  await evaluate(click("Sync now"));
  await waitFor("uploaded", hasText("↑1"), 60_000);
  await sleep(2500); // hold on the green, synced state

  await cdp("Page.stopScreencast").catch(() => {});
  await sleep(300);

  // --- assemble ----------------------------------------------------------------
  if (frameCount < 2) throw new Error(`only ${frameCount} frames captured`);
  const list = join(TMP, "concat.txt");
  const lines = [];
  for (let i = 1; i <= frameCount; i++) {
    const n = String(i).padStart(4, "0");
    lines.push(`file 'frames/frame-${n}.jpg'`);
    lines.push(`duration ${(durations[i - 1] ?? 0.2).toFixed(3)}`);
  }
  // concat demuxer wants the last frame repeated without a trailing duration.
  lines.push(`file 'frames/frame-${String(frameCount).padStart(4, "0")}.jpg'`);
  writeFileSync(list, lines.join("\n") + "\n");
  execFileSync("ffmpeg", [
    "-y", "-f", "concat", "-safe", "0", "-i", list,
    "-vf", "scale=420:-1:flags=lanczos,split[s0][s1];[s0]palettegen=max_colors=160[p];[s1][p]paletteuse=dither=bayer:bayer_scale=4",
    "-loop", "0", OUT_GIF,
  ], { stdio: "inherit" });

  console.log(`frames: ${frameCount}, gif: ${OUT_GIF} (${readFileSync(OUT_GIF).length} bytes)`);
}

main()
  .catch((err) => {
    console.error("demo capture failed:", err.message);
    process.exitCode = 1;
  })
  .finally(async () => {
    await sleep(200);
    stopAll();
    await sleep(300);
    rmSync(TMP, { recursive: true, force: true });
  });