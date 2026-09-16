import { store } from "@/lib/store";
import { requireWorkspaceAccess } from "@/lib/auth";

export const dynamic = "force-dynamic";

// GET /api/workspaces/:id/manifest — latest encrypted manifest snapshot.
// 404 when the workspace has no manifest yet.
export async function GET(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!(await requireWorkspaceAccess(req, id))) {
    return Response.json({ error: "unauthorized" }, { status: 401 });
  }
  const s = store();
  const version = await s.latestVersion(id);
  if (version === 0) return Response.json({ error: "no manifest" }, { status: 404 });
  const data = await s.getManifest(id, version);
  if (!data) return Response.json({ error: "no manifest" }, { status: 404 });
  return Response.json({
    version,
    data_b64: Buffer.from(data).toString("base64"),
  });
}

// POST /api/workspaces/:id/manifest — append a new encrypted snapshot.
// Body: { parent_version, data_b64 }. 409 if parent_version is stale.
export async function POST(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!(await requireWorkspaceAccess(req, id))) {
    return Response.json({ error: "unauthorized" }, { status: 401 });
  }
  let body: { parent_version?: number; data_b64?: string };
  try {
    body = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  if (typeof body.parent_version !== "number" || !body.data_b64) {
    return Response.json({ error: "parent_version and data_b64 required" }, { status: 400 });
  }
  const data = Buffer.from(body.data_b64, "base64");
  const version = await store().appendManifest(id, body.parent_version, data);
  if (version === null) {
    return Response.json({ error: "version conflict" }, { status: 409 });
  }
  return Response.json({ version });
}
