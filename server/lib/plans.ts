// Storage-tier plan config. Product IDs come from the Creem dashboard
// (Products) and are wired in via env vars — see .env.example.
import { FREE_QUOTA_BYTES } from "./store";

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
