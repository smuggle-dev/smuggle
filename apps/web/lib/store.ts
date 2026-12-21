// Storage abstraction for the smuggle backend.
//
// Zero-knowledge: the server stores ciphertext file blobs, ciphertext manifests,
// and — for accounts — only values it can't derive the encryption key from:
//   - a per-user Argon2id salt (not secret),
//   - a verifier of the client's loginKey (a scrypt hash, like a password hash),
//   - the wrapped (encrypted) account key (by password, and by recovery key).
// The actual keys are derived on the client from the password and never sent.
//
// Storage is split so each backend swaps independently:
//   - MetaStore — accounts, tokens, workspaces, encrypted manifests (Neon / fs)
//   - BlobStore — encrypted file blobs (Cloudflare R2 / fs)

import { promises as fs } from "node:fs";
import path from "node:path";
import crypto from "node:crypto";
import { PgStore } from "./pgStore";
import { R2Store } from "./r2Store";

// Storage granted to an account with no active Creem subscription.
export const FREE_QUOTA_BYTES = 1 * 1024 ** 3; // 1 GiB

export interface NewUser {
  email: string;
  username: string; // unique lowercase slug, e.g. "alice"
  pwSalt: string; // scrypt salt for the password (normal auth credential)
  pwHash: string; // scrypt(password)
  recoverySaltB64: string; // Argon2id salt for the recovery key
  recoveryPwSalt: string; // scrypt salt for the recovery verifier
  recoveryPwHash: string; // scrypt(recoveryAuthKey) — proves the recovery key for password reset
  wrappedAccountKeyB64: string; // account key sealed by the recovery-key-derived wrap key
  publicKeyB64: string; // X25519 public key for ECIES invite wrapping (may be empty on old accounts)
}
export interface User extends NewUser {
  id: string;
  plan: string; // "free" | plan slug from lib/plans.ts
  quotaBytes: number; // total ciphertext bytes this account may store across owned workspaces
  creemCustomerId: string | null;
  creemSubscriptionId: string | null;
  subscriptionStatus: string; // "none" | "active" | "canceled" | "past_due" ...
}

export interface Billing {
  plan: string;
  quotaBytes: number;
  creemCustomerId: string | null;
  creemSubscriptionId: string | null;
  subscriptionStatus: string;
}

export interface WorkspaceMember {
  userId: string;
  username: string;
  email: string;
  wrappedDataKeyB64: string; // data key ECIES-sealed for this member's X25519 public key
  role: string; // "member" | "admin" etc.
}

// Credentials to rotate when the password is changed/reset. Only the password
// changes — the recovery key (and thus the wrapped account key) is untouched.
export interface NewCredentials {
  pwSalt: string;
  pwHash: string;
}

export interface WorkspaceMeta {
  ownerId: string;
  name: string; // human-readable slug, unique per owner
  wrappedDataKeyB64: string; // data key sealed by the account key
}

// A pending device-authorization (RFC 8628-style). The CLI/tray polls with the
// secret deviceCode; the user approves via the short userCode in the browser.
export interface DeviceAuth {
  deviceCode: string; // secret, held by the CLI/tray
  userCode: string; // short human code (normalized, no dash), unique while pending
  status: "pending" | "approved" | "denied";
  userId: string | null; // set on approval
  token: string | null; // access token, minted on approval, handed out once
  createdAt: number; // epoch ms
  expiresAt: number; // epoch ms
}
export type DeviceApproveResult = "approved" | "expired" | "invalid";
export type DeviceTokenResult =
  | { token: string }
  | { status: "authorization_pending" | "expired" | "access_denied" };

