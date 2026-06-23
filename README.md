# smuggle — a Dropbox for developers

Continuous, automatic, **end-to-end-encrypted** folder sync for code. Unlike git
there are no repos and no commits — a folder just stays mirrored across your
machines. And unlike git, secret files like `.env` are **synced** (encrypted),
not ignored, so a fresh machine is ready to run without copying secrets by hand.

```
smuggle login --register          # create an account (email + password) → shows a recovery key
smuggle init .                    # turn the current folder into a workspace
smuggle service install           # background agent: starts at login, watches all workspaces

# on another machine:
smuggle login                     # email + password
smuggle unlock                    # paste your recovery key once (unlocks decryption on this device)
smuggle clone <id> ~/work
smuggle service install
```

`smuggle service install` registers a per-user background agent (launchd / systemd
/ Task Scheduler) that starts at login and restarts on crash. For a single
foreground watcher instead, use `smuggle daemon -C <dir>`. See
[docs/SERVICE.md](docs/SERVICE.md).

## Why

| | git | smuggle |
|---|---|---|
| Granularity | manual commits | automatic, continuous |
| Setup | `git init`, remotes, branches | `smuggle init` |
| Secrets (`.env`) | `.gitignore` them | synced, end-to-end encrypted |
| Conflicts | merge/rebase | Dropbox-style "conflicted copy" (no data loss) |

## Zero-knowledge by design

All encryption happens on your device. The server stores **only ciphertext** —
encrypted file blobs and an encrypted manifest — and never sees your file
contents or even their paths.

Auth and encryption use **two separate secrets**. Your **password** logs you in
(normal account auth) — it's *never* used as an encryption key. Your files are
encrypted under a random account key that is wrapped by a **256-bit recovery key**
(shown once at signup); a new device runs `smuggle unlock` and pastes it once. The
server can authenticate you but **cannot decrypt your files** — it only holds
*wrapped* keys, and the recovery key never reaches it. Because encryption rides on
the 256-bit recovery key (not the password), a weak password or a database breach
can't expose your files, and changing your password never affects them. See
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Layout

- `cli/` — the Go `smuggle` CLI + sync daemon (single binary).
- `server/` — the zero-knowledge backend **and website** (Next.js): a landing
  page, account **sign-up / login** with cookie sessions, a **dashboard**
  listing your workspaces, and the device-authorization `/activate` page. Ships
  a local-filesystem storage adapter for dev/self-host; Vercel Blob + Neon is
  the production target.
- `docs/` — architecture and roadmap.

## Accounts

Create an account either on the website (visit the server URL → **Sign up**) or
from the CLI (`smuggle login --register`). `smuggle login` then authenticates a
device via the browser device-flow (or `--email/--password` for CI). One account
syncs all your machines; workspaces are owned by your account.

## Quick start (local)

```bash
# 1. backend
cd server && npm install && npm run dev        # http://localhost:8787

# 2. CLI
cd ../cli && go build -o /tmp/smuggle ./cmd/smuggle

# 3. use it
/tmp/smuggle login --register --email you@example.com --password yourpassword
/tmp/smuggle init ~/my-project        # prints your recovery key — save it
/tmp/smuggle daemon -C ~/my-project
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
