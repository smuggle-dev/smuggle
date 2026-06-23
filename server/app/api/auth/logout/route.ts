import { clearSession } from "@/lib/session";

export const dynamic = "force-dynamic";

// POST /api/auth/logout — clear the web session cookie and revoke its token.
export async function POST() {
  await clearSession();
  return Response.json({ ok: true });
}
