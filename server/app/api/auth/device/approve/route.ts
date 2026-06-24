import { normalizeUserCode, store } from "@/lib/store";
import { currentUserId } from "@/lib/session";

export const dynamic = "force-dynamic";

// Reject cross-site POSTs: this is a cookie-authenticated state change, so it is
// CSRF-eligible. Allow same-origin (Origin header host match) or browsers that
// signal Sec-Fetch-Site: same-origin/none.
function sameOrigin(req: Request): boolean {
  const origin = req.headers.get("origin");
  if (origin) {
    try {
      return new URL(origin).host === new URL(req.url).host;
    } catch {
      return false;
    }
  }
  const site = req.headers.get("sec-fetch-site");
  return site === null || site === "same-origin" || site === "none";
}

// POST /api/auth/device/approve { user_code } -> { status }
// Cookie-authenticated: binds a pending device authorization to the logged-in
// user and mints the access token the device will poll for.
export async function POST(req: Request) {
  if (!sameOrigin(req)) return Response.json({ error: "forbidden" }, { status: 403 });

  const userId = await currentUserId();
  if (!userId) return Response.json({ error: "unauthorized" }, { status: 401 });

  let b: { user_code?: string };
  try {
    b = await req.json();
  } catch {
    return Response.json({ error: "invalid json" }, { status: 400 });
  }
  const code = normalizeUserCode(b.user_code || "");
  if (!code) return Response.json({ status: "invalid" });

  const token = await store().createToken(userId);
  const result = await store().approveDeviceAuth(code, userId, token);
  if (result !== "approved") {
    // Token wasn't bound to a device — don't leave it usable.
    await store().deleteToken(token);
  }
  return Response.json({ status: result });
}
