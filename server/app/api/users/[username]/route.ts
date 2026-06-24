import { store } from "@/lib/store";
import { requireUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

// GET /api/users/:username — check if a user exists (used before invite).
// Returns { id, username } if found; 404 if not. Requires authentication.
export async function GET(req: Request, { params }: { params: Promise<{ username: string }> }) {
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });
  const { username } = await params;
  const user = await store().getUserByUsername(username);
  if (!user) return Response.json({ error: "not found" }, { status: 404 });
  return Response.json({ id: user.id, username: user.username });
}
