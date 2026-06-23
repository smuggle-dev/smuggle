import { currentUser } from "@/lib/session";

export const dynamic = "force-dynamic";

// GET /api/me — the logged-in user (via session cookie), or 401.
export async function GET() {
  const user = await currentUser();
  if (!user) return Response.json({ error: "unauthenticated" }, { status: 401 });
  return Response.json({ email: user.email });
}
