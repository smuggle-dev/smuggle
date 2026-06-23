import { redirect } from "next/navigation";
import { currentUser } from "@/lib/session";
import { store } from "@/lib/store";
import LogoutButton from "../components/LogoutButton";

export const dynamic = "force-dynamic";

export default async function Dashboard() {
  const user = await currentUser();
  if (!user) redirect("/login");

  const workspaces = await store().listWorkspacesByOwner(user.id);

  return (
    <main className="container">
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
        <div>
          <h1 style={{ marginBottom: 0 }}>Your workspaces</h1>
          <p className="muted" style={{ marginTop: 4 }}>
            Signed in as {user.email}
          </p>
        </div>
        <LogoutButton />
      </div>

      {workspaces.length === 0 ? (
        <div className="feature" style={{ marginTop: "1.5rem" }}>
          <h3>No workspaces yet</h3>
          <p>
            Create one from the CLI: log in, then <code>smuggle init &lt;folder&gt;</code>. It’ll show
            up here.
          </p>
        </div>
      ) : (
        <ul className="ws-list">
          {workspaces.map((w) => (
            <li key={w.id} className="ws-item">
              <code>{w.id}</code>
              <span className="pill">owner: you</span>
            </li>
          ))}
        </ul>
      )}

      <section style={{ marginTop: "2.5rem" }}>
        <h2 style={{ fontSize: "1.05rem" }}>Add this account on another machine</h2>
        <pre className="codeblock">
          <code>{`smuggle login                 # same account
smuggle clone <workspace-id> <dir>
# paste your recovery key once, then it's cached`}</code>
        </pre>
        <p className="muted" style={{ fontSize: "0.85rem" }}>
          Your recovery key was shown once at <code>smuggle init</code>. It’s the only thing that can
          decrypt a workspace on a new device — keep it in your password manager.
        </p>
      </section>
    </main>
  );
}
