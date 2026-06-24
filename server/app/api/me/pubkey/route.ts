import { store } from "@/lib/store";
import { requireUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

// POST /api/me/pubkey — upload the authenticated user's X25519 public key.
// This is called after login/unlock so the user can receive workspace invites.
export async function POST(req: Request) {
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });

  let body: { public_key_b64?: string };
  try {
    body = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  if (!body.public_key_b64) {
    return Response.json({ error: "public_key_b64 required" }, { status: 400 });
  }

  await store().setPublicKey(userId, body.public_key_b64);
  return Response.json({ ok: true });
}
