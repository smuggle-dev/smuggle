import { join } from "node:path";
import { app, BrowserWindow, ipcMain } from "electron";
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

function createWindow(): void {
  const win = new BrowserWindow({
    width: 1000,
    height: 700,
    minWidth: 720,
    minHeight: 480,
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

  if (process.env.ELECTRON_RENDERER_URL) {
    win.loadURL(process.env.ELECTRON_RENDERER_URL);
  } else {
    win.loadFile(join(__dirname, "../renderer/index.html"));
  }
}

app.whenReady().then(() => {
  createWindow();
  app.on("activate", () => {
    if (BrowserWindow.getAllWindows().length === 0) createWindow();
  });
});

app.on("window-all-closed", () => {
  if (process.platform !== "darwin") app.quit();
});
