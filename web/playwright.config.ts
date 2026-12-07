import { defineConfig } from "@playwright/test";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

export default defineConfig({
  testDir: "./tests",
  workers: 1,
  use: {
    baseURL: "http://127.0.0.1:3100",
    browserName: "chromium",
    screenshot: "only-on-failure",
    launchOptions: process.env.CHROMIUM_PATH
      ? { executablePath: process.env.CHROMIUM_PATH }
      : {},
  },
  webServer: [
    {
      command: "go run ./cmd/context-studio",
      cwd: fileURLToPath(new URL("..", import.meta.url)),
      url: "http://127.0.0.1:3100/api/health",
      env: {
        CONTEXT_STUDIO_PORT: "3100",
        CONTEXT_STUDIO_DATA: mkdtempSync(join(tmpdir(), "context-studio-e2e-")),
        CONTEXT_STUDIO_CONTEXT_ROOT: join(
          tmpdir(),
          "context-studio-e2e-no-lmtx",
        ),
      },
      reuseExistingServer: false,
      timeout: 30000,
    },
    {
      command: "go run ./cmd/context-studio",
      cwd: fileURLToPath(new URL("..", import.meta.url)),
      url: "http://127.0.0.1:3101/api/health",
      env: {
        CONTEXT_STUDIO_PORT: "3101",
        CONTEXT_STUDIO_DATA: mkdtempSync(
          join(tmpdir(), "context-studio-auth-e2e-"),
        ),
        CONTEXT_STUDIO_AUTH: "1",
      },
      reuseExistingServer: false,
      timeout: 30000,
    },
  ],
});
