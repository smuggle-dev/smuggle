import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

// Fixed-window per-IP rate limiting on the endpoints that cost the server
// real money per request: registration and login (scrypt), password recovery
// (scrypt), and blob uploads (bandwidth + storage I/O).
//
// Counters are in-memory, which on serverless means per-instance — good
// enough against casual abuse and script kiddies at this stage; the upgrade
// path (a shared counter store) is noted in docs/ROADMAP.md. The client IP
// comes from x-forwarded-for, which the hosting proxy sets; direct/local
// requests share one "local" bucket.
const LIMITS: { name: string; test: RegExp; limit: number; windowMs: number }[] = [
  // A human registers once; a family behind one NAT needs a little slack.
  { name: "register", test: /^\/api\/auth\/register$/, limit: 40, windowMs: 3_600_000 },
  // Login is the brute-force target — keep it tighter than register.
  { name: "login", test: /^\/api\/auth\/login$/, limit: 100, windowMs: 3_600_000 },
  // Recovery proves a 256-bit key; nobody recovers ten times an hour.
  { name: "recover", test: /^\/api\/auth\/recover$/, limit: 20, windowMs: 3_600_000 },
  // A first sync of a large project is hundreds of PUTs in a minute — keep
  // this generous; the storage quota is the real cap on upload abuse.
  { name: "blobs", test: /^\/api\/workspaces\/[^/]+\/blobs\//, limit: 1000, windowMs: 60_000 },
];

const buckets = new Map<string, { count: number; resetAt: number }>();

export function middleware(req: NextRequest) {
  const path = req.nextUrl.pathname;
  const rule = LIMITS.find((r) => r.test.test(path));
  if (!rule) return NextResponse.next();

  const ip = req.headers.get("x-forwarded-for")?.split(",")[0].trim() || "local";
  const key = `${rule.name}:${ip}`;
  const now = Date.now();
  let bucket = buckets.get(key);
  if (!bucket || bucket.resetAt <= now) {
    bucket = { count: 0, resetAt: now + rule.windowMs };
    buckets.set(key, bucket);
  }
  bucket.count++;

  // Opportunistic cleanup once the table grows past a few thousand keys.
  if (buckets.size > 2000) {
    for (const [k, v] of buckets) if (v.resetAt <= now) buckets.delete(k);
  }

  if (bucket.count > rule.limit) {
    const retryAfter = Math.max(1, Math.ceil((bucket.resetAt - now) / 1000));
    return NextResponse.json(
      { error: "rate limited — try again later" },
      { status: 429, headers: { "retry-after": String(retryAfter) } },
    );
  }
  return NextResponse.next();
}

export const config = {
  matcher: "/api/:path*",
};