import crypto from "node:crypto";
import { store } from "./store";
import { currentUserId } from "@/lib/session";

// --- password hashing (scrypt; no external deps) ---------------------------

export function hashPassword(password: string): { salt: string; hash: string } {
  const salt = crypto.randomBytes(16).toString("hex");
  const hash = crypto.scryptSync(password, salt, 32).toString("hex");
  return { salt, hash };
}

export function verifyPassword(password: string, salt: string, expectedHash: string): boolean {
  const hash = crypto.scryptSync(password, salt, 32);
  const expected = Buffer.from(expectedHash, "hex");
  return hash.length === expected.length && crypto.timingSafeEqual(hash, expected);
}

// --- request authentication ------------------------------------------------

function bearer(req: Request): string {
  const h = req.headers.get("authorization") || "";
  return h.startsWith("Bearer ") ? h.slice(7) : "";
}

// requireUser resolves the access token to a user id, or null if unauthenticated.
// Falls back to the session cookie when no Bearer token is present (web UI).
export async function requireUser(req: Request): Promise<string | null> {
  const h = req.headers.get("authorization") || "";
  const token = h.startsWith("Bearer ") ? h.slice(7) : "";
  if (token) return store().userIdForToken(token);
  return currentUserId(); // web UI: httpOnly session cookie
}

// requireWorkspaceAccess returns the user id iff the caller is authenticated and
// is the owner of the workspace. Use this for owner-only operations (invite, revoke, list members).
export async function requireWorkspaceAccess(req: Request, workspaceId: string): Promise<string | null> {
  const userId = await requireUser(req);
  if (!userId) return null;
  const meta = await store().getMeta(workspaceId);
  if (!meta || meta.ownerId !== userId) return null;
  return userId;
}

// requireWorkspaceReadAccess returns the user id iff the caller is the owner OR
// a member of the workspace.
export async function requireWorkspaceReadAccess(
  req: Request,
  workspaceId: string,
): Promise<string | null> {
  const userId = await requireUser(req);
  if (!userId) return null;
  const meta = await store().getMeta(workspaceId);
  if (!meta) return null;
  if (meta.ownerId === userId) return userId;
  const memberKey = await store().getMemberWrappedKey(workspaceId, userId);
  return memberKey ? userId : null;
}
