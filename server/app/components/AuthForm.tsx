"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import {
  b64encode,
  b64decode,
  deriveLoginWrap,
  deriveRecovery,
  generateRecoveryKey,
  randomBytes,
  seal,
} from "@/lib/clientCrypto";

export default function AuthForm({ mode }: { mode: "register" | "login" }) {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [recoveryKey, setRecoveryKey] = useState(""); // shown once after register

  const isRegister = mode === "register";

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    if (isRegister) {
      if (password.length < 8) return setError("Password must be at least 8 characters.");
      if (password !== confirm) return setError("Passwords do not match.");
    }
    setBusy(true);
    try {
      if (isRegister) await register();
      else await login();
    } catch (err) {
      setError((err as Error).message || "Something went wrong.");
      setBusy(false);
    }
  }

  // All key derivation happens here, in the browser. The server never sees the
  // password — only a login verifier and the wrapped (encrypted) account key.
  async function register() {
    const loginSalt = randomBytes(16);
    const { loginKey, wrapKey } = await deriveLoginWrap(password, loginSalt);
    const accountKey = randomBytes(32);
    const wrappedAccount = await seal(wrapKey, accountKey);

    const rk = generateRecoveryKey();
    const recoverySalt = randomBytes(16);
    const rcv = await deriveRecovery(rk, recoverySalt);
    const wrappedAccountRecovery = await seal(rcv.wrapKey, accountKey);

    const res = await fetch("/api/auth/register", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({
        email,
        login_key: b64encode(loginKey),
        login_salt_b64: b64encode(loginSalt),
        wrapped_account_key_b64: b64encode(wrappedAccount),
        recovery_salt_b64: b64encode(recoverySalt),
        recovery_verifier: b64encode(rcv.authKey),
        wrapped_account_key_recovery_b64: b64encode(wrappedAccountRecovery),
      }),
    });
    if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || "Registration failed.");
    // Show the recovery key once before continuing.
    setRecoveryKey(rk);
    setBusy(false);
  }

  async function login() {
    const pre = await fetch("/api/auth/prelogin", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ email }),
    });
    if (!pre.ok) throw new Error("Could not start login.");
    const { login_salt_b64 } = await pre.json();
    const { loginKey } = await deriveLoginWrap(password, b64decode(login_salt_b64));
    const res = await fetch("/api/auth/login", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ email, login_key: b64encode(loginKey) }),
    });
    if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || "Invalid credentials.");
    router.push("/dashboard");
    router.refresh();
  }

  // After register: show the recovery key, then continue.
  if (recoveryKey) {
    return (
      <div className="center">
        <div className="card">
          <h1>Save your recovery key</h1>
          <p className="muted">
            This is shown once. Store it in your password manager — it can unlock your account if you
            ever forget your password. You normally just sign in with your password.
          </p>
          <pre className="codeblock" style={{ textAlign: "center", fontSize: "1.05rem" }}>
            {recoveryKey}
          </pre>
          <button
            className="btn"
            onClick={() => {
              router.push("/dashboard");
              router.refresh();
            }}
          >
            I&apos;ve saved it — continue
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="center">
      <div className="card">
        <h1>{isRegister ? "Create your account" : "Welcome back"}</h1>
        <p className="muted">
          {isRegister
            ? "Your password is turned into keys in your browser — we never see it."
            : "Log in to manage your workspaces."}
        </p>
        <form onSubmit={submit}>
          <label htmlFor="email">Email</label>
          <input id="email" type="email" autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          <label htmlFor="password">Password</label>
          <input
            id="password"
            type="password"
            autoComplete={isRegister ? "new-password" : "current-password"}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder={isRegister ? "at least 8 characters" : ""}
            required
          />
          {isRegister && (
            <>
              <label htmlFor="confirm">Confirm password</label>
              <input id="confirm" type="password" autoComplete="new-password" value={confirm} onChange={(e) => setConfirm(e.target.value)} required />
            </>
          )}
          {error && <p className="error">{error}</p>}
          <button className="btn" type="submit" disabled={busy}>
            {busy ? "Working…" : isRegister ? "Create account" : "Log in"}
          </button>
        </form>
        <p className="muted" style={{ marginTop: "1.25rem", fontSize: "0.88rem" }}>
          {isRegister ? (
            <>Already have an account? <Link href="/login">Log in</Link></>
          ) : (
            <>New here? <Link href="/register">Create an account</Link></>
          )}
        </p>
      </div>
    </div>
  );
}
