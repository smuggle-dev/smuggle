// Billing surface: checkout auth gating and the Creem webhook — signature
// verification plus the grant/revoke → quota flow that a zero-knowledge
// server can enforce without ever seeing user data.
//
// Requires the test server to have been started with:
//   CREEM_WEBHOOK_SECRET=e2e-webhook-secret CREEM_PRODUCT_PLUS=plus-test-product
import { createHmac } from "node:crypto";
import { describe, expect, it } from "vitest";
import { api, jsonInit, registerUser } from "./helpers";

const SECRET = process.env.CREEM_WEBHOOK_SECRET || "e2e-webhook-secret";
const PLUS_PRODUCT_ID = process.env.CREEM_PRODUCT_PLUS || "plus-test-product";

async function sendWebhook(event: Record<string, unknown>) {
  const body = JSON.stringify(event);
  const signature = createHmac("sha256", SECRET).update(body).digest("hex");
  const res = await fetch((process.env.E2E_REMOTE || "http://localhost:8787") + "/api/billing/webhook", {
    method: "POST",
    headers: { "content-type": "application/json", "creem-signature": signature },
    body,
  });
  return { status: res.status, body: await res.json().catch(() => null) };
}

function subscriptionEvent(eventType: string, referenceId: string, overrides: Record<string, unknown> = {}) {
  return {
    id: `evt_${Math.random().toString(36).slice(2)}`,
    eventType,
    created_at: Date.now(),
    object: {
      object: "subscription",
      id: "sub_test123",
      product: { id: PLUS_PRODUCT_ID },
      customer: "cus_test123",
      metadata: { referenceId },
      status: eventType.startsWith("subscription.expired") ? "expired" : "active",
      ...overrides,
    },
  };
}

describe("billing: checkout", () => {
  it("requires auth and rejects non-plan slugs", async () => {
    const anon = await api("/api/billing/checkout", jsonInit("POST", { plan: "plus" }));
    expect(anon.status).toBe(401);

    const a = await registerUser("bill");
    const bad = await api("/api/billing/checkout", jsonInit("POST", { plan: "gold" }), a.token);
    expect(bad.status).toBe(400);
    const free = await api("/api/billing/checkout", jsonInit("POST", { plan: "free" }), a.token);
    expect(free.status).toBe(400);
  });
});

describe("billing: webhook", () => {
  it("rejects missing and invalid signatures", async () => {
    const body = JSON.stringify(subscriptionEvent("subscription.active", "usr_x"));
    const noSig = await fetch((process.env.E2E_REMOTE || "http://localhost:8787") + "/api/billing/webhook", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body,
    });
    expect(noSig.status).toBe(400);

    const wrongSig = await fetch((process.env.E2E_REMOTE || "http://localhost:8787") + "/api/billing/webhook", {
      method: "POST",
      headers: { "content-type": "application/json", "creem-signature": "deadbeef" },
      body,
    });
    expect(wrongSig.status).toBe(400);
  });

  it("grants access on subscription.active and reverts to free on expiry", async () => {
    const a = await registerUser("bill");

    const granted = await sendWebhook(subscriptionEvent("subscription.active", a.id));
    expect(granted.status).toBe(200);

    let me = await api("/api/me", {}, a.token);
    expect((me.body as { plan: string }).plan).toBe("plus");
    expect((me.body as { quota_bytes: number }).quota_bytes).toBe(50 * 1024 ** 3);
    expect((me.body as { subscription_status?: string }).subscription_status).toBeUndefined(); // /api/me doesn't expose it; plan+quota are the user-visible truth

    // Repeated delivery is idempotent (updateBilling is a plain overwrite).
    const again = await sendWebhook(subscriptionEvent("subscription.active", a.id));
    expect(again.status).toBe(200);

    const expired = await sendWebhook(subscriptionEvent("subscription.expired", a.id));
    expect(expired.status).toBe(200);

    me = await api("/api/me", {}, a.token);
    expect((me.body as { plan: string }).plan).toBe("free");
    expect((me.body as { quota_bytes: number }).quota_bytes).toBe(1024 ** 3);
  });

  it("ignores events for unknown users and unknown products", async () => {
    const unknownUser = await sendWebhook(subscriptionEvent("subscription.active", "usr_does-not-exist"));
    expect(unknownUser.status).toBe(200); // accepted, attributed to nobody

    const a = await registerUser("bill");
    const wrongProduct = await sendWebhook(
      subscriptionEvent("subscription.active", a.id, { product: { id: "some-other-product" } }),
    );
    expect(wrongProduct.status).toBe(200);
    const me = await api("/api/me", {}, a.token);
    expect((me.body as { plan: string }).plan).toBe("free"); // untouched
  });
});