// A pending device-link request: an already-unlocked device seals this
// account's account key to a brand-new device's one-off X25519 public key,
// so the new device can skip typing the recovery key. Unlike DeviceAuth
// above, both sides here are already authenticated as the *same* user (via
// their own Bearer tokens) — the id doesn't need to be a guarded secret,
// authorization is just "does the caller's userId match this record's."
// The security-critical step (comparing a fingerprint of ephemeralPubB64
// out of band) happens entirely client-side; the server only ever relays
// public keys and ciphertext.
export interface DeviceLink {
  id: string;
  userId: string;
  ephemeralPubB64: string; // new device's one-off X25519 public key
  sealedKeyB64: string | null; // account key sealed to ephemeralPubB64, set on approval
  status: "pending" | "approved";
  createdAt: number; // epoch ms
  expiresAt: number; // epoch ms
}
export type DeviceLinkConsumeResult =
  | { sealedKeyB64: string }
  | { status: "pending" | "expired" | "not_found" };

export interface MetaStore {
  createUser(u: NewUser): Promise<User>;
  getUserByEmail(email: string): Promise<User | null>;
  getUserById(id: string): Promise<User | null>;
  getUserByUsername(username: string): Promise<User | null>;
  updateCredentials(userId: string, c: NewCredentials): Promise<void>;
  setUsername(userId: string, username: string): Promise<void>;
  setPublicKey(userId: string, publicKeyB64: string): Promise<void>;
  updateBilling(userId: string, b: Billing): Promise<void>;

  createToken(userId: string): Promise<string>;
  userIdForToken(token: string): Promise<string | null>;
  deleteToken(token: string): Promise<void>;

  createDeviceAuth(rec: DeviceAuth): Promise<void>; // throws on userCode collision
  approveDeviceAuth(userCode: string, userId: string, token: string): Promise<DeviceApproveResult>;
  consumeDeviceToken(deviceCode: string): Promise<DeviceTokenResult>; // one-time on success

  createDeviceLink(rec: DeviceLink): Promise<void>;
  listPendingDeviceLinks(userId: string): Promise<DeviceLink[]>; // excludes expired
  approveDeviceLink(id: string, userId: string, sealedKeyB64: string): Promise<boolean>; // false if not found/wrong owner/not pending/expired
  consumeDeviceLink(id: string, userId: string): Promise<DeviceLinkConsumeResult>; // one-time on success

  createWorkspace(meta: WorkspaceMeta): Promise<string>;
  deleteWorkspace(id: string): Promise<void>;
  getMeta(id: string): Promise<WorkspaceMeta | null>;
  getMetaBySlug(ownerId: string, name: string): Promise<(WorkspaceMeta & { id: string }) | null>;
  listWorkspacesByOwner(ownerId: string): Promise<{ id: string; createdAt: number }[]>;

  // Member management (workspace collaborators with ECIES-wrapped data keys).
  addMember(workspaceId: string, member: WorkspaceMember): Promise<void>;
  removeMember(workspaceId: string, userId: string): Promise<void>;
  listMembers(workspaceId: string): Promise<WorkspaceMember[]>;
  getMemberWrappedKey(workspaceId: string, userId: string): Promise<{ wrappedDataKeyB64: string; role: string } | null>;

  latestVersion(id: string): Promise<number>;
  getManifest(id: string, version: number): Promise<Uint8Array | null>;
  appendManifest(id: string, parentVersion: number, data: Uint8Array): Promise<number | null>;

  // Storage-quota bookkeeping (ciphertext bytes only — the server can't see
  // plaintext). Sizes are recorded per (workspace, blob) so a re-PUT of the
  // same content-addressed blob id is never double-counted.
  hasBlobRecord(workspaceId: string, blobId: string): Promise<boolean>;
  recordBlobSize(workspaceId: string, blobId: string, size: number): Promise<void>;
  totalBytesUsedByOwner(ownerId: string): Promise<number>;
}

export interface BlobStore {
  putBlob(workspaceId: string, blobId: string, data: Uint8Array): Promise<void>;
  getBlob(workspaceId: string, blobId: string): Promise<Uint8Array | null>;
}

export type Store = MetaStore & BlobStore;

