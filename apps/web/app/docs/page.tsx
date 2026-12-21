import Link from "next/link";

export const metadata = {
  title: "Docs — smuggle",
};

export default function DocsIndex() {
  return (
    <main className="container">
      <h1>Docs</h1>
      <p className="muted">Reference material for running smuggle day to day.</p>

      <div className="feature-grid" style={{ marginTop: "1.5rem" }}>
        <Link href="/docs/getting-started" className="feature" style={{ textDecoration: "none", color: "inherit" }}>
          <h3>Getting started</h3>
          <p>Install, sign in, sync a folder, add a second machine — including the one-time recovery key step.</p>
        </Link>
        <Link href="/docs/security" className="feature" style={{ textDecoration: "none", color: "inherit" }}>
          <h3>Security model</h3>
          <p>Zero-knowledge concretely: what the server stores, the key hierarchy, revocation tradeoffs, local surface.</p>
        </Link>
        <Link href="/docs/config" className="feature" style={{ textDecoration: "none", color: "inherit" }}>
          <h3>.smuggle config</h3>
          <p>Every field in the per-workspace config file: ignore patterns, local-only files, sync tuning.</p>
        </Link>
      </div>
    </main>
  );
}
