import Link from "next/link";
import { currentUser } from "@/lib/session";
import InstallTabs from "./components/InstallTabs";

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

      <section style={{ display: "flex", justifyContent: "center", marginTop: "2rem" }}>
        {/* The product demonstrating itself: register, the one-time recovery
            key, a workspace, and a real sync — captured from the app. */}
        <img
          src="/demo.gif"
          alt="Smuggle app demo: create an account, save the recovery key, create a workspace, and sync a .env file"
          style={{
            width: "100%",
            maxWidth: 420,
            borderRadius: "var(--radius, 16px)",
            border: "1px solid var(--border)",
          }}
        />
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

      <section className="how">
        <h2>How it works</h2>
        <div className="faq-item">
          <h3>1. Install Smuggle</h3>
          <p>
            Download the app (or <code>brew install smuggle-dev/tap/smuggle</code>) and sign in. You&rsquo;ll get a
            recovery key — save it; it&rsquo;s the master copy of your encryption.
          </p>
        </div>
        <div className="faq-item">
          <h3>2. Point it at a folder</h3>
          <p>
            <code>smuggle init ~/my-project</code> (or “New workspace” in the app). Everything inside — including{" "}
            <code>.env</code> — starts syncing continuously, encrypted on your device before it leaves.
          </p>
        </div>
        <div className="faq-item">
          <h3>3. Add your other machines</h3>
          <p>
            Sign in on a second machine and unlock once with the recovery key (or link devices without typing it).
            Both folders stay mirrored from then on.
          </p>
        </div>
      </section>

      <section className="how">
        <h2>Questions developers actually ask</h2>
        <div className="faq-item">
          <h3>What happens to my .env file?</h3>
          <p>
            It syncs like any other file, encrypted on your device before upload. A fresh machine pulls it down and
            is ready to run — no AirDrop, no password-manager paste, no “wait, which branch had the secrets”.
          </p>
        </div>
        <div className="faq-item">
          <h3>Can your server read my files?</h3>
          <p>
            No. All encryption happens on your devices. The server stores only ciphertext blobs and an encrypted
            manifest — it never sees your file contents, their names, or even their paths.
          </p>
        </div>
        <div className="faq-item">
          <h3>Do I need git?</h3>
          <p>
            No repos, no commits, no branches — a folder just stays mirrored. And the two compose: keep using git
            inside a synced folder for version history; Smuggle handles the “keep both machines working” half.
          </p>
        </div>
        <div className="faq-item">
          <h3>What if I edit the same file on two machines?</h3>
          <p>
            If both copies changed since the last sync, Smuggle keeps both: the incoming version lands on disk and
            your local edit is saved alongside as a “conflicted copy”. Nothing is silently overwritten away.
          </p>
        </div>
        <div className="faq-item">
          <h3>I forgot my password. Lost my files?</h3>
          <p>
            No. Your files are encrypted under a recovery key, not your password — so a weak password (or a server
            breach) can’t expose them, and changing your password never touches your encryption. Recover from any
            machine with the recovery key.
          </p>
        </div>
      </section>

      <InstallTabs />
    </main>
  );
}
