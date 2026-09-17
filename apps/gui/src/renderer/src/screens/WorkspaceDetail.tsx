import { useEffect, useState, type FormEvent } from "react";
import type { MemberInfo, WorkspaceInfo, WorkspaceStatus } from "../../../shared/rpc";
import { useAsyncAction } from "../useAsyncAction";
import { historyEntryColor, historyEntrySummary, lastSyncedLabel, statusColor, statusLabel } from "../workspaceStatus";
import ErrorBanner from "../components/ErrorBanner";

interface Props {
  dir: string;
  onBack: () => void;
}

// Same cadence as Home's own workspace.list poll, so status here doesn't lag
// noticeably behind what the list screen just showed.
const POLL_INTERVAL_MS = 4000;

export default function WorkspaceDetail({ dir, onBack }: Props) {
  const [workspace, setWorkspace] = useState<WorkspaceInfo | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [members, setMembers] = useState<MemberInfo[] | null>(null);
  const [membersError, setMembersError] = useState<string | null>(null);
  const [history, setHistory] = useState<WorkspaceStatus[] | null>(null);
  const [inviteUsername, setInviteUsername] = useState("");
  const [revokingUsername, setRevokingUsername] = useState<string | null>(null);
  const syncNow = useAsyncAction<unknown>();
  const invite = useAsyncAction<{ ok: boolean }>();
  const revoke = useAsyncAction<{ ok: boolean }>();

  // No workspace.get — reuse the same list the Home screen shows and pick
  // this one out of it, rather than adding a second daemon method for what
  // is otherwise identical data.
  function refreshWorkspace() {
    window.api
      .rpc("workspace.list")
      .then((ws) => {
        const found = ws.find((w) => w.dir === dir) ?? null;
        setWorkspace(found);
        setLoadError(found ? null : "This workspace is no longer registered on this device.");
      })
      .catch((err: unknown) => setLoadError((err as Error).message));
  }

  function refreshMembers() {
    window.api
      .rpc("workspace.members.list", { dir })
      .then((ms) => {
        setMembers(ms);
        setMembersError(null);
      })
      .catch((err: unknown) => setMembersError((err as Error).message));
  }

  // Best-effort — a history hiccup shouldn't block the rest of the screen,
  // so failures here are silent rather than another error banner.
  function refreshHistory() {
    window.api
      .rpc("workspace.history", { dir })
      .then(setHistory)
      .catch(() => {});
  }

  useEffect(() => {
    refreshWorkspace();
    refreshHistory();
    const interval = setInterval(() => {
      refreshWorkspace();
      refreshHistory();
    }, POLL_INTERVAL_MS);
    return () => clearInterval(interval);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [dir]);

  useEffect(() => {
    refreshMembers();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [dir]);

  async function onSyncNow() {
    const result = await syncNow.run(() => window.api.rpc("workspace.syncNow", { dir }));
    if (result) {
      refreshWorkspace();
      refreshHistory();
    }
  }

  async function onInvite(e: FormEvent) {
    e.preventDefault();
    const result = await invite.run(() => window.api.rpc("workspace.members.invite", { dir, username: inviteUsername }));
    if (result) {
      setInviteUsername("");
      refreshMembers();
    }
  }

  async function onRevoke(username: string) {
    setRevokingUsername(username);
    const result = await revoke.run(() => window.api.rpc("workspace.members.revoke", { dir, username }));
    setRevokingUsername(null);
    if (result) refreshMembers();
  }

  if (!workspace) {
    return (
      <>
        {loadError ? <ErrorBanner message={loadError} /> : <p className="muted">Loading&hellip;</p>}
        <button className="btn-link" onClick={onBack}>
          &larr; Workspaces
        </button>
      </>
    );
  }

  const synced = lastSyncedLabel(workspace.status?.lastSyncedAt);
  const result = workspace.status?.lastResult;

  return (
    <>
      <button className="btn-link" onClick={onBack}>
        &larr; Workspaces
      </button>
      <h2>{workspace.name ?? workspace.workspaceId ?? workspace.dir}</h2>
      <small style={{ wordBreak: "break-all" }}>{workspace.dir}</small>

      <div className="card" style={{ display: "flex", flexDirection: "column", gap: "0.6rem" }}>
        <div style={{ display: "flex", alignItems: "center", gap: "0.5rem" }}>
          <span className={`status-dot status-dot--${statusColor(workspace)}`} aria-hidden />
          <strong>{statusLabel(workspace)}</strong>
        </div>
        {synced && <small>Last synced {synced}</small>}
        {result && (
          <small>
            &uarr;{result.uploaded} &darr;{result.downloaded} &times;{result.deleted}
            {result.conflicts?.length ? ` · ${result.conflicts.length} conflict copy` : ""}
          </small>
        )}
        {syncNow.error && <ErrorBanner message={syncNow.error} />}
        <button className="btn btn-secondary" onClick={onSyncNow} disabled={syncNow.pending || workspace.locked}>
          {syncNow.pending ? "Syncing…" : "Sync now"}
        </button>
      </div>

      <div className="card" style={{ display: "flex", flexDirection: "column", gap: "0.6rem" }}>
        <p>
          <strong>Members</strong>
        </p>
        {membersError && <ErrorBanner message={membersError} />}
        {!membersError && members === null && <p className="muted">Loading&hellip;</p>}
        {members?.length === 0 && <small>Just you so far.</small>}
        {members && members.length > 0 && (
          <div>
            {members.map((m) => (
              <div key={m.username} className="list-row" style={{ cursor: "default" }}>
                <span className="title">
                  {m.username} <small className="muted">{m.role}</small>
                </span>
                <button
                  className="btn-link"
                  onClick={() => onRevoke(m.username)}
                  disabled={revoke.pending && revokingUsername === m.username}
                >
                  {revoke.pending && revokingUsername === m.username ? "Removing…" : "Remove"}
                </button>
              </div>
            ))}
          </div>
        )}
        <form onSubmit={onInvite} style={{ display: "flex", gap: "0.5rem" }}>
          <input
            type="text"
            placeholder="username"
            value={inviteUsername}
            onChange={(e) => setInviteUsername(e.target.value)}
            required
            style={{ flex: 1 }}
          />
          <button className="btn btn-secondary" type="submit" disabled={invite.pending || inviteUsername.length === 0}>
            {invite.pending ? "Inviting…" : "Invite"}
          </button>
        </form>
        {invite.error && <ErrorBanner message={invite.error} />}
      </div>

      <div className="card" style={{ display: "flex", flexDirection: "column", gap: "0.6rem" }}>
        <p>
          <strong>Recent activity</strong>
        </p>
        {history?.length === 0 && <small>No sync attempts yet.</small>}
        {history && history.length > 0 && (
          <div>
            {[...history].reverse().map((h, i) => (
              // No stable id on a status report — index into a list that
              // only grows at the front (newest prepended here) is fine.
              <div key={i} className="list-row" style={{ cursor: "default" }}>
                <span className={`status-dot status-dot--${historyEntryColor(h)}`} aria-hidden />
                <span className="title">{historyEntrySummary(h)}</span>
                <small>{lastSyncedLabel(h.at) ?? ""}</small>
              </div>
            ))}
          </div>
        )}
      </div>
    </>
  );
}