export function newWorkspaceId() {
  return "wsp_" + crypto.randomBytes(9).toString("hex");
}
export function newUserId() {
  return "usr_" + crypto.randomBytes(9).toString("hex");
}
export function newToken() {
  return crypto.randomBytes(24).toString("base64url");
}
export function newDeviceCode() {
  return crypto.randomBytes(32).toString("base64url");
}
export function newDeviceLinkId() {
  return "dl_" + crypto.randomBytes(9).toString("hex");
}
export const VALID_DEVICE_LINK_ID = /^dl_[a-f0-9]{18}$/;
// A raw X25519 public key, base64-encoded (32 bytes -> 44 chars w/ padding).
export const VALID_X25519_PUB_B64 = /^[A-Za-z0-9+/]{42,44}={0,2}$/;
// Unambiguous human alphabet for device user-codes: no 0/O/1/I and no vowels.
const USER_CODE_ALPHABET = "BCDFGHJKLMNPQRSTVWXYZ23456789";
export const VALID_USER_CODE = /^[BCDFGHJKLMNPQRSTVWXYZ23456789]{8}$/;
export function newUserCode() {
  const b = crypto.randomBytes(8);
  let s = "";
  for (let i = 0; i < 8; i++) s += USER_CODE_ALPHABET[b[i] % USER_CODE_ALPHABET.length];
  return s;
}
// normalizeUserCode strips formatting (dashes, spaces) and upcases for lookup.
export function normalizeUserCode(input: string) {
  return input.toUpperCase().replace(/[^BCDFGHJKLMNPQRSTVWXYZ23456789]/g, "");
}
const VALID_DEVICE_CODE = /^[A-Za-z0-9_-]+$/;
export const VALID_BLOB_ID = /^[a-f0-9]{1,128}$/;
const b64url = (s: string) => Buffer.from(s).toString("base64url");

// ---------------------------------------------------------------------------
// Filesystem adapter (local dev / self-host).
// ---------------------------------------------------------------------------
export class FsStore implements Store {
  constructor(private readonly root: string) {}

  private p(...parts: string[]) {
    return path.join(this.root, ...parts);
  }
  private async writeJSON(file: string, v: unknown, exclusive = false) {
    await fs.mkdir(path.dirname(file), { recursive: true });
    await fs.writeFile(file, JSON.stringify(v), exclusive ? { flag: "wx" } : {});
  }
  private async readJSON<T>(file: string): Promise<T | null> {
    try {
      return JSON.parse(await fs.readFile(file, "utf8")) as T;
    } catch {
      return null;
    }
  }

