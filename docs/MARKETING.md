# Marketing — Smuggle

Strategy for reaching developers **without a launch event**: a slow,
steady build-in-public motion aimed at one audience first. Written
2026-12-21; revisit quarterly.

## The bet

No Show HN / Product Hunt ceremony. Instead: a weekly cadence of honest
devlog posts, permanent listings that compound (SEO, alternative sites,
awesome-lists), and engineering work that *is* content (every hard bug
fixed in public is a post). Slower ramp, but the audience that arrives
sticks, and nothing depends on a single algorithmic lucky day.

## Audience (first)

**Solo developers with more than one machine.** The person who has:

- copied a `.env` file over AirDrop / Slack-dm'd-it-to-yourself / pasted
  it from 1Password at least once and hated it,
- tried `git init` in their home directory and given up,
- a laptop + a desktop + maybe a work machine, and no good way to keep
  dotfiles-ish project state (secrets, local configs, scratch notes)
  mirrored between them without a repo per folder.

This is the widest slice of "developers who sync things" and it matches
what's already shipped (single-user, multi-machine E2EE sync). Team
collaboration (invites/members/revocation) exists but is **not** the
front door yet — it's the upgrade story for later ("your workspace, now
with your team").

Secondary, do not optimize for yet: small teams, self-hosters (the
Docker filesystem adapter is deferred), Windows users (macOS-first V1).

## Message pillars

Every piece of content lands one of these three. If a post doesn't, it's
the wrong post.

1. **"Your `.env` finally travels."** The wedge. Concrete, felt pain:
   a new machine is 20 minutes of secret-copying away from runnable.
   Smuggle makes it zero. This is the hook; everything else is trust.
2. **"The server is blind."** Zero-knowledge as the *trust anchor*, not
   the headline. Evidence over adjectives: ciphertext-only storage, keys
   never leave your devices, a server breach exposes nothing. This is
   what converts the curious into the confident — and what makes the
   backend test coverage (the "credibility floor") a marketing asset,
   not just engineering hygiene.
3. **"Sync without the repo tax."** No `git init`, no commits, no
   remotes, no merge conflicts — a folder just stays mirrored, and
   conflicting edits become a Dropbox-style conflicted copy instead of a
   rebase. For the audience that wants Dropbox's simplicity with git's
   privacy.

**Voice** (from `branding/GUIDELINES.md`): warm, confident, a little
mischievous; dry raccoon humor in success/empty moments; never cute in
error states, on the recovery key, or anywhere billing is discussed.
Trustworthy first — no dark patterns, no manufactured urgency.

## Channels & cadence

### 1. Devlog on smuggle.dev (the anchor) — weekly

A `/changelog` (or `/blog`) page on the existing Next.js app. Every
entry: what shipped, what broke, what was learned. The engineering log
is the content engine — real items already sitting in the repo that make
good posts:

