# Background agent (auto-start)

Installing the CLI (brew/scoop/curl) never starts anything on its own. To have
devbox sync in the background and start at login, install the **agent**:

```bash
devbox login
devbox init ~/project        # registers the workspace
devbox service install       # starts now + at every login, watches ALL workspaces
devbox service status
devbox service uninstall
```

The agent runs `devbox daemon --all`: it watches **every registered workspace**
at once and re-scans the registry every ~10s, so new `devbox init`/`clone`
folders start syncing without a restart, and workspaces that aren't unlocked yet
are retried automatically.

## What it installs (per-user, runs as you)

| OS | Mechanism | Starts at login | Restarts on crash | Logs |
|----|-----------|:---:|:---:|------|
| macOS | launchd LaunchAgent `~/Library/LaunchAgents/dev.devbox.agent.plist` | ✓ (`RunAtLoad`) | ✓ (`KeepAlive`) | `~/Library/Logs/devbox/agent.log` |
| Linux | systemd user unit `~/.config/systemd/user/devbox-agent.service` | ✓ | ✓ (`Restart=always`) | `journalctl --user -u devbox-agent` |
| Windows | Task Scheduler logon task `devbox-agent` | ✓ (LogonTrigger) | ✓ (`RestartOnFailure`) | — |

All three run as the **logged-in user**, not as root/SYSTEM, so the agent can
reach your files and your credentials (keychain / Credential Manager). A
system-level daemon/Windows Service would run as a different identity and
couldn't — which is why we don't use one.

## The workspace registry

`init` and `clone` record the absolute workspace path in
`<user-config-dir>/devbox/workspaces.json` (e.g.
`~/Library/Application Support/devbox/` on macOS, `~/.config/devbox/` on Linux).
The agent watches exactly this set.

## Caveats / follow-ups

- **macOS keychain + unsigned binary.** A background launchd agent that reads
  the keychain may be blocked or prompt, because the binary isn't code-signed.
  The real fix is to codesign + notarize the release binary (see
  `docs/RELEASING.md`); until then, approving the keychain prompt once, or
  running the agent from a signed build, is needed for unattended sync.
- **Windows windowless.** The logon task runs hidden, but a console binary can
  still flash briefly; the clean fix is shipping a GUI-subsystem `devboxw.exe`
  (built with `-H windowsgui`) for the task to launch.
- **After a Homebrew upgrade** the binary path can change; re-run
  `devbox service install` to point the unit at the new path.
- **Windows install channels:** Homebrew is macOS/Linux only. On Windows install
  via Scoop/winget or the `.zip` from GitHub Releases, then `devbox service install`.
