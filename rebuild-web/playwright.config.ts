import { defineConfig } from "@playwright/test";
const live = process.env.REBUILD_AUTH_LIVE === "1";
const port = live ? 5174 : 5173;
export default defineConfig({
  testDir: "./tests",
  testMatch: live ? "**/auth.live.spec.ts" : "**/*.spec.ts",
  testIgnore: live ? [] : ["**/auth.live.spec.ts"],
  workers: live ? 1 : undefined,
  use: { baseURL: `http://127.0.0.1:${port}`, browserName: "chromium" },
  webServer: {
    command: `node node_modules/vite/bin/vite.js --host 127.0.0.1 --port ${port} --strictPort${live ? " --bypass-lock" : ""}`,
    url: `http://127.0.0.1:${port}`,
    env: {
      API_PROXY_TARGET: live
        ? "http://127.0.0.1:8081"
        : "http://127.0.0.1:8080",
    },
    reuseExistingServer: !live,
  },
  reporter: "list",
});
