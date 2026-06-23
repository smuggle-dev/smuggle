import Link from "next/link";
import { currentUser } from "@/lib/session";

export const dynamic = "force-dynamic";

export default async function Home() {
  const user = await currentUser();
  return (
    <main className="container">
      <section className="hero" style={{ paddingTop: "2.5rem" }}>
        <h1>
          Dropbox for devs<span style={{ color: "var(--accent)" }}>.</span>
        </h1>
        <p>
          Continuous, automatic, <strong>end-to-end-encrypted</strong> folder sync. No repos, no
          commits — and secret files like <code>.env</code> are synced too, encrypted, instead of
          ignored. The server never sees your files or even their paths.
        </p>
        <div className="cta-row">
          {user ? (
            <Link href="/dashboard" className="cta primary">
              Go to dashboard →
            </Link>
          ) : (
            <>
              <Link href="/register" className="cta primary">
                Get started
              </Link>
              <Link href="/login" className="cta ghost">
                Log in
              </Link>
            </>
          )}
        </div>
      </section>

      <section className="feature-grid">
        <div className="feature">
          <h3>No repos, no commits</h3>
          <p>A folder just stays mirrored across your machines. Save a file; it syncs.</p>
        </div>
        <div className="feature">
          <h3>Secrets travel, safely</h3>
          <p>
            <code>.env</code> is synced end-to-end encrypted — a fresh machine is ready to run.
          </p>
        </div>
        <div className="feature">
          <h3>Zero-knowledge</h3>
          <p>Keys live on your devices. The server stores only ciphertext.</p>
        </div>
        <div className="feature">
          <h3>No lost work</h3>
          <p>Conflicting edits become a “conflicted copy” — nothing is overwritten away.</p>
        </div>
      </section>

      <section style={{ marginTop: "3rem" }}>
        <h2 style={{ fontSize: "1.1rem" }}>Get the CLI</h2>
        <pre className="codeblock">
          <code>{`brew install devbox-dev/tap/devbox

devbox login        # authenticate this device
devbox init .       # sync the current folder
devbox daemon       # watch + auto-sync`}</code>
        </pre>
      </section>
    </main>
  );
}
