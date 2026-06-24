import { store } from "@/lib/store";
import { requireUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

// GET /api/workspaces/:id/members/me — get the caller's wrapped data key (for members).
export async function GET(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });
  const { id } = await params;
  const memberKey = await store().getMemberWrappedKey(id, userId);
  if (!memberKey) return Response.json({ error: "not a member" }, { status: 403 });
  return Response.json({ wrapped_data_key_b64: memberKey.wrappedDataKeyB64 });
}
