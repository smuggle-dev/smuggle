import { Webhook, type GrantAccessContext, type RevokeAccessContext } from "@creem_io/nextjs";
import { store, FREE_QUOTA_BYTES } from "@/lib/store";
import { PLANS, planForProductId } from "@/lib/plans";

// Both callbacks below may fire more than once for the same subscription —
// updateBilling is a plain overwrite, so repeats are harmless (idempotent).

async function grantAccess({ id, product, customer, metadata, status }: GrantAccessContext) {
  const userId = metadata?.referenceId;
  if (typeof userId !== "string") return;
  const productId = typeof product === "string" ? product : product.id;
  const slug = planForProductId(productId);
  if (!slug) return; // not one of our configured plan products
  // An event can reference a user we don't have (test firings, deleted
  // accounts): Postgres' 0-row UPDATE makes that a no-op; mirror it here so
  // both storage adapters answer 200 instead of throwing.
  if (!(await store().getUserById(userId))) return;
  await store().updateBilling(userId, {
    plan: slug,
    quotaBytes: PLANS[slug].quotaBytes,
    creemCustomerId: typeof customer === "string" ? customer : customer.id,
    creemSubscriptionId: id,
    subscriptionStatus: status,
  });
}

// Revoked on pause/expiry — drop the account back to the free quota. Existing
// blobs are never deleted here: the server is zero-knowledge and can't judge
// what's safe to remove, so a downgrade only blocks *new* writes over quota.
async function revokeAccess({ customer, metadata }: RevokeAccessContext) {
  const userId = metadata?.referenceId;
  if (typeof userId !== "string") return;
  if (!(await store().getUserById(userId))) return; // see grantAccess
  await store().updateBilling(userId, {
    plan: "free",
    quotaBytes: FREE_QUOTA_BYTES,
    creemCustomerId: typeof customer === "string" ? customer : customer.id,
    creemSubscriptionId: null,
    subscriptionStatus: "expired",
  });
}

export const POST = Webhook({
  webhookSecret: process.env.CREEM_WEBHOOK_SECRET!,
  onGrantAccess: grantAccess,
  onRevokeAccess: revokeAccess,
});