  async createUser(u: NewUser): Promise<User> {
    const id = newUserId();
    const user: User = {
      id,
      ...u,
      plan: "free",
      quotaBytes: FREE_QUOTA_BYTES,
      creemCustomerId: null,
      creemSubscriptionId: null,
      subscriptionStatus: "none",
    };
    await this.writeJSON(this.p("users", `email-${b64url(u.email)}.json`), { id }, true);
    await this.writeJSON(this.p("users", `username-${b64url(u.username)}.json`), { id }, true);
    await this.writeJSON(this.p("users", `${id}.json`), user);
    return user;
  }
  async getUserByEmail(email: string): Promise<User | null> {
    const idx = await this.readJSON<{ id: string }>(this.p("users", `email-${b64url(email)}.json`));
    return idx ? this.getUserById(idx.id) : null;
  }
  async getUserByUsername(username: string): Promise<User | null> {
    const idx = await this.readJSON<{ id: string }>(this.p("users", `username-${b64url(username)}.json`));
    return idx ? this.getUserById(idx.id) : null;
  }
  async getUserById(id: string): Promise<User | null> {
    if (!/^usr_[a-f0-9]+$/.test(id)) return null;
    const user = await this.readJSON<User>(this.p("users", `${id}.json`));
    if (!user) return null;
    // Backfill billing defaults for accounts created before these fields existed.
    return {
      ...user,
      plan: user.plan ?? "free",
      quotaBytes: user.quotaBytes ?? FREE_QUOTA_BYTES,
      creemCustomerId: user.creemCustomerId ?? null,
      creemSubscriptionId: user.creemSubscriptionId ?? null,
      subscriptionStatus: user.subscriptionStatus ?? "none",
    };
  }
  async updateCredentials(userId: string, c: NewCredentials): Promise<void> {
    const user = await this.getUserById(userId);
    if (!user) throw new Error("no such user");
    user.pwSalt = c.pwSalt;
    user.pwHash = c.pwHash;
    await this.writeJSON(this.p("users", `${userId}.json`), user);
  }
  async setUsername(userId: string, username: string): Promise<void> {
    const user = await this.getUserById(userId);
    if (!user) throw new Error("no such user");
    const newIndexFile = this.p("users", `username-${b64url(username)}.json`);
    // Check for collision before writing.
    const existing = await this.readJSON<{ id: string }>(newIndexFile);
    if (existing && existing.id !== userId) {
      const err = new Error("username already taken") as Error & { code: string };
      err.code = "EEXIST";
      throw err;
    }
    // Write the new username index first, then remove the old one if it changed.
    await this.writeJSON(newIndexFile, { id: userId });
    if (user.username && user.username !== username) {
      await fs.rm(this.p("users", `username-${b64url(user.username)}.json`), { force: true });
    }
    user.username = username;
    await this.writeJSON(this.p("users", `${userId}.json`), user);
  }

  async setPublicKey(userId: string, publicKeyB64: string): Promise<void> {
    const user = await this.getUserById(userId);
    if (!user) throw new Error("no such user");
    user.publicKeyB64 = publicKeyB64;
    await this.writeJSON(this.p("users", `${userId}.json`), user);
  }
  async updateBilling(userId: string, b: Billing): Promise<void> {
    const user = await this.getUserById(userId);
    if (!user) throw new Error("no such user");
    Object.assign(user, b);
    await this.writeJSON(this.p("users", `${userId}.json`), user);
  }

  async createToken(userId: string): Promise<string> {
    const token = newToken();
    await this.writeJSON(this.p("tokens", `${token}.json`), { userId });
    return token;
  }
  async userIdForToken(token: string): Promise<string | null> {
    if (!/^[A-Za-z0-9_-]+$/.test(token)) return null;
    const rec = await this.readJSON<{ userId: string }>(this.p("tokens", `${token}.json`));
    return rec?.userId ?? null;
  }
  async deleteToken(token: string): Promise<void> {
    if (!/^[A-Za-z0-9_-]+$/.test(token)) return;
    await fs.rm(this.p("tokens", `${token}.json`), { force: true });
  }

