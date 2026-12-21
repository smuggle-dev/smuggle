import Link from "next/link";

export const metadata = {
  title: "Getting started — smuggle",
};

const STEPS: { h: string; p: React.ReactNode }[] = [
  {
    h: "1. Install and sign in",
    p: (
      <>
        Download <strong>Smuggle.app</strong> (or <code>brew install smuggle-dev/tap/smuggle</code>) and create an
        account. You&rsquo;ll be shown a <strong>recovery key</strong> exactly once — it&rsquo;s the master copy of
        your encryption. Put it in a password manager now; everything below depends on it.
      </>
    ),
  },
  {
    h: "2. Sync your first folder",
    p: (
      <>
        Point Smuggle at a folder (<code>smuggle init ~/my-project</code>, or “New workspace” in the app). Everything
        inside — <code>.env</code> included — starts syncing continuously, encrypted on your device before it leaves.
      </>
    ),
  },
  {
    h: "3. Add your second machine",
    p: (
      <>
        Sign in on the new machine and unlock once with the recovery key — or link devices without typing it
        (<code>smuggle device link</code> + <code>device approve</code> on the machine that&rsquo;s already open).
        Both folders stay mirrored from then on, and conflicting edits become a conflicted copy instead of a lost
        edit.
      </>
    ),
  },
];

export default function GettingStarted() {
  return (
    <main className="container" style={{ maxWidth: 720 }}>
      <p style={{ marginTop: "2rem" }}>
        <Link href="/docs" className="muted">
          &larr; Docs
        </Link>
      </p>
      <h1 style={{ marginTop: "0.5rem" }}>Getting started</h1>
      <p className="muted">Three steps, one of which you only get to do once.</p>

      {STEPS.map((s) => (
        <div key={s.h} className="faq-item">
          <h3>{s.h}</h3>
          <p>{s.p}</p>
        </div>
      ))}

      <div className="faq-item">
        <h3>When it goes wrong</h3>
        <p>
          Forgot your password: recover with the recovery key (your files were never encrypted under the password, so
          nothing is lost). Lost both: a fresh machine plus the recovery key restores everything. Wrong machine
          cloned into the wrong folder: Smuggle refuses to overwrite a folder that isn&rsquo;t one of its own.
        </p>
      </div>
    </main>
  );
}