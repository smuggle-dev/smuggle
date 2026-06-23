// Cloudflare R2 blob adapter. Implements BlobStore for the encrypted,
// content-addressed file blobs. R2 is S3-compatible, so we use the AWS S3 SDK
// pointed at the R2 endpoint.
//
// Env: R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY, R2_BUCKET.

import { S3Client, PutObjectCommand, GetObjectCommand } from "@aws-sdk/client-s3";
import type { BlobStore } from "./store";
import { VALID_BLOB_ID } from "./store";

export class R2Store implements BlobStore {
  private client: S3Client;
  private bucket: string;

  constructor() {
    this.bucket = requireEnv("R2_BUCKET");
    // R2 endpoint is derived from the account id. R2_ENDPOINT can override it
    // for an S3-compatible endpoint (e.g. MinIO in tests), which needs
    // path-style addressing.
    const endpoint =
      process.env.R2_ENDPOINT || `https://${requireEnv("R2_ACCOUNT_ID")}.r2.cloudflarestorage.com`;
    this.client = new S3Client({
      region: "auto",
      endpoint,
      forcePathStyle: !!process.env.R2_ENDPOINT,
      credentials: {
        accessKeyId: requireEnv("R2_ACCESS_KEY_ID"),
        secretAccessKey: requireEnv("R2_SECRET_ACCESS_KEY"),
      },
    });
  }

  private key(workspaceId: string, blobId: string) {
    return `workspaces/${workspaceId}/blobs/${blobId}`;
  }

  async putBlob(workspaceId: string, blobId: string, data: Uint8Array): Promise<void> {
    if (!VALID_BLOB_ID.test(blobId)) throw new Error("invalid blob id");
    await this.client.send(
      new PutObjectCommand({
        Bucket: this.bucket,
        Key: this.key(workspaceId, blobId),
        Body: data,
        ContentType: "application/octet-stream",
      }),
    );
  }

  async getBlob(workspaceId: string, blobId: string): Promise<Uint8Array | null> {
    if (!VALID_BLOB_ID.test(blobId)) return null;
    try {
      const res = await this.client.send(
        new GetObjectCommand({ Bucket: this.bucket, Key: this.key(workspaceId, blobId) }),
      );
      if (!res.Body) return null;
      // The SDK augments the stream with transformToByteArray().
      return await (res.Body as { transformToByteArray(): Promise<Uint8Array> }).transformToByteArray();
    } catch (e) {
      if (isNotFound(e)) return null;
      throw e;
    }
  }
}

function requireEnv(name: string): string {
  const v = process.env[name];
  if (!v) throw new Error(`${name} is required for the R2 store`);
  return v;
}

function isNotFound(e: unknown): boolean {
  const name = (e as { name?: string })?.name;
  const status = (e as { $metadata?: { httpStatusCode?: number } })?.$metadata?.httpStatusCode;
  return name === "NoSuchKey" || name === "NotFound" || status === 404;
}