- The `defaultRemote()` bug: a 308 redirect from apex → www strips the
  `Authorization` header in both Go's `net/http` and Node's `fetch`, so
  the billing screen was silently unauthenticated. (Post: "The bug that
  took a redirect to find" — great title, universal pain.)
- Go field names vs JSON tags serializing into the GUI and the tray
  silently reading `undefined`.
- Why encryption is tied to a recovery key and *not* the password
  (weak passwords and server breaches can't expose files).
- Building the zero-knowledge backend: what the server is allowed to see
  (salts, verifiers, wrapped keys — and nothing else), enforced by tests.

Cadence beats quality-per-post at this stage: **one short post a week**,
shipping notes minimum. A post can be 300 words.

### 2. Listings (permanent, do once, maintain)

- **alternative.to**: claim/list Smuggle under Dropbox alternatives,
  plus any "sync" or "secrets" category that exists. One-time 30 min.
- **Awesome lists**: `awesome-mac` (it's a macOS tray app),
  `awesome-cli-apps`, any E2EE/zero-knowledge or "self-hosted" list that
  fits. PRs are cheap; each list is a permanent referral source.
- **Homebrew tap** (`smuggle-dev/tap/smuggle`) — already the plan for
  Phase D's remainder; a public tap is itself a discovery surface
  (brew analytics show what people install).
- **Future, only if asked for**: Product Hunt (later, not now),
  Uptrend, Stackshare, "alternatives to X" sites beyond alternative.to.

### 3. Communities (participation, not broadcasting)

- **Hacker News**: comment substantively on threads about sync, E2EE,
  secret management, "how do you handle .env", Dropbox alternatives.
  No launch post yet — when the backend test coverage + rate limiting
  land (the credibility floor), a **Show HN** becomes viable; the
  build-in-public history makes it land better anyway ("I've been
  building this weekly for 3 months").
- **Reddit**: r/commandline, r/SideProject (launch-ish posts fit there),
  r/selfhosted *only after* the Docker adapter ships (they'll ask).
- **X/Twitter**: optional. If used, follow the build-in-public thread
  format — ship updates + the odd engineering war story. The raccoon
  voice works here. Don't invest in growth-hacking mechanics.

### 4. SEO on smuggle.dev (compounds with the devlog)

Target queries, in order of intent strength:

- "sync .env between computers" / "share .env securely" / "env file
  across machines" — the wedge query; low competition, exact pain.
- "dropbox for developers" / "dropbox alternative for code"
- "end-to-end encrypted folder sync" / "e2ee sync mac"
- "sync secrets between machines without git"
- "git for files that aren't code" / "sync dotfiles without git"

Actions: the FAQ/How-it-works sections on the homepage (query-shaped
headings), OG image + metadata (done — see `app/layout.tsx`,
`app/opengraph-image.tsx`), and devlog posts titled around these
phrases. Domain authority comes from the listings above; don't buy
links.

## Metrics (watch monthly, don't chase)

- Signups/week (the only vanity metric that matters), split app vs web.
- Workspaces created, and **second-device joins** — the activation
  metric for a multi-machine product. If people register but never add
  machine #2, the onboarding is lying to them.
- Referrers in analytics (which listing/post actually sent humans).
- GitHub stars (weak signal; ignore except as a social-proof number).

## Pre-launch-readiness checklist (for a later Show HN)

Build-in-public now means a Show HN *later* is stronger, not skipped.
Before pulling that trigger:

- [x] Homepage + README tell the solo-dev story (done 2026-12-21)
- [x] Brand/OG assets (done — opengraph-image, brand guidelines)
- [x] Backend test coverage: auth, member authorization, billing webhook
      (done 2026-12-21 — `apps/web/test/`, 18 tests against a live server,
      wired into CI's Full E2E job)
- [x] Rate limiting on register + blob upload (public signup = abuse surface)
      — done 2026-12-21 (`apps/web/middleware.ts`)
- [x] Demo GIF of the actual magic (2026-12-21, `apps/web/public/demo.gif` —
      register → recovery key → workspace → sync, captured from the real
      app over CDP; the second-machine half is covered by the README
      caption and the e2e suite). A split-screen A/B-saves-appears capture
      remains a nice-to-have.
- [x] Self-hosted Docker image (done 2026-12-21 — `docker-compose.yml` +
      `apps/web/Dockerfile`, filesystem store, verified by the full e2e
      suite against the container)
- [x] Pricing page live (done 2026-12-21 — `/pricing`, public plans API
      reading real Creem prices; checkout resolves the user server-side)

## The Theo (t3.gg) adjacency — a ready-made wedge

Research 2026-12-21 (Theo Browne, t3.gg — T3 Code, T3 Chat, Ping.gg,
Lawn, Unduck; ~595K YouTube subs). His current projects and stated pain
points overlap Smuggle's target audience almost exactly:

- **His own complaint list is our pitch.** "Everything I Hate About T3
  Code" (2026-12-20) lists *"settings and config don't sync across
  machines"* and the absence of a shared secrets store; he floats a
  "peer leader machine" to hold shared settings. That is Smuggle,
  described from the inside.
- **He runs the exact target setup.** "Why I'm moving to Linux (for
  real)" (~Jul 2026): dev moved off his MacBook onto networked Linux
  boxes + Tailscale + tmux + a `computers.md` fleet file — with no
  dotfiles/secret-sync solution described anywhere.
- **Long-standing env interest.** "We Fixed Environment Variables"
  (T3 Env era) shows the audience cares about env ergonomics; E2EE-synced
  `.env` is the "fresh machine ready to run" answer.
- **Philosophy fit:** local-first (Unduck), open-source + flat pricing
  (Lawn), no-central-server (T3 Code). No direct competitor found in his
  portfolio — but he might build sync himself (medium risk, and the
  peer-leader idea is basically our architecture).
- **One technical objection to preempt:** his community is actively
  debating Electron-vs-not for T3 Code desktop (t3code discussion
  #35647). Smuggle's desktop app is Electron.

**Plays, in order:**

1. **T3 Code fleet-sync content.** Write (and keep a live recipe for)
   syncing T3 Code settings/config + `.env`s + fleet notes across a
   machine fleet with Smuggle. Reply to the discussion, post it on X
   where he's active. Small scope, directly answers his own video.
2. **"5 machines, messy .envs" devlog posts** aimed at the Linux-fleet
   audience his videos trained — pillar #1 content with a known shape.
3. **An honest Electron-vs-Tauri post** (we chose Electron: bundled Go
   sidecar, tray API, maturity — say so plainly) and participate in
   #35647. Defuses the one objection before it's raised at us.
4. **Team-collab demo as "no per-seat math"** — invites/revocation
   E2EE vs subscription-per-seat pricing (his Lawn/team features have
   ToS/cost friction). Medium feasibility; only after pillar #1 lands.
5. **Monitor, don't build:** a T3 Chat data/config integration is
   speculative (server-side product, no stated need).

## Anti-goals

- No paid ads until organic + devlog prove which pillar converts.
- No influencer outreach until the demo GIF exists (the product demos
  itself; don't pay to explain it).
- No team-collaboration front-door messaging until solo-dev activation
  (second-device join) is consistently positive.