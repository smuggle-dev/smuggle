---
title: The redirect that was eating our auth
date: 2026-12-21
summary: A one-line bug made a whole screen silently unauthenticated. A cross-host redirect was swallowing the Authorization header — and Go, Node, and browsers all do it.
---

Smuggle's billing screen was quietly lying to us. It called `/api/me` with a
bearer token the daemon handed it, and the server answered `401` — as if the
token were garbage. It wasn't. The token worked fine from `curl`. The problem
was that the header never arrived at the server that mattered.

## The hunt

The obvious suspects, in order: expired token (no — fresh from the daemon),
cookie vs bearer confusion (no — the GUI sends a bearer), clock skew (no —
same machine), CORS stripping it (no — same origin, sort of).

"Sort of" was the tell.

## The actual bug

The desktop app resolved the backend as `https://smuggle.dev` — the apex.
The apex doesn't serve the site; it **308-redirects** to
`https://www.smuggle.dev`. And when a redirect changes hosts, the
`Authorization` header does not make the trip. Go's `net/http` drops it,
Node's `fetch` drops it, and browsers drop it too — it's the spec's behavior
for cross-host redirects, and for good reason (you don't want to leak
credentials to a domain the redirect pointed you at).

So the request went out authenticated, got redirected, arrived at `www`
*unauthenticated*, and `401`'d. No error about the redirect, no warning —
just an auth failure that looked like every other auth failure. The redirect
was eating our auth, and the only evidence was a status code.

## The fix

One line: default to the canonical host, and leave a comment so the next
person doesn't "simplify" it back to the apex.

```go
// The canonical host, not the apex — a cross-host 308 redirect strips the
// Authorization header both Go's net/http and Node's fetch attach, so a
// caller that relies on it loses auth silently at the redirect hop.
func defaultRemote() string { return "https://www.smuggle.dev" }
```

Plus the same lesson recorded where it bit: the daemon's remote resolution
now carries the explanation inline, and any future host that "only exists to
redirect" is a trap for authenticated callers.

## What it taught us

- **Redirects are part of your API contract.** A `301/302/308` between hosts
  is a silent auth boundary, not a convenience.
- **Silent auth failures wear many costumes.** A `401` with a valid token
  means the header didn't arrive — verify arrival (logs, `curl`), not just
  the verdict.
- **The apex domain is a liability for clients.** Browsers love it because
  they re-follow redirects transparently; libraries and daemons don't get
  that grace for headers. Publish the canonical host and mean it.

We shipped the fix the same day and moved on. But every time someone
reports a mystery `401` from a client we wrote ourselves, I think about the
raccoon standing at the redirect, watching our credential walk past it into
the wrong host.

*— the smuggle devlog. Next week: why idle sync was burning database
compute, and the 60× fix.*