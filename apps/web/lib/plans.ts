// Storage-tier plan config. Product IDs come from the Creem dashboard
// (Products) and are wired in via env vars — see .env.example.
import { FREE_QUOTA_BYTES } from "./store";
import { creem } from "./creem";

const GB = 1024 ** 3;

export type PlanSlug = "free" | "plus" | "pro";

// Share of quota at which the dashboard and tray start warning the user.
export const QUOTA_WARNING_RATIO = 0.9;

export const PLANS: Record<PlanSlug, { quotaBytes: number; productId: string | null }> = {
  free: { quotaBytes: FREE_QUOTA_BYTES, productId: null },
  plus: { quotaBytes: 50 * GB, productId: process.env.CREEM_PRODUCT_PLUS || null },
  pro: { quotaBytes: 500 * GB, productId: process.env.CREEM_PRODUCT_PRO || null },
};

export function isPlanSlug(v: string): v is PlanSlug {
  return v === "free" || v === "plus" || v === "pro";
}

// Maps a Creem product id back to the plan it grants, for webhook handling.
export function planForProductId(productId: string): PlanSlug | null {
  for (const slug of Object.keys(PLANS) as PlanSlug[]) {
    if (PLANS[slug].productId === productId) return slug;
  }
  return null;
}

export interface PublicPlan {
  slug: PlanSlug;
  name: string;
  quotaBytes: number;
  /** null when Creem is unreachable (e.g. local dev without keys). */
  priceCents: number | null;
}

const PLAN_NAMES: Record<PlanSlug, string> = { free: "Free", plus: "Plus", pro: "Pro" };

// Public pricing for /pricing. Prices come from Creem — the billing source of
// truth — so the page can't drift from what checkout actually charges. When
// Creem isn't configured the price is null and the page shows quota-only copy.
export async function publicPlans(): Promise<PublicPlan[]> {
  const out: PublicPlan[] = [];
  for (const slug of ["free", "plus", "pro"] as PlanSlug[]) {
    const p = PLANS[slug];
    let priceCents: number | null = null;
    if (p.productId && process.env.CREEM_API_KEY) {
      try {
        const product = await creem.products.get(p.productId);
        if (typeof product?.price === "number") priceCents = product.price;
      } catch {
        // leave null — the page degrades gracefully
      }
    }
    out.push({ slug, name: PLAN_NAMES[slug], quotaBytes: p.quotaBytes, priceCents });
  }
  return out;
}
