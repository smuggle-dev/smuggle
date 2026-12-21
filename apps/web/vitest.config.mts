import { defineConfig } from "vitest/config";
// API tests run against a *live* server (the honest test — route handlers,
// middleware, and the storage adapter all execute for real). Start one with
// `make e2e` / scripts/e2e-all.sh, or manually:
//   SMUGGLE_DATA_DIR=/tmp/smuggle-test-data CREEM_WEBHOOK_SECRET=e2e-webhook-secret \
//     CREEM_PRODUCT_PLUS=plus-test-product npm run dev
// then point the suite at it: E2E_REMOTE=http://localhost:8787 npx vitest run
export default defineConfig({
  resolve: {
    alias: { "@": import.meta.dirname },
  },
  test: {
    environment: "node",
    include: ["test/**/*.test.ts"],
    // Tests share one server and its storage; sequential files keep fixture
    // accounts/workspaces from interfering through global state.
    fileParallelism: false,
    testTimeout: 30_000,
    hookTimeout: 30_000,
  },
});