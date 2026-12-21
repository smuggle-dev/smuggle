import Link from "next/link";
import { publicPlans, type PublicPlan } from "@/lib/plans";
import PlanCheckout from "./PlanCheckout";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "Pricing",
  description:
    "Smuggle storage tiers. Quotas count ciphertext bytes — the server can't see your files, so it can't see which tier you actually need.",
};

const FEATURES: Record<string, string[]> = {
  free: [
    "1 GiB of encrypted storage",
    "Unlimited machines per workspace",
    "Zero-knowledge: the server sees ciphertext only",
    "Conflicted copies — nothing is silently overwritten",
  ],
  plus: ["50 GiB of encrypted storage", "Everything in Free"],
  pro: ["500 GiB of encrypted storage", "Everything in Plus"],
};

function gib(bytes: number): string {
  const n = bytes / 1024 ** 3;
  return n >= 1024 ? `${Math.round(n / 1024)} TiB` : `${n} GiB`;
}

function priceLine(p: PublicPlan): string {
  if (p.priceCents === null) return "—";
  const dollars = (p.priceCents / 100).toFixed(2).replace(/\.00$/, "");
  return `$${dollars}`;
}

export default async function PricingPage() {
  const plans = await publicPlans();
  return (
    <main className="container">
      <section className="hero" style={{ paddingTop: "2.5rem" }}>
        <h1>
          Pricing<span style={{ color: "var(--accent)" }}>.</span>
        </h1>
        <p>
          Storage is counted in <strong>ciphertext bytes</strong> — the server enforces your quota without ever
          seeing what&rsquo;s inside it.
        </p>
      </section>

      <section className="feature-grid" style={{ gridTemplateColumns: "repeat(auto-fit, minmax(240px, 1fr))" }}>
        {plans.map((p) => (
          <div key={p.slug} className="feature" style={{ display: "flex", flexDirection: "column", gap: "0.7rem" }}>
            <h3 style={{ margin: 0 }}>{p.name}</h3>
            <div style={{ fontSize: "2rem", fontWeight: 600, lineHeight: 1 }}>
              {priceLine(p)}
              {p.priceCents !== null && <span style={{ fontSize: "0.9rem", color: "var(--muted)" }}> /mo</span>}
            </div>
            <ul style={{ margin: 0, paddingLeft: "1.1rem", color: "var(--muted)", fontSize: "0.9rem" }}>
              {(FEATURES[p.slug] ?? []).map((f) => (
                <li key={f}>{f}</li>
              ))}
            </ul>
            <div style={{ marginTop: "auto" }}>
              {p.slug === "free" ? (
                <Link href="/register" className="cta ghost" style={{ width: "100%", display: "block", textAlign: "center" }}>
                  Start free
                </Link>
              ) : (
                <PlanCheckout slug={p.slug} label={`Get ${p.name}`} />
              )}
            </div>
          </div>
        ))}
      </section>

      <p className="muted" style={{ marginTop: "1.5rem", fontSize: "0.9rem" }}>
        Prices are billed through Creem at checkout. Quota applies per account across owned workspaces; a downgrade
        blocks new writes over quota but never deletes what&rsquo;s already there — the server is zero-knowledge and
        can&rsquo;t judge what&rsquo;s safe to remove.
      </p>
    </main>
  );
}