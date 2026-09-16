# Storage backends

The backend stores two kinds of data behind separate, independently swappable
interfaces (`apps/web/lib/store.ts`):

| Seam | Holds | Production | Local dev |
|------|-------|-----------|-----------|
| `MetaStore` | accounts, tokens, device codes, workspaces, **encrypted manifests** | **Neon (Postgres)** | filesystem |
| `BlobStore` | **encrypted file blobs** | **Cloudflare R2** (S3 API) | filesystem |

`store()` composes the right pair from environment variables. With none set it
uses a single filesystem store (zero-config local dev). Each adapter can be
enabled on its own — e.g. Neon for metadata while blobs stay on disk.

Everything stored remains zero-knowledge: manifests in Postgres are `bytea`
ciphertext (no plaintext paths), and R2 holds encrypted, content-addressed
blobs. Keys never leave the client.

## Neon (metadata)

1. Create a Neon project; copy the **pooled** connection string.
2. Set `DATABASE_URL`. The schema (users, tokens, device_codes, workspaces,
   manifests) is created automatically on first use — no migration step.

```
DATABASE_URL=postgresql://user:pass@ep-xxx-pooler.region.aws.neon.tech/neondb?sslmode=require
```

The adapter uses the standard `pg` driver (works on Vercel Fluid Compute / Node)
and an atomic optimistic-concurrency insert for manifest versions.

## Cloudflare R2 (blobs)

1. Create an R2 bucket and an API token (Access Key ID + Secret).
2. Set:

```
R2_ACCOUNT_ID=...
R2_ACCESS_KEY_ID=...
R2_SECRET_ACCESS_KEY=...
R2_BUCKET=smuggle-blobs
```

Blobs are keyed `workspaces/<id>/blobs/<blobId>`. For an S3-compatible endpoint
(e.g. MinIO in tests) set `R2_ENDPOINT=...` to override the URL (uses path-style).

## Local development

Copy `apps/web/.env.example` to `apps/web/.env.local` (gitignored) and fill in
whichever backends you want. Omit everything to use the filesystem store under
`apps/web/.data`. `npm run dev` auto-loads `.env.local`.

## Verifying

`scripts/e2e.sh` runs the full client↔server flow; point the server at Neon
and/or R2 via env and the same 13 checks (including the zero-knowledge
assertions) exercise the real adapters.
