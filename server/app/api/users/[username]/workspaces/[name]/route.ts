import { store } from "@/lib/store";
import { requireUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

// GET /api/users/:username/workspaces/:name — resolve a "username/workspace"
// slug to a workspace ID. The caller must be authenticated. They must be
// either the owner or a member of the workspace.
export async function GET(req: Request, { params }: { params: Promise<{ username: string; name: string }> }) {
  const callerId = await requireUser(req);
  if (!callerId) return Response.json({ error: "unauthorized" }, { status: 401 });

  const { username, name } = await params;
  const owner = await store().getUserByUsername(username);
  if (!owner) return Response.json({ error: "user not found" }, { status: 404 });

  const ws = await store().getMetaBySlug(owner.id, name);
  if (!ws) return Response.json({ error: "workspace not found" }, { status: 404 });

  // Access check: must be the owner, or a member.
  if (ws.ownerId !== callerId) {
    const memberKey = await store().getMemberWrappedKey(ws.id, callerId);
    if (!memberKey) return Response.json({ error: "not found" }, { status: 404 });
  }

  return Response.json({ workspace_id: ws.id });
}
