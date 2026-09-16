import { useEffect, useState } from "react";
import type { AuthStatusResult } from "../../shared/rpc";

type Connection =
  | { state: "connecting" }
  | { state: "connected"; status: AuthStatusResult }
  | { state: "error"; message: string };

export default function App() {
  const [conn, setConn] = useState<Connection>({ state: "connecting" });

  useEffect(() => {
    let cancelled = false;
    window.api
      .rpc("auth.status")
      .then((status) => {
        console.log("auth.status resolved:", JSON.stringify(status));
        if (!cancelled) setConn({ state: "connected", status });
      })
      .catch((err: unknown) => {
        console.error("auth.status failed:", (err as Error).message);
        if (!cancelled) setConn({ state: "error", message: (err as Error).message });
      });
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <main className="shell">
      <h1>Smuggle</h1>
      {conn.state === "connecting" && (
        <p className="muted">Connecting to the sync daemon&hellip;</p>
      )}
      {conn.state === "error" && (
        <div className="card error">
          <strong>Couldn&rsquo;t reach the daemon</strong>
          <p>{conn.message}</p>
        </div>
      )}
      {conn.state === "connected" && (
        <div className="card">
          <dl>
            <dt>Server</dt>
            <dd>{conn.status.remote}</dd>
            <dt>Logged in</dt>
            <dd>{conn.status.loggedIn ? "yes" : "no"}</dd>
            <dt>Unlocked</dt>
            <dd>{conn.status.unlocked ? "yes" : "no"}</dd>
          </dl>
        </div>
      )}
    </main>
  );
}
