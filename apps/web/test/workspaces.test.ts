// Workspace surface: lifecycle, slug resolution, member authorization
// (owner vs member vs stranger), manifest versioning, blob round-trip and
// quota accounting. This is the "credibility floor" from docs/ROADMAP.md —
// for a zero-knowledge product, the authorization checks ARE the product.
import { describe, expect, it } from "vitest";
import { b64encode, randomBytes, sealForRecipient } from "../lib/clientCrypto";
import { api, jsonInit, registerUser } from "./helpers";

async function createWorkspace(token: string, name: string) {
  return api(
    "/api/workspaces",
    jsonInit("POST", { name, wrapped_data_key_b64: b64encode(randomBytes(32)) }),
    token,
  );
}

describe("workspaces: lifecycle", () => {
  it("creates, lists, and validates workspaces", async () => {
    const a = await registerUser("wslife");

    const created = await createWorkspace(a.token, "proj-one");
    expect(created.status).toBe(200);
    const wsId = (created.body as { workspace_id: string }).workspace_id;
    expect(wsId).toMatch(/^wsp_[a-f0-9]+$/);

    const listed = await api("/api/workspaces", {}, a.token);
    expect(listed.status).toBe(200);
    expect((listed.body as { workspaces: { id: string }[] }).workspaces.map((w) => w.id)).toContain(wsId);

    // A different account's list doesn't contain it.
    const b = await registerUser("wslife");
    const bListed = await api("/api/workspaces", {}, b.token);
    expect((bListed.body as { workspaces: { id: string }[] }).workspaces.map((w) => w.id)).not.toContain(wsId);

    // Validation.
    const badName = await createWorkspace(a.token, "Not Valid!");
    expect(badName.status).toBe(400);
    const noKey = await api("/api/workspaces", jsonInit("POST", { name: "proj-two" }), a.token);
    expect(noKey.status).toBe(400);
    const dup = await createWorkspace(a.token, "proj-one");
    expect(dup.status).toBe(409);

    // Unauthenticated.
    const anon = await api("/api/workspaces");
    expect(anon.status).toBe(401);
  });
});

describe("workspaces: member authorization", () => {
  it("hides workspaces from strangers, grants members ECIES-wrapped key access, and revokes", async () => {
    const owner = await registerUser("wsauth-o");
    const created = await createWorkspace(owner.token, "shared-proj");
    const wsId = (created.body as { workspace_id: string }).workspace_id;

    const slug = (username: string) => `/api/users/${username}/workspaces/shared-proj`;

    // Stranger: 404 (not 403 — no existence leak).
    const stranger = await registerUser("wsauth-s");
    const strangerRes = await api(slug(owner.username), {}, stranger.token);
    expect(strangerRes.status).toBe(404);

    // Owner resolves their own slug.
    const ownerRes = await api(slug(owner.username), {}, owner.token);
    expect(ownerRes.status).toBe(200);
    expect((ownerRes.body as { workspace_id: string }).workspace_id).toBe(wsId);

    // Owner invites the stranger as a member, sealing the data key to the
    // member's X25519 public key (real ECIES, same as the CLI does).
    const inv = await api(
      `/api/workspaces/${wsId}/members`,
      jsonInit("POST", {
        user_id: stranger.id,
        wrapped_data_key_b64: b64encode(
          await sealForRecipient(
            // The stranger's public key came from their registration.
            Uint8Array.from(atob(stranger.publicKeyB64), (c) => c.charCodeAt(0)),
            randomBytes(32),
          ),
        ),
        role: "member",
      }),
      owner.token,
    );
    expect(inv.status).toBe(200);

    // The member can now resolve the slug and fetch their wrapped data key.
    const memberRes = await api(slug(owner.username), {}, stranger.token);
    expect(memberRes.status).toBe(200);
    const myKey = await api(`/api/workspaces/${wsId}/members/me`, {}, stranger.token);
    expect(myKey.status).toBe(200);
    expect((myKey.body as { wrapped_data_key_b64: string }).wrapped_data_key_b64).toBeTruthy();

    // Member management itself is owner-only.
    const memberLists = await api(`/api/workspaces/${wsId}/members`, {}, stranger.token);
    expect(memberLists.status).toBe(401);
    const ownerLists = await api(`/api/workspaces/${wsId}/members`, {}, owner.token);
    expect(ownerLists.status).toBe(200);
    expect(
      (ownerLists.body as { members: { username: string }[] }).members.map((m) => m.username),
    ).toContain(stranger.username);

    // Revoke: the member drops back to 404.
    const revoked = await api(`/api/workspaces/${wsId}/members/${stranger.id}`, { method: "DELETE" }, owner.token);
    expect(revoked.status).toBe(200);
    const afterRevoke = await api(slug(owner.username), {}, stranger.token);
    expect(afterRevoke.status).toBe(404);
    const noKeyAfter = await api(`/api/workspaces/${wsId}/members/me`, {}, stranger.token);
    expect(noKeyAfter.status).toBe(403);
  });
});

