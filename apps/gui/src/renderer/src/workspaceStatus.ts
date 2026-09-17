import type { WorkspaceInfo, WorkspaceStatus } from "../../shared/rpc";

export type StatusColor = "green" | "orange" | "red" | "gray";

// Mirrors the tray icon's dot logic (src/main/trayStatus.ts computeColor),
// scoped to a single workspace instead of the whole app: locked or errored
// is red, actively syncing is orange, caught up is green. Gray is this
// screen's own addition — no status yet because the daemon hasn't
// reconciled this workspace into its watch list on this tick, not an error.
export function statusColor(w: WorkspaceInfo): StatusColor {
  if (w.locked) return "red";
  if (!w.status) return "gray";
  if (w.status.state === "error") return "red";
  if (w.status.state === "syncing") return "orange";
  return "green";
}

export function statusLabel(w: WorkspaceInfo): string {
  if (w.locked) return "Locked";
  if (!w.status) return "Not yet watched";
  if (w.status.state === "error") return w.status.lastError || "Error";
  if (w.status.state === "syncing") return "Syncing…";
  return "Up to date";
}

// The daemon reports a Go zero-value time.Time ("0001-...") until the
// first sync attempt completes — treat anything before the Unix epoch as
// "never happened" rather than rendering a year-1 date.
export function lastSyncedLabel(iso: string | undefined): string | null {
  if (!iso) return null;
  const date = new Date(iso);
  if (date.getUTCFullYear() < 1971) return null;
  return date.toLocaleString();
}

// workspace.history entries are always terminal (never "syncing" — the
// agent only records outcomes, see internal/agent.History), so unlike
// statusColor/statusLabel above there's no locked/undefined/syncing case
// to handle here.
export function historyEntryColor(status: WorkspaceStatus): StatusColor {
  return status.state === "error" ? "red" : "green";
}

export function historyEntrySummary(status: WorkspaceStatus): string {
  if (status.state === "error") return status.lastError || "Error";
  const r = status.lastResult;
  if (!r) return "Synced";
  const parts = [`↑${r.uploaded}`, `↓${r.downloaded}`, `×${r.deleted}`];
  if (r.conflicts?.length) parts.push(`${r.conflicts.length} conflict copy`);
  return parts.join(" ");
}
