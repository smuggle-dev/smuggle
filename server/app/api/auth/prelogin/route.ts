import { store } from "@/lib/store";
import crypto from "node:crypto";

export const dynamic = "force-dynamic";

// POST /api/auth/prelogin { email } -> { recovery_salt_b64 }
// Returns the recovery salt the client needs to derive its recovery keys before
// authenticating (used by `smuggle recover`). Unknown emails get a deterministic
// pseudo-salt so the response doesn't reveal whether the account exists.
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
  if (user) return Response.json({ recovery_salt_b64: user.recoverySaltB64 });
  return Response.json({
    recovery_salt_b64: crypto.createHash("sha256").update(`smuggle-prelogin:${email}`).digest().subarray(0, 16).toString("base64"),
  });
}
