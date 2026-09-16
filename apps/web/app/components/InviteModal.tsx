"use client";

import { useState } from "react";
import {
  b64encode, b64decode, deriveRecovery, open, sealForRecipient
} from "@/lib/clientCrypto";

interface Props {
  workspaceId: string;
  workspaceName: string;
  onClose: () => void;
}

export default function InviteModal({ workspaceId, workspaceName, onClose }: Props) {
  const [step, setStep] = useState<"unlock" | "invite">("unlock");
  const [recoveryKey, setRecoveryKey] = useState("");
  const [dataKey, setDataKey] = useState<Uint8Array | null>(null);
  const [targetUsername, setTargetUsername] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState(false);

  async function unlock(e: React.FormEvent) {
    e.preventDefault();
    setError(""); setBusy(true);
    try {
      // 1. Fetch recovery salt + wrapped account key
      const acctRes = await fetch("/api/account");
      if (!acctRes.ok) throw new Error("Failed to load account.");
      const { recovery_salt_b64, wrapped_account_key_b64 } = await acctRes.json();

      // 2. Derive account key from recovery key
      const salt = b64decode(recovery_salt_b64);
      const { wrapKey } = await deriveRecovery(recoveryKey, salt);
      const wrappedAccount = b64decode(wrapped_account_key_b64);
      let accountKey: Uint8Array;
      try {
        accountKey = await open(wrapKey, wrappedAccount);
      } catch {
        throw new Error("Wrong recovery key.");
      }

      // 3. Fetch workspace wrapped data key
      const wsRes = await fetch(`/api/workspaces/${workspaceId}`);
      if (!wsRes.ok) throw new Error("Failed to load workspace.");
      const { wrapped_data_key_b64, key_type } = await wsRes.json();
      const wrappedDataKey = b64decode(wrapped_data_key_b64);

      // 4. Decrypt data key (owner path only — members can't invite from web yet)
      if (key_type !== "account") throw new Error("Only the workspace owner can invite from the web.");
      const dk = await open(accountKey, wrappedDataKey);
      setDataKey(dk);
      setStep("invite");
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  async function invite(e: React.FormEvent) {
    e.preventDefault();
    if (!dataKey) return;
    setError(""); setBusy(true);
    try {
      // Fetch recipient's public key
      const pkRes = await fetch(`/api/users/${encodeURIComponent(targetUsername)}/pubkey`);
      if (!pkRes.ok) {
        const body = await pkRes.json().catch(() => ({}));
        throw new Error(body.error || "User not found or has no public key.");
      }
      const { user_id, public_key_b64 } = await pkRes.json();
      const recipientPubKey = b64decode(public_key_b64);

      // ECIES seal the data key for the recipient
      const wrapped = await sealForRecipient(recipientPubKey, dataKey);

      // Store the member record
      const addRes = await fetch(`/api/workspaces/${workspaceId}/members`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          user_id,
          wrapped_data_key_b64: b64encode(wrapped),
          role: "member",
        }),
      });
      if (!addRes.ok) throw new Error((await addRes.json().catch(() => ({}))).error || "Invite failed.");
      setDone(true);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  // Simple modal overlay
  return (
    <div style={{ position: "fixed", inset: 0, background: "rgba(0,0,0,0.5)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 100 }}>
      <div className="card" style={{ width: "100%", maxWidth: 460, margin: "1rem" }}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "1rem" }}>
          <h2 style={{ margin: 0, fontSize: "1.1rem" }}>Invite to {workspaceName}</h2>
          <button onClick={onClose} style={{ background: "none", border: "none", cursor: "pointer", fontSize: "1.2rem" }}>&#x2715;</button>
        </div>

        {done ? (
          <>
            <p>&#x2713; <strong>{targetUsername}</strong> has been invited. They can clone with:</p>
            <pre className="codeblock"><code>smuggle clone {workspaceId} &lt;dir&gt;</code></pre>
            <button className="btn" onClick={onClose}>Done</button>
          </>
        ) : step === "unlock" ? (
          <form onSubmit={unlock}>
            <p className="muted" style={{ fontSize: "0.88rem" }}>
              Inviting requires your recovery key to decrypt the workspace key in your browser.
              This never leaves your device.
            </p>
            <label htmlFor="rk">Recovery key</label>
            <input
              id="rk"
              type="text"
              placeholder="SMGG-XXXX-XXXX-..."
              value={recoveryKey}
              onChange={(e) => setRecoveryKey(e.target.value)}
              required
            />
            {error && <p className="error">{error}</p>}
            <button className="btn" type="submit" disabled={busy}>{busy ? "Unlocking..." : "Unlock"}</button>
          </form>
        ) : (
          <form onSubmit={invite}>
            <label htmlFor="invitee">Invite by username</label>
            <input
              id="invitee"
              type="text"
              placeholder="alice"
              value={targetUsername}
              onChange={(e) => setTargetUsername(e.target.value.toLowerCase())}
              required
            />
            <p className="muted" style={{ fontSize: "0.85rem" }}>
              They must have a Smuggle account and have run <code>smuggle unlock</code> on a device.
            </p>
            {error && <p className="error">{error}</p>}
            <button className="btn" type="submit" disabled={busy}>{busy ? "Inviting..." : "Send invite"}</button>
          </form>
        )}
      </div>
    </div>
  );
}
