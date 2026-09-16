import type { AuthStatusResult } from "../../shared/rpc";

export type Screen =
  | { name: "loading" }
  | { name: "connectError"; message: string }
  | { name: "welcome" }
  | { name: "register" }
  | { name: "login" }
  | { name: "unlock" }
  | { name: "deviceLinkWaiting"; linkId: string; fingerprint: string }
  | { name: "home" };

// screenAfterStatus decides where the user lands given the daemon's current
// auth.status — the single source of truth this app routes on.
export function screenAfterStatus(status: AuthStatusResult): Screen {
  if (!status.loggedIn) return { name: "welcome" };
  if (!status.unlocked) return { name: "unlock" };
  return { name: "home" };
}
