import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import path from "node:path";
import { test } from "@playwright/test";
import {
  MATCHES,
  type MatchFiles,
  checkRenderer,
  openMatch,
  playMatch,
  rendererOf,
  writeMatchFiles,
} from "./match-probe";

/**
 * The frame times of the two matches in Chromium on the machine's own graphics
 * card, for `native/scripts/framecheck.sh` (backlog item 207, docs/testing.md);
 * skipped unless FRAMECHECK_TIMES names the folder to write the times to.
 *
 * A frame is timed from the moment the page is given its animation frame to the
 * moment the page has asked for the next one and the graphics card has finished
 * what was drawn (`gl.finish()` on every context): the core's tick and frame, the
 * page's reading of the reply and its drawing. The browser's own presentation of
 * the canvas to the screen is not in it.
 */

const folder = process.env.FRAMECHECK_TIMES;

function timesFolder(): string {
  if (folder === undefined) throw new Error("FRAMECHECK_TIMES is not set");
  return folder;
}

// The rounds of the native check: the first is the warm-up.
const ROUNDS = 5;

test.skip(folder === undefined, "FRAMECHECK_TIMES is not set");
test.describe.configure({ mode: "serial", timeout: 900_000 });
// ANGLE on EGL reaches the graphics card where the default may give SwiftShader (decision 060).
test.use({
  launchOptions: {
    args: ["--use-angle=gl-egl", "--ignore-gpu-blocklist", "--enable-gpu"],
  },
});

let files: MatchFiles;
test.afterAll(() => {
  rmSync(files.dir, { recursive: true, force: true });
});

test.beforeAll(() => {
  files = writeMatchFiles(ROUNDS);
});

for (const name of MATCHES) {
  test(`${name} frame times`, async ({ page, browser }) => {
    await openMatch(page, { files, name, rounds: ROUNDS, timed: true });
    checkRenderer(await rendererOf(page));
    const probed = await playMatch(page);
    const dir = timesFolder();
    mkdirSync(dir, { recursive: true });
    writeFileSync(
      path.join(dir, `${name}-web.json`),
      JSON.stringify({
        renderer: probed.renderer,
        browser: `Chromium ${browser.version()}`,
        frames_ms: probed.times,
      }),
    );
  });
}
