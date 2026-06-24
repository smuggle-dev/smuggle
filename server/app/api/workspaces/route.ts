import { store } from "@/lib/store";
import { requireUser } from "@/lib/auth";

export const dynamic = "force-dynamic";

// GET /api/workspaces — list the authenticated user's workspaces.
export async function GET(req: Request) {
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });
  const workspaces = await store().listWorkspacesByOwner(userId);
  return Response.json({ workspaces });
}

// POST /api/workspaces — register a new workspace owned by the caller.
// Body: { name, wrapped_data_key_b64 }  ->  { workspace_id }
// The data key is wrapped by the caller's account key; the server can't unwrap it.
export async function POST(req: Request) {
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });

  let body: { name?: string; wrapped_data_key_b64?: string };
  try {
    body = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  if (!body.wrapped_data_key_b64) {
    return Response.json({ error: "wrapped_data_key_b64 required" }, { status: 400 });
  }
  if (!body.name) {
    return Response.json({ error: "name required" }, { status: 400 });
  }
  if (!/^[a-z0-9][a-z0-9-]{0,49}$/.test(body.name)) {
    return Response.json({ error: "name must match ^[a-z0-9][a-z0-9-]{0,49}$" }, { status: 400 });
  }
  try {
    const id = await store().createWorkspace({
      ownerId: userId,
      name: body.name,
      wrappedDataKeyB64: body.wrapped_data_key_b64,
    });
    return Response.json({ workspace_id: id });
  } catch (e) {
    if ((e as { code?: string })?.code === "23505" || (e as { code?: string })?.code === "EEXIST") {
      return Response.json({ error: "workspace name already taken" }, { status: 409 });
    }
    console.error("create workspace failed:", e);
    return Response.json({ error: "failed to create workspace" }, { status: 500 });
  }
}
