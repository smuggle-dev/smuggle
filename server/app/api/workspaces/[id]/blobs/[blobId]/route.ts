import { store, VALID_BLOB_ID } from "@/lib/store";
import { requireWorkspaceAccess } from "@/lib/auth";

export const dynamic = "force-dynamic";

// PUT /api/workspaces/:id/blobs/:blobId — store encrypted, content-addressed
// content. Idempotent: re-storing the same blob id is a harmless overwrite.
export async function PUT(req: Request, { params }: { params: Promise<{ id: string; blobId: string }> }) {
  const { id, blobId } = await params;
  const ownerId = await requireWorkspaceAccess(req, id);
  if (!ownerId) {
    return Response.json({ error: "unauthorized" }, { status: 401 });
  }
  if (!VALID_BLOB_ID.test(blobId)) {
    return Response.json({ error: "invalid blob id" }, { status: 400 });
  }
  const buf = new Uint8Array(await req.arrayBuffer());

  // Re-storing an already-known blob id is a harmless overwrite (see above)
  // and never counts twice against the owner's storage quota.
  if (!(await store().hasBlobRecord(id, blobId))) {
    const [owner, used] = await Promise.all([store().getUserById(ownerId), store().totalBytesUsedByOwner(ownerId)]);
    const quotaBytes = owner?.quotaBytes ?? 0;
    if (used + buf.byteLength > quotaBytes) {
      return Response.json({ error: "storage quota exceeded" }, { status: 402 });
    }
  }

  try {
    await store().putBlob(id, blobId, buf);
  } catch (e) {
    console.error("putBlob failed:", e);
    return Response.json({ error: "blob store error" }, { status: 500 });
  }
  await store().recordBlobSize(id, blobId, buf.byteLength);
  return Response.json({ ok: true });
}

// GET /api/workspaces/:id/blobs/:blobId — fetch encrypted content.
export async function GET(req: Request, { params }: { params: Promise<{ id: string; blobId: string }> }) {
  const { id, blobId } = await params;
  if (!(await requireWorkspaceAccess(req, id))) {
    return Response.json({ error: "unauthorized" }, { status: 401 });
  }
  if (!VALID_BLOB_ID.test(blobId)) {
    return Response.json({ error: "invalid blob id" }, { status: 400 });
  }
  let data: Uint8Array | null;
  try {
    data = await store().getBlob(id, blobId);
  } catch (e) {
    console.error("getBlob failed:", e);
    return Response.json({ error: "blob store error" }, { status: 500 });
  }
  if (!data) return Response.json({ error: "not found" }, { status: 404 });
  return new Response(Buffer.from(data), {
    headers: { "content-type": "application/octet-stream" },
  });
}
