import { useState, type FormEvent } from "react";
import type { AuthStatusResult, RpcMethods } from "../../../shared/rpc";
import { useAsyncAction } from "../useAsyncAction";
import ErrorBanner from "../components/ErrorBanner";

interface Props {
  onUnlocked: () => void;
  onDeviceLinkStarted: (linkId: string, fingerprint: string) => void;
}

export default function Unlock({ onUnlocked, onDeviceLinkStarted }: Props) {
  const [recoveryKey, setRecoveryKey] = useState("");
  const unlock = useAsyncAction<AuthStatusResult>();
  const link = useAsyncAction<RpcMethods["device.link.start"]["result"]>();

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const result = await unlock.run(() => window.api.rpc("auth.unlock", { recoveryKey }));
    if (result) onUnlocked();
  }

  async function onLinkDevice() {
    const result = await link.run(() => window.api.rpc("device.link.start", {}));
    if (result) onDeviceLinkStarted(result.linkId, result.fingerprint);
  }

  return (
    <>
      <h2>Unlock this device</h2>
      <p className="muted">
        You&rsquo;re logged in, but this device needs your recovery key to decrypt your files — it&rsquo;s never
        sent anywhere.
      </p>
      {unlock.error && <ErrorBanner message={unlock.error} />}
      <form onSubmit={onSubmit}>
        <label>
          Recovery key
          <input
            type="text"
            value={recoveryKey}
            onChange={(e) => setRecoveryKey(e.target.value)}
            placeholder="SMGG-XXXX-XXXX-…"
            autoFocus
            required
          />
        </label>
        <div className="actions">
          <button className="btn btn-primary" type="submit" disabled={unlock.pending}>
            {unlock.pending ? "Unlocking…" : "Unlock"}
          </button>
        </div>
      </form>

      <div className="card">
        <p>Don&rsquo;t have your recovery key handy?</p>
        <small>
          If you have another device where Smuggle is already unlocked, you can link this one instead — no recovery
          key needed.
        </small>
        {link.error && <ErrorBanner message={link.error} />}
        <div className="actions">
          <button className="btn btn-secondary" onClick={onLinkDevice} disabled={link.pending}>
            {link.pending ? "Starting…" : "Link this device"}
          </button>
        </div>
      </div>
    </>
  );
}
