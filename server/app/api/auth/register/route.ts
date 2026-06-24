import { store } from "@/lib/store";
import { hashPassword } from "@/lib/auth";
import { setSession } from "@/lib/session";

export const dynamic = "force-dynamic";

interface Body {
  email?: string;
  username?: string; // unique lowercase slug
  password?: string; // normal auth credential (not used for encryption)
  recovery_salt_b64?: string;
  recovery_verifier?: string; // recovery-key-derived verifier (for password reset)
  wrapped_account_key_b64?: string; // account key wrapped by the recovery-key-derived key
  public_key_b64?: string; // X25519 public key for ECIES invite wrapping
}

const VALID_USERNAME = /^[a-z0-9][a-z0-9_-]{1,28}[a-z0-9]$|^[a-z0-9]{1,30}$/;

// POST /api/auth/register — create an account. The account key is wrapped by the
// recovery key on the client; we receive only that wrapped blob plus a normal
// password hash and a recovery verifier. The server can't decrypt anything.
export async function POST(req: Request) {
  let b: Body;
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  const email = (b.email || "").trim().toLowerCase();
  const username = (b.username || "").trim().toLowerCase();
  if (!email || !b.password || b.password.length < 8 || !b.recovery_salt_b64 || !b.recovery_verifier || !b.wrapped_account_key_b64) {
    return Response.json({ error: "missing fields (password min 8 chars)" }, { status: 400 });
  }
  if (!username || !VALID_USERNAME.test(username)) {
    return Response.json({ error: "username required (3-30 chars, lowercase letters/digits/hyphens/underscores)" }, { status: 400 });
  }

  const pw = hashPassword(b.password);
  const recovery = hashPassword(b.recovery_verifier);
  try {
    const user = await store().createUser({
      email,
      username,
      pwSalt: pw.salt,
      pwHash: pw.hash,
      recoverySaltB64: b.recovery_salt_b64,
      recoveryPwSalt: recovery.salt,
      recoveryPwHash: recovery.hash,
      wrappedAccountKeyB64: b.wrapped_account_key_b64,
      publicKeyB64: b.public_key_b64 ?? "",
    });
    const token = await store().createToken(user.id);
    await setSession(token);
    return Response.json({ access_token: token });
  } catch (e) {
    if ((e as { code?: string })?.code === "23505" || (e as { code?: string })?.code === "EEXIST") {
      return Response.json({ error: "email or username already registered" }, { status: 409 });
    }
    console.error("register failed:", e);
    return Response.json({ error: "registration failed" }, { status: 500 });
  }
}
