import { describe, expect, it } from "vitest";
import { screenAfterStatus } from "./routing";

describe("screenAfterStatus", () => {
  it("routes to welcome when not logged in", () => {
    expect(screenAfterStatus({ remote: "r", loggedIn: false, unlocked: false })).toEqual({ name: "welcome" });
  });

  it("routes to welcome when not logged in even if unlocked is somehow true", () => {
    // Shouldn't happen in practice (the daemon wouldn't report this), but
    // logged-out must always win — never skip straight past auth.
    expect(screenAfterStatus({ remote: "r", loggedIn: false, unlocked: true })).toEqual({ name: "welcome" });
  });

  it("routes to unlock when logged in but not unlocked", () => {
    expect(screenAfterStatus({ remote: "r", loggedIn: true, unlocked: false })).toEqual({ name: "unlock" });
  });

  it("routes to home when logged in and unlocked", () => {
    expect(screenAfterStatus({ remote: "r", loggedIn: true, unlocked: true })).toEqual({ name: "home" });
  });
});
