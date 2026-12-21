// Rate limiting (apps/web/middleware.ts): fixed-window per-IP counters on the
// endpoints that cost the server real money per request. This file sorts last
// alphabetically so its bucket exhaustion can't disturb the other suites.
//
// The requests here carry an explicit TEST-NET address as x-forwarded-for, so
// they always get a fresh window even when the suite is re-run against the
// same long-running dev server — and so the helper's shared bucket is untouched.
import { describe, expect, it } from "vitest";
import { REMOTE } from "./helpers";

const IP = `203.0.113.${Math.floor(Math.random() * 250) + 1}`;

// Empty body is fine: the middleware runs before the route handler, so a 429
// must arrive regardless of payload validity (a passed limiter yields 400).
function post(path: string, ip: string) {
  return fetch(REMOTE + path, {
    method: "POST",
    headers: { "content-type": "application/json", "x-forwarded-for": ip },
    body: JSON.stringify({}),
  });
}

describe("rate limiting", () => {
  it("429s register once the per-IP window is exhausted", async () => {
    let saw429 = false;
    let count = 0;
    for (let i = 0; i < 45; i++) {
      const res = await post("/api/auth/register", IP);
      count++;
      if (res.status === 429) {
        saw429 = true;
        break;
      }
      // Before the window closes every request must reach the route handler.
      expect(res.status).toBe(400);
    }
    expect(saw429).toBe(true);
    // Register limit is 40/hour: the 41st request from one IP is the first 429.
    expect(count).toBe(41);

    // The rejection carries a Retry-After clients can honor.
    const after = await post("/api/auth/register", IP);
    expect(after.status).toBe(429);
    expect(Number(after.headers.get("retry-after"))).toBeGreaterThan(0);
  });

  it("keeps windows per IP", async () => {
    // A different IP has its own bucket: it passes the limiter and reaches the
    // route handler (400 for the empty body), even mid-exhaustion above.
    const res = await post("/api/auth/register", "203.0.113.250");
    expect(res.status).toBe(400);
  });
});