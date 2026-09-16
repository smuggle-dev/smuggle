import { useEffect, useState } from "react";

interface Props {
  fingerprint: string;
  onUnlocked: () => void;
  onCancel: () => void;
}

const POLL_INTERVAL_MS = 3000;

export default function DeviceLinkWaiting({ fingerprint, onUnlocked, onCancel }: Props) {
  const [checking, setChecking] = useState(false);

  useEffect(() => {
    let cancelled = false;
    const interval = setInterval(async () => {
      setChecking(true);
      try {
        const status = await window.api.rpc("auth.status");
        if (!cancelled && status.unlocked) onUnlocked();
      } catch {
        // Transient connection hiccup — just try again next tick.
      } finally {
        if (!cancelled) setChecking(false);
      }
    }, POLL_INTERVAL_MS);
    return () => {
      cancelled = true;
      clearInterval(interval);
    };
  }, [onUnlocked]);

  return (
    <>
      <h2>Waiting for approval</h2>
      <p className="muted">
        On a device where Smuggle is already unlocked, go to <strong>Link a device</strong> and confirm this code
        matches exactly before approving:
      </p>
      <div className="card">
        <div className="fingerprint">{fingerprint}</div>
      </div>
      <p className="muted">
        <span className="spinner" aria-hidden style={{ opacity: checking ? 1 : 0.3 }} /> Waiting&hellip;
      </p>
      <button className="btn btn-link" onClick={onCancel}>
        &larr; Use my recovery key instead
      </button>
    </>
  );
}
