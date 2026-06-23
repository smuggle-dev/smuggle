# devbox — a Dropbox for developers

Continuous, automatic, **end-to-end-encrypted** folder sync for code. Unlike git
there are no repos and no commits — a folder just stays mirrored across your
machines. And unlike git, secret files like `.env` are **synced** (encrypted),
not ignored, so a fresh machine is ready to run without copying secrets by hand.

```
devbox login --register          # create an account (email + password)
devbox init .                    # turn the current folder into a workspace
devbox service install           # background agent: starts at login, watches all workspaces

# on another machine — just your password, no recovery key:
devbox login                     # same account
devbox clone <id> ~/work         # decrypts using the account key your password unlocked
devbox service install           # same one-time setup
```

`devbox service install` registers a per-user background agent (launchd / systemd
/ Task Scheduler) that starts at login and restarts on crash. For a single
foreground watcher instead, use `devbox daemon -C <dir>`. See
[docs/SERVICE.md](docs/SERVICE.md).

## Why

| | git | devbox |
|---|---|---|
| Granularity | manual commits | automatic, continuous |
| Setup | `git init`, remotes, branches | `devbox init` |
| Secrets (`.env`) | `.gitignore` them | synced, end-to-end encrypted |
| Conflicts | merge/rebase | Dropbox-style "conflicted copy" (no data loss) |

## Zero-knowledge by design

All encryption happens on your device. The server stores **only ciphertext** —
encrypted file blobs and an encrypted manifest — and never sees your file
contents or even their paths.

Auth and encryption are deliberately separate, both driven by your **account
password** — which is turned into keys *on your device* (Argon2id) and never sent
to the server. One half logs you in; the other half unlocks a random account key
that decrypts your workspaces. So a new machine needs **only your password** — no
recovery key to paste. The server can authenticate you but **cannot decrypt your
files**; it only holds *wrapped* keys. A one-time **recovery key** (shown at
signup) is a backup for a forgotten password — used only by `devbox recover`.
The website derives the same keys in the browser (Argon2id via WASM), so it never
sends your password either. See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Layout

- `cli/` — the Go `devbox` CLI + sync daemon (single binary).
- `server/` — the zero-knowledge backend **and website** (Next.js): a landing
  page, account **sign-up / login** with cookie sessions, a **dashboard**
  listing your workspaces, and the device-authorization `/activate` page. Ships
  a local-filesystem storage adapter for dev/self-host; Vercel Blob + Neon is
  the production target.
- `docs/` — architecture and roadmap.

## Accounts

Create an account either on the website (visit the server URL → **Sign up**) or
from the CLI (`devbox login --register`). `devbox login` then authenticates a
device via the browser device-flow (or `--email/--password` for CI). One account
syncs all your machines; workspaces are owned by your account.

## Quick start (local)

```bash
# 1. backend
cd server && npm install && npm run dev        # http://localhost:8787

# 2. CLI
cd ../cli && go build -o /tmp/devbox ./cmd/devbox

# 3. use it
/tmp/devbox login --register --email you@example.com --password yourpassword
/tmp/devbox init ~/my-project        # prints your recovery key — save it
/tmp/devbox daemon -C ~/my-project
```

## Tests

```bash
cd cli && go test ./...          # unit + in-process two-machine integration
bash scripts/e2e.sh              # full e2e against a running backend
```

## Status

MVP: single-user, multi-machine, encrypted sync with conflict copies. Team
sharing, version-history UI, BYO-bucket/self-host adapters, and chunked dedup
are designed-for but deferred — see [docs/ROADMAP.md](docs/ROADMAP.md).
