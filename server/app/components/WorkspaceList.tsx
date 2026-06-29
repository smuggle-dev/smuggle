"use client";

import { useState } from "react";
import InviteModal from "./InviteModal";

interface Workspace {
  id: string;
  name: string;
}

interface Props {
  workspaces: Workspace[];
  username: string;
}

const BTN: React.CSSProperties = { width: "auto", marginTop: 0, fontSize: "0.82rem", padding: "0.3rem 0.9rem", flexShrink: 0 };

export default function WorkspaceList({ workspaces, username }: Props) {
  const [activeInviteWorkspace, setActiveInviteWorkspace] = useState<{ id: string; name: string } | null>(null);
  const [confirmDelete, setConfirmDelete] = useState<string | null>(null);
  const [deleted, setDeleted] = useState<Set<string>>(new Set());
  const [deleting, setDeleting] = useState(false);

  async function doDelete(id: string) {
    setDeleting(true);
    try {
      await fetch(`/api/workspaces/${id}`, { method: "DELETE" });
      setDeleted((prev) => new Set(prev).add(id));
    } finally {
      setDeleting(false);
      setConfirmDelete(null);
    }
  }

  const visible = workspaces.filter((w) => !deleted.has(w.id));

  if (visible.length === 0) {
    return (
      <div className="feature" style={{ marginTop: "1.5rem" }}>
        <h3>No workspaces yet</h3>
        <p>
          Create one from the CLI: log in, then <code>smuggle init &lt;name&gt; &lt;dir&gt;</code>. It&apos;ll show
          up here.
        </p>
      </div>
    );
  }

  return (
    <>
      <ul className="ws-list">
        {visible.map((w) => (
          <li key={w.id} className="ws-item">
            <div style={{ minWidth: 0 }}>
              <code style={{ wordBreak: "break-all" }}>{username}/{w.name || w.id.slice(0, 8)}</code>
              <span className="pill" style={{ marginLeft: "0.5rem" }}>owner</span>
            </div>
            <div style={{ display: "flex", gap: "0.5rem", flexShrink: 0 }}>
              {confirmDelete === w.id ? (
                <>
                  <span style={{ fontSize: "0.82rem", color: "var(--muted)", alignSelf: "center" }}>Delete?</span>
                  <button className="btn" style={{ ...BTN, background: "var(--danger, #e53e3e)", color: "#fff" }} disabled={deleting} onClick={() => doDelete(w.id)}>
                    Yes
                  </button>
                  <button className="btn secondary" style={{ ...BTN }} onClick={() => setConfirmDelete(null)}>
                    No
                  </button>
                </>
              ) : (
                <>
                  <button className="btn" style={BTN} onClick={() => setActiveInviteWorkspace({ id: w.id, name: w.name })}>
                    Invite
                  </button>
                  <button className="btn secondary" style={BTN} onClick={() => setConfirmDelete(w.id)}>
                    Delete
                  </button>
                </>
              )}
            </div>
          </li>
        ))}
      </ul>

      {activeInviteWorkspace && (
        <InviteModal
          workspaceId={activeInviteWorkspace.id}
          workspaceName={activeInviteWorkspace.name}
          onClose={() => setActiveInviteWorkspace(null)}
        />
      )}
    </>
  );
}
