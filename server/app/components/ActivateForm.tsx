"use client";

import { useState } from "react";

type Status = "idle" | "ok" | "expired" | "invalid";

// Approve a device login. The code is prefilled from the URL but submission is
// an explicit click (anti-CSRF / anti-phishing): the user confirms the code
// matches the one shown by the app before approving.
export default function ActivateForm({ prefill, email }: { prefill: string; email: string }) {
  const [code, setCode] = useState(prefill);
  const [status, setStatus] = useState<Status>("idle");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      const res = await fetch("/api/auth/device/approve", {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ user_code: code }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || "Something went wrong.");
      setStatus(data.status === "approved" ? "ok" : data.status === "expired" ? "expired" : "invalid");
    } catch (err) {
      setError((err as Error).message || "Something went wrong.");
    } finally {
      setBusy(false);
    }
  }

  if (status === "ok") {
    return (
      <div className="center">
        <div className="card">
          <h1>Device approved ✓</h1>
          <p className="muted">
            Return to the Smuggle app on your device — it&apos;s now signed in. If your files
            aren&apos;t decrypting yet, run <code>smuggle unlock</code> (or use <strong>Unlock…</strong>{" "}
            in the tray) with your recovery key.
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="center">
      <div className="card">
        <h1>Approve this device</h1>
        <p className="muted">
          Signed in as {email}. Confirm the code shown by the Smuggle app to authorize it on your
          account.
        </p>
        <form onSubmit={submit}>
          <label htmlFor="code">Device code</label>
          <input
            id="code"
            type="text"
            value={code}
            onChange={(e) => setCode(e.target.value)}
            placeholder="XXXX-XXXX"
            autoComplete="off"
            autoCapitalize="characters"
            required
          />
          {status === "expired" && <p className="error">That code has expired — start login again from the app.</p>}
          {status === "invalid" && <p className="error">That code isn&apos;t valid. Check it matches the app.</p>}
          {error && <p className="error">{error}</p>}
          <button className="btn" type="submit" disabled={busy}>
            {busy ? "Approving…" : "Approve device"}
          </button>
        </form>
      </div>
    </div>
  );
}
