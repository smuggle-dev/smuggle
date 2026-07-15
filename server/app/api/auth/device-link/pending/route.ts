import { requireUser } from "@/lib/auth";
import { store } from "@/lib/store";

export const dynamic = "force-dynamic";

// GET /api/auth/device-link/pending — the already-unlocked (trusted) device
// lists this account's pending link requests, so it can show the requester's
// fingerprint for the human out-of-band comparison before approving.
export async function GET(req: Request) {
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });

  const links = await store().listPendingDeviceLinks(userId);
  return Response.json({
    links: links.map((l) => ({ id: l.id, ephemeral_pub_b64: l.ephemeralPubB64, created_at: l.createdAt })),
  });
}
