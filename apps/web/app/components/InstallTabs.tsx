"use client";

import { useEffect, useState } from "react";

type OS = "unix" | "windows";

const INSTALL: Record<OS, string> = {
  unix: `# Homebrew (macOS / Linux)
brew install smuggle-dev/tap/smuggle

# On macOS this also installs the Smuggle menu-bar app
# to /Applications — launch "Smuggle" from Spotlight.

# …or the install script
curl -fsSL https://raw.githubusercontent.com/smuggle-dev/smuggle/main/scripts/install.sh | sh`,
  windows: `# Scoop (https://scoop.sh) — installs the smuggle CLI + the tray app
scoop bucket add smuggle https://github.com/smuggle-dev/scoop-bucket
scoop install smuggle

# Then search "Smuggle" in the Start menu to launch the tray.
# Prefer not to use Scoop? Grab the .zip from the Releases page:
#   https://github.com/smuggle-dev/smuggle/releases`,
};

const USAGE = `smuggle login --register   # create an account (shows your recovery key)
smuggle init .             # sync the current folder
smuggle unlock             # on a new device: paste your recovery key once
smuggle service install    # run in the background, auto-start at login`;

export default function InstallTabs() {
  const [os, setOs] = useState<OS>("unix");

  // Default the tab to the visitor's OS.
  useEffect(() => {
    const ua = navigator.userAgent || "";
    if (/Windows/i.test(ua)) setOs("windows");
  }, []);

  const tab = (id: OS, label: string) => (
    <button
      key={id}
      onClick={() => setOs(id)}
      style={{
        padding: "0.45rem 0.9rem",
        borderRadius: 8,
        border: "1px solid var(--border)",
        background: os === id ? "var(--accent)" : "transparent",
        color: os === id ? "#04150e" : "var(--text)",
        fontWeight: 700,
        fontFamily: "inherit",
        cursor: "pointer",
        fontSize: "0.85rem",
      }}
    >
      {label}
    </button>
  );

  return (
    <section style={{ marginTop: "3rem" }}>
      <h2 style={{ fontSize: "1.1rem" }}>Get Smuggle</h2>
      <div style={{ display: "flex", gap: "0.5rem", marginBottom: "0.75rem" }}>
        {tab("unix", "macOS / Linux")}
        {tab("windows", "Windows")}
      </div>
      <CodeBlock text={INSTALL[os]} />
      <p className="muted" style={{ margin: "1.25rem 0 0.5rem", fontSize: "0.9rem" }}>
        {os === "unix"
          ? "On macOS, launch Smuggle from Spotlight — register, unlock, and manage workspaces from there."
          : "Launch Smuggle from the Start menu — register, unlock, and manage workspaces from there."}
      </p>
      <details style={{ marginTop: "1.25rem" }}>
        <summary style={{ cursor: "pointer", fontSize: "0.9rem", color: "var(--muted)" }}>
          Prefer the command line? (scripting, CI, headless machines)
        </summary>
        <div style={{ marginTop: "0.75rem" }}>
          <CodeBlock text={USAGE} />
        </div>
      </details>
    </section>
  );
}

function CodeBlock({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);
  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      /* clipboard may be unavailable; ignore */
    }
  }
  return (
    <div style={{ position: "relative" }}>
      <button
        onClick={copy}
        style={{
          position: "absolute",
          top: 8,
          right: 8,
          padding: "0.25rem 0.6rem",
          borderRadius: 6,
          border: "1px solid var(--border)",
          background: "var(--panel)",
          color: "var(--muted)",
          fontFamily: "inherit",
          fontSize: "0.75rem",
          cursor: "pointer",
        }}
      >
        {copied ? "copied" : "copy"}
      </button>
      <pre className="codeblock" style={{ margin: 0 }}>
        <code>{text}</code>
      </pre>
    </div>
  );
}
