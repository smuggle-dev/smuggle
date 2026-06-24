import { store } from "@/lib/store";
import { requireWorkspaceAccess } from "@/lib/auth";

export const dynamic = "force-dynamic";

// GET /api/workspaces/:id/members — list workspace members (owner only).
export async function GET(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!(await requireWorkspaceAccess(req, id))) {
    return Response.json({ error: "unauthorized" }, { status: 401 });
  }
  const members = await store().listMembers(id);
  return Response.json({
    members: members.map((m) => ({
      user_id: m.userId,
      username: m.username,
      email: m.email,
      role: m.role,
    })),
  });
}

// POST /api/workspaces/:id/members — add a member (owner only).
// Body: { user_id, wrapped_data_key_b64, role }
export async function POST(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!(await requireWorkspaceAccess(req, id))) {
    return Response.json({ error: "unauthorized" }, { status: 401 });
  }

  let body: { user_id?: string; wrapped_data_key_b64?: string; role?: string };
  try {
    body = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  if (!body.user_id || !body.wrapped_data_key_b64) {
    return Response.json({ error: "user_id and wrapped_data_key_b64 required" }, { status: 400 });
  }

  const user = await store().getUserById(body.user_id);
  if (!user) return Response.json({ error: "user not found" }, { status: 404 });

  await store().addMember(id, {
    userId: body.user_id,
    username: user.username,
    email: user.email,
    wrappedDataKeyB64: body.wrapped_data_key_b64,
    role: body.role ?? "member",
  });
  return Response.json({ ok: true });
}
