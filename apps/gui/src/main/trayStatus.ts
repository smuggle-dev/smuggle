import { join } from "node:path";
import { app, Menu, nativeTheme, shell, Tray } from "electron";
import type { RpcClient } from "./rpcClient";

export const DOCS_URL = "https://smuggle.dev/docs";

type StatusColor = "green" | "orange" | "red";

const POLL_INTERVAL_MS = 4000;

// A dark menu bar needs a LIGHT icon for contrast and vice versa — "dark"/
// "light" here names the ICON's own color, the inverse of the menu bar's
// current appearance. Unlike a macOS "template" image, these are full-color
// (the status dot), so the OS can't auto-adapt them for us; we track
// nativeTheme ourselves instead.
function iconTheme(): "dark" | "light" {
  return nativeTheme.shouldUseDarkColors ? "light" : "dark";
}

function iconPath(color: StatusColor): string {
  const name = `trayIcon-${iconTheme()}-${color}.png`;
  return app.isPackaged ? join(process.resourcesPath, name) : join(__dirname, "../../resources", name);
}

// createStatusTray owns the tray icon's whole lifecycle: the context menu,
// click-to-open behavior, and polling the daemon to color the status dot —
// green (logged in, unlocked, nothing syncing or errored), orange (a
// workspace is actively syncing), red (not logged in, not unlocked, or a
// workspace reported an error). Defaults to red until the first poll
// resolves, and on any poll failure (daemon unreachable) — red is the "pay
// attention" state, the right default for "we don't actually know."
export function createStatusTray(getClient: () => Promise<RpcClient>, onOpen: () => void, onQuit: () => void): Tray {
  let color: StatusColor = "red";

  const tray = new Tray(iconPath(color));
  tray.setToolTip("smuggle");

  // Deliberately not tray.setContextMenu(): on macOS that menu also pops up
  // on a plain left-click, which would make left-click show the menu instead
  // of opening the window. Wiring click/right-click ourselves and popping
  // the menu up only for the latter keeps the two clicks doing one thing
  // each — left opens the app, right shows the menu.
  const menu = Menu.buildFromTemplate([
    { label: "Open smuggle", click: onOpen },
    { type: "separator" },
    { label: "Docs", click: () => shell.openExternal(DOCS_URL) },
    { type: "separator" },
    { label: "Quit smuggle", click: onQuit },
  ]);
  tray.on("click", onOpen);
  tray.on("right-click", () => tray.popUpContextMenu(menu));

  function applyIcon(): void {
    tray.setImage(iconPath(color));
  }

  nativeTheme.on("updated", applyIcon);

  async function computeColor(): Promise<StatusColor> {
    try {
      const client = await getClient();
      const auth = await client.call("auth.status", {});
      if (!auth.loggedIn || !auth.unlocked) return "red";
      const workspaces = await client.call("workspace.list");
      if (workspaces.some((w) => w.status?.state === "error")) return "red";
      if (workspaces.some((w) => w.status?.state === "syncing")) return "orange";
      return "green";
    } catch {
      return "red";
    }
  }

  async function poll(): Promise<void> {
    const next = await computeColor();
    if (next !== color) {
      color = next;
      applyIcon();
    }
  }

  poll();
  setInterval(poll, POLL_INTERVAL_MS);

  return tray;
}
