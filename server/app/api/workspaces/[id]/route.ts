import { store } from "@/lib/store";
import { requireUser, requireWorkspaceAccess } from "@/lib/auth";

export async function DELETE(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const userId = await requireWorkspaceAccess(req, id);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });
  await store().deleteWorkspace(id);
  return new Response(null, { status: 204 });
}

export const dynamic = "force-dynamic";

// GET /api/workspaces/:id — return the workspace's wrapped (encrypted) data key.
// For the owner: key_type="account", wrapped by their account key.
// For a member: key_type="ecies", wrapped by their X25519 public key via ECIES.
export async function GET(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });

  const meta = await store().getMeta(id);
  if (!meta) return Response.json({ error: "not found" }, { status: 404 });

  // Owner gets the standard account-key-wrapped data key.
  if (meta.ownerId === userId) {
    return Response.json({
      workspace_id: id,
      wrapped_data_key_b64: meta.wrappedDataKeyB64,
      key_type: "account",
    });
  }

  // Member gets their ECIES-wrapped copy of the data key.
  const memberKey = await store().getMemberWrappedKey(id, userId);
  if (!memberKey) return Response.json({ error: "unauthorized" }, { status: 401 });

  return Response.json({
    workspace_id: id,
    wrapped_data_key_b64: memberKey.wrappedDataKeyB64,
    key_type: "ecies",
  });
}
