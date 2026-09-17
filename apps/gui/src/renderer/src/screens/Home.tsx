import { useEffect, useState } from "react";
import type { AuthStatusResult, DeviceStatusResult, WorkspaceInfo } from "../../../shared/rpc";
import { useAsyncAction } from "../useAsyncAction";
import { statusColor, statusLabel } from "../workspaceStatus";
import ErrorBanner from "../components/ErrorBanner";
import CreateWorkspaceForm from "../components/CreateWorkspaceForm";
import icon from "../assets/icon.svg";

interface Props {
  onLoggedOut: () => void;
  onOpenWorkspace: (dir: string) => void;
  onOpenSettings: () => void;
  onOpenBilling: () => void;
}

// Polls at the same cadence as the tray icon (src/main/trayStatus.ts) so the
// two stay roughly in sync without either one driving the other.
const POLL_INTERVAL_MS = 4000;

export default function Home({ onLoggedOut, onOpenWorkspace, onOpenSettings, onOpenBilling }: Props) {
  const [workspaces, setWorkspaces] = useState<WorkspaceInfo[] | null>(null);
  const [listError, setListError] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);
  const [device, setDevice] = useState<DeviceStatusResult | null>(null);
  const logout = useAsyncAction<AuthStatusResult>();

  function refreshList() {
    window.api
      .rpc("workspace.list")
      .then((ws) => {
        setWorkspaces(ws);
        setListError(null);
      })
      .catch((err: unknown) => setListError((err as Error).message));
  }

  useEffect(() => {
    refreshList();
    const interval = setInterval(refreshList, POLL_INTERVAL_MS);
    return () => clearInterval(interval);
  }, []);
  // Same id/name every workspace on this machine stamps as "last changed
  // by" — surfacing it here is just so a user can recognize their own
  // device; renaming it is a `smuggle device rename` CLI-only affordance
  // for now.
  useEffect(() => {
    window.api.rpc("device.status").then(setDevice).catch(() => setDevice(null));
  }, []);

  async function onLogout() {
    const result = await logout.run(() => window.api.rpc("auth.logout", {}));
    if (result) onLoggedOut();
  }

  return (
    <>
      <h2>You&rsquo;re all set</h2>
      <p className="muted">
        {device ? <>{device.name} is logged in and unlocked.</> : "This device is logged in and unlocked."}
      </p>

      {creating ? (
        <CreateWorkspaceForm
          onCreated={() => {
            setCreating(false);
            refreshList();
          }}
          onCancel={() => setCreating(false)}
        />
      ) : (
        <>
          <div className="card">
            <p>
              <strong>Workspaces</strong>
            </p>
            {listError && <ErrorBanner message={listError} />}
            {!listError && workspaces === null && <p className="muted">Loading&hellip;</p>}
            {workspaces?.length === 0 && (
              <div
                style={{
                  display: "flex",
                  flexDirection: "column",
                  alignItems: "center",
                  gap: "0.6rem",
                  padding: "0.75rem 0 0.25rem",
                  textAlign: "center",
                }}
              >
                <img src={icon} alt="" style={{ width: 40, height: 40, opacity: 0.7 }} />
                <small>Nothing here yet — create your first workspace below.</small>
              </div>
            )}
            {workspaces && workspaces.length > 0 && (
              <div>
                {workspaces.map((w) => (
                  <button key={w.dir} className="list-row" onClick={() => onOpenWorkspace(w.dir)}>
                    <span className={`status-dot status-dot--${statusColor(w)}`} aria-hidden />
                    <span className="title">{w.name ?? w.workspaceId ?? w.dir}</span>
                    <small>{statusLabel(w)}</small>
                    <span className="chevron" aria-hidden>
                      &rsaquo;
                    </span>
                  </button>
                ))}
              </div>
            )}
          </div>

          <button className="btn btn-primary" onClick={() => setCreating(true)}>
            New workspace
          </button>
        </>
      )}

      {logout.error && <ErrorBanner message={logout.error} />}
      <button className="btn btn-secondary" onClick={onLogout} disabled={logout.pending}>
        {logout.pending ? "Logging out…" : "Log out"}
      </button>

      <div style={{ display: "flex", justifyContent: "center", gap: "1.25rem" }}>
        <button className="btn-link" onClick={onOpenBilling}>
          Billing
        </button>
        <button className="btn-link" onClick={onOpenSettings}>
          Settings
        </button>
        <button className="btn-link" onClick={() => window.api.openDocs()}>
          Docs
        </button>
      </div>
    </>
  );
}
