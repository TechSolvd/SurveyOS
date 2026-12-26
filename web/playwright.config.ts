import { defineConfig } from "@playwright/test";
export default defineConfig({
  timeout: 10000,
  testDir: "e2e",
  use: {
    baseURL: process.env.TEST_ORIGIN,
    ignoreHTTPSErrors: true,
    launchOptions: {
      executablePath:
        process.env.PLAYWRIGHT_BROWSERS_PATH +
        "/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell",
      args: ["--renderer-process-limit=1"],
    },
  },
});
