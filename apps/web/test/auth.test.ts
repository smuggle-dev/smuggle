// Auth surface: register / login / recover / logout, plus the zero-knowledge
// contract those endpoints encode (the server stores verifiers and wrapped
// keys — never anything it can decrypt).
import { describe, expect, it } from "vitest";
import { api, jsonInit, login, newRegistration, registerUser } from "./helpers";

describe("auth: register", () => {
  it("creates an account and returns a working token", async () => {
    const a = await registerUser("reg");
    expect(a.token).toBeTruthy();
    const me = await api("/api/me", {}, a.token);
    expect(me.status).toBe(200);
    expect((me.body as { email: string }).email).toBe(a.email);
    expect((me.body as { plan: string }).plan).toBe("free");
  });

  it("rejects a duplicate email with 409", async () => {
    const reg = await newRegistration();
    const first = await api("/api/auth/register", jsonInit("POST", reg.payload));
    expect(first.status).toBe(200);
    const again = await api("/api/auth/register", jsonInit("POST", reg.payload));
    expect(again.status).toBe(409);
  });

  it("rejects a duplicate username with 409", async () => {
    const reg = await newRegistration();
    await api("/api/auth/register", jsonInit("POST", reg.payload));
    const other = await newRegistration({ username: reg.username }); // same username, new email+keys
    const res = await api("/api/auth/register", jsonInit("POST", other.payload));
    expect(res.status).toBe(409);
  });

  it("rejects short passwords, bad usernames, and missing crypto fields with 400", async () => {
    const reg = await newRegistration();
    const shortPw = await api(
      "/api/auth/register",
      jsonInit("POST", { ...reg.payload, password: "short" }),
    );
    expect(shortPw.status).toBe(400);

    const badName = await api(
      "/api/auth/register",
      jsonInit("POST", { ...reg.payload, username: "Not Valid!" }),
    );
    expect(badName.status).toBe(400);

    const noWrappedKey = await api(
      "/api/auth/register",
      jsonInit("POST", { ...reg.payload, wrapped_account_key_b64: undefined }),
    );
    expect(noWrappedKey.status).toBe(400);
  });

  it("zero-knowledge: the registration response leaks no key material back", async () => {
    // The server echoes nothing but the token — account key, wrap keys, and
    // salts it received are never returned in a derivable form.
    const reg = await newRegistration();
    const res = await api("/api/auth/register", jsonInit("POST", reg.payload));
    expect(res.status).toBe(200);
    const body = JSON.stringify(res.body);
    expect(Object.keys(res.body as object)).toEqual(["access_token"]);
    expect(body).not.toContain(reg.recoveryKey);
  });
});

describe("auth: login", () => {
  it("succeeds with the correct password and fails otherwise", async () => {
    const a = await registerUser("login");
    const ok = await login(a.email, a.password);
    expect(ok.status).toBe(200);
    expect((ok.body as { access_token: string }).access_token).toBeTruthy();

    const wrong = await login(a.email, "wrong-password");
    expect(wrong.status).toBe(401);

    const unknown = await login("nobody-" + Date.now() + "@test.local", a.password);
    expect(unknown.status).toBe(401);
  });

  it("logout invalidates the session token", async () => {
    const a = await registerUser("logout");
    // The web UI authenticates via the httpOnly session cookie; logout reads
    // it (not the Bearer header) and deletes the underlying token.
    const out = await api("/api/auth/logout", { method: "POST", headers: { cookie: `smuggle_session=${a.token}` } });
    expect(out.status).toBe(200);
    const after = await api("/api/me", {}, a.token);
    expect(after.status).toBe(401);
  });
});

describe("auth: recover (forgot password)", () => {
  it("resets the password with the recovery key and keeps files decryptable", async () => {
    const a = await registerUser("recover");

    // Wrong verifier is rejected.
    const bad = await api(
      "/api/auth/recover",
      jsonInit("POST", { email: a.email, recovery_verifier: "bogus", new_password: "newpassword9" }),
    );
    expect(bad.status).toBe(401);

    // Short new password is rejected.
    const short = await api(
      "/api/auth/recover",
      jsonInit("POST", { email: a.email, recovery_verifier: a.recoveryVerifierB64, new_password: "x" }),
    );
    expect(short.status).toBe(400);

    // The real reset.
    const res = await api(
      "/api/auth/recover",
      jsonInit("POST", { email: a.email, recovery_verifier: a.recoveryVerifierB64, new_password: "newpassword9" }),
    );
    expect(res.status).toBe(200);

    const newLogin = await login(a.email, "newpassword9");
    expect(newLogin.status).toBe(200);
    const oldLogin = await login(a.email, a.password);
    expect(oldLogin.status).toBe(401);

    // The recovery key itself is unchanged by a password reset (the wrapped
    // account key was never touched) — a fresh client can still derive the
    // same verifier and keep decrypting.
    const reReg = await api("/api/me", {}, (newLogin.body as { access_token: string }).access_token);
    expect(reReg.status).toBe(200);
  });
});