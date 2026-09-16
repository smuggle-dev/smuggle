import { NextRequest, NextResponse } from "next/server";
import { requireUser } from "@/lib/auth";
import { store } from "@/lib/store";
import { creem } from "@/lib/creem";
import { PLANS, isPlanSlug } from "@/lib/plans";

export const dynamic = "force-dynamic";

// POST /api/billing/checkout — start a Creem checkout for a paid storage
// tier. The user id is resolved server-side (never trust a client-supplied
// id) and stamped into checkout metadata so the webhook can attribute the
// resulting subscription to the right account.
export async function POST(req: NextRequest) {
  const userId = await requireUser(req);
  if (!userId) return NextResponse.json({ error: "unauthorized" }, { status: 401 });

  const { plan } = (await req.json().catch(() => ({}))) as { plan?: string };
  if (!plan || !isPlanSlug(plan) || plan === "free") {
    return NextResponse.json({ error: "invalid plan" }, { status: 400 });
  }
  const productId = PLANS[plan].productId;
  if (!productId) {
    return NextResponse.json({ error: "plan not configured" }, { status: 500 });
  }

  const user = await store().getUserById(userId);
  if (!user) return NextResponse.json({ error: "unauthorized" }, { status: 401 });

  const checkout = await creem.checkouts.create({
    productId,
    successUrl: new URL("/dashboard?upgraded=1", req.nextUrl.origin).toString(),
    customer: { email: user.email },
    metadata: { referenceId: userId },
  });

  if (!checkout.checkoutUrl) {
    return NextResponse.json({ error: "failed to create checkout" }, { status: 502 });
  }
  return NextResponse.json({ url: checkout.checkoutUrl });
}
