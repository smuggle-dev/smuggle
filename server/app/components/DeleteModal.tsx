"use client";

import { useState } from "react";

interface Props {
  workspaceId: string;
  workspaceName: string;
  onClose: () => void;
  onDeleted: () => void;
}

export default function DeleteModal({ workspaceId, workspaceName, onClose, onDeleted }: Props) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function handleDelete() {
    setError("");
    setBusy(true);
    try {
      const res = await fetch(`/api/workspaces/${workspaceId}`, { method: "DELETE" });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.error || "Delete failed.");
      }
      onDeleted();
    } catch (err) {
      setError((err as Error).message);
      setBusy(false);
    }
  }

  const label = workspaceName || workspaceId.slice(0, 8);

  return (
    <div style={{ position: "fixed", inset: 0, background: "rgba(0,0,0,0.6)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 100 }}>
      <div className="card" style={{ width: "100%", maxWidth: 420, margin: "1rem" }}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "1rem" }}>
          <h2 style={{ margin: 0, fontSize: "1.1rem", color: "var(--danger)" }}>Delete workspace</h2>
          <button onClick={onClose} disabled={busy} style={{ background: "none", border: "none", cursor: "pointer", fontSize: "1.2rem", color: "var(--muted)" }}>&#x2715;</button>
        </div>

        <p style={{ marginTop: 0 }}>
          You are about to permanently delete <strong>{label}</strong>.
        </p>
        <ul className="muted" style={{ fontSize: "0.88rem", paddingLeft: "1.2rem", lineHeight: 1.7 }}>
          <li>All synced files stored on the server will be erased.</li>
          <li>All collaborators will lose access immediately.</li>
          <li>Local copies on your devices are not affected.</li>
          <li><strong>This cannot be undone.</strong></li>
        </ul>

        {error && <p className="error">{error}</p>}

        <div style={{ display: "flex", gap: "0.6rem", marginTop: "1.5rem" }}>
          <button
            className="btn"
            style={{ background: "var(--danger)", color: "#fff", flex: 1, marginTop: 0 }}
            onClick={handleDelete}
            disabled={busy}
          >
            {busy ? "Deleting…" : "Delete workspace"}
          </button>
          <button className="btn secondary" style={{ flex: 1, marginTop: 0 }} onClick={onClose} disabled={busy}>
            Cancel
          </button>
        </div>
      </div>
    </div>
  );
}