  private async rmDeviceAuth(rec: { deviceCode: string; userCode: string }): Promise<void> {
    await fs.rm(this.p("device", `${rec.deviceCode}.json`), { force: true });
    await fs.rm(this.p("device", `code-${rec.userCode}.json`), { force: true });
  }
  async createDeviceAuth(rec: DeviceAuth): Promise<void> {
    if (!VALID_DEVICE_CODE.test(rec.deviceCode) || !VALID_USER_CODE.test(rec.userCode)) {
      throw new Error("invalid device auth");
    }
    // Claim the user code first (exclusive) so a collision throws before we
    // write the record — the caller retries with a fresh code, no orphan left.
    await this.writeJSON(this.p("device", `code-${rec.userCode}.json`), { deviceCode: rec.deviceCode }, true);
    await this.writeJSON(this.p("device", `${rec.deviceCode}.json`), rec);
  }
  async approveDeviceAuth(userCode: string, userId: string, token: string): Promise<DeviceApproveResult> {
    if (!VALID_USER_CODE.test(userCode)) return "invalid";
    const idx = await this.readJSON<{ deviceCode: string }>(this.p("device", `code-${userCode}.json`));
    if (!idx) return "invalid";
    const rec = await this.readJSON<DeviceAuth>(this.p("device", `${idx.deviceCode}.json`));
    if (!rec) return "invalid";
    if (Date.now() > rec.expiresAt) {
      await this.rmDeviceAuth(rec);
      return "expired";
    }
    if (rec.status !== "pending") return "invalid"; // already approved/denied
    rec.status = "approved";
    rec.userId = userId;
    rec.token = token;
    await this.writeJSON(this.p("device", `${rec.deviceCode}.json`), rec);
    return "approved";
  }
  async consumeDeviceToken(deviceCode: string): Promise<DeviceTokenResult> {
    if (!VALID_DEVICE_CODE.test(deviceCode)) return { status: "expired" };
    const rec = await this.readJSON<DeviceAuth>(this.p("device", `${deviceCode}.json`));
    if (!rec) return { status: "expired" }; // unknown or already consumed (generic)
    if (Date.now() > rec.expiresAt) {
      await this.rmDeviceAuth(rec);
      return { status: "expired" };
    }
    if (rec.status === "denied") {
      await this.rmDeviceAuth(rec);
      return { status: "access_denied" };
    }
    if (rec.status === "approved" && rec.token) {
      await this.rmDeviceAuth(rec); // one-time use
      return { token: rec.token };
    }
    return { status: "authorization_pending" };
  }

  async createDeviceLink(rec: DeviceLink): Promise<void> {
    await this.writeJSON(this.p("device-links", `${rec.id}.json`), rec, true);
  }
  async listPendingDeviceLinks(userId: string): Promise<DeviceLink[]> {
    let files: string[];
    try {
      files = await fs.readdir(this.p("device-links"));
    } catch {
      return [];
    }
    const now = Date.now();
    const out: DeviceLink[] = [];
    for (const f of files) {
      if (!f.endsWith(".json")) continue;
      const rec = await this.readJSON<DeviceLink>(this.p("device-links", f));
      if (rec && rec.userId === userId && rec.status === "pending" && rec.expiresAt > now) out.push(rec);
    }
    return out;
  }
  async approveDeviceLink(id: string, userId: string, sealedKeyB64: string): Promise<boolean> {
    if (!VALID_DEVICE_LINK_ID.test(id)) return false;
    const rec = await this.readJSON<DeviceLink>(this.p("device-links", `${id}.json`));
    if (!rec || rec.userId !== userId || rec.status !== "pending" || rec.expiresAt <= Date.now()) return false;
    rec.status = "approved";
    rec.sealedKeyB64 = sealedKeyB64;
    await this.writeJSON(this.p("device-links", `${id}.json`), rec);
    return true;
  }
  async consumeDeviceLink(id: string, userId: string): Promise<DeviceLinkConsumeResult> {
    if (!VALID_DEVICE_LINK_ID.test(id)) return { status: "not_found" };
    const rec = await this.readJSON<DeviceLink>(this.p("device-links", `${id}.json`));
    if (!rec || rec.userId !== userId) return { status: "not_found" };
    if (rec.expiresAt <= Date.now()) {
      await fs.rm(this.p("device-links", `${id}.json`), { force: true });
      return { status: "expired" };
    }
    if (rec.status === "approved" && rec.sealedKeyB64) {
      await fs.rm(this.p("device-links", `${id}.json`), { force: true }); // one-time use
      return { sealedKeyB64: rec.sealedKeyB64 };
    }
    return { status: "pending" };
  }

