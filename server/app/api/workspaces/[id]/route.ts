import { store } from "@/lib/store";
import { requireWorkspaceAccess } from "@/lib/auth";

export const dynamic = "force-dynamic";

// GET /api/workspaces/:id — return the workspace's wrapped (encrypted) data key,
// which an authorized device unwraps with its account key. The server can't.
export async function GET(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!(await requireWorkspaceAccess(req, id))) {
    return Response.json({ error: "unauthorized" }, { status: 401 });
  }
  const meta = await store().getMeta(id);
  if (!meta) return Response.json({ error: "not found" }, { status: 404 });
  return Response.json({ workspace_id: id, wrapped_data_key_b64: meta.wrappedDataKeyB64 });
}
