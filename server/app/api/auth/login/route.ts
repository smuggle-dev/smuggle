import { store } from "@/lib/store";
import { verifyPassword } from "@/lib/auth";
import { setSession } from "@/lib/session";

export const dynamic = "force-dynamic";

// POST /api/auth/login { email, login_key } ->
//   { access_token, wrapped_account_key_b64, login_salt_b64 }
// The client derived login_key from the password locally; we verify it and hand
// back the wrapped account key for the client to unwrap with its wrap key.
export async function POST(req: Request) {
  let b: { email?: string; login_key?: string };
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  const email = (b.email || "").trim().toLowerCase();
  const user = await store().getUserByEmail(email);
  if (!user || !b.login_key || !verifyPassword(b.login_key, user.pwSalt, user.pwHash)) {
    return Response.json({ error: "invalid credentials" }, { status: 401 });
  }
  const token = await store().createToken(user.id);
  await setSession(token);
  return Response.json({
    access_token: token,
    wrapped_account_key_b64: user.wrappedAccountKeyB64,
    login_salt_b64: user.loginSaltB64,
  });
}
