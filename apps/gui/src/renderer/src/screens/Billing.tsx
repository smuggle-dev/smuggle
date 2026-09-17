import { useEffect, useState } from "react";
import type { AccountSummary, PlanSlug } from "../../../shared/billing";
import { useAsyncAction } from "../useAsyncAction";
import ErrorBanner from "../components/ErrorBanner";

interface Props {
  onBack: () => void;
}

function formatBytes(bytes: number): string {
  const gb = bytes / 1024 ** 3;
  if (gb >= 1) return `${gb.toFixed(gb >= 10 ? 0 : 1)} GB`;
  return `${(bytes / 1024 ** 2).toFixed(0)} MB`;
}

// Mirrors apps/web/app/components/BillingSection.tsx — the storage tiers
// aren't served by any API, so this list (and the GB figures below) has to
// be kept in sync with that file and lib/plans.ts by hand if plans change.
const TIER_RANK: Record<PlanSlug, number> = { free: 0, plus: 1, pro: 2 };
const UPGRADE_OPTIONS: { plan: PlanSlug; label: string }[] = [
  { plan: "plus", label: "Upgrade to Plus (50 GB)" },
  { plan: "pro", label: "Upgrade to Pro (500 GB)" },
];
const QUOTA_WARNING_RATIO = 0.9;

export default function Billing({ onBack }: Props) {
  const [account, setAccount] = useState<AccountSummary | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const checkout = useAsyncAction<void>();
  const [checkingOutPlan, setCheckingOutPlan] = useState<PlanSlug | null>(null);

  useEffect(() => {
    window.api
      .getAccountSummary()
      .then((a) => {
        setAccount(a);
        setLoadError(null);
      })
      .catch((err: unknown) => setLoadError((err as Error).message));
  }, []);

  async function onUpgrade(plan: PlanSlug) {
    setCheckingOutPlan(plan);
    await checkout.run(() => window.api.startCheckout(plan));
    setCheckingOutPlan(null);
  }

  return (
    <>
      <button className="btn-link" onClick={onBack}>
        &larr; Back
      </button>
      <h2>Billing</h2>

      {loadError && <ErrorBanner message={loadError} />}
      {!loadError && !account && <p className="muted">Loading&hellip;</p>}

      {account && (
        <div className="card" style={{ display: "flex", flexDirection: "column", gap: "0.6rem" }}>
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
            <strong>Storage</strong>
            <small style={{ textTransform: "capitalize" }}>{account.plan} plan</small>
          </div>
          <small>
            {formatBytes(account.used_bytes)} of {formatBytes(account.quota_bytes)} used
          </small>
          {(() => {
            const ratio = account.quota_bytes > 0 ? account.used_bytes / account.quota_bytes : 0;
            const nearQuota = ratio >= QUOTA_WARNING_RATIO;
            return (
              <>
                <div
                  style={{
                    height: 6,
                    borderRadius: 999,
                    background: "var(--bg)",
                    border: "1px solid var(--border)",
                    overflow: "hidden",
                  }}
                >
                  <div
                    style={{
                      width: `${Math.min(100, ratio * 100)}%`,
                      height: "100%",
                      background: nearQuota ? "var(--error-fg)" : "var(--moss)",
                    }}
                  />
                </div>
                {nearQuota && (
                  <small style={{ color: "var(--error-fg)" }}>
                    {ratio >= 1
                      ? "You've reached your storage limit — new files won't sync until you free up space or upgrade."
                      : "You're near your storage limit."}
                  </small>
                )}
              </>
            );
          })()}

          {checkout.error && <ErrorBanner message={checkout.error} />}
          {UPGRADE_OPTIONS.filter((o) => TIER_RANK[o.plan] > TIER_RANK[account.plan]).map((o) => (
            <button
              key={o.plan}
              className="btn btn-secondary"
              disabled={checkout.pending}
              onClick={() => onUpgrade(o.plan)}
            >
              {checkout.pending && checkingOutPlan === o.plan ? "Opening checkout…" : o.label}
            </button>
          ))}
        </div>
      )}
    </>
  );
}
