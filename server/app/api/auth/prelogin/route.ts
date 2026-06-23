import { store } from "@/lib/store";
import crypto from "node:crypto";

export const dynamic = "force-dynamic";

// POST /api/auth/prelogin { email } -> { login_salt_b64, recovery_salt_b64 }
// Returns the public Argon2id salts the client needs to derive its keys. For an
// unknown email it returns deterministic pseudo-salts so the response shape
// doesn't reveal whether the account exists (resists enumeration).
export async function POST(req: Request) {
  let body: { email?: string };
  try {
    body = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  const email = (body.email || "").trim().toLowerCase();
  if (!email) return Response.json({ error: "email required" }, { status: 400 });

  const user = await store().getUserByEmail(email);
  if (user) {
    return Response.json({ login_salt_b64: user.loginSaltB64, recovery_salt_b64: user.recoverySaltB64 });
  }
  return Response.json({
    login_salt_b64: fakeSalt(email, "login"),
    recovery_salt_b64: fakeSalt(email, "recovery"),
  });
}

function fakeSalt(email: string, kind: string): string {
  return crypto.createHash("sha256").update(`devbox-prelogin-${kind}:${email}`).digest().subarray(0, 16).toString("base64");
}
