// Browser-side end-to-end crypto. Runs in the user's browser so the password is
// turned into keys locally and never sent to the server. It MUST match the Go
// CLI (apps/cli/internal/crypto) byte-for-byte so a wrapped key created here opens in
// the CLI and vice versa:
//
//   - Argon2id: time=1, memory=64MiB, parallelism=4, 32-byte output
//   - HKDF-SHA256 with empty salt and the same info strings
//   - AES-256-GCM (12-byte nonce prepended) for wrapping keys
//
// (File contents are encrypted only by the CLI with XChaCha20, which the browser
// never needs.)
"use client";

import { argon2id } from "hash-wasm";
import { x25519 } from "@noble/curves/ed25519";

const KEY_LEN = 32;
const subtle = () => globalThis.crypto.subtle;
// WebCrypto's BufferSource typing conflicts with TS 5.7's generic Uint8Array;
// these are always ArrayBuffer-backed, so the cast is safe.
const buf = (u: Uint8Array): BufferSource => u as unknown as BufferSource;

export function b64encode(b: Uint8Array): string {
  let s = "";
  for (const byte of b) s += String.fromCharCode(byte);
  return btoa(s);
}
export function b64decode(s: string): Uint8Array {
  const bin = atob(s);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

export function randomBytes(n: number): Uint8Array {
  const b = new Uint8Array(n);
  globalThis.crypto.getRandomValues(b);
  return b;
}

async function argon2Master(password: string, salt: Uint8Array): Promise<Uint8Array> {
  return argon2id({
    password,
    salt,
    parallelism: 4,
    iterations: 1,
    memorySize: 65536, // KiB = 64 MiB
    hashLength: KEY_LEN,
    outputType: "binary",
  });
}

async function hkdf(ikm: Uint8Array, info: string): Promise<Uint8Array> {
  const key = await subtle().importKey("raw", buf(ikm), "HKDF", false, ["deriveBits"]);
  const bits = await subtle().deriveBits(
    { name: "HKDF", hash: "SHA-256", salt: buf(new Uint8Array(0)), info: buf(new TextEncoder().encode(info)) },
    key,
    KEY_LEN * 8,
  );
  return new Uint8Array(bits);
}

// DeriveRecovery mirrors crypto.DeriveRecovery (recovery key is normalized).
export async function deriveRecovery(recoveryKey: string, salt: Uint8Array) {
  const norm = recoveryKey.toUpperCase().replace(/-/g, "").replace(/\s/g, "").replace(/^SMGG/, "");
  const master = await argon2Master(norm, salt);
  return {
    authKey: await hkdf(master, "smuggle-rcv-auth-v1"),
    wrapKey: await hkdf(master, "smuggle-rcv-wrap-v1"),
  };
}

// seal/open: AES-256-GCM with a prepended 12-byte nonce. Matches Go Seal/Open.
export async function seal(key: Uint8Array, plaintext: Uint8Array): Promise<Uint8Array> {
  const k = await subtle().importKey("raw", buf(key), "AES-GCM", false, ["encrypt"]);
  const nonce = randomBytes(12);
  const ct = new Uint8Array(await subtle().encrypt({ name: "AES-GCM", iv: buf(nonce) }, k, buf(plaintext)));
  const out = new Uint8Array(nonce.length + ct.length);
  out.set(nonce, 0);
  out.set(ct, nonce.length);
  return out;
}
export async function open(key: Uint8Array, blob: Uint8Array): Promise<Uint8Array> {
  const k = await subtle().importKey("raw", buf(key), "AES-GCM", false, ["decrypt"]);
  const nonce = blob.subarray(0, 12);
  const ct = blob.subarray(12);
  const pt = await subtle().decrypt({ name: "AES-GCM", iv: buf(nonce) }, k, buf(ct));
  return new Uint8Array(pt);
}

// x25519KeypairFromAccountKey mirrors the Go CLI: HKDF(accountKey, "smuggle-x25519-v1")
// as the private scalar, then derive the public key.
export async function x25519KeypairFromAccountKey(
  accountKey: Uint8Array,
): Promise<{ pubKey: Uint8Array; privKey: Uint8Array }> {
  const privKey = await hkdf(accountKey, "smuggle-x25519-v1");
  const pubKey = x25519.getPublicKey(privKey);
  return { pubKey, privKey };
}

// sealForRecipient encrypts plaintext for a recipient's X25519 public key (ECIES).
// Output: ephemeralPub(32) || AES-256-GCM-sealed(plaintext).
// Matches the Go crypto.SealForRecipient.
export async function sealForRecipient(
  recipientPubKey: Uint8Array,
  plaintext: Uint8Array,
): Promise<Uint8Array> {
  const ephPrivKey = randomBytes(32);
  const ephPubKey = x25519.getPublicKey(ephPrivKey);
  const shared = x25519.getSharedSecret(ephPrivKey, recipientPubKey);
  const wrapKey = await hkdf(shared, "smuggle-invite-v1");
  const sealed = await seal(wrapKey, plaintext);
  const out = new Uint8Array(ephPubKey.length + sealed.length);
  out.set(ephPubKey);
  out.set(sealed, ephPubKey.length);
  return out;
}

// Recovery key generation, mirroring the Go format (SMGG-XXXX-... Crockford b32).
const RK_ALPHABET = "0123456789ABCDEFGHJKMNPQRSTVWXYZ";
export function generateRecoveryKey(): string {
  const raw = randomBytes(32); // 256-bit — the sole secret protecting the account key
  // base32 (Crockford) without padding
  let bits = 0;
  let value = 0;
  let enc = "";
  for (const byte of raw) {
    value = (value << 8) | byte;
    bits += 8;
    while (bits >= 5) {
      enc += RK_ALPHABET[(value >>> (bits - 5)) & 31];
      bits -= 5;
    }
  }
  if (bits > 0) enc += RK_ALPHABET[(value << (5 - bits)) & 31];
  const groups = ["SMGG"];
  for (let i = 0; i < enc.length; i += 4) groups.push(enc.slice(i, i + 4));
  return groups.join("-");
}
