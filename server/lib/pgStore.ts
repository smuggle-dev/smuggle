// Neon (Postgres) metadata adapter. Accounts, tokens, workspaces, and encrypted
// manifest snapshots. Uses the standard `pg` driver (works against Neon's pooled
// connection string and any Postgres, which keeps it testable locally).

import { Pool } from "pg";
import type { MetaStore, NewCredentials, NewUser, User, WorkspaceMeta } from "./store";
import { newToken, newUserId, newWorkspaceId } from "./store";

export class PgStore implements MetaStore {
  private pool: Pool;
  private ready: Promise<void> | null = null;

  constructor(connectionString: string) {
    const isLocal = /@(localhost|127\.0\.0\.1)/.test(connectionString);
    const clean = connectionString.replace(/([?&])(sslmode|channel_binding)=[^&]*/g, "$1").replace(/[?&]$/, "");
    this.pool = new Pool({
      connectionString: clean,
      ssl: isLocal ? false : { rejectUnauthorized: false },
      max: 10,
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
      `insert into users(id,email,pw_salt,pw_hash,login_salt_b64,wrapped_account_key_b64,
         recovery_salt_b64,recovery_pw_salt,recovery_pw_hash,wrapped_account_key_recovery_b64)
       values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
      [
        id,
        u.email,
        u.pwSalt,
        u.pwHash,
        u.loginSaltB64,
        u.wrappedAccountKeyB64,
        u.recoverySaltB64,
        u.recoveryPwSalt,
        u.recoveryPwHash,
        u.wrappedAccountKeyRecoveryB64,
      ],
    );
    return { id, ...u };
  }

  private mapUser(r: Record<string, string>): User {
    return {
      id: r.id,
      email: r.email,
      pwSalt: r.pw_salt,
      pwHash: r.pw_hash,
      loginSaltB64: r.login_salt_b64,
      wrappedAccountKeyB64: r.wrapped_account_key_b64,
      recoverySaltB64: r.recovery_salt_b64,
      recoveryPwSalt: r.recovery_pw_salt,
      recoveryPwHash: r.recovery_pw_hash,
      wrappedAccountKeyRecoveryB64: r.wrapped_account_key_recovery_b64,
    };
  }
  async getUserByEmail(email: string): Promise<User | null> {
    const rows = await this.q<Record<string, string>>("select * from users where email=$1", [email]);
    return rows[0] ? this.mapUser(rows[0]) : null;
  }
  async getUserById(id: string): Promise<User | null> {
    const rows = await this.q<Record<string, string>>("select * from users where id=$1", [id]);
    return rows[0] ? this.mapUser(rows[0]) : null;
  }
  async updateCredentials(userId: string, c: NewCredentials): Promise<void> {
    await this.q(
      "update users set pw_salt=$2, pw_hash=$3, login_salt_b64=$4, wrapped_account_key_b64=$5 where id=$1",
      [userId, c.pwSalt, c.pwHash, c.loginSaltB64, c.wrappedAccountKeyB64],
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

  async createWorkspace(meta: WorkspaceMeta): Promise<string> {
    const id = newWorkspaceId();
    await this.q("insert into workspaces(id,owner_id,wrapped_data_key_b64) values($1,$2,$3)", [
      id,
      meta.ownerId,
      meta.wrappedDataKeyB64,
    ]);
    return id;
  }
  async getMeta(id: string): Promise<WorkspaceMeta | null> {
    const rows = await this.q<{ owner_id: string; wrapped_data_key_b64: string }>(
      "select owner_id, wrapped_data_key_b64 from workspaces where id=$1",
      [id],
    );
    const r = rows[0];
    return r ? { ownerId: r.owner_id, wrappedDataKeyB64: r.wrapped_data_key_b64 } : null;
  }
  async listWorkspacesByOwner(ownerId: string): Promise<{ id: string; createdAt: number }[]> {
    const rows = await this.q<{ id: string; created_at: Date }>(
      "select id, created_at from workspaces where owner_id=$1 order by created_at desc",
      [ownerId],
    );
    return rows.map((r) => ({ id: r.id, createdAt: new Date(r.created_at).getTime() }));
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
}

const SCHEMA = `
create table if not exists users (
  id text primary key,
  email text unique not null,
  pw_salt text not null,
  pw_hash text not null,
  login_salt_b64 text not null,
  wrapped_account_key_b64 text not null,
  recovery_salt_b64 text not null,
  recovery_pw_salt text not null,
  recovery_pw_hash text not null,
  wrapped_account_key_recovery_b64 text not null,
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
  wrapped_data_key_b64 text not null,
  created_at timestamptz not null default now()
);
create table if not exists manifests (
  workspace_id text not null references workspaces(id) on delete cascade,
  version int not null,
  data bytea not null,
  created_at timestamptz not null default now(),
  primary key (workspace_id, version)
);
create index if not exists workspaces_owner_idx on workspaces(owner_id);
`;
