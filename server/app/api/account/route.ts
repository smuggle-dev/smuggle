import { store } from "@/lib/store";
import { requireUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

// GET /api/account — for an authenticated user, return the recovery salt and the
// recovery-wrapped account key, so the client can unlock decryption by entering
// the recovery key (`smuggle unlock`). The server can't unwrap it.
export async function GET(req: Request) {
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });
  const user = await store().getUserById(userId);
  if (!user) return Response.json({ error: "not found" }, { status: 404 });
  return Response.json({
    recovery_salt_b64: user.recoverySaltB64,
    wrapped_account_key_b64: user.wrappedAccountKeyB64,
  });
}
