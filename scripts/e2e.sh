#!/usr/bin/env bash
# End-to-end test of the recovery-key model: log in with a password, unlock once
# per device with the recovery key, then everything syncs. Covers a second
# machine, unauthorized denial, conflict copies, forgotten-password recovery,
# device linking (join without the recovery key), and the zero-knowledge
# guarantee.
set -euo pipefail

SMUGGLE="${SMUGGLE:-/tmp/smuggle}"
REMOTE="${REMOTE:-http://localhost:8787}"
SERVER_DATA="${SERVER_DATA:-/Users/jamiedavies/Documents/Github/devbox/apps/web/.data}"
ROOT="$(mktemp -d /tmp/smuggle-e2e.XXXXXX)"
export SMUGGLE_REMOTE="$REMOTE"

A="$ROOT/A"; B="$ROOT/B"; D="$ROOT/D"
EMAIL="e2e-$$@test.local"; PASSWORD="password12345"
WSNAME="e2ews$$" # workspace slug (init takes <name> [dir]; must match ^[a-z0-9][a-z0-9-]*$)
SECRET="API_KEY=top-secret-do-not-leak-9f3a"
RK=""
pass=0; fail=0
ok()  { echo "  PASS: $1"; pass=$((pass+1)); }
bad() { echo "  FAIL: $1"; fail=$((fail+1)); }
# Each "machine" has its own keychain; RK is read at call time (set after step 1).
# SMUGGLE_USERNAME is needed because register prompts for one (no default).
asA() { SMUGGLE_KEYSTORE_DIR="$ROOT/ks-A" SMUGGLE_EMAIL="$EMAIL" SMUGGLE_PASSWORD="$PASSWORD" SMUGGLE_USERNAME="e2ea$$" "$SMUGGLE" "$@"; }
asB() { SMUGGLE_KEYSTORE_DIR="$ROOT/ks-B" SMUGGLE_EMAIL="$EMAIL" SMUGGLE_PASSWORD="$PASSWORD" SMUGGLE_RECOVERY_KEY="$RK" "$SMUGGLE" "$@"; }

echo "== 1. machine A: register (email+password) + init with a secret .env =="
OUT="$(asA login --register)"
echo "$OUT" | sed 's/^/    /'
RK="$(echo "$OUT" | grep 'SMGG-' | awk '{print $2}')"
[ -n "$RK" ] && ok "recovery key generated" || bad "no recovery key"
mkdir -p "$A/src"; printf '%s' "$SECRET" > "$A/.env"; printf 'package main\n' > "$A/src/main.go"
mkdir -p "$A/node_modules/x"; printf 'junk' > "$A/node_modules/x/i.js"
WSID="$(asA init "$WSNAME" "$A" | tee /dev/stderr | grep -o 'wsp_[a-f0-9]*' | head -1)"
[ -n "$WSID" ] && ok "workspace created ($WSID)" || bad "no workspace id"

echo "== 2. machine B: log in (password) + unlock once (recovery key) + clone =="
asB login | sed 's/^/    /'
asB unlock | sed 's/^/    /'
asB clone "$WSID" "$B" | sed 's/^/    /'
[ "$(cat "$B/.env" 2>/dev/null)" = "$SECRET" ] && ok ".env synced to B" || bad ".env missing/mismatch on B"
[ -f "$B/src/main.go" ] && ok "src/main.go synced to B" || bad "main.go missing on B"
[ ! -e "$B/node_modules" ] && ok "node_modules ignored" || bad "node_modules leaked"

echo "== 3. another account is denied =="
asC() { SMUGGLE_KEYSTORE_DIR="$ROOT/ks-C" SMUGGLE_EMAIL="intruder-$$@test.local" SMUGGLE_PASSWORD="password12345" SMUGGLE_USERNAME="e2ec$$" "$SMUGGLE" "$@"; }
asC login --register >/dev/null 2>&1
if asC clone "$WSID" "$ROOT/C" >/dev/null 2>&1; then bad "another account cloned the workspace"; else ok "another account denied"; fi

echo "== 4. edit on B propagates to A =="
printf 'package main // edited on B\n' > "$B/src/main.go"
asB sync -C "$B" >/dev/null
asA sync -C "$A" >/dev/null
grep -q 'edited on B' "$A/src/main.go" && ok "A received B's edit" || bad "A did not get B's edit"

