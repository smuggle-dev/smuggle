# Architecture

smuggle keeps a folder mirrored across a user's machines, continuously and
automatically, with everything end-to-end encrypted. The server is a
**zero-knowledge** rendezvous point: it stores ciphertext and assigns version
numbers, and nothing else.

```
┌── Machine A ──────────┐         ┌── Backend (Next.js) ────────┐         ┌── Machine B ──────────┐
│ smuggle CLI / daemon   │         │  /api/workspaces            │         │ smuggle CLI / daemon   │
│  fsnotify → scan      │  HTTPS  │  - meta (salt, token)       │  HTTPS  │  poll → pull          │
│  hash → encrypt → PUT  │ ──────► │  - encrypted blobs          │ ◄────── │  decrypt → write disk │
│  encrypt manifest      │         │  - encrypted manifests (vN) │         │                       │
└───────────────────────┘         └─────────────────────────────┘         └───────────────────────┘
```

## Authentication vs. encryption

Deliberately separate, with **two distinct secrets**:

- **Authentication = your password.** Normal account login: the client sends the
  password over TLS, the server stores a scrypt hash and issues a token. The
  password is *only* an auth credential — it never touches the encryption keys,
  so a server that sees it (or a stolen password hash) still can't decrypt files.
- **Encryption = your recovery key.** A random per-user **account key** is wrapped
  by a **256-bit recovery key** (Argon2id → wrap key) and stored on the server,
  which can't unwrap it. Each workspace's random **data key** is wrapped by the
  account key. A new device logs in (password) then either runs `smuggle
  unlock` once, pasting the recovery key to unwrap + cache the account key, or
  links against an already-unlocked device (below) to get the account key
  without retyping it.

### Device linking (`apps/cli/internal/devicelink`)

An alternative to typing the recovery key on every device: an already-unlocked
device hands its account key to a brand-new one over a channel the server can
only relay, not read.

1. **New device** (`smuggle device link`) generates a one-off X25519 keypair
   and registers the public half with the server, showing a verification code
   derived from it.
2. **Trusted device** (`smuggle device approve`) fetches the pending
   request's public key and computes the *same* fingerprint independently,
   locally, from the raw key bytes — never trusting a server-supplied string.
3. A human confirms both codes match, then the trusted device seals the
   account key to that public key (ECIES, domain-separated from workspace
   invites) and uploads only the sealed blob.
4. The new device polls, receives the sealed blob, and unseals it with its
   ephemeral private key (which never left that process).

The fingerprint check is the security-critical step: the server relays public
keys between the two devices, so a compromised/malicious server could try to
substitute its own key mid-relay and get the account key sealed to an
attacker instead. Computing the fingerprint independently on both ends from
the raw key bytes — rather than trusting a label the server sends — is what
catches that substitution before approval. The recovery key remains the
disaster-recovery fallback (and the only option for the very first device,
since there's nothing yet to link against).

This split means: a database breach exposes only scrypt(password) [useless for
decryption] and the recovery-wrapped account key [protected by 256 bits, not
brute-forceable]. **A weak password can never expose your files.** Password
changes never touch the keys, so they can't break decryption.

## Cryptography

- **Account key / data keys** are wrapped with **AES-256-GCM** (`Seal`/`Open`),
  chosen so the browser (WebCrypto) and the Go CLI interoperate — a key wrapped
  in one opens in the other (verified by a cross-impl known-answer test).
- **Recovery key**: a 256-bit code shown **once at signup**. Argon2id derives a
  verifier (proves the key to reset a forgotten password) and a wrap key
  (unwraps the account key). The server stores neither — only a scrypt hash of
  the verifier and the wrapped account key.
- **File contents & manifest** are encrypted with **XChaCha20-Poly1305** and
  blob IDs are HMAC-SHA256 — these are touched only by the Go client.
- **Sub-keys** (HKDF-SHA256 from the data key):
  - `encKey` — file & manifest encryption with **XChaCha20-Poly1305** (random
    24-byte nonce prepended to each ciphertext; AEAD detects tampering).
  - `nameKey` — keys an HMAC-SHA256 used to derive a **blob id** from plaintext.
    Content-addressing gives dedup; the HMAC means the server can't confirm
    whether a known file is present.
- The **manifest is encrypted too**, so paths and filenames never reach the
  server. (See `apps/cli/internal/crypto`.)

## Data model

- **Entry** — one file: `{path, blobId, size, mtimeNs, executable}`.
- **Manifest** — a full snapshot: `{version, device, entries[path]→Entry}`. Each
  push is an immutable new version (the basis for future history/rollback).
- Three manifests drive every sync: **base** (last synced, on disk in
  `.smuggledata/base.json`), **local** (scanned from disk now), **remote** (latest
  from the server, decrypted).

## Sync loop (`apps/cli/internal/sync`)

1. **Scan** the workspace honouring `.smuggle` ignore rules → `local` manifest.
   Unchanged files (same size+mtime as base) reuse their cached blob id.
2. **Fetch** the latest encrypted manifest, decrypt → `remote` (+ version).
3. **Reconcile** base/local/remote per path:
   - only local changed → take local (upload + push)
   - only remote changed → take remote (download + write to disk)
   - both changed identically → converged, no conflict
   - both changed differently → **conflict**: remote wins on disk, the local
     version is preserved as `name (conflicted copy …).ext` — never lost.
4. **Upload** blobs the server lacks (content-addressed, idempotent), **apply**
   remote writes/deletes to disk, then **push** a new encrypted manifest with
   `parent_version`. A `409` (someone pushed first) triggers a re-read + retry.
5. Persist the merged manifest as the new base.

The daemon (`apps/cli/internal/daemon`) wraps this: it debounces fsnotify events to
push promptly and polls on an interval to pull other devices' changes (the MVP
has no server push channel — see roadmap).

## Backend (`apps/web/`)

Next.js route handlers over a `Store` interface:

- `POST /api/auth/register` · `POST /api/auth/login` → `{access_token}`
- `POST /api/auth/device` · `/device/token` · `/device/approve` → device flow
- `POST /api/workspaces` → create (stores ownerId, salt, wrapped key) → `{id}`
- `GET  /api/workspaces/:id` → public salt + wrapped key (owner only)
- `GET/POST  /api/workspaces/:id/manifest` → latest / append-with-parent-version
- `GET/PUT  /api/workspaces/:id/blobs/:blobId` → encrypted content

Passwords are scrypt-hashed. Access is authorized per request by access token →
user → workspace ownership.

The MVP `Store` is a filesystem adapter (`lib/store.ts`), suitable for local dev
and self-hosting. The production target uses Neon (Postgres) for metadata and
an S3-compatible store (e.g. Cloudflare R2) for blobs.

## Trust boundary

Everything above the HTTPS line is trusted (your machines, your passphrase).
Everything below stores ciphertext only. A full server compromise leaks
encrypted blobs and manifests and traffic metadata (sizes, timing, blob counts)
— but not file contents, names, or paths.
