# Releasing the CLI

The `smuggle` CLI is a single static Go binary distributed via GitHub Releases,
Homebrew, a curl installer, and `go install`. Releases are automated with
[GoReleaser](https://goreleaser.com).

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
`checksums.txt`, creates the GitHub Release, and updates the Homebrew cask.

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
