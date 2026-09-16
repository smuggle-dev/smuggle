import Link from "next/link";

export const metadata = {
  title: ".smuggle config — smuggle docs",
  description: "Reference for the .smuggle workspace config file: every field, what it does, and how to edit it safely.",
};

export default function ConfigDocs() {
  return (
    <main className="container">
      <p className="muted" style={{ marginBottom: "0.5rem" }}>
        <Link href="/docs">Docs</Link> / .smuggle config
      </p>
      <h1>The .smuggle config file</h1>
      <p>
        Every workspace has a single <code>.smuggle</code> file at its root, written by{" "}
        <code>smuggle init</code>/<code>smuggle clone</code> and read on every sync. It&rsquo;s plain{" "}
        <a href="https://toml.io" target="_blank" rel="noreferrer">
          TOML
        </a>
        , safe to open in a text editor — the generated file itself explains each field with comments, this page
        just goes a bit deeper.
      </p>

      <div className="card" style={{ marginTop: "1.5rem" }}>
        <h3 style={{ marginTop: 0 }}>What you can safely edit</h3>
        <p>
          Everything except <code>workspace_id</code> and <code>remote</code>, which identify this workspace to the
          server. Changing either turns this directory into (or breaks the link to) a different workspace — smuggle
          won&rsquo;t stop you, but it&rsquo;s almost never what you meant to do.
        </p>
      </div>

      <h2 style={{ marginTop: "2rem" }}>Fields</h2>

      <h3>
        <code>workspace_id</code> <span className="muted">string, generated</span>
      </h3>
      <p>The server-assigned id for this workspace (e.g. <code>wsp_a1b2c3d4</code>). Don&rsquo;t hand-edit this.</p>

      <h3>
        <code>name</code> <span className="muted">string, optional</span>
      </h3>
      <p>
        The human-readable name shown in the desktop app. Set automatically when you <code>init</code> a workspace,
        or when you <code>clone</code> one by <code>owner/name</code> slug. Cloning by raw workspace ID instead
        leaves this empty — smuggle doesn&rsquo;t do a separate lookup just to fill it in.
      </p>

      <h3>
        <code>remote</code> <span className="muted">string, generated</span>
      </h3>
      <p>The backend this workspace syncs against. Don&rsquo;t hand-edit this either, for the same reason as above.</p>

      <h3>
        <code>ignore</code> <span className="muted">array of strings, default <code>[]</code></span>
      </h3>
      <p>
        Patterns for files and folders smuggle should never sync, in <code>.gitignore</code> syntax. These apply{" "}
        <strong>on top of</strong> the built-in defaults, so you never need to repeat them:
      </p>
      <pre className="codeblock">
        <code>{`.git/
node_modules/
dist/
build/
*.log`}</code>
      </pre>
      <p>
        Notably absent: <code>.env</code>. Unlike git, smuggle syncs secret files by default (encrypted) instead of
        ignoring them — that&rsquo;s the actual point of the tool. Add your own patterns to <code>ignore</code> for
        anything else you don&rsquo;t want tracked at all, on any device.
      </p>

      <h3>
        <code>local_only</code> <span className="muted">array of strings, default <code>[]</code></span>
      </h3>
      <p>
        Patterns for files that stay on <strong>this device only</strong>: tracked locally, never uploaded, and
        never deleted here if the same path is removed on another device. Different from <code>ignore</code> —
        local-only files are still tracked, just not synced. Useful for machine-specific overrides, e.g. a{" "}
        <code>secrets.local.env</code> you deliberately don&rsquo;t want following you to another machine.
      </p>

      <h3>
        <code>[sync]</code> <span className="muted">table</span>
      </h3>
      <p>
        <code>debounce_ms</code> <span className="muted">(int, default 500)</span> — milliseconds to wait after the
        last local file change before syncing. Batches rapid edits (a build writing many files at once, a large
        find-and-replace) into one sync instead of one per file. Raise it for a noisier workspace; lower it if you
        want changes to propagate faster and don&rsquo;t mind more frequent syncs.
      </p>

      <h2 style={{ marginTop: "2rem" }}>Full example</h2>
      <pre className="codeblock">
        <code>{`workspace_id = "wsp_a1b2c3d4"
name = "api-server"
remote = "https://smuggle.dev"

ignore = ["*.tmp", "coverage/"]
local_only = ["secrets.local.env"]

[sync]
debounce_ms = 500`}</code>
      </pre>
    </main>
  );
}