  async createWorkspace(meta: WorkspaceMeta): Promise<string> {
    const id = newWorkspaceId();
    await fs.mkdir(this.p("workspaces", id, "blobs"), { recursive: true });
    await fs.mkdir(this.p("workspaces", id, "manifests"), { recursive: true });
    await fs.mkdir(this.p("workspaces", id, "members"), { recursive: true });
    await this.writeJSON(this.p("workspaces", id, "meta.json"), meta, true);
    // Index by owner+name slug for fast slug resolution. Exclusive write:
    // a duplicate name must fail the way Postgres' unique index fails it
    // (EEXIST -> 409 in the route), not silently overwrite the index. On a
    // rejected duplicate, remove the directory we just created so it doesn't
    // linger as a phantom workspace in listWorkspacesByOwner.
    try {
      await this.writeJSON(this.p("slugs", `${b64url(meta.ownerId)}-${b64url(meta.name)}.json`), { id }, true);
    } catch (e) {
      await fs.rm(this.p("workspaces", id), { recursive: true, force: true });
      throw e;
    }
    return id;
  }
  async deleteWorkspace(id: string): Promise<void> {
    if (!/^wsp_[a-f0-9]+$/.test(id)) return;
    const meta = await this.getMeta(id);
    if (meta) {
      try { await fs.rm(this.p("slugs", `${b64url(meta.ownerId)}-${b64url(meta.name)}.json`)); } catch { /* ok */ }
    }
    await fs.rm(this.p("workspaces", id), { recursive: true, force: true });
  }
  async getMeta(id: string): Promise<WorkspaceMeta | null> {
    if (!/^wsp_[a-f0-9]+$/.test(id)) return null;
    return this.readJSON<WorkspaceMeta>(this.p("workspaces", id, "meta.json"));
  }
  async getMetaBySlug(ownerId: string, name: string): Promise<(WorkspaceMeta & { id: string }) | null> {
    const idx = await this.readJSON<{ id: string }>(this.p("slugs", `${b64url(ownerId)}-${b64url(name)}.json`));
    if (!idx) return null;
    const meta = await this.getMeta(idx.id);
    return meta ? { ...meta, id: idx.id } : null;
  }
  async listWorkspacesByOwner(ownerId: string): Promise<{ id: string; createdAt: number }[]> {
    let ids: string[];
    try {
      ids = await fs.readdir(this.p("workspaces"));
    } catch {
      return [];
    }
    const out: { id: string; createdAt: number }[] = [];
    for (const id of ids) {
      const meta = await this.getMeta(id);
      if (meta?.ownerId !== ownerId) continue;
      let createdAt = 0;
      try {
        createdAt = (await fs.stat(this.p("workspaces", id, "meta.json"))).mtimeMs;
      } catch {}
      out.push({ id, createdAt });
    }
    return out.sort((a, b) => b.createdAt - a.createdAt);
  }

  async addMember(workspaceId: string, member: WorkspaceMember): Promise<void> {
    await fs.mkdir(this.p("workspaces", workspaceId, "members"), { recursive: true });
    await this.writeJSON(this.p("workspaces", workspaceId, "members", `${member.userId}.json`), member);
  }
  async removeMember(workspaceId: string, userId: string): Promise<void> {
    await fs.rm(this.p("workspaces", workspaceId, "members", `${userId}.json`), { force: true });
  }
  async listMembers(workspaceId: string): Promise<WorkspaceMember[]> {
    let files: string[];
    try {
      files = await fs.readdir(this.p("workspaces", workspaceId, "members"));
    } catch {
      return [];
    }
    const out: WorkspaceMember[] = [];
    for (const f of files) {
      if (!f.endsWith(".json")) continue;
      const m = await this.readJSON<WorkspaceMember>(this.p("workspaces", workspaceId, "members", f));
      if (m) out.push(m);
    }
    return out;
  }
  async getMemberWrappedKey(workspaceId: string, userId: string): Promise<{ wrappedDataKeyB64: string; role: string } | null> {
    const m = await this.readJSON<WorkspaceMember>(this.p("workspaces", workspaceId, "members", `${userId}.json`));
    return m ? { wrappedDataKeyB64: m.wrappedDataKeyB64, role: m.role } : null;
  }

