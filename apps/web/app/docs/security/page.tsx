import Link from "next/link";

export const metadata = {
  title: "Security model — smuggle",
};

export default function SecurityModel() {
  return (
    <main className="container" style={{ maxWidth: 720 }}>
      <p style={{ marginTop: "2rem" }}>
        <Link href="/docs" className="muted">
          &larr; Docs
        </Link>
      </p>
      <h1 style={{ marginTop: "0.5rem" }}>Security model</h1>
      <p className="muted">What the server can and cannot see, and what each secret in the system protects.</p>

      <div className="faq-item">
        <h3>Zero-knowledge, concretely</h3>
        <p>
          All encryption happens on your devices. The server stores, per account: an Argon2id salt, a scrypt hash of
          your password (normal auth only), a verifier proving you hold the recovery key, and the account key
          <em> wrapped</em> (encrypted) under keys derived from the recovery key. Per workspace: ciphertext blobs and
          an encrypted manifest. No plaintext file contents, no file names, no directory paths. A full server
          compromise exposes ciphertext and metadata that the ciphertext already hides — including paths, which never
          appear in manifests.
        </p>
      </div>

      <div className="faq-item">
        <h3>The key hierarchy</h3>
        <p>
          Your <strong>password</strong> only logs you in — it is not an encryption key, so changing it (or a weak
          one) never exposes or re-encrypts files. Your <strong>recovery key</strong> (256-bit) wraps the account
          key; it unlocks decryption on any device and resets your password. The <strong>account key</strong> seals
          workspace data keys; workspace <strong>data keys</strong> encrypt file blobs. Device linking hands the
          account key between devices over a channel the server only relays, sealed to a one-off key and confirmed by
          a human-verified fingerprint.
        </p>
      </div>

      <div className="faq-item">
        <h3>Teams and revocation</h3>
        <p>
          Invites wrap the workspace data key with ECIES against the member&rsquo;s X25519 public key, so the server
          never sees it. Revoking a member removes their wrapped copy — but because the data key itself doesn&rsquo;t
          rotate on revoke, a revoked member who kept their copy can still decrypt <em>old</em> data until the
          workspace key is rotated. That tradeoff is documented, not hidden: rotating means re-encrypting every blob.
        </p>
      </div>

      <div className="faq-item">
        <h3>Local attack surface</h3>
        <p>
          The daemon&rsquo;s control socket is a Unix domain socket at mode 0600 — filesystem-permissioned, not
          reachable by other local processes or browser tabs. The desktop app talks to it over that socket; the
          billing screen talks to the API directly with a cached bearer token, because the token is not crypto
          material. Keychain/keystore entries are labelled so access prompts are readable, not blank.
        </p>
      </div>

      <div className="faq-item">
        <h3>Server-side abuse controls</h3>
        <p>
          Registration, login, recovery, and blob uploads are rate-limited per IP (fixed windows, with
          Retry-After); storage quota is enforced on upload in ciphertext bytes. Rate-limit counters are
          per-instance on serverless today; a shared counter store is the noted upgrade path.
        </p>
      </div>
    </main>
  );
}