import type { AuthStatusResult } from "../../shared/rpc";

export type Screen =
  | { name: "loading" }
  | { name: "connectError"; message: string }
  | { name: "register" }
  | { name: "login" }
  | { name: "unlock" }
  | { name: "deviceLinkWaiting"; linkId: string; fingerprint: string }
  | { name: "home" }
  | { name: "workspaceDetail"; dir: string }
  | { name: "settings" }
  | { name: "billing" };

// screenAfterStatus decides where the user lands given the daemon's current
// auth.status — the single source of truth this app routes on. Login, not a
// separate "welcome" choice screen, is the default when logged out — most
// launches are a returning user, not a new signup.
export function screenAfterStatus(status: AuthStatusResult): Screen {
  if (!status.loggedIn) return { name: "login" };
  if (!status.unlocked) return { name: "unlock" };
  return { name: "home" };
}
