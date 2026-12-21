// Shared helpers for the API test suite. Everything here mirrors what the Go
// CLI's client does (internal/session + internal/crypto), so the tests exercise
// the same wire format the real clients send.
import {
  b64encode,
  deriveRecovery,
  generateRecoveryKey,
  randomBytes,
  seal,
  x25519KeypairFromAccountKey,
} from "../lib/clientCrypto";

export const REMOTE = (process.env.E2E_REMOTE || "http://localhost:8787").replace(/\/$/, "");

export interface ApiResult {
  status: number;
  body: unknown;
}

// Per-process client identity. The middleware rate-limits by x-forwarded-for;
// giving each test run its own synthetic IP keeps repeated suite runs against
// one long-running dev server from exhausting a shared bucket. (The rate-limit
// test itself uses an explicit IP so it always gets a fresh window.)
const TEST_IP = `10.20.${Math.floor(Math.random() * 250) + 1}.${Math.floor(Math.random() * 250) + 1}`;

export async function api(path: string, init: RequestInit = {}, token?: string): Promise<ApiResult> {
  const res = await fetch(REMOTE + path, {
    ...init,
    headers: {
      "x-forwarded-for": TEST_IP,
      ...(init.headers as Record<string, string> | undefined),
      ...(token ? { authorization: `Bearer ${token}` } : {}),
    },
  });
  let body: unknown = null;
  try {
    body = await res.json();
  } catch {
    // endpoints that return empty bodies
  }
  return { status: res.status, body };
}

export function jsonInit(method: string, body: unknown): RequestInit {
  return { method, headers: { "content-type": "application/json" }, body: JSON.stringify(body) };
}

export interface Registration {
  email: string;
  username: string;
  password: string;
  recoveryKey: string;
  recoveryVerifierB64: string;
  accountKey: Uint8Array;
  publicKeyB64: string;
  payload: Record<string, unknown>;
}

let seq = 0;

// Builds a full registration (keys derived client-side, exactly like the CLI's
// session.Register): the account key is sealed under the recovery-key-derived
// wrap key; the server only ever sees ciphertext + a verifier.
export async function newRegistration(overrides: { email?: string; username?: string } = {}): Promise<Registration> {
  const n = `e2e${Date.now().toString(36)}${(seq++).toString(36)}`;
  const email = overrides.email ?? `${n}@test.local`;
  const username = overrides.username ?? n;
  const password = "password12345";

  const accountKey = randomBytes(32);
  const recoveryKey = generateRecoveryKey();
  const recoverySalt = randomBytes(16);
  const rcv = await deriveRecovery(recoveryKey, recoverySalt);
  const wrappedAccount = await seal(rcv.wrapKey, accountKey);
  const keypair = await x25519KeypairFromAccountKey(accountKey);

  return {
    email,
    username,
    password,
    recoveryKey,
    recoveryVerifierB64: b64encode(rcv.authKey),
    accountKey,
    publicKeyB64: b64encode(keypair.pubKey),
    payload: {
      email,
      username,
      password,
      recovery_salt_b64: b64encode(recoverySalt),
      recovery_verifier: b64encode(rcv.authKey),
      wrapped_account_key_b64: b64encode(wrappedAccount),
      public_key_b64: b64encode(keypair.pubKey),
    },
  };
}

export interface Account extends Registration {
  token: string;
  id: string;
}

// Registers and logs the account in, returning everything later tests need.
export async function registerUser(prefix = "e2e"): Promise<Account> {
  const reg = await newRegistration();
  const res = await api("/api/auth/register", jsonInit("POST", reg.payload));
  if (res.status !== 200) {
    throw new Error(`registerUser(${prefix}) failed: ${res.status} ${JSON.stringify(res.body)}`);
  }
  const token = (res.body as { access_token: string }).access_token;
  const me = await api("/api/me", {}, token);
  return { ...reg, token, id: (me.body as { id: string }).id };
}

export async function login(email: string, password: string): Promise<ApiResult> {
  return api("/api/auth/login", jsonInit("POST", { email, password }));
}