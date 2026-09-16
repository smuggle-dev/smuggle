import { requireUser } from "@/lib/auth";
import { store } from "@/lib/store";

export const dynamic = "force-dynamic";

// GET /api/me — the authenticated user (Bearer token or session cookie), or 401.
// Used by both the web dashboard and the CLI/tray (e.g. to poll storage usage).
export async function GET(req: Request) {
  const id = await requireUser(req);
  if (!id) return Response.json({ error: "unauthenticated" }, { status: 401 });
  const user = await store().getUserById(id);
  if (!user) return Response.json({ error: "unauthenticated" }, { status: 401 });
  const usedBytes = await store().totalBytesUsedByOwner(id);
  return Response.json({
    id: user.id,
    email: user.email,
    username: user.username ?? "",
    public_key_b64: user.publicKeyB64 ?? "",
    plan: user.plan,
    used_bytes: usedBytes,
    quota_bytes: user.quotaBytes,
  });
}

// PATCH /api/me — update mutable account fields (username, public_key_b64).
export async function PATCH(req: Request) {
  const id = await requireUser(req);
  if (!id) return Response.json({ error: "unauthenticated" }, { status: 401 });
  let body: { username?: string; public_key_b64?: string };
  try { body = await req.json(); } catch { return Response.json({ error: "invalid json" }, { status: 400 }); }

  const VALID_USERNAME = /^[a-z0-9][a-z0-9-]{1,28}[a-z0-9]$/;
  if (body.username !== undefined) {
    if (!VALID_USERNAME.test(body.username)) {
      return Response.json({ error: "username must be 3-30 chars, lowercase letters/digits/hyphens" }, { status: 400 });
    }
    try {
      await store().setUsername(id, body.username);
    } catch (e) {
      if ((e as { code?: string })?.code === "23505" || (e as { code?: string })?.code === "EEXIST") {
        return Response.json({ error: "username already taken" }, { status: 409 });
      }
      throw e;
    }
  }
  if (body.public_key_b64 !== undefined) {
    await store().setPublicKey(id, body.public_key_b64);
  }
  return Response.json({ ok: true });
}
