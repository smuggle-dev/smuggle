# Releasing the CLI

The `smuggle` CLI is a single static Go binary distributed via GitHub Releases,
Homebrew, a curl installer, and `go install`. Releases are automated with
[GoReleaser](https://goreleaser.com).

**Two repos:** development happens in `FragAverage/devbox` (private); releases
publish to `smuggle-dev/smuggle` (public — the site, tap, and listings point
there). `.github/workflows/mirror.yml` force-pushes main + tags to the public
repo on every push, over an SSH deploy key (`MIRROR_SSH_KEY` secret) — the
`GORELEASER_TOKEN` PAT lacks the `workflow` scope, so it cannot push commits
that touch `.github/workflows/*`.

## One-time setup

1. Create the release repo `github.com/smuggle-dev/smuggle` and a tap repo
   `github.com/smuggle-dev/homebrew-tap`.
2. Create a GitHub token with `contents:write` on both repos; expose it to CI as
   `GITHUB_TOKEN` (and `HOMEBREW_TAP_GITHUB_TOKEN` if the tap is a separate repo).
3. (Recommended) Get an Apple **Developer ID** and add codesigning +
   notarization so macOS users don't hit Gatekeeper. Until then the Homebrew
   cask strips the quarantine xattr on install as a stopgap.

## Cutting a release

```bash
git tag -a v0.2.0 -m "v0.2.0"
git push origin v0.2.0
goreleaser release --clean          # needs GITHUB_TOKEN
```

This cross-compiles darwin/linux/windows × amd64/arm64, generates
`checksums.txt`, creates the GitHub Release, updates the Homebrew cask, and
(attached to the same release) publishes the desktop app: `Smuggle-<v>.dmg`,
`Smuggle-<v>-mac.zip`, and `latest-mac.yml` — the three things
`electron-updater` needs to auto-update a packaged install.

## The desktop app

CI builds the Electron app **before** GoReleaser so the universal-binary hook
can swap it into the macOS tarball — the cask's `app "Smuggle.app"` then
installs the shipped product, not the systray bundle. The CLI binary the
cask puts on PATH comes from the same tarball.

Two rules that keep the update story honest:

1. **`apps/gui/package.json`'s version must equal the tag.** electron-builder
   names its artifacts from it; a mismatch means `latest-mac.yml` points at
   files that don't exist on the release.
2. **CI signs with no Developer ID yet** (no cert in secrets), so release
   builds are unsigned and unnotarized; the cask strips the quarantine xattr
   as a stopgap. When the cert lands, add `APPLE_ID`,
   `APPLE_APP_SPECIFIC_PASSWORD`, and `APPLE_TEAM_ID` as repository secrets —
   electron-builder picks them up and notarizes automatically.

## Verifying locally (no publish)

```bash
goreleaser check                    # validate .goreleaser.yaml
goreleaser build --snapshot --clean # build all targets into ./dist
```

## Install channels for users

```bash
# Homebrew
brew install smuggle-dev/tap/smuggle

# curl installer (latest) — macOS / Linux
curl -fsSL https://raw.githubusercontent.com/smuggle-dev/smuggle/main/scripts/install.sh | sh

# PowerShell installer (latest) — Windows
irm https://raw.githubusercontent.com/smuggle-dev/smuggle/main/scripts/install.ps1 | iex

# Go users
go install github.com/smuggle-dev/smuggle/cmd/smuggle@latest
```

An `npm i -g smuggle` wrapper (postinstall fetches the matching binary) is a
planned addition since the target audience already has npm.
