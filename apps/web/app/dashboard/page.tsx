import { redirect } from "next/navigation";
import { currentUser } from "@/lib/session";
import { store } from "@/lib/store";
import { isPlanSlug, QUOTA_WARNING_RATIO } from "@/lib/plans";
import LogoutButton from "../components/LogoutButton";
import WorkspaceList from "../components/WorkspaceList";
import BillingSection from "../components/BillingSection";

export const dynamic = "force-dynamic";

export default async function Dashboard() {
  const user = await currentUser();
  if (!user) redirect("/login");

  const workspaceRefs = await store().listWorkspacesByOwner(user.id);

  // Fetch names for each workspace to display slugs.
  const workspaces = (
    await Promise.all(
      workspaceRefs.map(async (w) => {
        const meta = await store().getMeta(w.id);
        return meta ? { id: w.id, name: meta.name } : null;
      })
    )
  ).filter((w): w is { id: string; name: string } => w !== null);

  const username = user.username || user.email.split("@")[0];
  const usedBytes = await store().totalBytesUsedByOwner(user.id);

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

      <BillingSection
        plan={isPlanSlug(user.plan) ? user.plan : "free"}
        usedBytes={usedBytes}
        quotaBytes={user.quotaBytes}
        quotaWarningRatio={QUOTA_WARNING_RATIO}
      />

      <WorkspaceList workspaces={workspaces} username={username} />

      <section style={{ marginTop: "2.5rem" }}>
        <h2 style={{ fontSize: "1.05rem" }}>Add this account on another machine</h2>
        <p className="muted" style={{ fontSize: "0.9rem" }}>
          Install Smuggle there, launch it, and log in — it walks you through unlocking (recovery
          key or linking from this device) and cloning a workspace.
        </p>
        <details style={{ marginTop: "0.75rem" }}>
          <summary style={{ cursor: "pointer", fontSize: "0.85rem", color: "var(--muted)" }}>
            Prefer the command line?
          </summary>
          <pre className="codeblock" style={{ marginTop: "0.75rem" }}>
            <code>{`smuggle login                 # same account
smuggle clone ${username}/<name> <dir>
# paste your recovery key once, then it’s cached`}</code>
          </pre>
          <p className="muted" style={{ fontSize: "0.85rem" }}>
            Your recovery key was shown once at <code>smuggle init</code>. It&apos;s the only thing that
            can decrypt a workspace on a new device — keep it in your password manager.
          </p>
        </details>
      </section>
    </main>
  );
}
