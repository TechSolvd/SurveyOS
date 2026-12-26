import { defineConfig } from "@playwright/test";
import { readdirSync } from "node:fs";
import { join } from "node:path";

// Use the browser shipped by the repository's Nix development shell.
const browsers = process.env.PLAYWRIGHT_BROWSERS_PATH!;
const shell = readdirSync(browsers).find((name) => name.startsWith("chromium_headless_shell-"));
if (!shell) throw new Error("Run the browser tests in nix develop");
export default defineConfig({
  testDir: "e2e",
  workers: 1,
  use: {
    baseURL: process.env.TEST_ORIGIN,
    ignoreHTTPSErrors: true,
    launchOptions: {
      executablePath: join(
        browsers,
        shell,
        "chrome-headless-shell-linux64",
        "chrome-headless-shell",
      ),
      args: ["--renderer-process-limit=1"],
    },
  },
});
