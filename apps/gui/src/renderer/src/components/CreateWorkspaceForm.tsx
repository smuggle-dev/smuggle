import { useState, type FormEvent } from "react";
import { useAsyncAction } from "../useAsyncAction";
import ErrorBanner from "./ErrorBanner";

interface Props {
  onCreated: () => void;
  onCancel: () => void;
}

export default function CreateWorkspaceForm({ onCreated, onCancel }: Props) {
  const [name, setName] = useState("");
  const [dir, setDir] = useState<string | null>(null);
  const { run, pending, error } = useAsyncAction<{ workspaceId: string }>();

  async function onPickFolder() {
    const picked = await window.api.pickDirectory();
    if (picked) setDir(picked);
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!dir) return;
    const result = await run(() => window.api.rpc("workspace.init", { name, dir }));
    if (result) onCreated();
  }

  return (
    <form onSubmit={onSubmit} className="card" style={{ display: "flex", flexDirection: "column", gap: "0.85rem" }}>
      {error && <ErrorBanner message={error} />}
      <label>
        Name
        <input
          type="text"
          value={name}
          onChange={(e) => setName(e.target.value.toLowerCase())}
          placeholder="my-project"
          autoFocus
          required
          minLength={1}
          maxLength={50}
          pattern="[a-z0-9][\-a-z0-9]*"
        />
      </label>
      <div>
        <div style={{ fontSize: "0.88rem", fontWeight: 500, marginBottom: "0.3rem" }}>Folder</div>
        <button
          type="button"
          className="btn btn-secondary"
          onClick={onPickFolder}
          style={{ width: "100%", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", display: "block" }}
        >
          {dir ?? "Choose folder…"}
        </button>
      </div>
      <div className="actions">
        <button className="btn btn-primary" type="submit" disabled={pending || !dir || name.length === 0}>
          {pending ? "Creating…" : "Create workspace"}
        </button>
        <button className="btn btn-link" type="button" onClick={onCancel}>
          Cancel
        </button>
      </div>
    </form>
  );
}
