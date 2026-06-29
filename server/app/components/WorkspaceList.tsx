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

export default function WorkspaceList({ workspaces, username }: Props) {
  const [activeInviteWorkspace, setActiveInviteWorkspace] = useState<{ id: string; name: string } | null>(null);

  if (workspaces.length === 0) {
    return (
      <div className="feature" style={{ marginTop: "1.5rem" }}>
        <h3>No workspaces yet</h3>
        <p>
          Create one from the CLI: log in, then <code>smuggle init &lt;folder&gt;</code>. It&apos;ll show
          up here.
        </p>
      </div>
    );
  }

  return (
    <>
      <ul className="ws-list">
        {workspaces.map((w) => (
          <li key={w.id} className="ws-item">
            <div style={{ minWidth: 0 }}>
              <code style={{ wordBreak: "break-all" }}>{username}/{w.name || w.id.slice(0, 8)}</code>
              <span className="pill" style={{ marginLeft: "0.5rem" }}>owner</span>
            </div>
            <button
              className="btn"
              style={{ width: "auto", marginTop: 0, fontSize: "0.82rem", padding: "0.3rem 0.9rem", flexShrink: 0 }}
              onClick={() => setActiveInviteWorkspace({ id: w.id, name: w.name })}
            >
              Invite
            </button>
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
