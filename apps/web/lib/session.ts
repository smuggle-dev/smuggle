// Web session helpers. The website authenticates with an httpOnly cookie
// holding an access token (the same token type the CLI uses). Server Components
// and route handlers read it via next/headers `cookies()`.

import { cookies } from "next/headers";
import { store } from "./store";

export const SESSION_COOKIE = "smuggle_session";

// setSession stores the token in an httpOnly cookie (call from a route handler).
export async function setSession(token: string) {
  const jar = await cookies();
  jar.set(SESSION_COOKIE, token, {
    httpOnly: true,
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
    path: "/",
    maxAge: 60 * 60 * 24 * 30, // 30 days
  });
}

export async function clearSession() {
  const jar = await cookies();
  const token = jar.get(SESSION_COOKIE)?.value;
  if (token) await store().deleteToken(token);
  jar.delete(SESSION_COOKIE);
}

// currentUserId resolves the session cookie to a user id, or null.
export async function currentUserId(): Promise<string | null> {
  const jar = await cookies();
  const token = jar.get(SESSION_COOKIE)?.value;
  if (!token) return null;
  return store().userIdForToken(token);
}

// currentUser returns the logged-in user's public fields, or null.
export async function currentUser(): Promise<{
  id: string;
  email: string;
  username: string;
  plan: string;
  quotaBytes: number;
} | null> {
  const id = await currentUserId();
  if (!id) return null;
  const user = await store().getUserById(id);
  return user
    ? { id: user.id, email: user.email, username: user.username ?? "", plan: user.plan, quotaBytes: user.quotaBytes }
    : null;
}
