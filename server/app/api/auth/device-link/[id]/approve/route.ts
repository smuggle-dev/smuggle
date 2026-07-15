import { requireUser } from "@/lib/auth";
import { store, VALID_DEVICE_LINK_ID } from "@/lib/store";

export const dynamic = "force-dynamic";

// POST /api/auth/device-link/:id/approve — the trusted device uploads the
// account key sealed to the new device's ephemeral public key, AFTER the
// human has confirmed the fingerprint matches out of band. The server only
// ever sees ciphertext here.
export async function POST(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const userId = await requireUser(req);
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });
  if (!VALID_DEVICE_LINK_ID.test(id)) return Response.json({ error: "invalid id" }, { status: 400 });

  let b: { sealed_key_b64?: string };
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  if (!b.sealed_key_b64 || b.sealed_key_b64.length > 200) {
    return Response.json({ error: "invalid sealed_key_b64" }, { status: 400 });
  }

  const ok = await store().approveDeviceLink(id, userId, b.sealed_key_b64);
  if (!ok) return Response.json({ error: "not found, not yours, or expired" }, { status: 404 });
  return Response.json({ ok: true });
}
