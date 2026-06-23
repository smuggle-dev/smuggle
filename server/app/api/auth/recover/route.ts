import { store } from "@/lib/store";
import { hashPassword, verifyPassword } from "@/lib/auth";
import { setSession } from "@/lib/session";

export const dynamic = "force-dynamic";

interface Body {
  email?: string;
  recovery_verifier?: string; // proves possession of the recovery key
  new_login_key?: string; // verifier for the new password
  new_login_salt_b64?: string;
  new_wrapped_account_key_b64?: string; // account key re-wrapped under the new password
  wrapped_account_key_b64?: string; // alias accepted from older clients
}

// POST /api/auth/recover — reset the password using the recovery key. The client
// proves it holds the recovery key (recovery_verifier), and supplies the account
// key re-wrapped under a new password. We never see the recovery key or the
// account key. Returns a fresh session.
export async function POST(req: Request) {
  let b: Body;
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  const email = (b.email || "").trim().toLowerCase();
  const newWrapped = b.new_wrapped_account_key_b64 || b.wrapped_account_key_b64;
  const user = await store().getUserByEmail(email);
  if (!user || !b.recovery_verifier || !verifyPassword(b.recovery_verifier, user.recoveryPwSalt, user.recoveryPwHash)) {
    return Response.json({ error: "invalid recovery key" }, { status: 401 });
  }
  if (!b.new_login_key || !b.new_login_salt_b64 || !newWrapped) {
    return Response.json({ error: "missing new credentials" }, { status: 400 });
  }
  const login = hashPassword(b.new_login_key);
  await store().updateCredentials(user.id, {
    pwSalt: login.salt,
    pwHash: login.hash,
    loginSaltB64: b.new_login_salt_b64,
    wrappedAccountKeyB64: newWrapped,
  });
  const token = await store().createToken(user.id);
  await setSession(token);
  return Response.json({ access_token: token });
}
