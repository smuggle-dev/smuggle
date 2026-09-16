# Smuggle brand & UI guidelines (v1)

Live visual reference (color/type boards, component previews, the restyled
onboarding screens): https://claude.ai/artifact/4Nksh3x2vn7BZMkgZ1BzrC

This file is the durable, repo-local copy of the same decisions — read this
when writing CSS; open the artifact when you need to *see* it.

## Direction

A raccoon sneaking your files past everyone but you — playful mark, dead
serious cryptography. The UI should feel the same way: warm, confident, a
little mischievous, never precious about it.

- **Trustworthy first.** Zero-knowledge crypto is the entire pitch. Every
  screen should read as precise and calm — no dark patterns, no manufactured
  urgency.
- **Warm, not corporate.** The raccoon earns its keep: dry humor in empty
  states and success moments, never in error states or anything
  security-critical.
- **Built for developers.** Monospace where precision matters (keys, IDs,
  paths), generous whitespace, dark-mode-first — this audience lives in a
  terminal.

## Color

Moss green is the only color for primary actions and links — one accent per
screen keeps focus obvious. Lantern gold is reserved for things that deserve
a second look (the recovery key reveal, quota warnings, a device-link
fingerprint) — never for routine UI. Never pure black or pure white; every
neutral has a warm undertone.

Dark mode is the **primary** target, not a variant — design there first.

| Token | Light | Dark |
|---|---|---|
| Background | `#FAF8F3` | `#15140F` |
| Surface (cards) | `#F3F0E8` | `#1D1B15` |
| Border | `#E4DFD3` | `#38352A` |
| Text primary | `#201D19` | `#F3EFE4` |
| Text muted | `#6B6558` | `#A79E8C` |
| Moss (accent) | `#2F6E4E` | `#4EA37B` |
| Lantern gold | `#D98E2B` | `#E8A83D` |
| Error | `#B3432B` | `#E0674A` |

Text on a moss or gold fill: `#FFFFFF` on moss, `#15140F` on gold — both
verified ≥4.5:1.

## Typography

Three faces, one job each:

- **Space Grotesk** (weights 500/600/700) — headings, the wordmark. Anything
  that should feel like a decision.
- **IBM Plex Sans** (400/500/600) — everything you read.
- **IBM Plex Mono** (400/500) — anything copied character-for-character:
  recovery keys, workspace IDs, file paths.

Deliberately not Inter/Roboto/Arial — see `artifact-type/reference/craft.md`'s
note on avoiding default-AI-generated-UI typefaces.

| Role | Size/line-height | Family / weight |
|---|---|---|
| Display | 52/60 | Space Grotesk 600–700 |
| H2 | 32/40 | Space Grotesk 600 |
| H4 | 20/28 | Space Grotesk 600 |
| Body | 16/24 | IBM Plex Sans 400 |
| Small | 14/20 | IBM Plex Sans 400 |
| Mono | 15/24 | IBM Plex Mono 400 |

Never italic for UI copy — reserve it for the odd bit of raccoon commentary
in empty states.

**Electron note:** the artifact loads these via a Google Fonts `@import` for
portability. The real app should self-host the font files (`.woff2`) instead
— an Electron app should work offline, and a live CDN font request on every
launch is an unnecessary dependency.

## Spacing, radius, elevation

8px rhythm: `4` (icon gaps) · `8` (tight) · `16` (default gap) · `24`
(section gap) · `32` (card padding) · `48` (screen padding) · `64` (between
major blocks).

Radius gets more generous the more "contained" the element is, echoing the
rounded folder/ears in the mark:

| Radius | Use |
|---|---|
| `6px` (sm) | inputs, checkboxes |
| `10px` (md) | buttons, badges |
| `16px` (lg) | cards, panels |
| `24px` (xl) | recovery-key reveal, modals |

Elevation: flat (default surface, border only) → raised (`0 4px 16px
rgba(32,29,25,0.08)`, popovers/tooltips) → floating (`0 12px 32px
rgba(32,29,25,0.14)`, modals and the recovery-key reveal). Never combine a
border with a shadow except on modals — pick one per surface.

## Mascot & iconography

The raccoon is the app icon and a handful of moments worth a smile — **never**
persistent UI chrome.

**Where he appears:** empty workspace list, first-sync-complete, the macOS
Dock/tray icon (the one place he's permanent).

**Never:** the recovery-key screen, error/conflict states, the login form,
anywhere billing is discussed. Those moments need to read as competent, not
cute.

Everyday icons are plain two-color stroke work — 1.5–1.6px stroke, round
joins, 24px grid, no fill except the rare confirmed/success glyph in moss.
Same family as Feather/Lucide-style icons. Sync-status dots are filled
circles, 8px, in moss / gold / error — not the raccoon standing in for a
status icon.

## Components (see the artifact for rendered previews)

- **Buttons:** primary = moss fill, `#0B1F14` text (dark mode) / white
  (light mode), `10px` radius, `10px 18px` padding, 600 weight. Secondary =
  transparent with a `1px` border. Tertiary = text-only in moss.
- **Inputs:** `6px` radius, `1px` border; focus = `2px` moss ring, no
  default browser outline.
- **Recovery-key reveal:** `24px` radius, floating elevation, key rendered in
  IBM Plex Mono inside a gold-bordered box — this is the one screen gold is
  structural, not just an accent.
- **Sync-status pills:** pill-shaped, `1px` border, an 8px status dot (moss
  = idle/synced, gold = syncing, error-red = conflict) plus a label.

## Applying this

The Phase B onboarding screens (`apps/gui/src/renderer/src/screens/`) are
still on the original placeholder styling (system-ui, generic green
`#16a34a`/`#34c759`, no Space Grotesk/Plex). Restyling them to match this
system — with self-hosted fonts — is the next step before Phase C.