describe("workspaces: manifests, blobs, quota", () => {
  it("versions manifests and rejects stale parents", async () => {
    const a = await registerUser("wsman");
    const created = await createWorkspace(a.token, "manifest-proj");
    const wsId = (created.body as { workspace_id: string }).workspace_id;

    // No manifest yet.
    const empty = await api(`/api/workspaces/${wsId}/manifest`, {}, a.token);
    expect(empty.status).toBe(404);

    const v1 = await api(
      `/api/workspaces/${wsId}/manifest`,
      jsonInit("POST", { parent_version: 0, data_b64: b64encode(randomBytes(64)) }),
      a.token,
    );
    expect(v1.status).toBe(200);
    expect((v1.body as { version: number }).version).toBe(1);

    // Stale parent (0 again, when latest is 1) conflicts.
    const stale = await api(
      `/api/workspaces/${wsId}/manifest`,
      jsonInit("POST", { parent_version: 0, data_b64: b64encode(randomBytes(64)) }),
      a.token,
    );
    expect(stale.status).toBe(409);

    const latest = await api(`/api/workspaces/${wsId}/manifest`, {}, a.token);
    expect((latest.body as { version: number }).version).toBe(1);

    // Stranger is unauthorized.
    const b = await registerUser("wsman");
    const strangerGet = await api(`/api/workspaces/${wsId}/manifest`, {}, b.token);
    expect(strangerGet.status).toBe(401);
  });

  it("round-trips blobs, enforces access control, and accounts quota without double-counting", async () => {
    const a = await registerUser("wsblob");
    const created = await createWorkspace(a.token, "blob-proj");
    const wsId = (created.body as { workspace_id: string }).workspace_id;

    // Distinct from e2e.sh's secret on purpose: this test talks to the blob
  // route directly (the wire format), and encryption happens client-side in
  // the real flow — so these bytes land in server storage as plaintext by
  // design. e2e.sh's zero-knowledge grep shares this data dir in e2e-all.
  const secret = new TextEncoder().encode("API_KEY=blob-layer-roundtrip-test-4f8a");
    const blobId = "a1".repeat(16); // valid content-addressed hex id

    const put = await api(`/api/workspaces/${wsId}/blobs/${blobId}`, { method: "PUT", body: secret }, a.token);
    expect(put.status).toBe(200);

    // Blob GET returns raw octet-stream bytes, not JSON — fetch directly.
    const getRes = await fetch(`${process.env.E2E_REMOTE || "http://localhost:8787"}/api/workspaces/${wsId}/blobs/${blobId}`, {
      headers: { authorization: `Bearer ${a.token}` },
    });
    expect(getRes.status).toBe(200);
    expect(getRes.headers.get("content-type")).toBe("application/octet-stream");
    const got = new TextDecoder().decode(await getRes.arrayBuffer());
    expect(got).toBe("API_KEY=blob-layer-roundtrip-test-4f8a");

    // The quota reflects the stored bytes.
    const me = await api("/api/me", {}, a.token);
    const used = (me.body as { used_bytes: number }).used_bytes;
    expect(used).toBeGreaterThanOrEqual(secret.byteLength);

    // Re-storing the same blob id is an idempotent overwrite: no double count.
    const usedBefore = used;
    await api(`/api/workspaces/${wsId}/blobs/${blobId}`, { method: "PUT", body: secret }, a.token);
    const me2 = await api("/api/me", {}, a.token);
    expect((me2.body as { used_bytes: number }).used_bytes).toBe(usedBefore);

    // A stranger can't read (or write) the blob.
    const b = await registerUser("wsblob");
    const strangerGet = await api(`/api/workspaces/${wsId}/blobs/${blobId}`, {}, b.token);
    expect(strangerGet.status).toBe(401);
    const strangerPut = await api(
      `/api/workspaces/${wsId}/blobs/${"b2".repeat(16)}`,
      { method: "PUT", body: secret },
      b.token,
    );
    expect(strangerPut.status).toBe(401);

    // Invalid blob id is rejected.
    const badId = await api(`/api/workspaces/${wsId}/blobs/NOT-HEX!`, { method: "PUT", body: secret }, a.token);
    expect(badId.status).toBe(400);
  });
});