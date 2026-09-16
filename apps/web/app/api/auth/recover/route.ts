import { store } from "@/lib/store";
import { hashPassword, verifyPassword } from "@/lib/auth";
import { setSession } from "@/lib/session";

export const dynamic = "force-dynamic";

// POST /api/auth/recover { email, recovery_verifier, new_password }
// Resets a forgotten password. The client proves it holds the recovery key
// (recovery_verifier); we set a new password hash. The recovery key — and thus
// the wrapped account key — is unchanged, so files remain decryptable with it.
export async function POST(req: Request) {
  let b: { email?: string; recovery_verifier?: string; new_password?: string };
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  const email = (b.email || "").trim().toLowerCase();
  const user = await store().getUserByEmail(email);
  if (!user || !b.recovery_verifier || !verifyPassword(b.recovery_verifier, user.recoveryPwSalt, user.recoveryPwHash)) {
    return Response.json({ error: "invalid recovery key" }, { status: 401 });
  }
  if (!b.new_password || b.new_password.length < 8) {
    return Response.json({ error: "new password must be at least 8 characters" }, { status: 400 });
  }
  const pw = hashPassword(b.new_password);
  await store().updateCredentials(user.id, { pwSalt: pw.salt, pwHash: pw.hash });
  const token = await store().createToken(user.id);
  await setSession(token);
  return Response.json({ access_token: token });
}
