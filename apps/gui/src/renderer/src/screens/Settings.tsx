import { useEffect, useState, type FormEvent } from "react";
import type { DeviceStatusResult } from "../../../shared/rpc";
import { useAsyncAction } from "../useAsyncAction";
import ErrorBanner from "../components/ErrorBanner";

interface Props {
  onBack: () => void;
}

export default function Settings({ onBack }: Props) {
  const [device, setDevice] = useState<DeviceStatusResult | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [name, setName] = useState("");
  const rename = useAsyncAction<DeviceStatusResult>();

  function refresh() {
    window.api
      .rpc("device.status")
      .then((d) => {
        setDevice(d);
        setName(d.name);
        setLoadError(null);
      })
      .catch((err: unknown) => setLoadError((err as Error).message));
  }

  useEffect(refresh, []);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) return;
    const result = await rename.run(() => window.api.rpc("device.rename", { name: trimmed }));
    if (result) setDevice(result);
  }

  return (
    <>
      <button className="btn-link" onClick={onBack}>
        &larr; Back
      </button>
      <h2>Settings</h2>

      <div className="card" style={{ display: "flex", flexDirection: "column", gap: "0.85rem" }}>
        <p>
          <strong>This device</strong>
        </p>
        <p className="muted">
          Every workspace this machine syncs stamps its changes with this name — worth setting to something
          you&rsquo;ll recognize if you ever have more than one machine on an account.
        </p>
        {loadError && <ErrorBanner message={loadError} />}
        {!loadError && !device && <p className="muted">Loading&hellip;</p>}
        {device && (
          <form onSubmit={onSubmit} style={{ display: "flex", flexDirection: "column", gap: "0.6rem" }}>
            <label>
              Name
              <input
                type="text"
                value={name}
                onChange={(e) => setName(e.target.value)}
                maxLength={100}
                required
              />
            </label>
            {rename.error && <ErrorBanner message={rename.error} />}
            <button
              className="btn btn-secondary"
              type="submit"
              disabled={rename.pending || name.trim().length === 0 || name.trim() === device.name}
            >
              {rename.pending ? "Saving…" : "Save"}
            </button>
            <small className="muted" style={{ wordBreak: "break-all" }}>
              {device.id}
            </small>
          </form>
        )}
      </div>
    </>
  );
}
