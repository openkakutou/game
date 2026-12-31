import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import path from "node:path";
import { expect, test } from "@playwright/test";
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
 * card, for `native/scripts/framecheck.sh` (backlog items 207 and 208,
 * docs/testing.md, decision 212); skipped unless FRAMECHECK_TIMES names the
 * folder to write the times to. Run it with `playwright.framecheck.config.ts`,
 * which serves the page on a port of its own.
 *
 * Each match is played twice, in two pages one after the other:
 * - timed: a frame is timed from the moment the page is given its animation
 *   frame to the moment the page has asked for the next one and the graphics
 *   card has finished what was drawn (read back, since `gl.finish()` is only a
 *   flush in Chromium): the core's tick and frame, the page's reading of the
 *   reply and its drawing, then the wait for the card, noted apart. The
 *   browser's own presentation of the canvas to the screen is not in it. These
 *   times are shown; they are not what the page is judged on.
 * - live: the page is left to the browser's own animation frames and each gap
 *   between two of them is noted, without any wait of ours. The page is judged
 *   on the 60 Hz periods in which it gave no frame (`framecheck-report`).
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
  test(`${name} frame times`, async ({ page, context, browser }) => {
    await openMatch(page, { files, name, rounds: ROUNDS, mode: "timed" });
    checkRenderer(await rendererOf(page));
    const timed = await playMatch(page);
    await page.close();
    const livePage = await context.newPage();
    await openMatch(livePage, { files, name, rounds: ROUNDS, mode: "live" });
    const liveRenderer = await rendererOf(livePage);
    checkRenderer(liveRenderer);
    expect(
      liveRenderer,
      `the live run drew with "${liveRenderer}", the timed run with "${timed.renderer}"`,
    ).toBe(timed.renderer);
    const live = await playMatch(livePage);
    const dir = timesFolder();
    mkdirSync(dir, { recursive: true });
    writeFileSync(
      path.join(dir, `${name}-web.json`),
      JSON.stringify({
        renderer: timed.renderer,
        browser: `Chromium ${browser.version()}`,
        frames_ms: timed.times,
        wait_ms: timed.waits,
        animation_gaps_ms: live.gaps,
      }),
    );
  });
}
