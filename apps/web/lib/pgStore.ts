// Neon (Postgres) metadata adapter. Accounts, tokens, workspaces, and encrypted
// manifest snapshots. Uses the standard `pg` driver (works against Neon's pooled
// connection string and any Postgres, which keeps it testable locally).

import { Pool } from "pg";
import type {
  Billing,
  DeviceApproveResult,
  DeviceAuth,
  DeviceLink,
  DeviceLinkConsumeResult,
  DeviceTokenResult,
  MetaStore,
  NewCredentials,
  NewUser,
  User,
  WorkspaceMeta,
  WorkspaceMember,
} from "./store";
import { FREE_QUOTA_BYTES } from "./store";
import { newToken, newUserId, newWorkspaceId } from "./store";

export class PgStore implements MetaStore {
  private pool: Pool;
  private ready: Promise<void> | null = null;

  constructor(connectionString: string) {
    const isLocal = /@(localhost|127\.0\.0\.1)/.test(connectionString);
    const clean = connectionString
      .replace(/[?&](sslmode|channel_binding)=[^&]*/g, "")
      .replace(/\?&/, "?")
      .replace(/[?&]$/, "");
    this.pool = new Pool({
      connectionString: clean,
      ssl: isLocal ? false : { rejectUnauthorized: false },
      max: 10,
      connectionTimeoutMillis: 10_000,  // fail fast instead of queuing forever
      idleTimeoutMillis: 30_000,
    });
  }

  private ensureSchema(): Promise<void> {
    if (!this.ready) {
      this.ready = this.pool
        .query(SCHEMA)
        .then(() => undefined)
        .catch((e) => {
          this.ready = null;
          throw e;
        });
    }
    return this.ready;
  }

  private async q<T = unknown>(text: string, params: unknown[] = []): Promise<T[]> {
    await this.ensureSchema();
    const res = await this.pool.query(text, params);
    return res.rows as T[];
  }

