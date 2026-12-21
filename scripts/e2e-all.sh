#!/usr/bin/env bash
# Full end-to-end suite in one command: starts a throwaway backend on a free
# port, then runs all three layers against it —
#   1. backend API tests   (apps/web/test — vitest, live server)
#   2. CLI recovery-key e2e (scripts/e2e.sh)
#   3. desktop app e2e      (apps/gui/scripts/e2e.mjs, driven over CDP)
# and tears everything down. No manual `make dev` prerequisite anymore.
#
# Env knobs:
#   E2E_PORT               port for the throwaway backend (default: 8791)
#   SMUGGLE_E2E_SKIP_GUI=1 skip the desktop-app layer (e.g. CI linux runners)
#   SMUGGLE_E2E_SKIP_CLI=1 skip the CLI layer
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PORT="${E2E_PORT:-8791}"
REMOTE="http://localhost:${PORT}"
TMP="$(mktemp -d /tmp/smuggle-e2e-all.XXXXXX)"
SERVER_PID=""

cleanup() {
  if [ -n "$SERVER_PID" ] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill "$SERVER_PID" 2>/dev/null || true
    # next dev spawns children; make sure the port is really released
    for _ in 1 2 3 4 5; do
      sleep 0.5
      lsof -ti ":$PORT" >/dev/null 2>&1 || break
      pkill -P "$SERVER_PID" 2>/dev/null || true
    done
    kill -9 "$SERVER_PID" 2>/dev/null || true
  fi
  rm -rf "$TMP"
}
trap cleanup EXIT

echo "== e2e-all: starting throwaway backend on :$PORT (data: $TMP/data) =="
mkdir -p "$TMP/data"
(
  cd "$ROOT/apps/web"
  SMUGGLE_DATA_DIR="$TMP/data" \
  CREEM_WEBHOOK_SECRET="e2e-webhook-secret" \
  CREEM_PRODUCT_PLUS="plus-test-product" \
  CREEM_PRODUCT_PRO="pro-test-product" \
    npx next dev -p "$PORT"
) >"$TMP/server.log" 2>&1 &
SERVER_PID=$!

echo "== waiting for the backend to answer on :$PORT =="
for i in $(seq 1 120); do
  if curl -s -o /dev/null --max-time 2 "$REMOTE/" 2>/dev/null; then
    break
  fi
  if ! kill -0 "$SERVER_PID" 2>/dev/null; then
    echo "!! backend died during startup; log tail:"
    tail -20 "$TMP/server.log"
    exit 1
  fi
  sleep 1
  if [ "$i" -eq 120 ]; then
    echo "!! backend never came up; log tail:"
    tail -20 "$TMP/server.log"
    exit 1
  fi
done
# First requests compile on demand in dev mode; give the health probe a beat.
sleep 2
curl -s -o /dev/null --max-time 10 "$REMOTE/" || { echo "!! backend not serving"; tail -20 "$TMP/server.log"; exit 1; }
echo "   backend up (pid $SERVER_PID)"

fail=0

# ---- 1. backend API tests ----------------------------------------------------
if [ "${SMUGGLE_E2E_SKIP_API:-0}" != "1" ]; then
  echo
  echo "== 1/3 backend API tests (apps/web) =="
  if ! (cd "$ROOT/apps/web" && E2E_REMOTE="$REMOTE" \
    CREEM_WEBHOOK_SECRET="e2e-webhook-secret" \
    CREEM_PRODUCT_PLUS="plus-test-product" \
    npx vitest run > "$TMP/api.log" 2>&1); then
    fail=1
    echo "   (api test log tail:)"
    tail -30 "$TMP/api.log" | sed 's/^/   /'
    echo "   (server log tail:)"
    tail -30 "$TMP/server.log" | sed 's/^/   /'
  fi
fi

# ---- 2. CLI e2e ---------------------------------------------------------------
if [ "${SMUGGLE_E2E_SKIP_CLI:-0}" != "1" ]; then
  echo
  echo "== 2/3 CLI end-to-end (recovery-key model) =="
  make -C "$ROOT" build-cli >/dev/null
  if ! SMUGGLE="$ROOT/bin/smuggle" REMOTE="$REMOTE" SERVER_DATA="$TMP/data" \
    bash "$ROOT/scripts/e2e.sh"; then
    fail=1
  fi
fi

# ---- 3. desktop app e2e --------------------------------------------------------
if [ "${SMUGGLE_E2E_SKIP_GUI:-0}" != "1" ]; then
  echo
  echo "== 3/3 desktop app end-to-end (Electron over CDP) =="
  (
    cd "$ROOT/apps/gui"
    # Rebuild only when out/ is missing or older than the sources.
    if [ ! -f out/main/index.js ] || [ -n "$(find src package.json electron.vite.config.ts -newer out/main/index.js 2>/dev/null | head -1)" ]; then
      echo "   (building the app first — out/ is stale)"
      npm run build >/dev/null
    fi
    SMUGGLE_BIN="$ROOT/bin/smuggle" E2E_REMOTE="$REMOTE" SERVER_DATA="$TMP/data" \
      node scripts/e2e.mjs
  ) || fail=1
fi

echo
if [ "$fail" -eq 0 ]; then
  echo "== E2E-ALL: PASSED =="
else
  echo "== E2E-ALL: FAILED (see output above; server log: $TMP/server.log) =="
fi
exit "$fail"