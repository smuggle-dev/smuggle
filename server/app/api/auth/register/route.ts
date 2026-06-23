import { store } from "@/lib/store";
import { hashPassword } from "@/lib/auth";
import { setSession } from "@/lib/session";

export const dynamic = "force-dynamic";

interface Body {
  email?: string;
  login_key?: string; // client-derived verifier material (never the password)
  login_salt_b64?: string;
  wrapped_account_key_b64?: string;
  recovery_salt_b64?: string;
  recovery_verifier?: string; // recovery-key-derived verifier material
  wrapped_account_key_recovery_b64?: string;
}

// POST /api/auth/register — create an account. The client has already derived
// keys from the password locally; we only ever receive verifiers + wrapped keys.
export async function POST(req: Request) {
  let b: Body;
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  const email = (b.email || "").trim().toLowerCase();
  if (
    !email ||
    !b.login_key ||
    !b.login_salt_b64 ||
    !b.wrapped_account_key_b64 ||
    !b.recovery_salt_b64 ||
    !b.recovery_verifier ||
    !b.wrapped_account_key_recovery_b64
  ) {
    return Response.json({ error: "missing fields" }, { status: 400 });
  }

  const login = hashPassword(b.login_key);
  const recovery = hashPassword(b.recovery_verifier);
  try {
    const user = await store().createUser({
      email,
      pwSalt: login.salt,
      pwHash: login.hash,
      loginSaltB64: b.login_salt_b64,
      wrappedAccountKeyB64: b.wrapped_account_key_b64,
      recoverySaltB64: b.recovery_salt_b64,
      recoveryPwSalt: recovery.salt,
      recoveryPwHash: recovery.hash,
      wrappedAccountKeyRecoveryB64: b.wrapped_account_key_recovery_b64,
    });
    const token = await store().createToken(user.id);
    await setSession(token);
    return Response.json({ access_token: token });
  } catch (e) {
    if ((e as { code?: string })?.code === "23505" || (e as { code?: string })?.code === "EEXIST") {
      return Response.json({ error: "email already registered" }, { status: 409 });
    }
    console.error("register failed:", e);
    return Response.json({ error: "registration failed" }, { status: 500 });
  }
}