  async createUser(u: NewUser): Promise<User> {
    const id = newUserId();
    await this.q(
      `insert into users(id,email,username,pw_salt,pw_hash,recovery_salt_b64,recovery_pw_salt,recovery_pw_hash,wrapped_account_key_b64,public_key_b64)
       values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
      [id, u.email, u.username, u.pwSalt, u.pwHash, u.recoverySaltB64, u.recoveryPwSalt, u.recoveryPwHash, u.wrappedAccountKeyB64, u.publicKeyB64 ?? ""],
    );
    return {
      id,
      ...u,
      plan: "free",
      quotaBytes: FREE_QUOTA_BYTES,
      creemCustomerId: null,
      creemSubscriptionId: null,
      subscriptionStatus: "none",
    };
  }

  private mapUser(r: Record<string, string>): User {
    return {
      id: r.id,
      email: r.email,
      username: r.username ?? "",
      pwSalt: r.pw_salt,
      pwHash: r.pw_hash,
      recoverySaltB64: r.recovery_salt_b64,
      recoveryPwSalt: r.recovery_pw_salt,
      recoveryPwHash: r.recovery_pw_hash,
      wrappedAccountKeyB64: r.wrapped_account_key_b64,
      publicKeyB64: r.public_key_b64 ?? "",
      plan: r.plan ?? "free",
      quotaBytes: r.quota_bytes != null ? Number(r.quota_bytes) : FREE_QUOTA_BYTES,
      creemCustomerId: (r as { creem_customer_id?: string | null }).creem_customer_id ?? null,
      creemSubscriptionId: (r as { creem_subscription_id?: string | null }).creem_subscription_id ?? null,
      subscriptionStatus: (r as { subscription_status?: string }).subscription_status ?? "none",
    };
  }
  async getUserByEmail(email: string): Promise<User | null> {
    const rows = await this.q<Record<string, string>>("select * from users where email=$1", [email]);
    return rows[0] ? this.mapUser(rows[0]) : null;
  }
  async getUserByUsername(username: string): Promise<User | null> {
    const rows = await this.q<Record<string, string>>("select * from users where username=$1", [username]);
    return rows[0] ? this.mapUser(rows[0]) : null;
  }
  async getUserById(id: string): Promise<User | null> {
    const rows = await this.q<Record<string, string>>("select * from users where id=$1", [id]);
    return rows[0] ? this.mapUser(rows[0]) : null;
  }
  async updateCredentials(userId: string, c: NewCredentials): Promise<void> {
    await this.q("update users set pw_salt=$2, pw_hash=$3 where id=$1", [userId, c.pwSalt, c.pwHash]);
  }
  async setUsername(userId: string, username: string): Promise<void> {
    await this.q("update users set username=$2 where id=$1", [userId, username]);
  }
  async setPublicKey(userId: string, publicKeyB64: string): Promise<void> {
    await this.q("update users set public_key_b64=$2 where id=$1", [userId, publicKeyB64]);
  }
  async updateBilling(userId: string, b: Billing): Promise<void> {
    await this.q(
      `update users set plan=$2, quota_bytes=$3, creem_customer_id=$4, creem_subscription_id=$5, subscription_status=$6
       where id=$1`,
      [userId, b.plan, b.quotaBytes, b.creemCustomerId, b.creemSubscriptionId, b.subscriptionStatus],
    );
  }

  async createToken(userId: string): Promise<string> {
    const token = newToken();
    await this.q("insert into tokens(token,user_id) values($1,$2)", [token, userId]);
    return token;
  }
  async userIdForToken(token: string): Promise<string | null> {
    const rows = await this.q<{ user_id: string }>("select user_id from tokens where token=$1", [token]);
    return rows[0]?.user_id ?? null;
  }
  async deleteToken(token: string): Promise<void> {
    await this.q("delete from tokens where token=$1", [token]);
  }

  async createDeviceAuth(rec: DeviceAuth): Promise<void> {
    // Throws on a user_code unique violation; the caller retries with a fresh code.
    await this.q(
      `insert into device_auth(device_code,user_code,status,user_id,token,created_at,expires_at)
       values($1,$2,$3,$4,$5,to_timestamp($6/1000.0),to_timestamp($7/1000.0))`,
      [rec.deviceCode, rec.userCode, rec.status, rec.userId, rec.token, rec.createdAt, rec.expiresAt],
    );
  }
  async approveDeviceAuth(userCode: string, userId: string, token: string): Promise<DeviceApproveResult> {
    const rows = await this.q<{ device_code: string }>(
      `update device_auth set status='approved', user_id=$2, token=$3
       where user_code=$1 and status='pending' and expires_at > now() returning device_code`,
      [userCode, userId, token],
    );
    if (rows[0]) return "approved";
    const existing = await this.q<{ device_code: string }>("select device_code from device_auth where user_code=$1", [
      userCode,
    ]);
    return existing[0] ? "expired" : "invalid";
  }
  async consumeDeviceToken(deviceCode: string): Promise<DeviceTokenResult> {
    // Atomic: only an approved, unexpired row yields its token, exactly once.
    const del = await this.q<{ token: string | null }>(
      "delete from device_auth where device_code=$1 and status='approved' and expires_at > now() returning token",
      [deviceCode],
    );
    if (del[0]?.token) return { token: del[0].token };
    const rows = await this.q<{ status: string; expired: boolean }>(
      "select status, (expires_at <= now()) as expired from device_auth where device_code=$1",
      [deviceCode],
    );
    const r = rows[0];
    if (!r) return { status: "expired" };
    if (r.expired) {
      await this.q("delete from device_auth where device_code=$1", [deviceCode]);
      return { status: "expired" };
    }
    if (r.status === "denied") {
      await this.q("delete from device_auth where device_code=$1", [deviceCode]);
      return { status: "access_denied" };
    }
    return { status: "authorization_pending" };
  }

  async createDeviceLink(rec: DeviceLink): Promise<void> {
    await this.q(
      `insert into device_links(id,user_id,ephemeral_pub_b64,sealed_key_b64,status,created_at,expires_at)
       values($1,$2,$3,$4,$5,to_timestamp($6/1000.0),to_timestamp($7/1000.0))`,
      [rec.id, rec.userId, rec.ephemeralPubB64, rec.sealedKeyB64, rec.status, rec.createdAt, rec.expiresAt],
    );
  }
  async listPendingDeviceLinks(userId: string): Promise<DeviceLink[]> {
    const rows = await this.q<{
      id: string;
      user_id: string;
      ephemeral_pub_b64: string;
      sealed_key_b64: string | null;
      status: string;
      created_at: Date;
      expires_at: Date;
    }>(
      `select id, user_id, ephemeral_pub_b64, sealed_key_b64, status, created_at, expires_at
       from device_links where user_id=$1 and status='pending' and expires_at > now()`,
      [userId],
    );
    return rows.map((r) => ({
      id: r.id,
      userId: r.user_id,
      ephemeralPubB64: r.ephemeral_pub_b64,
      sealedKeyB64: r.sealed_key_b64,
      status: r.status as DeviceLink["status"],
      createdAt: new Date(r.created_at).getTime(),
      expiresAt: new Date(r.expires_at).getTime(),
    }));
  }
  async approveDeviceLink(id: string, userId: string, sealedKeyB64: string): Promise<boolean> {
    const rows = await this.q<{ id: string }>(
      `update device_links set status='approved', sealed_key_b64=$3
       where id=$1 and user_id=$2 and status='pending' and expires_at > now() returning id`,
      [id, userId, sealedKeyB64],
    );
    return rows.length > 0;
  }
  async consumeDeviceLink(id: string, userId: string): Promise<DeviceLinkConsumeResult> {
    // Atomic: only an approved, unexpired row owned by this caller yields its
    // sealed key, exactly once.
    const del = await this.q<{ sealed_key_b64: string | null }>(
      `delete from device_links
       where id=$1 and user_id=$2 and status='approved' and expires_at > now()
       returning sealed_key_b64`,
      [id, userId],
    );
    if (del[0]?.sealed_key_b64) return { sealedKeyB64: del[0].sealed_key_b64 };
    const rows = await this.q<{ expired: boolean }>(
      "select (expires_at <= now()) as expired from device_links where id=$1 and user_id=$2",
      [id, userId],
    );
    const r = rows[0];
    if (!r) return { status: "not_found" };
    if (r.expired) {
      await this.q("delete from device_links where id=$1 and user_id=$2", [id, userId]);
      return { status: "expired" };
    }
    return { status: "pending" };
  }

  async createWorkspace(meta: WorkspaceMeta): Promise<string> {
    const id = newWorkspaceId();
    await this.q("insert into workspaces(id,owner_id,name,wrapped_data_key_b64) values($1,$2,$3,$4)", [
      id,
      meta.ownerId,
      meta.name,
      meta.wrappedDataKeyB64,
    ]);
    return id;
  }
  async deleteWorkspace(id: string): Promise<void> {
    await this.q("delete from workspaces where id=$1", [id]);
  }
  async getMeta(id: string): Promise<WorkspaceMeta | null> {
    const rows = await this.q<{ owner_id: string; name: string; wrapped_data_key_b64: string }>(
      "select owner_id, name, wrapped_data_key_b64 from workspaces where id=$1",
      [id],
    );
    const r = rows[0];
    return r ? { ownerId: r.owner_id, name: r.name ?? "", wrappedDataKeyB64: r.wrapped_data_key_b64 } : null;
  }
  async getMetaBySlug(ownerId: string, name: string): Promise<(WorkspaceMeta & { id: string }) | null> {
    const rows = await this.q<{ id: string; owner_id: string; name: string; wrapped_data_key_b64: string }>(
      "select id, owner_id, name, wrapped_data_key_b64 from workspaces where owner_id=$1 and name=$2",
      [ownerId, name],
    );
    const r = rows[0];
    return r ? { id: r.id, ownerId: r.owner_id, name: r.name, wrappedDataKeyB64: r.wrapped_data_key_b64 } : null;
  }
  async listWorkspacesByOwner(ownerId: string): Promise<{ id: string; createdAt: number }[]> {
    const rows = await this.q<{ id: string; created_at: Date }>(
      "select id, created_at from workspaces where owner_id=$1 order by created_at desc",
      [ownerId],
    );
    return rows.map((r) => ({ id: r.id, createdAt: new Date(r.created_at).getTime() }));
  }

  async addMember(workspaceId: string, member: WorkspaceMember): Promise<void> {
    await this.q(
      `insert into workspace_members(workspace_id,user_id,wrapped_data_key_b64,role)
       values($1,$2,$3,$4) on conflict(workspace_id,user_id) do update set wrapped_data_key_b64=$3,role=$4`,
      [workspaceId, member.userId, member.wrappedDataKeyB64, member.role],
    );
  }
  async removeMember(workspaceId: string, userId: string): Promise<void> {
    await this.q("delete from workspace_members where workspace_id=$1 and user_id=$2", [workspaceId, userId]);
  }
  async listMembers(workspaceId: string): Promise<WorkspaceMember[]> {
    const rows = await this.q<{ user_id: string; username: string; email: string; wrapped_data_key_b64: string; role: string }>(
      `select m.user_id, u.username, u.email, m.wrapped_data_key_b64, m.role
       from workspace_members m join users u on u.id = m.user_id
       where m.workspace_id=$1 order by m.created_at`,
      [workspaceId],
    );
    return rows.map((r) => ({
      userId: r.user_id,
      username: r.username,
      email: r.email,
      wrappedDataKeyB64: r.wrapped_data_key_b64,
      role: r.role,
    }));
  }
  async getMemberWrappedKey(workspaceId: string, userId: string): Promise<{ wrappedDataKeyB64: string; role: string } | null> {
    const rows = await this.q<{ wrapped_data_key_b64: string; role: string }>(
      "select wrapped_data_key_b64, role from workspace_members where workspace_id=$1 and user_id=$2",
      [workspaceId, userId],
    );
    const r = rows[0];
    return r ? { wrappedDataKeyB64: r.wrapped_data_key_b64, role: r.role } : null;
  }

  async latestVersion(id: string): Promise<number> {
    const rows = await this.q<{ v: string }>(
      "select coalesce(max(version),0) as v from manifests where workspace_id=$1",
      [id],
    );
    return Number(rows[0]?.v ?? 0);
  }
  async getManifest(id: string, version: number): Promise<Uint8Array | null> {
    const rows = await this.q<{ data: Buffer }>("select data from manifests where workspace_id=$1 and version=$2", [
      id,
      version,
    ]);
    return rows[0] ? new Uint8Array(rows[0].data) : null;
  }
  async appendManifest(id: string, parentVersion: number, data: Uint8Array): Promise<number | null> {
    try {
      const rows = await this.q<{ version: number }>(
        `insert into manifests(workspace_id, version, data)
         select $1, $2 + 1, $3
         where (select coalesce(max(version),0) from manifests where workspace_id=$1) = $2
         returning version`,
        [id, parentVersion, Buffer.from(data)],
      );
      return rows[0]?.version ?? null;
    } catch {
      return null;
    }
  }

  async hasBlobRecord(workspaceId: string, blobId: string): Promise<boolean> {
    const rows = await this.q("select 1 from blob_sizes where workspace_id=$1 and blob_id=$2", [workspaceId, blobId]);
    return rows.length > 0;
  }
  async recordBlobSize(workspaceId: string, blobId: string, size: number): Promise<void> {
    await this.q(
      "insert into blob_sizes(workspace_id, blob_id, size) values($1,$2,$3) on conflict(workspace_id, blob_id) do nothing",
      [workspaceId, blobId, size],
    );
  }
  async totalBytesUsedByOwner(ownerId: string): Promise<number> {
    const rows = await this.q<{ total: string }>(
      `select coalesce(sum(b.size), 0) as total
       from blob_sizes b join workspaces w on w.id = b.workspace_id
       where w.owner_id = $1`,
      [ownerId],
    );
    return Number(rows[0]?.total ?? 0);
  }
}

const SCHEMA = `
create table if not exists users (
  id text primary key,
  email text unique not null,
  username text unique,
  pw_salt text not null,
  pw_hash text not null,
  recovery_salt_b64 text not null,
  recovery_pw_salt text not null,
  recovery_pw_hash text not null,
  wrapped_account_key_b64 text not null,
  public_key_b64 text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists tokens (
  token text primary key,
  user_id text not null references users(id) on delete cascade,
  created_at timestamptz not null default now()
);
create table if not exists workspaces (
  id text primary key,
  owner_id text not null references users(id) on delete cascade,
  name text not null default '',
  wrapped_data_key_b64 text not null,
  created_at timestamptz not null default now(),
  unique(owner_id, name)
);
create table if not exists workspace_members (
  workspace_id text not null references workspaces(id) on delete cascade,
  user_id text not null references users(id) on delete cascade,
  wrapped_data_key_b64 text not null,
  role text not null default 'member',
  created_at timestamptz not null default now(),
  primary key (workspace_id, user_id)
);
create table if not exists manifests (
  workspace_id text not null references workspaces(id) on delete cascade,
  version int not null,
  data bytea not null,
  created_at timestamptz not null default now(),
  primary key (workspace_id, version)
);
create index if not exists workspaces_owner_idx on workspaces(owner_id);
create table if not exists device_auth (
  device_code text primary key,
  user_code text unique not null,
  status text not null default 'pending',
  user_id text references users(id) on delete cascade,
  token text,
  created_at timestamptz not null default now(),
  expires_at timestamptz not null
);
create index if not exists device_auth_user_code_idx on device_auth(user_code);

-- idempotent migrations for columns added after initial deploy
alter table users add column if not exists username text unique;
alter table users add column if not exists public_key_b64 text not null default '';
alter table workspaces add column if not exists name text not null default '';
create unique index if not exists workspaces_owner_name_idx on workspaces(owner_id, name) where name <> '';

-- billing (Creem)
alter table users add column if not exists plan text not null default 'free';
alter table users add column if not exists quota_bytes bigint not null default 1073741824;
alter table users add column if not exists creem_customer_id text;
alter table users add column if not exists creem_subscription_id text;
alter table users add column if not exists subscription_status text not null default 'none';
create table if not exists blob_sizes (
  workspace_id text not null references workspaces(id) on delete cascade,
  blob_id text not null,
  size bigint not null,
  created_at timestamptz not null default now(),
  primary key (workspace_id, blob_id)
);
create index if not exists blob_sizes_workspace_idx on blob_sizes(workspace_id);

-- device linking (hand off the account key to a new device without the
-- recovery key; see internal/devicelink client-side)
create table if not exists device_links (
  id text primary key,
  user_id text not null references users(id) on delete cascade,
  ephemeral_pub_b64 text not null,
  sealed_key_b64 text,
  status text not null default 'pending',
  created_at timestamptz not null default now(),
  expires_at timestamptz not null
);
create index if not exists device_links_user_idx on device_links(user_id);
`;
