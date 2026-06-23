#!/usr/bin/env bash
# End-to-end test of the password-derived flow: a second machine syncs using ONLY
# the account password (no recovery key), unauthorized accounts are denied,
# conflicts make conflict-copies, the recovery key resets a forgotten password,
# and the server never stores plaintext.
set -euo pipefail

DEVBOX="${DEVBOX:-/tmp/devbox}"
REMOTE="${REMOTE:-http://localhost:8787}"
SERVER_DATA="${SERVER_DATA:-/Users/jamiedavies/Documents/Github/devbox/server/.data}"
ROOT="$(mktemp -d /tmp/devbox-e2e.XXXXXX)"
export DEVBOX_REMOTE="$REMOTE"

A="$ROOT/A"; B="$ROOT/B"; D="$ROOT/D"
EMAIL="e2e-$$@test.local"; PASSWORD="password12345"
SECRET="API_KEY=top-secret-do-not-leak-9f3a"
pass=0; fail=0
ok()  { echo "  PASS: $1"; pass=$((pass+1)); }
bad() { echo "  FAIL: $1"; fail=$((fail+1)); }
# Each "machine" gets its own keychain (file backend) + login env.
asA() { DEVBOX_KEYSTORE_DIR="$ROOT/ks-A" DEVBOX_EMAIL="$EMAIL" DEVBOX_PASSWORD="$PASSWORD" "$DEVBOX" "$@"; }
asB() { DEVBOX_KEYSTORE_DIR="$ROOT/ks-B" DEVBOX_EMAIL="$EMAIL" DEVBOX_PASSWORD="$PASSWORD" "$DEVBOX" "$@"; }

echo "== 1. machine A: register (password) + init with a secret .env =="
OUT="$(asA login --register)"
echo "$OUT" | sed 's/^/    /'
RK="$(echo "$OUT" | grep 'DVBX-' | awk '{print $2}')"
[ -n "$RK" ] && ok "recovery key generated ($RK)" || bad "no recovery key"
mkdir -p "$A/src"; printf '%s' "$SECRET" > "$A/.env"; printf 'package main\n' > "$A/src/main.go"
mkdir -p "$A/node_modules/x"; printf 'junk' > "$A/node_modules/x/i.js"
WSID="$(asA init "$A" | tee /dev/stderr | grep 'Initialized workspace' | awk '{print $3}')"
[ -n "$WSID" ] && ok "workspace created ($WSID)" || bad "no workspace id"

echo "== 2. machine B: log in with PASSWORD ONLY (no recovery key) + clone =="
asB login | sed 's/^/    /'
asB clone "$WSID" "$B" | sed 's/^/    /'
[ "$(cat "$B/.env" 2>/dev/null)" = "$SECRET" ] && ok ".env synced to B with only a password" || bad ".env missing/mismatch on B"
[ -f "$B/src/main.go" ] && ok "src/main.go synced to B" || bad "main.go missing on B"
[ ! -e "$B/node_modules" ] && ok "node_modules ignored" || bad "node_modules leaked"

echo "== 3. another account is denied =="
asC() { DEVBOX_KEYSTORE_DIR="$ROOT/ks-C" DEVBOX_EMAIL="intruder-$$@test.local" DEVBOX_PASSWORD="password12345" "$DEVBOX" "$@"; }
asC login --register >/dev/null 2>&1
if asC clone "$WSID" "$ROOT/C" >/dev/null 2>&1; then bad "another account cloned the workspace"; else ok "another account denied (ownership enforced)"; fi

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
# Machine D has an empty keychain and uses the recovery key + a NEW password.
asD() { DEVBOX_KEYSTORE_DIR="$ROOT/ks-D" DEVBOX_EMAIL="$EMAIL" DEVBOX_RECOVERY_KEY="$RK" DEVBOX_NEW_PASSWORD="newpass98765" "$DEVBOX" "$@"; }
asD recover | sed 's/^/    /'
asD clone "$WSID" "$D" | sed 's/^/    /'
[ "$(cat "$D/.env" 2>/dev/null)" = "$SECRET" ] && ok "recovered access and synced files" || bad "recovery did not restore access"
# New password now works for a fresh login; old one should not.
asE_new() { DEVBOX_KEYSTORE_DIR="$ROOT/ks-E" DEVBOX_EMAIL="$EMAIL" DEVBOX_PASSWORD="newpass98765" "$DEVBOX" "$@"; }
asE_old() { DEVBOX_KEYSTORE_DIR="$ROOT/ks-E2" DEVBOX_EMAIL="$EMAIL" DEVBOX_PASSWORD="$PASSWORD" "$DEVBOX" "$@"; }
asE_new login >/dev/null 2>&1 && ok "new password works" || bad "new password rejected"
if asE_old login >/dev/null 2>&1; then bad "old password still works after reset"; else ok "old password rejected after reset"; fi

echo "== 7. zero-knowledge: server stores no plaintext =="
grep -rqs -- "$SECRET" "$SERVER_DATA" && bad "PLAINTEXT secret in server storage!" || ok "secret never appears in server storage"
grep -rqs -- ".env" "$SERVER_DATA"/workspaces/*/manifests 2>/dev/null && bad "path '.env' in manifests" || ok "paths never appear in manifests"

echo
echo "== RESULT: $pass passed, $fail failed =="
rm -rf "$ROOT"
[ "$fail" -eq 0 ]