  async latestVersion(id: string): Promise<number> {
    try {
      const files = await fs.readdir(this.p("workspaces", id, "manifests"));
      const versions = files
        .filter((f) => f.endsWith(".bin"))
        .map((f) => parseInt(f.replace(".bin", ""), 10))
        .filter((n) => !Number.isNaN(n));
      return versions.length ? Math.max(...versions) : 0;
    } catch {
      return 0;
    }
  }
  async getManifest(id: string, version: number): Promise<Uint8Array | null> {
    try {
      return await fs.readFile(this.p("workspaces", id, "manifests", `${version}.bin`));
    } catch {
      return null;
    }
  }
  async appendManifest(id: string, parentVersion: number, data: Uint8Array): Promise<number | null> {
    const latest = await this.latestVersion(id);
    if (parentVersion !== latest) return null;
    const next = latest + 1;
    try {
      await fs.writeFile(this.p("workspaces", id, "manifests", `${next}.bin`), data, { flag: "wx" });
    } catch {
      return null;
    }
    return next;
  }

  async putBlob(workspaceId: string, blobId: string, data: Uint8Array): Promise<void> {
    if (!VALID_BLOB_ID.test(blobId)) throw new Error("invalid blob id");
    await fs.mkdir(this.p("workspaces", workspaceId, "blobs"), { recursive: true });
    await fs.writeFile(this.p("workspaces", workspaceId, "blobs", blobId), data);
  }
  async getBlob(workspaceId: string, blobId: string): Promise<Uint8Array | null> {
    if (!VALID_BLOB_ID.test(blobId)) return null;
    try {
      return await fs.readFile(this.p("workspaces", workspaceId, "blobs", blobId));
    } catch {
      return null;
    }
  }

  // Blob bytes on disk are the source of truth for size, so no separate
  // ledger is needed in dev — these just stat the filesystem directly.
  async hasBlobRecord(workspaceId: string, blobId: string): Promise<boolean> {
    if (!VALID_BLOB_ID.test(blobId)) return false;
    try {
      await fs.stat(this.p("workspaces", workspaceId, "blobs", blobId));
      return true;
    } catch {
      return false;
    }
  }
  async recordBlobSize(): Promise<void> {
    // no-op: FsStore derives usage from the filesystem in totalBytesUsedByOwner
  }
  async totalBytesUsedByOwner(ownerId: string): Promise<number> {
    const owned = await this.listWorkspacesByOwner(ownerId);
    let total = 0;
    for (const { id } of owned) {
      let files: string[];
      try {
        files = await fs.readdir(this.p("workspaces", id, "blobs"));
      } catch {
        continue;
      }
      for (const f of files) {
        try {
          total += (await fs.stat(this.p("workspaces", id, "blobs", f))).size;
        } catch {
          // ignore races with concurrent deletes
        }
      }
    }
    return total;
  }
}

