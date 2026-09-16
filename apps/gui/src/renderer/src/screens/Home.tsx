import { useEffect, useState } from "react";
import type { AuthStatusResult, WorkspaceInfo } from "../../../shared/rpc";
import { useAsyncAction } from "../useAsyncAction";
import ErrorBanner from "../components/ErrorBanner";
import icon from "../assets/icon.svg";

interface Props {
  onLoggedOut: () => void;
}

// Placeholder home screen — Phase C replaces this with the real workspace
// list, sync status, and member management. For now it just confirms the
// onboarding loop closed, and gives a way to log out to re-test it.
export default function Home({ onLoggedOut }: Props) {
  const [workspaces, setWorkspaces] = useState<WorkspaceInfo[] | null>(null);
  const [listError, setListError] = useState<string | null>(null);
  const logout = useAsyncAction<AuthStatusResult>();

  useEffect(() => {
    window.api
      .rpc("workspace.list")
      .then(setWorkspaces)
      .catch((err: unknown) => setListError((err as Error).message));
  }, []);

  async function onLogout() {
    const result = await logout.run(() => window.api.rpc("auth.logout", {}));
    if (result) onLoggedOut();
  }

  return (
    <>
      <h2>You&rsquo;re all set</h2>
      <p className="muted">This device is logged in and unlocked.</p>

      <div className="card">
        <p>
          <strong>Workspaces</strong>
        </p>
        {listError && <ErrorBanner message={listError} />}
        {!listError && workspaces === null && <p className="muted">Loading&hellip;</p>}
        {workspaces?.length === 0 && (
          <div style={{ display: "flex", flexDirection: "column", alignItems: "center", gap: "0.6rem", padding: "0.75rem 0 0.25rem", textAlign: "center" }}>
            <img src={icon} alt="" style={{ width: 40, height: 40, opacity: 0.7 }} />
            <small>Nothing here yet — workspace creation is coming in the next part of the app.</small>
          </div>
        )}
        {workspaces && workspaces.length > 0 && (
          <ul>
            {workspaces.map((w) => (
              <li key={w.dir}>
                {w.workspaceId ?? w.dir} {w.locked && "(locked)"}
              </li>
            ))}
          </ul>
        )}
      </div>

      {logout.error && <ErrorBanner message={logout.error} />}
      <button className="btn btn-secondary" onClick={onLogout} disabled={logout.pending}>
        {logout.pending ? "Logging out…" : "Log out"}
      </button>
    </>
  );
}
