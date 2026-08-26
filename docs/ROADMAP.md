# Roadmap

The MVP is a thin vertical slice: **single-user, multi-machine, end-to-end
encrypted sync** with Dropbox-style conflict copies. The codebase leaves seams
so the deferred work is cheap to add.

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
*Seam: `server/lib/store.ts` split into `MetaStore` + `BlobStore`.*
- ✅ **Neon (Postgres)** metadata adapter — done, tested against live Neon.
- ✅ **Cloudflare R2** blob adapter — done (S3-compatible; live test pending creds).
- **Self-hosted**: ship the filesystem adapter in a Docker image.
- **Direct-to-bucket uploads**: hand the client presigned R2 URLs so blob bytes
  skip the app server entirely (lower egress, faster large files).

### Team collaboration (remaining)
*Seam: key derivation in `cli/internal/crypto` + workspace/auth on the server.*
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
- **Real-time push** (SSE/WebSocket) to replace polling in the daemon.
- Migrate the local base index from JSON to **SQLite** for large workspaces.
- OS-keychain caching of the derived key (avoid re-entering the passphrase);
  symlink and file-mode fidelity; partial-failure resume.

### Security hardening
- Rotate workspace tokens; scope tokens per device.
- Rate limiting / quota on the backend; blob garbage collection for versions no
  longer referenced once history retention is bounded.
