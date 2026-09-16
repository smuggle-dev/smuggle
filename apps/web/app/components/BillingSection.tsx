"use client";

import { useState } from "react";
import type { PlanSlug } from "@/lib/plans";

interface Props {
  plan: PlanSlug;
  usedBytes: number;
  quotaBytes: number;
  // Passed from the server component rather than imported directly: lib/plans
  // transitively pulls in pgStore's `pg` dependency, which can't be bundled
  // for the client.
  quotaWarningRatio: number;
}

function formatBytes(bytes: number): string {
  const gb = bytes / 1024 ** 3;
  if (gb >= 1) return `${gb.toFixed(gb >= 10 ? 0 : 1)} GB`;
  return `${(bytes / 1024 ** 2).toFixed(0)} MB`;
}

const TIER_RANK: Record<PlanSlug, number> = { free: 0, plus: 1, pro: 2 };

const UPGRADE_OPTIONS: { plan: PlanSlug; label: string }[] = [
  { plan: "plus", label: "Upgrade to Plus (50 GB)" },
  { plan: "pro", label: "Upgrade to Pro (500 GB)" },
];

export default function BillingSection({ plan, usedBytes, quotaBytes, quotaWarningRatio }: Props) {
  const [pending, setPending] = useState<PlanSlug | null>(null);
  const [error, setError] = useState<string | null>(null);
  const ratio = quotaBytes > 0 ? usedBytes / quotaBytes : 0;
  const pct = Math.min(100, ratio * 100);
  const nearQuota = ratio >= quotaWarningRatio;
  const upgradeOptions = UPGRADE_OPTIONS.filter((o) => TIER_RANK[o.plan] > TIER_RANK[plan]);

  async function upgrade(target: PlanSlug) {
    setError(null);
    setPending(target);
    try {
      const res = await fetch("/api/billing/checkout", {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ plan: target }),
      });
      const data = await res.json();
      if (!res.ok || !data.url) throw new Error(data.error || "checkout failed");
      window.location.href = data.url;
    } catch (e) {
      setError(e instanceof Error ? e.message : "checkout failed");
      setPending(null);
    }
  }

  return (
    <section className="feature" style={{ marginTop: "1.5rem" }}>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
        <h3 style={{ margin: 0 }}>Storage</h3>
        <span className="pill">{plan} plan</span>
      </div>
      <p className="muted" style={{ fontSize: "0.85rem", margin: "0.5rem 0" }}>
        {formatBytes(usedBytes)} of {formatBytes(quotaBytes)} used
      </p>
      <div
        style={{
          height: 8,
          borderRadius: 999,
          background: "var(--panel-2)",
          border: "1px solid var(--border)",
          overflow: "hidden",
        }}
      >
        <div style={{ width: `${pct}%`, height: "100%", background: nearQuota ? "var(--danger)" : "var(--accent)" }} />
      </div>

      {nearQuota && (
        <p className="muted" style={{ color: "var(--danger)", fontSize: "0.85rem", marginTop: "0.5rem" }}>
          {ratio >= 1
            ? "You've reached your storage limit — new files won't sync until you free up space or upgrade."
            : "You're near your storage limit."}
          {upgradeOptions.length > 0 && " Upgrade to keep syncing without interruption."}
        </p>
      )}

      {upgradeOptions.length > 0 && (
        <div style={{ display: "flex", gap: "0.5rem", marginTop: "1rem", flexWrap: "wrap" }}>
          {upgradeOptions.map((o) => (
            <button
              key={o.plan}
              className="btn secondary"
              disabled={pending !== null}
              onClick={() => upgrade(o.plan)}
            >
              {pending === o.plan ? "Redirecting…" : o.label}
            </button>
          ))}
        </div>
      )}
      {error && (
        <p className="muted" style={{ color: "var(--danger)", fontSize: "0.85rem", marginTop: "0.5rem" }}>
          {error}
        </p>
      )}
    </section>
  );
}
