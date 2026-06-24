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
          <li key={w.id} className="ws-item" style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: "0.75rem" }}>
            <div>
              <code>{username}/{w.name}</code>
              <span className="pill" style={{ marginLeft: "0.5rem" }}>owner: you</span>
            </div>
            <button
              className="btn"
              style={{ fontSize: "0.82rem", padding: "0.25rem 0.75rem" }}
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
