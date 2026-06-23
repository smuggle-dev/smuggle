// Known-answer test producer: uses the REAL browser crypto module to derive keys
// and wrap an account key from fixed inputs, emitting JSON for the Go test to
// verify. Proves the browser and Go CLI crypto interoperate.
//   node scripts/crypto-kat.mjs > /tmp/kat.json
import { deriveLoginWrap, seal, b64encode } from "../lib/clientCrypto.ts";

const password = "kat-password-123";
const salt = new Uint8Array(16);
for (let i = 0; i < 16; i++) salt[i] = i;
const accountKey = new Uint8Array(32);
for (let i = 0; i < 32; i++) accountKey[i] = i + 16;

const { loginKey, wrapKey } = await deriveLoginWrap(password, salt);
const sealed = await seal(wrapKey, accountKey);

process.stdout.write(
  JSON.stringify({
    password,
    salt_b64: b64encode(salt),
    account_key_b64: b64encode(accountKey),
    login_key_b64: b64encode(loginKey),
    wrap_key_b64: b64encode(wrapKey),
    sealed_b64: b64encode(sealed),
  }),
);
