// Simulates the browser register flow (using the real clientCrypto module) and
// hits the live register endpoint, so we can then verify the Go CLI can log into
// the resulting account. Run from server/: EMAIL=.. PASSWORD=.. node scripts/web-sim.mjs
import {
  deriveLoginWrap,
  deriveRecovery,
  generateRecoveryKey,
  randomBytes,
  seal,
  b64encode,
} from "../lib/clientCrypto.ts";

const remote = process.env.REMOTE || "http://localhost:8787";
const email = process.env.EMAIL;
const password = process.env.PASSWORD;

const loginSalt = randomBytes(16);
const { loginKey, wrapKey } = await deriveLoginWrap(password, loginSalt);
const accountKey = randomBytes(32);
const wrappedAccount = await seal(wrapKey, accountKey);

const rk = generateRecoveryKey();
const recoverySalt = randomBytes(16);
const rcv = await deriveRecovery(rk, recoverySalt);
const wrappedRcv = await seal(rcv.wrapKey, accountKey);

const res = await fetch(remote + "/api/auth/register", {
  method: "POST",
  headers: { "content-type": "application/json" },
  body: JSON.stringify({
    email,
    login_key: b64encode(loginKey),
    login_salt_b64: b64encode(loginSalt),
    wrapped_account_key_b64: b64encode(wrappedAccount),
    recovery_salt_b64: b64encode(recoverySalt),
    recovery_verifier: b64encode(rcv.authKey),
    wrapped_account_key_recovery_b64: b64encode(wrappedRcv),
  }),
});
console.log("browser-register status:", res.status);
process.exit(res.ok ? 0 : 1);
