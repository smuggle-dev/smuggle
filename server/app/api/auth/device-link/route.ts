import { requireUser } from "@/lib/auth";
import { newDeviceLinkId, store, VALID_X25519_PUB_B64 } from "@/lib/store";

export const dynamic = "force-dynamic";

const EXPIRES_IN = 600; // seconds — matches the login device-auth flow

// POST /api/auth/device-link — a brand-new device starts a link request,
// authenticated as the account it's already logged into (unlike the login
// device-auth flow, this never bootstraps trust from nothing: both the new
// device and the approving device are already proven to be the same user
// via their own Bearer tokens). Body: { ephemeral_pub_b64 }.
export async function POST(req: Request) {
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });

  let b: { ephemeral_pub_b64?: string };
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  if (!b.ephemeral_pub_b64 || !VALID_X25519_PUB_B64.test(b.ephemeral_pub_b64)) {
    return Response.json({ error: "invalid ephemeral_pub_b64" }, { status: 400 });
  }

  const id = newDeviceLinkId();
  const now = Date.now();
  await store().createDeviceLink({
    id,
    userId,
    ephemeralPubB64: b.ephemeral_pub_b64,
    sealedKeyB64: null,
    status: "pending",
    createdAt: now,
    expiresAt: now + EXPIRES_IN * 1000,
  });
  return Response.json({ id, expires_in: EXPIRES_IN });
}
