// The JSON-RPC 2.0 contract for the daemon's control socket
// (apps/cli/internal/ipc). Keep this in sync with the Go method/param/result
// types by hand — there's no codegen for it, so a mismatch here won't be
// caught until a call actually fails at runtime. When adding a method on the
// Go side, add its entry here too.

export interface JsonRpcRequest {
  jsonrpc: "2.0";
  id: number;
  method: string;
  params?: unknown;
}

export interface JsonRpcError {
  code: number;
  message: string;
}

export interface JsonRpcResponse<T = unknown> {
  jsonrpc: "2.0";
  id: number;
  result?: T;
  error?: JsonRpcError;
}

// A thrown error carrying the JSON-RPC error code, so callers can
// distinguish e.g. "method not found" from an ordinary handler error.
export class RpcError extends Error {
  code: number;
  constructor(message: string, code: number) {
    super(message);
    this.name = "RpcError";
    this.code = code;
  }
}

export interface AuthStatusResult {
  remote: string;
  loggedIn: boolean;
  unlocked: boolean;
}

export interface WorkspaceStatus {
  state: "syncing" | "idle" | "error";
  // Set on every terminal (idle or error) report — unlike lastSyncedAt,
  // which is only meaningful after a successful sync, this timestamps
  // failures too (see apps/cli/internal/daemon.Status.At).
  at?: string;
  lastSyncedAt?: string;
  lastError?: string;
  lastResult?: {
    uploaded: number;
    downloaded: number;
    deleted: number;
    conflicts?: string[];
    pushed: boolean;
    version: number;
  };
}

export interface WorkspaceInfo {
  dir: string;
  workspaceId?: string;
  // Empty for a workspace cloned by raw ID rather than "owner/name" slug —
  // fall back to workspaceId/dir for display in that case.
  name?: string;
  remote?: string;
  locked: boolean;
  status?: WorkspaceStatus;
}

export interface SyncResult {
  uploaded: number;
  downloaded: number;
  deleted: number;
  conflicts?: string[];
  pushed: boolean;
  version: number;
}

export interface MemberInfo {
  username: string;
  email: string;
  role: string;
}

export interface PendingLinkInfo {
  id: string;
  fingerprint: string;
}

export interface DeviceStatusResult {
  id: string;
  name: string;
}

// RpcMethods maps every method name to its {params, result} shape. Methods
// with no params use `undefined`.
export interface RpcMethods {
  "auth.status": { params: { remote?: string }; result: AuthStatusResult };
  "auth.login": { params: { remote?: string; email: string; password: string }; result: AuthStatusResult };
  "auth.register": {
    params: { remote?: string; email: string; username: string; password: string };
    result: { remote: string; recoveryKey: string };
  };
  "auth.logout": { params: { remote?: string }; result: AuthStatusResult };
  "auth.unlock": { params: { remote?: string; recoveryKey: string }; result: AuthStatusResult };
  "auth.token": { params: { remote?: string }; result: { remote: string; token: string } };
  "auth.recover": {
    params: { remote?: string; email: string; recoveryKey: string; newPassword: string };
    result: AuthStatusResult;
  };

  "workspace.list": { params: undefined; result: WorkspaceInfo[] };
  "workspace.init": {
    params: { remote?: string; name: string; dir: string };
    result: { dir: string; workspaceId: string; sync: SyncResult };
  };
  "workspace.clone": {
    params: { remote?: string; workspaceSlug: string; dir: string };
    result: { dir: string; workspaceId: string; sync: SyncResult };
  };
  "workspace.syncNow": { params: { dir: string }; result: SyncResult };
  // Oldest first, capped at the daemon's in-memory history limit (20) — see
  // apps/cli/internal/agent.History. Resets on daemon restart.
  "workspace.history": { params: { dir: string }; result: WorkspaceStatus[] };
  "workspace.members.list": { params: { dir: string }; result: MemberInfo[] };
  "workspace.members.invite": { params: { dir: string; username: string }; result: { ok: boolean } };
  "workspace.members.revoke": { params: { dir: string; username: string }; result: { ok: boolean } };

  "device.link.start": {
    params: { remote?: string };
    result: { remote: string; linkId: string; fingerprint: string };
  };
  "device.link.pending": { params: { remote?: string }; result: PendingLinkInfo[] };
  "device.link.approve": { params: { remote?: string; linkId: string }; result: { ok: boolean } };

  "device.status": { params: undefined; result: DeviceStatusResult };
  "device.rename": { params: { name: string }; result: DeviceStatusResult };
}

export type RpcMethodName = keyof RpcMethods;
