import { join } from "node:path";
import { app, BrowserWindow, dialog, ipcMain, Menu, Tray } from "electron";
import { ensureDaemonRunning } from "./daemon";
import type { RpcClient } from "./rpcClient";
import type { RpcMethodName, RpcMethods } from "../shared/rpc";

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
  const result = await dialog.showOpenDialog({
    properties: ["openDirectory", "createDirectory"],
  });
  if (result.canceled || result.filePaths.length === 0) return null;
  return result.filePaths[0];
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

function createTray(): void {
  // Electron treats a filename containing "Template" as a macOS template
  // image automatically (recolored for light/dark menu bars, no manual
  // nativeImage.setTemplateImage call needed). resources/ isn't bundled
  // through electron-vite's asset pipeline — it's referenced by absolute
  // path directly from the app's resources directory instead.
  const iconPath = app.isPackaged
    ? join(process.resourcesPath, "iconTemplate.png")
    : join(__dirname, "../../resources/iconTemplate.png");
  const tray = new Tray(iconPath);
  tray.setToolTip("smuggle");
  tray.setContextMenu(
    Menu.buildFromTemplate([
      { label: "Open smuggle", click: showWindow },
      { type: "separator" },
      {
        label: "Quit smuggle",
        click: () => {
          isQuitting = true;
          app.quit();
        },
      },
    ]),
  );
  tray.on("click", showWindow);
}

app.whenReady().then(() => {
  // Tray-only, like the smuggle-tray app it replaces — no permanent Dock
  // icon for a background sync utility that's mostly not being looked at.
  if (process.platform === "darwin") app.dock?.hide();
  createTray();
  mainWindow = createWindow();
  app.on("activate", () => showWindow());
});

app.on("before-quit", () => {
  isQuitting = true;
});

app.on("window-all-closed", () => {
  // Never quit on window close — see the close handler above. The window
  // is hidden, not destroyed, so "all closed" only fires on deliberate quit.
});
