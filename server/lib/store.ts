// Storage abstraction for the devbox backend.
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

export interface NewUser {
  email: string;
  pwSalt: string; // scrypt salt for the login verifier
  pwHash: string; // scrypt(loginKey)
  loginSaltB64: string; // Argon2id salt for client password derivation
  wrappedAccountKeyB64: string; // account key sealed by the password-derived wrap key
  recoverySaltB64: string; // Argon2id salt for the recovery key
  recoveryPwSalt: string; // scrypt salt for the recovery verifier
  recoveryPwHash: string; // scrypt(recoveryAuthKey)
  wrappedAccountKeyRecoveryB64: string; // account key sealed by the recovery wrap key
}
export interface User extends NewUser {
  id: string;
}

// Credentials to rotate when a password is changed/reset.
export interface NewCredentials {
  pwSalt: string;
  pwHash: string;
  loginSaltB64: string;
  wrappedAccountKeyB64: string;
}

export interface WorkspaceMeta {
  ownerId: string;
  wrappedDataKeyB64: string; // data key sealed by the account key
}

export interface MetaStore {
  createUser(u: NewUser): Promise<User>;
  getUserByEmail(email: string): Promise<User | null>;
  getUserById(id: string): Promise<User | null>;
  updateCredentials(userId: string, c: NewCredentials): Promise<void>;

  createToken(userId: string): Promise<string>;
  userIdForToken(token: string): Promise<string | null>;
  deleteToken(token: string): Promise<void>;

  createWorkspace(meta: WorkspaceMeta): Promise<string>;
  getMeta(id: string): Promise<WorkspaceMeta | null>;
  listWorkspacesByOwner(ownerId: string): Promise<{ id: string; createdAt: number }[]>;

  latestVersion(id: string): Promise<number>;
  getManifest(id: string, version: number): Promise<Uint8Array | null>;
  appendManifest(id: string, parentVersion: number, data: Uint8Array): Promise<number | null>;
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
    const user: User = { id, ...u };
    await this.writeJSON(this.p("users", `email-${b64url(u.email)}.json`), { id }, true);
    await this.writeJSON(this.p("users", `${id}.json`), user);
    return user;
  }
  async getUserByEmail(email: string): Promise<User | null> {
    const idx = await this.readJSON<{ id: string }>(this.p("users", `email-${b64url(email)}.json`));
    return idx ? this.getUserById(idx.id) : null;
  }
  async getUserById(id: string): Promise<User | null> {
    if (!/^usr_[a-f0-9]+$/.test(id)) return null;
    return this.readJSON<User>(this.p("users", `${id}.json`));
  }
  async updateCredentials(userId: string, c: NewCredentials): Promise<void> {
    const user = await this.getUserById(userId);
    if (!user) throw new Error("no such user");
    Object.assign(user, c);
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

  async createWorkspace(meta: WorkspaceMeta): Promise<string> {
    const id = newWorkspaceId();
    await fs.mkdir(this.p("workspaces", id, "blobs"), { recursive: true });
    await fs.mkdir(this.p("workspaces", id, "manifests"), { recursive: true });
    await this.writeJSON(this.p("workspaces", id, "meta.json"), meta, true);
    return id;
  }
  async getMeta(id: string): Promise<WorkspaceMeta | null> {
    if (!/^wsp_[a-f0-9]+$/.test(id)) return null;
    return this.readJSON<WorkspaceMeta>(this.p("workspaces", id, "meta.json"));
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
  updateCredentials: MetaStore["updateCredentials"] = (...a) => this.meta.updateCredentials(...a);
  createToken: MetaStore["createToken"] = (...a) => this.meta.createToken(...a);
  userIdForToken: MetaStore["userIdForToken"] = (...a) => this.meta.userIdForToken(...a);
  deleteToken: MetaStore["deleteToken"] = (...a) => this.meta.deleteToken(...a);
  createWorkspace: MetaStore["createWorkspace"] = (...a) => this.meta.createWorkspace(...a);
  getMeta: MetaStore["getMeta"] = (...a) => this.meta.getMeta(...a);
  listWorkspacesByOwner: MetaStore["listWorkspacesByOwner"] = (...a) => this.meta.listWorkspacesByOwner(...a);
  latestVersion: MetaStore["latestVersion"] = (...a) => this.meta.latestVersion(...a);
  getManifest: MetaStore["getManifest"] = (...a) => this.meta.getManifest(...a);
  appendManifest: MetaStore["appendManifest"] = (...a) => this.meta.appendManifest(...a);
  putBlob: BlobStore["putBlob"] = (...a) => this.blobs.putBlob(...a);
  getBlob: BlobStore["getBlob"] = (...a) => this.blobs.getBlob(...a);
}

let singleton: Store | null = null;

export function store(): Store {
  if (singleton) return singleton;
  const fsDir = process.env.DEVBOX_DATA_DIR || path.join(process.cwd(), ".data");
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
