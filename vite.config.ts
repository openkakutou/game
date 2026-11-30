import { defineConfig } from "vite";
import { configDefaults } from "vitest/config";

export default defineConfig({
  base: "./",
  // A missing file must be a real 404 in dev/preview (no SPA fallback), so a probe never mounts index.html.
  appType: "mpa",
  test: {
    environment: "jsdom",
    // Without this, Vitest's own default include glob (`*.spec.ts`) also
    // picks up the Playwright visual spec files under `tests/visual/` and
    // fails them under jsdom, where the `@playwright/test` `page` fixture
    // doesn't exist — same gap `web-ui-kit`'s own `vite.config.ts` documents.
    exclude: [...configDefaults.exclude, "tests/visual/**"],
  },
});
