import { createVisualProjectConfig } from "@openkakutou/web-ui-kit/testing/visual-preset";
import { defineConfig, devices } from "@playwright/test";

/**
 * The configuration of the frame check (`native/scripts/framecheck.sh`,
 * decision 212): it serves the page it builds on a port of its own and never
 * reuses a server found there, so the times can only be those of this build.
 * It builds the WASM modules (`npm run wasm:core`) from the sources of the moment
 * before it builds the page: this is the one place that does it, for the script
 * and for a direct `playwright test --config` alike.
 * Playwright fails, naming the port, when something already listens on it.
 */
const PORT = 4174;

export default defineConfig({
  ...createVisualProjectConfig({
    testDir: "./tests/visual",
    outputDir: "./test-results",
    use: { baseURL: `http://localhost:${PORT}` },
  }),
  testMatch: "match-times.spec.ts",
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: `npm run wasm:core && npm run prepare-visual-fixtures && vite build --config vite.visual.config.ts && vite preview --config vite.visual.config.ts --port ${PORT} --strictPort`,
    url: `http://localhost:${PORT}`,
    reuseExistingServer: false,
    // The WASM modules are built first, from a cold Go cache too (a failing build ends the check with its own message).
    timeout: 900_000,
  },
});
