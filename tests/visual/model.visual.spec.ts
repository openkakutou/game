import { existsSync } from "node:fs";
import path from "node:path";
import { waitForVisualReady } from "@openkakutou/web-ui-kit/testing/visual-preset";
import { type Page, expect, test } from "@playwright/test";

/**
 * A match between two 3D characters in a real browser, through the game core
 * and the WebGL2 skinned-model painter (backlog item 027). The character is
 * the repository's mannequin fixture (`native/testdata/model3d/mannequin`),
 * served in place of the fixture roster by routing the page's requests, so
 * nothing is copied or committed twice. It has no sprite file: its roster
 * entry names its model instead.
 */
const MANNEQUIN_DIR = path.resolve("native/testdata/model3d/mannequin");
const COMMON_DIR = path.resolve("common");
const ASSETS_MS = 1500;
const FRAMES_MS = 2000;
const FRAME_MS = 17;
const FRAME_SETTLE_MS = 150;

const ROSTER = [
  {
    id: "mannequin",
    portrait: "character/portrait-a.png",
    files: {
      def: "mannequin/mannequin.def",
      air: "mannequin/mannequin.air",
      cns: "mannequin/mannequin.cns",
      cmd: "mannequin/mannequin.cmd",
      model: "mannequin/mannequin.glb",
    },
  },
];

async function serveMannequin(page: Page) {
  await page.route("**/roster-manifest.json", (route) =>
    route.fulfill({ json: ROSTER }),
  );
  await page.route("**/mannequin/*", (route) => {
    const name = new URL(route.request().url()).pathname.split("/").pop();
    if (name === undefined || !existsSync(path.join(MANNEQUIN_DIR, name))) {
      return route.fulfill({ status: 404 });
    }
    return route.fulfill({ path: path.join(MANNEQUIN_DIR, name) });
  });
  await page.route("**/common/*", (route) => {
    const name = new URL(route.request().url()).pathname.split("/").pop();
    if (name === undefined || !existsSync(path.join(COMMON_DIR, name))) {
      return route.fulfill({ status: 404 });
    }
    return route.fulfill({ path: path.join(COMMON_DIR, name) });
  });
}

/**
 * Plays the page's clock one frame at a time, letting each frame finish in
 * real time before the next: the core catches up at most 5 ticks per frame,
 * so a frame skipped by a slow (software WebGL) browser would lose time and
 * the match would be at another tick on another machine.
 */
async function playFrames(page: Page, ms: number) {
  for (let played = 0; played < ms; played += FRAME_MS) {
    await page.clock.runFor(FRAME_MS);
    await page.waitForTimeout(FRAME_SETTLE_MS);
  }
}

async function press(page: Page, ...keys: string[]) {
  for (const key of keys) {
    await page.keyboard.press(key);
    await page.clock.runFor(100);
  }
}

test("two 3D characters stand on the floor facing each other", async ({
  page,
}) => {
  test.setTimeout(120_000);
  await serveMannequin(page);
  await page.clock.install({ time: 0 });
  await page.goto("/");
  const canvas = page.locator("canvas.app-canvas");
  await expect(canvas).toBeVisible({ timeout: 30_000 });
  await waitForVisualReady(page);
  await page.clock.runFor(FRAMES_MS);
  await page.waitForTimeout(ASSETS_MS);
  await press(page, "Enter");
  await press(
    page,
    ..."_"
      .repeat(8)
      .split("")
      .map(() => "ArrowDown"),
    "Enter",
  );
  await press(page, "Enter", "Enter", "Enter");
  await playFrames(page, 1000);
  await page.waitForTimeout(ASSETS_MS);
  await playFrames(page, 300);

  // The software WebGL of a headless browser is slow to read back.
  await expect(canvas).toHaveScreenshot("match-3d.png", { timeout: 60_000 });
});
