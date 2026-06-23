import { store } from "@/lib/store";
import { verifyPassword } from "@/lib/auth";

export const dynamic = "force-dynamic";

// POST /api/auth/recover/unwrap { email, recovery_verifier }
//   -> { wrapped_account_key_recovery_b64 }
// Proves possession of the recovery key, then returns the recovery-wrapped
// account key so the client can unwrap it locally and set a new password.
export async function POST(req: Request) {
  let b: { email?: string; recovery_verifier?: string };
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
  return Response.json({ wrapped_account_key_recovery_b64: user.wrappedAccountKeyRecoveryB64 });
}
