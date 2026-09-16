import { store } from "@/lib/store";
import { requireUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

// DELETE /api/workspaces/:id/members/:userId — revoke a member (owner only).
export async function DELETE(req: Request, { params }: { params: Promise<{ id: string; userId: string }> }) {
  const callerId = await requireUser(req);
  if (!callerId) return Response.json({ error: "unauthorized" }, { status: 401 });
  const { id, userId } = await params;
  const meta = await store().getMeta(id);
  if (!meta || meta.ownerId !== callerId) return Response.json({ error: "unauthorized" }, { status: 401 });
  await store().removeMember(id, userId);
  return Response.json({ ok: true });
}
