# Listings — where Smuggle gets found

Permanent referral sources, per `docs/MARKETING.md` ("Listings" section).
Each entry lists the target, the paste-ready copy, the status, and how to
re-check it later. Update the status column whenever something ships or
dies — a stale listing table is worse than none.

| Target | Type | Status | Last checked |
|---|---|---|---|
| [alternative.to](https://alternative.to) | alternatives directory | **pending** (needs account login) | 2026-12-21 |
| [jaywcjlove/awesome-mac](https://github.com/jaywcjlove/awesome-mac) → Cloud Storage | awesome list (macOS) | **PR filed** 2026-12-21 | 2026-12-21 |
| [agarrharr/awesome-cli-apps](https://github.com/agarrharr/awesome-cli-apps) | awesome list (CLI) | pending (repo README unreachable via raw — verify before submitting) | 2026-12-21 |
| Homebrew tap `smuggle-dev/tap/smuggle` | package manager | not started (Phase D remainder) | 2026-12-21 |
| [selfh.st](https://selfh.st) | self-hosted directory | later — needs the Docker adapter | — |
| [opensourcealternative.to](https://opensourcealternative.to) | alternatives directory | later | — |

## alternative.to

Log in, add the product with:

- **Name:** Smuggle
- **URL:** https://smuggle.dev
- **Tagline:** Dropbox for developers, end-to-end encrypted.
- **Description:** Continuous, automatic, end-to-end-encrypted folder sync
  for code. No repos, no commits — a folder just stays mirrored across your
  machines, and secret files like `.env` are synced encrypted instead of
  gitignored, so a fresh machine is ready to run. The server stores only
  ciphertext: it never sees your files or even their paths.
- **Categories to claim:** Cloud Storage / File Sync; Developer Tools if
  offered. (Skip "Self-hosted" until the Docker adapter ships.)
- **Alternatives to list under:** Dropbox, Syncthing (different tradeoff —
  no always-on server), Google Drive.

## jaywcjlove/awesome-mac — Cloud Storage

Insert alphabetically (after Seafile) in the `## Cloud Storage` section:

```markdown
* [Smuggle](https://smuggle.dev) - End-to-end-encrypted folder sync for developers: no repos, no commits, and .env files sync encrypted. ![][OSS]
```

Entry format matches the section's existing lines (`![][OSS]` = open-source
badge, already defined in that README). PR body:

> Adding Smuggle — a macOS menu-bar app + CLI for end-to-end-encrypted
> folder sync aimed at developers. It fits Cloud Storage because that's
> the job it does (keep folders mirrored across machines, encrypted); the
> differentiator is that secrets like `.env` are synced rather than
> gitignored. Happy to adjust placement if Developer Utilities is a better
> home.

## agarrharr/awesome-cli-apps

Paste-ready entry for whichever section matches at submit time (the repo's
README wasn't reachable via raw.githubusercontent on either branch on
2026-12-21 — check the default branch in the browser first):

```markdown
- [Smuggle](https://smuggle.dev) - End-to-end-encrypted folder sync for developers; `smuggle init` a folder and it stays mirrored across machines, `.env` included.
```

## House rules

- Every listing points at `https://www.smuggle.dev` (the canonical host —
  see the devlog post about the apex redirect eating auth headers).
- No paid placements until organic referrals prove which pillar converts
  (`docs/MARKETING.md` → Anti-goals).
- After any listing goes live, note it here with a date and check
  referrers in analytics a month later.