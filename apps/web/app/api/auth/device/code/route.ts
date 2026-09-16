import { newDeviceCode, newUserCode, store } from "@/lib/store";

export const dynamic = "force-dynamic";

const EXPIRES_IN = 600; // seconds
const INTERVAL = 5; // seconds between CLI polls

// POST /api/auth/device/code -> { device_code, user_code, verification_uri,
// verification_uri_complete, interval, expires_in }
// Unauthenticated: starts a device-authorization flow. The CLI/tray keeps the
// secret device_code and shows the human user_code; the user approves it in a
// browser session at /activate.
export async function POST(req: Request) {
  const origin = new URL(req.url).origin;
  const deviceCode = newDeviceCode();
  const now = Date.now();

  // Retry on the (astronomically unlikely) user_code collision.
  let userCode = "";
  for (let i = 0; i < 6; i++) {
    const candidate = newUserCode();
    try {
      await store().createDeviceAuth({
        deviceCode,
        userCode: candidate,
        status: "pending",
        userId: null,
        token: null,
        createdAt: now,
        expiresAt: now + EXPIRES_IN * 1000,
      });
      userCode = candidate;
      break;
    } catch {
      // collision — try another code
    }
  }
  if (!userCode) return Response.json({ error: "could not allocate code" }, { status: 500 });

  const display = `${userCode.slice(0, 4)}-${userCode.slice(4)}`;
  return Response.json({
    device_code: deviceCode,
    user_code: display,
    verification_uri: `${origin}/activate`,
    verification_uri_complete: `${origin}/activate?code=${display}`,
    interval: INTERVAL,
    expires_in: EXPIRES_IN,
  });
}
