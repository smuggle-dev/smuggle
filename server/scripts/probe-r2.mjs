// Diagnoses R2 credentials/permissions: lists buckets, checks the target
// bucket, and attempts a write/read/delete round-trip. Run from server/:
//   export $(grep -E '^R2_' .env.local | xargs) && node scripts/probe-r2.mjs
import {
  S3Client,
  ListBucketsCommand,
  HeadBucketCommand,
  PutObjectCommand,
  GetObjectCommand,
  DeleteObjectCommand,
} from "@aws-sdk/client-s3";

const { R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY, R2_BUCKET, R2_ENDPOINT } = process.env;
const client = new S3Client({
  region: "auto",
  endpoint: R2_ENDPOINT || `https://${R2_ACCOUNT_ID}.r2.cloudflarestorage.com`,
  forcePathStyle: !!R2_ENDPOINT,
  credentials: { accessKeyId: R2_ACCESS_KEY_ID, secretAccessKey: R2_SECRET_ACCESS_KEY },
});

const tag = (ok, msg) => console.log(`  ${ok ? "✓" : "✗"} ${msg}`);

try {
  const r = await client.send(new ListBucketsCommand({}));
  tag(true, `ListBuckets ok — buckets: ${(r.Buckets || []).map((b) => b.Name).join(", ") || "(none)"}`);
} catch (e) {
  tag(false, `ListBuckets failed: ${e.name} (token may lack list permission — not fatal)`);
}

try {
  await client.send(new HeadBucketCommand({ Bucket: R2_BUCKET }));
  tag(true, `HeadBucket "${R2_BUCKET}" ok — bucket exists and is reachable`);
} catch (e) {
  tag(false, `HeadBucket "${R2_BUCKET}" failed: ${e.name} ${e.$metadata?.httpStatusCode || ""}`);
}

const key = "workspaces/__probe__/blobs/deadbeef";
try {
  await client.send(new PutObjectCommand({ Bucket: R2_BUCKET, Key: key, Body: new Uint8Array([1, 2, 3]) }));
  tag(true, "PutObject ok — token CAN write");
  const g = await client.send(new GetObjectCommand({ Bucket: R2_BUCKET, Key: key }));
  await g.Body.transformToByteArray();
  tag(true, "GetObject ok — token CAN read");
  await client.send(new DeleteObjectCommand({ Bucket: R2_BUCKET, Key: key }));
  tag(true, "DeleteObject ok — cleaned up");
  console.log("\n  R2 is correctly configured.");
} catch (e) {
  tag(false, `Write/read failed: ${e.name} — ${e.message}`);
  console.log("\n  Likely fixes: ensure the R2 API token has *Object Read & Write* on");
  console.log(`  bucket "${R2_BUCKET}", and that the bucket exists in this account.`);
  process.exit(1);
}
