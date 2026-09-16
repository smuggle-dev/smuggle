import { store } from "@/lib/store";
import { verifyPassword } from "@/lib/auth";
import { setSession } from "@/lib/session";

export const dynamic = "force-dynamic";

// POST /api/auth/login { email, password } -> { access_token }
// Normal password authentication (the password is not an encryption key in this
// model, so verifying it server-side is fine). Decryption is unlocked separately
// with the recovery key (see /api/account + `smuggle unlock`).
export async function POST(req: Request) {
  let b: { email?: string; password?: string };
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  const email = (b.email || "").trim().toLowerCase();
  const user = await store().getUserByEmail(email);
  if (!user || !b.password || !verifyPassword(b.password, user.pwSalt, user.pwHash)) {
    return Response.json({ error: "invalid credentials" }, { status: 401 });
  }
  const token = await store().createToken(user.id);
  await setSession(token);
  return Response.json({ access_token: token });
}
