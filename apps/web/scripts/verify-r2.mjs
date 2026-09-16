// Verifies that encrypted blobs actually landed in Cloudflare R2 and that they
// are ciphertext (no plaintext file contents). Reads R2_* from the environment.
// Run from the server dir so @aws-sdk/client-s3 resolves: node scripts/verify-r2.mjs
import { S3Client, ListObjectsV2Command, GetObjectCommand } from "@aws-sdk/client-s3";

const { R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY, R2_BUCKET, R2_ENDPOINT } = process.env;
if (!R2_BUCKET || !R2_ACCESS_KEY_ID) {
  console.error("R2 env not set");
  process.exit(2);
}

const client = new S3Client({
  region: "auto",
  endpoint: R2_ENDPOINT || `https://${R2_ACCOUNT_ID}.r2.cloudflarestorage.com`,
  forcePathStyle: !!R2_ENDPOINT,
  credentials: { accessKeyId: R2_ACCESS_KEY_ID, secretAccessKey: R2_SECRET_ACCESS_KEY },
});

const list = await client.send(new ListObjectsV2Command({ Bucket: R2_BUCKET, Prefix: "workspaces/" }));
const objs = list.Contents || [];
console.log(`  blobs in R2 under workspaces/: ${objs.length}`);
if (objs.length === 0) {
  console.error("  FAIL: no blobs found in R2 (upload path not working)");
  process.exit(1);
}

// Plaintext markers the e2e writes into files; none should appear in any blob.
const markers = ["API_KEY", "package main", "top-secret", "A wins", "B loses"];
let leaked = false;
for (const o of objs.slice(0, 10)) {
  const r = await client.send(new GetObjectCommand({ Bucket: R2_BUCKET, Key: o.Key }));
  const buf = Buffer.from(await r.Body.transformToByteArray());
  const txt = buf.toString("latin1");
  const hit = markers.find((m) => txt.includes(m));
  if (hit) {
    leaked = true;
    console.error(`  LEAK: plaintext ${JSON.stringify(hit)} found in ${o.Key}`);
  }
}
console.log(leaked ? "  FAIL: plaintext found in R2" : "  R2 blobs are ciphertext (download path works, no plaintext) ✓");
process.exit(leaked ? 1 : 0);
