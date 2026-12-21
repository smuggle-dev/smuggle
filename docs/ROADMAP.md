# Roadmap

The MVP is a thin vertical slice: **single-user, multi-machine, end-to-end
encrypted sync** with Dropbox-style conflict copies. The codebase leaves seams
so the deferred work is cheap to add.

## V1: desktop app pivot (shipped)

The MVP is CLI-first. V1 moves to a **design-driven desktop app** as the
primary interface, with the CLI demoted to a power-user/scripting layer over
the same internal packages. Onboarding — register, see the recovery key once,
unlock on a new device, device linking — becomes a real designed UI flow
instead of CLI output and docs, which closes the onboarding bugs found in the
pre-V1 review (a wrong claim in the CLI's package comment, and a dashboard
snippet that skipped `smuggle unlock` and misdescribed where the recovery key
is shown).

**Architecture decisions:**

- **GUI toolkit**: Electron (React/TS) + the existing Go binary run as a
  background sidecar, following the shape of similar CLI-wrapping desktop
  tools (e.g. T3 Code's Node-shell-launches-a-subprocess model) — but adapted
  for a *persistent* daemon rather than an ephemeral per-session subprocess.
- **Transport**: a Unix domain socket (macOS/Linux) / named pipe (Windows),
  not loopback HTTP — filesystem-permissioned, not reachable by other local
  processes or browser tabs. `smuggle daemon --all` grows a JSON-RPC 2.0
  listener on this socket; it's the same process `smuggle service install`
  already registers with launchd/systemd/Task Scheduler, so the daemon keeps
  syncing (and stays queryable) whether or not the Electron window is open.
- **V1 platform scope**: macOS-first. The CLI stays cross-platform as today;
  Linux/Windows Electron packaging follows once the macOS app is validated.
- **`apps/cli/cmd/smuggle-tray`** (the `getlantern/systray`-based menu-bar
  app) is retired outright — Electron's own `Tray` API replaces it, including the
  native link/recovery-key dialogs and the ad-hoc macOS/Windows login-item
  code.
- **Billing**: native screens in the app, calling the existing
  `apps/web/app/api/billing/*` routes directly over HTTPS with the cached
  bearer token — not proxied through the Go daemon, since the token isn't
  crypto material the way the account/data/recovery keys are. Those keys
  never leave Go; that boundary is what keeps the zero-knowledge crypto in
  one audited implementation instead of duplicated in JS.
- **Packaging**: a single Homebrew cask (`smuggle-dev/tap/smuggle`) installing
  `Smuggle.app` with the Go binary bundled inside
  (`Contents/Resources/bin/smuggle`), symlinked onto `$PATH` on first run so
  installing the app still gets you the CLI. No separate CLI-only formula for
  V1.
- **Auto-update**: `electron-updater` wired to GitHub Releases, shipped in V1
  rather than deferred.
- **Mac App Store**: explicitly out of scope — MAS sandboxing would block the
  launchd daemon registration the design relies on.
- Requires enrolling in the **Apple Developer Program** for codesigning +
  notarization before shipping the `.app` to non-technical users (the current
  quarantine-xattr-stripping stopgap in the cask is not acceptable for a GUI
  app regular users download and open).

**Phases:**

- ✅ **Phase A — sidecar API.** `apps/cli/internal/daemon` / `agent` now
  track live per-workspace status; `apps/cli/internal/ipc` serves it plus
  auth (`status/login/register/logout/unlock/token/recover`), workspace
  (`list/init/clone/syncNow/members.*`), and `device.link.*` over a Unix
  socket as JSON-RPC. `smuggle daemon --all` starts it non-fatally. The
  security-sensitive logic (login/register/recover, workspace lifecycle,
  invite/revoke) was extracted into `internal/session` and
  `internal/workspace/lifecycle.go` so the CLI and the socket API share one
  implementation instead of two that can drift (as the HKDF label mismatch
  above did). Windows support (named pipes) is stubbed, not implemented.
- ✅ **Phase B — Electron shell + onboarding.** `apps/gui` (Electron + Vite +
  React) scaffolded and wired end-to-end to the sidecar, including the
  cold-start path (nothing installed → daemon starts itself). Real onboarding
  screens built: register (with a mandatory recovery-key-saved confirmation),
  login, unlock (recovery key or device-link), device-link waiting/polling,
  and a placeholder home screen Phase C replaces. Verified interactively via
  CDP against a local filesystem-backed apps/web instance (not
  smuggle.dev) — real register → recovery key → logout → login → unlock →
  device-link start, all against the real daemon and a real local server.
- ✅ **Phase C — core app screens.** Workspace list shows real per-workspace
  status (colored dot, last synced time, last sync result) with a "Sync now"
  action and member list/invite/revoke, tapping through from Home into a
  `WorkspaceDetail` screen — found and fixed a real bug along the way
  (`workspace.list`'s `status` field was serializing Go's raw field names
  instead of the camelCase shape the client expects, so `w.status?.state`,
  including the tray icon's syncing/error coloring, was silently reading
  `undefined`). A `Settings` screen renames this device. A `Billing` screen
  shows storage usage and starts a Creem checkout for Plus/Pro (HTTPS
  straight to apps/web, not the daemon, per the decision above) — there's no
  manage/cancel-subscription endpoint anywhere yet, web dashboard included,
  so that stays out of scope until the web side has one. `WorkspaceDetail`
  also shows a capped, in-memory "recent activity" history (last 20 sync
  outcomes per workspace, including failures) via a new `workspace.history`
  method — found another real bug fixing `defaultRemote()` along the way
  (it pointed at the apex domain, which 308-redirects to `www`, and a
  cross-host redirect strips the `Authorization` header both Go's
  `net/http` and Node's `fetch` attach — the billing screen's account fetch
  was silently unauthenticated until this was corrected).
- ✅ **Phase D — packaging & release.** `apps/gui/electron-builder.yml`
  packages `Smuggle.app` (dmg + zip) with the Go binary and tray icons
  bundled as `extraResources` at the paths `daemon.ts`/`trayStatus.ts`
  already expect when packaged — verified end-to-end (built, launched
  standalone, connected to the daemon, quit cleanly). `electron-updater`
  wired in, checking `smuggle-dev/smuggle`'s GitHub Releases on startup and
  every 6h while packaged. Codesigning and notarization are both real and
  verified: a Developer ID Application cert is in the login keychain (Team
  ID `8YQN3292CF` — a separate paid-membership team from the free personal
  team behind the machine's Apple Development cert, `5HZY7M52BP`),
  `make gui-package` picks it automatically (`codesign -dv` shows the full
  chain to Apple Root CA), and with `APPLE_ID`/`APPLE_APP_SPECIFIC_PASSWORD`/
  `APPLE_TEAM_ID=8YQN3292CF` set in the environment (never committed —
  export them in your own shell, they're not stored anywhere in this repo)
  electron-builder notarizes automatically: `spctl -a -vvv -t install`
  reports `accepted, source=Notarized Developer ID` and `stapler validate`
  passes. The Homebrew cask (`smuggle-dev/homebrew-tap`,
  `brew install smuggle-dev/tap/smuggle`) is generated by GoReleaser on every
  release and ships `Smuggle.app` to /Applications; the CI release pipeline
  (`release.yml`) builds the Electron app, runs goreleaser, and uploads the
  dmg/zip/`latest-mac.yml` the updater needs.
- ✅ **Phase E — CLI repositioning.** The CLI itself is unchanged (same
  internal packages the sidecar uses) — this was purely about not
  *documenting* it as the onboarding path anymore. The homepage's install
  section and the dashboard's "add this account on another machine" snippet
  both led with raw CLI commands as the only next step, stale now that
  Phase B/C built real onboarding screens into the app. Both now lead with
  "launch the app," CLI usage moved into a collapsed, explicitly
  scripting/CI-framed section. README keeps its CLI quick start as-is (a
  GitHub README's audience is already technical) but gained a short Desktop
  App pointer above it.

**Carried over from the pre-pivot review, unchanged by which UI ships:**

- ✅ Backend test coverage for auth, workspace member authorization, and the
  billing webhook — done 2026-12-21 (`apps/web/test/`, 18 tests against a live
  throwaway server; wired into `make e2e` and CI). This was the credibility
  floor for a zero-knowledge product regardless of which client talks to that
  API.
- ✅ Rate limiting on registration and blob upload before any public,
  unauthenticated signup (2026-12-21): fixed-window per-IP limits on
  register/login/recover/blob-PUT in `apps/web/middleware.ts`, covered by
  `apps/web/test/zz-ratelimit.test.ts`. Counters are per-instance on
  serverless — fine against casual abuse; the upgrade path (shared counter
  store) is noted under Security hardening.
- Documenting the whole-file-sync and revoke-doesn't-rotate-keys tradeoffs
  for users, since they're real security/behavior properties, not bugs.

## Shipped (MVP)

- `smuggle init / clone / sync / daemon / status`
- Argon2id passphrase key + XChaCha20-Poly1305 encryption; encrypted manifest
- Content-addressed encrypted blobs with dedup
- Three-way reconcile + conflict copies
- `.smuggle` ignore engine (secrets synced by default; `local_only` paths)
- Zero-knowledge Next.js backend with a filesystem storage adapter
- Unit + in-process integration tests + a full e2e script
- **Team collaboration:** Invites (via ECIES key wrapping), workspace members, and revocation.
- **Device linking:** unlock a new device from an already-unlocked one
  (`smuggle device link` / `device approve`, server-relayed but end-to-end
  sealed, human-verified fingerprint) — the recovery key remains the
  disaster-recovery fallback.

## Deferred

### Storage backends
*Seam: `apps/web/lib/store.ts` split into `MetaStore` + `BlobStore`.*
- ✅ **Neon (Postgres)** metadata adapter — done, tested against live Neon.
- ✅ **Cloudflare R2** blob adapter — done (S3-compatible; live test pending creds).
- ✅ **Self-hosted**: Docker image shipping the filesystem adapter — done
  2026-12-21 (`docker-compose.yml` + `apps/web/Dockerfile`; the full e2e suite
  runs against the container).
- **Direct-to-bucket uploads**: hand the client presigned R2 URLs so blob bytes
  skip the app server entirely (lower egress, faster large files).

### Team collaboration (remaining)
*Seam: key derivation in `apps/cli/internal/crypto` + workspace/auth on the server.*
- Multi-user workspaces, per-device tokens, and presence.

### Version history
*Seam: every manifest push is already retained as an immutable version.*
- `smuggle log` / `smuggle restore <version> [path]` and a browse/rollback UI.

### Background agent — shipped
- ✅ Workspace registry + `smuggle daemon --all` multi-workspace agent.
- ✅ `smuggle service install/uninstall/status` — launchd (macOS, verified),
  systemd user unit (Linux), Task Scheduler logon task (Windows).
- Follow-ups: **codesign + notarize** the binary (so the launchd agent can read
  the keychain unattended), a GUI-subsystem `smugglew.exe` for a windowless
  Windows task, and Scoop/winget publishing for Windows installs.

### Performance & robustness
- **Chunked / content-defined chunking** for large-file dedup and partial-file
  sync (MVP is whole-file).
- ✅ **Adaptive remote polling** (2026-12-21): the daemon's per-workspace
  pull tick was a fixed 5s, so every idle workspace pinged the backend —
  and its database — forever. Polls now back off geometrically (5s → 15s →
  45s → … capped at 5min) while they come back empty, and snap back to hot
  polling on any local fs event or a sync that moved something. This is the
  cheap half of the fix; the metered-billing pain (Neon compute-hours from
  constant polling) is fully addressed only by the push transport below.
  Measured 2026-12-21: an idle workspace now makes 2 backend requests per
  100s (the +45s/+90s backoff ticks), settling at 1 per 5min at the cap -
  versus 20 per 100s under the fixed 5s tick. An audit of every client's
  periodic call sites (GUI's 4s polls, tray, agent reconcile) found the
  rest are socket-local or one-shot; the daemon poll was the only steady-
  state server traffic.
- **Real-time push** (SSE/WebSocket) to replace polling in the daemon.
- Migrate the local base index from JSON to **SQLite** for large workspaces.
- OS-keychain caching of the derived key (avoid re-entering the passphrase);
  symlink and file-mode fidelity; partial-failure resume.

### Security hardening
- Rotate workspace tokens; scope tokens per device.
- ✅ Rate limiting (per-IP fixed window, `apps/web/middleware.ts`) and quota
  (enforced on blob PUT) on the backend. Remaining: **shared counter store**
  if per-instance limits ever prove too loose, and blob garbage collection for
  versions no longer referenced once history retention is bounded.
