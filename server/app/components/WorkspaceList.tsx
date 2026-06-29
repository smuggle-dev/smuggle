"use client";

import { useState } from "react";
import InviteModal from "./InviteModal";
import DeleteModal from "./DeleteModal";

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
  const [activeInvite, setActiveInvite] = useState<{ id: string; name: string } | null>(null);
  const [activeDelete, setActiveDelete] = useState<{ id: string; name: string } | null>(null);
  const [deleted, setDeleted] = useState<Set<string>>(new Set());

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
              <button className="btn" style={BTN} onClick={() => setActiveInvite({ id: w.id, name: w.name })}>
                Invite
              </button>
              <button className="btn secondary" style={BTN} onClick={() => setActiveDelete({ id: w.id, name: w.name })}>
                Delete
              </button>
            </div>
          </li>
        ))}
      </ul>

      {activeInvite && (
        <InviteModal
          workspaceId={activeInvite.id}
          workspaceName={activeInvite.name}
          onClose={() => setActiveInvite(null)}
        />
      )}

      {activeDelete && (
        <DeleteModal
          workspaceId={activeDelete.id}
          workspaceName={activeDelete.name}
          onClose={() => setActiveDelete(null)}
          onDeleted={() => {
            setDeleted((prev) => new Set(prev).add(activeDelete.id));
            setActiveDelete(null);
          }}
        />
      )}
    </>
  );
}
