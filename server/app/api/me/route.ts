import { currentUserId } from "@/lib/session";
import { store } from "@/lib/store";

export const dynamic = "force-dynamic";

// GET /api/me — the logged-in user (via session cookie), or 401.
export async function GET() {
  const id = await currentUserId();
  if (!id) return Response.json({ error: "unauthenticated" }, { status: 401 });
  const user = await store().getUserById(id);
  if (!user) return Response.json({ error: "unauthenticated" }, { status: 401 });
  return Response.json({ id: user.id, email: user.email, username: user.username ?? "", public_key_b64: user.publicKeyB64 ?? "" });
}
