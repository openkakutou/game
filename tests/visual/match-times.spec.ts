import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import path from "node:path";
import { expect, test } from "@playwright/test";
import {
  MATCHES,
  type MatchFiles,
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
    const renderer = await rendererOf(page);
    expect(
      renderer,
      "a software renderer says nothing of the graphics card: run this on the reference machine",
    ).not.toMatch(/swiftshader|llvmpipe|softpipe/i);
    const probed = await playMatch(page);
    const dir = folder ?? "";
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
