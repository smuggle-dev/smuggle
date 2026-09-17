// Not part of the daemon's JSON-RPC contract (shared/rpc.ts) — these cross a
// different wire entirely: plain HTTPS from the Electron main process straight
// to apps/web/app/api/billing|me/*, using the bearer token the daemon hands
// back from auth.token. See docs/ROADMAP.md's billing decision for why this
// doesn't go through the Go daemon.

export type PlanSlug = "free" | "plus" | "pro";

// Field names match apps/web/app/api/me/route.ts's JSON response verbatim
// (snake_case) rather than translating to camelCase, so there's one place —
// not two — that can drift from what the server actually sends.
export interface AccountSummary {
  id: string;
  email: string;
  username: string;
  plan: PlanSlug;
  used_bytes: number;
  quota_bytes: number;
}
