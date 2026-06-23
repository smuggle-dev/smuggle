# Releasing the CLI

The `devbox` CLI is a single static Go binary distributed via GitHub Releases,
Homebrew, a curl installer, and `go install`. Releases are automated with
[GoReleaser](https://goreleaser.com).

## One-time setup

1. Create the release repo `github.com/devbox-dev/devbox` and a tap repo
   `github.com/devbox-dev/homebrew-tap`.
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
`checksums.txt`, creates the GitHub Release, and updates the Homebrew cask.

## Verifying locally (no publish)

```bash
goreleaser check                    # validate .goreleaser.yaml
goreleaser build --snapshot --clean # build all targets into ./dist
```

## Install channels for users

```bash
# Homebrew
brew install devbox-dev/tap/devbox

# curl installer (latest) — macOS / Linux
curl -fsSL https://raw.githubusercontent.com/devbox-dev/devbox/main/scripts/install.sh | sh

# PowerShell installer (latest) — Windows
irm https://raw.githubusercontent.com/devbox-dev/devbox/main/scripts/install.ps1 | iex

# Go users
go install github.com/devbox-dev/devbox/cmd/devbox@latest
```

An `npm i -g devbox` wrapper (postinstall fetches the matching binary) is a
planned addition since the target audience already has npm.
