"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { b64encode, deriveRecovery, generateRecoveryKey, randomBytes, seal, x25519KeypairFromAccountKey } from "@/lib/clientCrypto";

// Only follow a same-origin relative path (guards against open redirects).
function safeNext(next?: string): string {
  return next && next.startsWith("/") && !next.startsWith("//") ? next : "/dashboard";
}

export default function AuthForm({ mode, next }: { mode: "register" | "login"; next?: string }) {
  const router = useRouter();
  const [username, setUsername] = useState("");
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
      if (!username || username.length < 3) return setError("Username required (3-30 chars).");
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

  // Register: the password is a normal auth credential; the account key is
  // generated here and wrapped by a 256-bit recovery key (also generated here).
  // The server only ever receives the wrapped key and verifiers.
  async function register() {
    const accountKey = randomBytes(32);
    const rk = generateRecoveryKey();
    const recoverySalt = randomBytes(16);
    const rcv = await deriveRecovery(rk, recoverySalt);
    const wrappedAccount = await seal(rcv.wrapKey, accountKey);
    const { pubKey } = await x25519KeypairFromAccountKey(accountKey);

    const res = await fetch("/api/auth/register", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({
        email,
        username,
        password,
        recovery_salt_b64: b64encode(recoverySalt),
        recovery_verifier: b64encode(rcv.authKey),
        wrapped_account_key_b64: b64encode(wrappedAccount),
        public_key_b64: b64encode(pubKey),
      }),
    });
    if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || "Registration failed.");
    setRecoveryKey(rk); // show once before continuing
    setBusy(false);
  }

  // Login is a normal password POST — the website never decrypts files, so it
  // doesn't need any keys, just authentication.
  async function login() {
    const res = await fetch("/api/auth/login", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ email, password }),
    });
    if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || "Invalid credentials.");
    router.push(safeNext(next));
    router.refresh();
  }

  // After register: show the recovery key, then continue.
  if (recoveryKey) {
    return (
      <div className="center">
        <div className="card">
          <h1>Save your recovery key</h1>
          <p className="muted">
            Shown once. Store it in your password manager — you&apos;ll need it to unlock smuggle on
            each new device (and to reset a forgotten password). It&apos;s the only thing that can
            decrypt your files; we can&apos;t recover it.
          </p>
          <pre className="codeblock" style={{ textAlign: "center", fontSize: "1.05rem" }}>
            {recoveryKey}
          </pre>
          <button
            className="btn"
            onClick={() => {
              router.push(safeNext(next));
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
            ? "Your password signs you in; a recovery key (generated next) encrypts your files end-to-end."
            : "Log in to manage your workspaces."}
        </p>
        <form onSubmit={submit}>
          {isRegister && (
            <>
              <label htmlFor="username">Username</label>
              <input
                id="username"
                type="text"
                autoComplete="username"
                value={username}
                onChange={(e) => setUsername(e.target.value.toLowerCase())}
                placeholder="lowercase, 3-30 chars"
                pattern="[a-z0-9][a-z0-9-]{1,28}[a-z0-9]"
                required
              />
            </>
          )}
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
