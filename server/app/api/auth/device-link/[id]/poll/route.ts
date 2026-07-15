import { requireUser } from "@/lib/auth";
import { store, VALID_DEVICE_LINK_ID } from "@/lib/store";

export const dynamic = "force-dynamic";

// POST /api/auth/device-link/:id/poll — the new device polls for the sealed
// account key. Returns it once (and only once) after approval, else a status.
export async function POST(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });
  if (!VALID_DEVICE_LINK_ID.test(id)) return Response.json({ status: "not_found" });

  const r = await store().consumeDeviceLink(id, userId);
  if ("sealedKeyB64" in r) return Response.json({ sealed_key_b64: r.sealedKeyB64 });
  return Response.json({ status: r.status });
}
