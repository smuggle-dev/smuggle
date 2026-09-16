import { store } from "@/lib/store";

export const dynamic = "force-dynamic";

// POST /api/auth/device/token { device_code }
// Unauthenticated polling endpoint. Returns the access token once (and only
// once) after approval, else a status the CLI understands. Always HTTP 200 so
// the CLI's 200-only JSON helper receives the body.
export async function POST(req: Request) {
  let b: { device_code?: string };
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  if (!b.device_code) return Response.json({ status: "expired" });

  const r = await store().consumeDeviceToken(b.device_code);
  if ("token" in r) return Response.json({ access_token: r.token });
  return Response.json({ status: r.status });
}
