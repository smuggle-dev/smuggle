import { store } from "@/lib/store";
import { requireUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

// GET /api/users/:username/pubkey — fetch a user's X25519 public key for key wrapping.
// Requires authentication. Returns 404 if user has no public key uploaded yet.
export async function GET(req: Request, { params }: { params: Promise<{ username: string }> }) {
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });
  const { username } = await params;
  const user = await store().getUserByUsername(username);
  if (!user) return Response.json({ error: "not found" }, { status: 404 });
  if (!user.publicKeyB64) return Response.json({ error: "user has no public key" }, { status: 404 });
  return Response.json({ user_id: user.id, public_key_b64: user.publicKeyB64 });
}