echo "== 5. conflicting edit -> conflict copy =="
printf 'A-side\n' > "$A/notes.txt"; asA sync -C "$A" >/dev/null; asB sync -C "$B" >/dev/null
printf 'A wins\n' > "$A/notes.txt"; printf 'B loses\n' > "$B/notes.txt"
asA sync -C "$A" >/dev/null
asB sync -C "$B" | sed 's/^/    /'
[ "$(cat "$B/notes.txt")" = "A wins" ] && ok "remote wins on disk" || bad "remote did not win"
C="$(find "$B" -name 'notes (conflicted copy*' | head -1)"
[ -n "$C" ] && [ "$(cat "$C")" = "B loses" ] && ok "local edit kept as conflict copy" || bad "no conflict copy"

echo "== 6. forgot password -> recover with recovery key on a fresh machine =="
asD() { SMUGGLE_KEYSTORE_DIR="$ROOT/ks-D" SMUGGLE_EMAIL="$EMAIL" SMUGGLE_RECOVERY_KEY="$RK" SMUGGLE_NEW_PASSWORD="newpass98765" "$SMUGGLE" "$@"; }
asD recover | sed 's/^/    /'
asD clone "$WSID" "$D" | sed 's/^/    /'
[ "$(cat "$D/.env" 2>/dev/null)" = "$SECRET" ] && ok "recovered access and synced files" || bad "recovery did not restore access"
asE_new() { SMUGGLE_KEYSTORE_DIR="$ROOT/ks-E" SMUGGLE_EMAIL="$EMAIL" SMUGGLE_PASSWORD="newpass98765" "$SMUGGLE" "$@"; }
asE_old() { SMUGGLE_KEYSTORE_DIR="$ROOT/ks-E2" SMUGGLE_EMAIL="$EMAIL" SMUGGLE_PASSWORD="$PASSWORD" "$SMUGGLE" "$@"; }
asE_new login >/dev/null 2>&1 && ok "new password works" || bad "new password rejected"
if asE_old login >/dev/null 2>&1; then bad "old password still works after reset"; else ok "old password rejected after reset"; fi

echo "== 7. device link: a new device joins without typing the recovery key =="
# Machine F logs in with the (post-reset) password, then requests a device
# link. Machine A — already unlocked since registration — approves it. The
# recovery key is never used on F; the account key arrives sealed to F's
# one-off key, relayed (never read) by the server.
asF() { SMUGGLE_KEYSTORE_DIR="$ROOT/ks-F" SMUGGLE_EMAIL="$EMAIL" SMUGGLE_PASSWORD="newpass98765" "$SMUGGLE" "$@"; }
asF login >/dev/null 2>&1
( asF device link >"$ROOT/link.out" 2>&1 & )
for _ in $(seq 1 40); do grep -q "Verification code:" "$ROOT/link.out" 2>/dev/null && break; sleep 0.5; done
CODE="$(awk '/Verification code:/{print $3; exit}' "$ROOT/link.out")"
[ -n "$CODE" ] && ok "device link requested (verification code shown)" || bad "device link never showed a code"
printf 'y\n' | asA device approve >"$ROOT/approve.out" 2>&1
grep -q "Approved" "$ROOT/approve.out" && ok "already-unlocked device approved it" || bad "approve failed: $(tr '\n' ' ' <"$ROOT/approve.out")"
for _ in $(seq 1 40); do grep -q "Linked\." "$ROOT/link.out" 2>/dev/null && break; sleep 0.5; done
grep -q "Linked\." "$ROOT/link.out" && ok "new device linked without the recovery key" || bad "device link never completed"
asF clone "$WSID" "$ROOT/F" >/dev/null 2>&1
[ "$(cat "$ROOT/F/.env" 2>/dev/null)" = "$SECRET" ] && ok "linked machine synced files" || bad "linked machine could not sync"

echo "== 8. zero-knowledge: server stores no plaintext =="
grep -rqs -- "$SECRET" "$SERVER_DATA" && bad "PLAINTEXT secret in server storage!" || ok "secret never appears in server storage"
grep -rqs -- ".env" "$SERVER_DATA"/workspaces/*/manifests 2>/dev/null && bad "path '.env' in manifests" || ok "paths never appear in manifests"

echo
echo "== RESULT: $pass passed, $fail failed =="
rm -rf "$ROOT"
[ "$fail" -eq 0 ]
