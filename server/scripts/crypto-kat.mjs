// Known-answer test producer: uses the REAL browser crypto module to derive the
// recovery wrap key and wrap an account key from fixed inputs, emitting JSON for
// the Go test to verify. Proves the browser register flow (recovery-key wrapping)
// interoperates with the Go CLI's unlock.
//   node scripts/crypto-kat.mjs > /tmp/kat.json
import { deriveRecovery, seal, b64encode } from "../lib/clientCrypto.ts";

const recoveryKey = "DVBX-KAT0-KAT1-KAT2-KAT3-KAT4-KAT5-KAT6-KAT7";
const salt = new Uint8Array(16);
for (let i = 0; i < 16; i++) salt[i] = i;
const accountKey = new Uint8Array(32);
for (let i = 0; i < 32; i++) accountKey[i] = i + 16;

const { authKey, wrapKey } = await deriveRecovery(recoveryKey, salt);
const sealed = await seal(wrapKey, accountKey);

process.stdout.write(
  JSON.stringify({
    recovery_key: recoveryKey,
    salt_b64: b64encode(salt),
    account_key_b64: b64encode(accountKey),
    auth_key_b64: b64encode(authKey),
    wrap_key_b64: b64encode(wrapKey),
    sealed_b64: b64encode(sealed),
  }),
);