// ---------------------------------------------------------------------------
// CompositeStore: metadata + blobs from separate adapters.
// ---------------------------------------------------------------------------
export class CompositeStore implements Store {
  constructor(
    private readonly meta: MetaStore,
    private readonly blobs: BlobStore,
  ) {}
  createUser: MetaStore["createUser"] = (...a) => this.meta.createUser(...a);
  getUserByEmail: MetaStore["getUserByEmail"] = (...a) => this.meta.getUserByEmail(...a);
  getUserById: MetaStore["getUserById"] = (...a) => this.meta.getUserById(...a);
  getUserByUsername: MetaStore["getUserByUsername"] = (...a) => this.meta.getUserByUsername(...a);
  updateCredentials: MetaStore["updateCredentials"] = (...a) => this.meta.updateCredentials(...a);
  setUsername: MetaStore["setUsername"] = (...a) => this.meta.setUsername(...a);
  setPublicKey: MetaStore["setPublicKey"] = (...a) => this.meta.setPublicKey(...a);
  updateBilling: MetaStore["updateBilling"] = (...a) => this.meta.updateBilling(...a);
  createToken: MetaStore["createToken"] = (...a) => this.meta.createToken(...a);
  userIdForToken: MetaStore["userIdForToken"] = (...a) => this.meta.userIdForToken(...a);
  deleteToken: MetaStore["deleteToken"] = (...a) => this.meta.deleteToken(...a);
  createDeviceAuth: MetaStore["createDeviceAuth"] = (...a) => this.meta.createDeviceAuth(...a);
  approveDeviceAuth: MetaStore["approveDeviceAuth"] = (...a) => this.meta.approveDeviceAuth(...a);
  consumeDeviceToken: MetaStore["consumeDeviceToken"] = (...a) => this.meta.consumeDeviceToken(...a);
  createDeviceLink: MetaStore["createDeviceLink"] = (...a) => this.meta.createDeviceLink(...a);
  listPendingDeviceLinks: MetaStore["listPendingDeviceLinks"] = (...a) => this.meta.listPendingDeviceLinks(...a);
  approveDeviceLink: MetaStore["approveDeviceLink"] = (...a) => this.meta.approveDeviceLink(...a);
  consumeDeviceLink: MetaStore["consumeDeviceLink"] = (...a) => this.meta.consumeDeviceLink(...a);
  createWorkspace: MetaStore["createWorkspace"] = (...a) => this.meta.createWorkspace(...a);
  deleteWorkspace: MetaStore["deleteWorkspace"] = (...a) => this.meta.deleteWorkspace(...a);
  getMeta: MetaStore["getMeta"] = (...a) => this.meta.getMeta(...a);
  getMetaBySlug: MetaStore["getMetaBySlug"] = (...a) => this.meta.getMetaBySlug(...a);
  listWorkspacesByOwner: MetaStore["listWorkspacesByOwner"] = (...a) => this.meta.listWorkspacesByOwner(...a);
  addMember: MetaStore["addMember"] = (...a) => this.meta.addMember(...a);
  removeMember: MetaStore["removeMember"] = (...a) => this.meta.removeMember(...a);
  listMembers: MetaStore["listMembers"] = (...a) => this.meta.listMembers(...a);
  getMemberWrappedKey: MetaStore["getMemberWrappedKey"] = (...a) => this.meta.getMemberWrappedKey(...a);
  latestVersion: MetaStore["latestVersion"] = (...a) => this.meta.latestVersion(...a);
  getManifest: MetaStore["getManifest"] = (...a) => this.meta.getManifest(...a);
  appendManifest: MetaStore["appendManifest"] = (...a) => this.meta.appendManifest(...a);
  putBlob: BlobStore["putBlob"] = (...a) => this.blobs.putBlob(...a);
  getBlob: BlobStore["getBlob"] = (...a) => this.blobs.getBlob(...a);
  hasBlobRecord: MetaStore["hasBlobRecord"] = (...a) => this.meta.hasBlobRecord(...a);
  recordBlobSize: MetaStore["recordBlobSize"] = (...a) => this.meta.recordBlobSize(...a);
  totalBytesUsedByOwner: MetaStore["totalBytesUsedByOwner"] = (...a) => this.meta.totalBytesUsedByOwner(...a);
}

let singleton: Store | null = null;

export function store(): Store {
  if (singleton) return singleton;
  const fsDir = process.env.SMUGGLE_DATA_DIR || path.join(process.cwd(), ".data");
  const fsStore = new FsStore(fsDir);

  let meta: MetaStore = fsStore;
  if (process.env.DATABASE_URL) meta = new PgStore(process.env.DATABASE_URL);

  let blobs: BlobStore = fsStore;
  if (process.env.R2_BUCKET && process.env.R2_ACCESS_KEY_ID && (process.env.R2_ACCOUNT_ID || process.env.R2_ENDPOINT)) {
    blobs = new R2Store();
  }

  singleton = meta === fsStore && blobs === fsStore ? fsStore : new CompositeStore(meta, blobs);
  return singleton;
}
