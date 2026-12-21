import { join } from "node:path";
import { app, BrowserWindow, dialog, ipcMain, shell } from "electron";
import { autoUpdater } from "electron-updater";
import { ensureDaemonRunning } from "./daemon";
import { createStatusTray, DOCS_URL } from "./trayStatus";
import type { RpcClient } from "./rpcClient";
import type { RpcMethodName, RpcMethods } from "../shared/rpc";
import type { AccountSummary, PlanSlug } from "../shared/billing";

// E2E test seam: expose Chromium's remote debugging port so scripts/e2e.mjs
// can drive the renderer over CDP. Set only by the test harness.
if (process.env.SMUGGLE_E2E_DEBUG_PORT) {
  app.commandLine.appendSwitch("remote-debugging-port", process.env.SMUGGLE_E2E_DEBUG_PORT);
}

let daemonClient: RpcClient | null = null;
let daemonConnecting: Promise<RpcClient> | null = null;

// getDaemonClient returns a live connection, establishing (or re-establishing,
// if the previous one died) one on demand rather than eagerly at startup —
// so the very first RPC call is what triggers "start the daemon if it's not
// running", matching the docs/ROADMAP.md plan.
async function getDaemonClient(): Promise<RpcClient> {
  if (daemonClient) return daemonClient;
  if (!daemonConnecting) {
    daemonConnecting = ensureDaemonRunning((msg) => console.log("[daemon]", msg))
      .then((client) => {
        daemonClient = client;
        daemonConnecting = null;
        console.log("[daemon] connected");
        return client;
      })
      .catch((err) => {
        daemonConnecting = null;
        throw err;
      });
  }
  return daemonConnecting;
}

ipcMain.handle(
  "rpc:call",
  async <M extends RpcMethodName>(_event: Electron.IpcMainInvokeEvent, method: M, params: RpcMethods[M]["params"]) => {
    const client = await getDaemonClient();
    try {
      return await client.call(method, params);
    } catch (err) {
      // The connection may have died (daemon restarted, crashed, etc.) —
      // drop it so the next call reconnects instead of failing forever.
      if (client === daemonClient) daemonClient = null;
      throw err;
    }
  },
);

ipcMain.handle("dialog:pickDirectory", async () => {
  // E2E test seam: a native open dialog can't be driven over CDP, so the
  // test harness pre-seeds the folder the picker should return.
  if (process.env.SMUGGLE_E2E_PICK_DIR) return process.env.SMUGGLE_E2E_PICK_DIR;
  const result = await dialog.showOpenDialog({
    properties: ["openDirectory", "createDirectory"],
  });
  if (result.canceled || result.filePaths.length === 0) return null;
  return result.filePaths[0];
});

// A specific, named action rather than a generic openExternal(url) — the
// renderer gets to open exactly this one URL, not anywhere it wants.
ipcMain.handle("shell:openDocs", () => shell.openExternal(DOCS_URL));

// Billing talks straight to apps/web's HTTPS API (not the Go daemon — see
// docs/ROADMAP.md) using the bearer token auth.token hands back. Two named
// handlers rather than a generic "fetch this URL" bridge: the renderer can
// ask for its own account summary or start a checkout, nothing else.
async function billingFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const client = await getDaemonClient();
  const { remote, token } = await client.call("auth.token", {});
  const res = await fetch(new URL(path, remote), {
    ...init,
    headers: { ...init?.headers, authorization: `Bearer ${token}` },
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error((data as { error?: string }).error || `request failed (${res.status})`);
  return data as T;
}

ipcMain.handle("billing:getAccount", () => billingFetch<AccountSummary>("/api/me"));

ipcMain.handle("billing:checkout", async (_event, plan: PlanSlug) => {
  const { url } = await billingFetch<{ url: string }>("/api/billing/checkout", {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ plan }),
  });
  // Creem's checkout is a hosted page, not something to embed in the app
  // window — same reasoning as the docs link opening externally.
  await shell.openExternal(url);
});

// The onboarding flow (and most of what's built so far) is a single
// centered column, not a dense desktop layout — a narrow, phone-proportioned
// window suits it better than a wide one with empty space on either side.
// Width is capped so resizing can't turn it back into a wide window; height
// is free to grow. Revisit once Phase C adds denser table/list UI.
const WINDOW_WIDTH = 420;
const WINDOW_HEIGHT = 800;
const WINDOW_MIN_WIDTH = 380;
const WINDOW_MAX_WIDTH = 460;
const WINDOW_MIN_HEIGHT = 640;

let mainWindow: BrowserWindow | null = null;
let isQuitting = false;

function createWindow(): BrowserWindow {
  const win = new BrowserWindow({
    width: WINDOW_WIDTH,
    height: WINDOW_HEIGHT,
    minWidth: WINDOW_MIN_WIDTH,
    maxWidth: WINDOW_MAX_WIDTH,
    minHeight: WINDOW_MIN_HEIGHT,
    show: false,
    titleBarStyle: "hiddenInset",
    webPreferences: {
      preload: join(__dirname, "../preload/index.js"),
      sandbox: true,
      contextIsolation: true,
      nodeIntegration: false,
    },
  });

  // Surfaced in the main process's own stdout — useful in dev, and cheap to
  // leave in since it only ever logs, never blocks anything.
  win.webContents.on("console-message", (event) => {
    console.log(`[renderer:${event.level}]`, event.message);
  });

  // This is a menu-bar utility, not a document window — closing it (the red
  // traffic light) should hide it, not quit the app or its background sync.
  // Only the tray's "Quit smuggle" actually quits.
  win.on("close", (event) => {
    if (!isQuitting) {
      event.preventDefault();
      win.hide();
    }
  });

  win.once("ready-to-show", () => win.show());

  if (process.env.ELECTRON_RENDERER_URL) {
    win.loadURL(process.env.ELECTRON_RENDERER_URL);
  } else {
    win.loadFile(join(__dirname, "../renderer/index.html"));
  }

  return win;
}

function showWindow(): void {
  if (!mainWindow || mainWindow.isDestroyed()) {
    mainWindow = createWindow();
    return;
  }
  mainWindow.show();
  mainWindow.focus();
}

// checkForUpdatesAndNotify only over a packaged build — electron-updater
// looks for app-update.yml next to the executable, which only exists in a
// build electron-builder produced, not `electron-vite dev`. This is a
// tray-resident app that can stay open for days, so a single startup check
// isn't enough; re-check periodically too.
const UPDATE_CHECK_INTERVAL_MS = 6 * 60 * 60 * 1000;

function checkForUpdates(): void {
  autoUpdater.checkForUpdatesAndNotify().catch((err) => console.log("[updater]", err));
}

app.whenReady().then(() => {
  // Tray-only, like the smuggle-tray app it replaces — no permanent Dock
  // icon for a background sync utility that's mostly not being looked at.
  if (process.platform === "darwin") app.dock?.hide();
  createStatusTray(getDaemonClient, showWindow, () => {
    isQuitting = true;
    app.quit();
  });
  mainWindow = createWindow();
  app.on("activate", () => showWindow());

  if (app.isPackaged) {
    checkForUpdates();
    setInterval(checkForUpdates, UPDATE_CHECK_INTERVAL_MS);
  }
});

app.on("before-quit", () => {
  isQuitting = true;
});

app.on("window-all-closed", () => {
  // Never quit on window close — see the close handler above. The window
  // is hidden, not destroyed, so "all closed" only fires on deliberate quit.
});
