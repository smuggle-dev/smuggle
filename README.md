# 📦 Smuggle — A Dropbox for Developers

**Continuous, automatic, end-to-end-encrypted folder sync for code.**

Unlike [git](https://git-scm.com/), there are no repos and no commits. A folder just stays mirrored across your machines. And unlike git, secret files like `.env` are **synced (encrypted)**, not ignored, so a fresh machine is ready to run without copying secrets by hand.

[![Build Status](https://img.shields.io/badge/build-passing-brightgreen.svg)](https://github.com/smuggle-dev/smuggle/actions)
![Go Version](https://img.shields.io/badge/go-1.26-blue)
![Status](https://img.shields.io/badge/status-MVP-orange)

![Smuggle demo: create an account, save the recovery key, and watch a .env sync](apps/web/public/demo.gif)

_Above: register → recovery key (shown once) → create a workspace → sync.
On a second machine, `smuggle login` + `clone` and the same folder appears —
`.env` included. Regenerate this capture with
`node apps/gui/scripts/demo-capture.mjs` (writes apps/web/public/demo.gif)._

---

## ✨ Key Features

| Feature | Git | **Smuggle** |
| :--- | :--- | :--- |
| **Granularity** | Manual commits | Automatic, continuous sync |
| **Setup** | `git init`, remotes, branches | `smuggle init` |
| **Secrets (`.env`)** | `.gitignore` them | **Synced, E2EE** |
| **Conflicts** | Merge/Rebase | Dropbox-style "conflicted copy" |

---

## 🖥 Desktop App

Most people should start with **[Smuggle.app](https://smuggle.dev)** — register, unlock, and manage
workspaces from a real UI instead of a terminal. `brew install smuggle-dev/tap/smuggle` (macOS) installs
it along with the `smuggle` CLI, symlinked onto your `PATH`.

The CLI below is the same engine the app runs on top of — useful directly for scripting, CI, or
headless machines, but not where a first-time user should start.

## 🛠 Quick Start (CLI)

### 1. Set up an account
```bash
smuggle login --register --email you@example.com --password yourpassword
```
> ⚠️ **Note:** You will be provided a **recovery key**. Save it securely; it is the ONLY way to recover your files if you lose your password.

### 2. Initialize a workspace
```bash
smuggle init ~/my-important-project
```

### 3. Start syncing
```bash
# Foreground watcher
smuggle daemon -C ~/my-important-project

# Or install as a background service
smuggle service install
```

### 4. Add another machine
Typing your recovery key on every machine gets old — after the first device,
link new ones from an already-unlocked one instead:
```bash
# On the new machine, after `smuggle login`:
smuggle device link

# On an already-unlocked machine, once the codes above match:
smuggle device approve
```
Both sides show a short verification code; confirm they match before
approving. The recovery key still works everywhere and remains your fallback
if no other device is unlocked.

---

## 🔐 Zero-Knowledge by Design

All encryption happens on **your device**. The server stores **only ciphertext**—encrypted file blobs and an encrypted manifest—and never sees your file contents or even their paths.

- **Two Separate Secrets:** Your **password** logs you in (standard account auth). Your files are encrypted under a random account key that is wrapped by a **256-bit recovery key**.
- **No Password Dependency:** Because encryption is tied to the recovery key (not your password), a weak password or a server breach cannot expose your files. Changing your password does not affect your encryption.
- **Unlocking new devices:** the recovery key always works, on any device. For convenience, an already-unlocked device can also hand its account key to a new one directly (`smuggle device link` / `device approve`) over a channel the server only relays, never reads — a human-verified fingerprint on both ends stops a compromised server from substituting its own key mid-handoff.
- **True E2EE:** The server is a "blind" storage provider. It can authenticate you but cannot decrypt your data.

---

## 📂 Project Structure

- `apps/cli/` — The `smuggle` CLI and sync daemon (written in Go).
- `apps/web/` — The zero-knowledge backend and web dashboard (Next.js).
- `docs/` — Architecture, service details, and roadmap.
- `scripts/` — Automation and e2e testing scripts.

---

## 🚀 Development

The project uses a `Makefile` to orchestrate common tasks.

### Requirements
- [Go 1.26+](https://go.dev/)
- [Node.js & npm](https://nodejs.org/)

### Common Tasks
| Command | Description |
| :--- | :--- |
| `make build` | Build CLI and macOS tray app |
| `make test` | Run Go unit and integration tests |
| `make e2e` | Run the full end-to-end suite (starts its own throwaway backend): API tests, CLI recovery-key e2e, and the desktop app driven over CDP |
| `make dev` | Run the backend + website in development mode |
| `make clean` | Remove build artifacts |

### Running the Stack (Local)
1. **Backend & Web:** `make dev`
2. **CLI Build:** `make build-cli`
3. **Run Tests:** `make test`

---

## 🐳 Self-hosting

The backend is one container with the filesystem storage adapter — no
database required:

```bash
docker compose up -d        # serves http://localhost:8787
```

Data lives in the `smuggle-data` volume. Point clients at your instance with
`SMUGGLE_REMOTE=http://localhost:8787` (or `smuggle ... --remote ...`).
Swapping in Neon/R2 for the metadata/blob stores later is a env-var change —
see [docs/STORAGE.md](docs/STORAGE.md).

---

## 🗺 Roadmap

Currently in **MVP** stage.
- [x] Single-user, multi-machine, E2EE sync.
- [x] Conflict resolution (conflicted copies).
- [x] **Team collaboration (Invites, Members, Revocation).**
- [ ] Version history UI.
- [ ] Chunked deduplication.
- [ ] BYO-bucket/self-host adapters.

*For a detailed roadmap, see [docs/ROADMAP.md](docs/ROADMAP.md).*
