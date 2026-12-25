import { existsSync } from "node:fs";
import path from "node:path";
import { waitForVisualReady } from "@openkakutou/web-ui-kit/testing/visual-preset";
import { type Page, expect, test } from "@playwright/test";
import { installClock, pauseClock, playFrames, press } from "./frames";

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

/** A stage with no art, drawn at the size the mannequins fit in whole: the fixture stage's own size cuts their heads. */
const BARE_STAGE = "[Info]\nname = Training Room\n\n[BGDef]\n";

async function serveMannequin(page: Page) {
  await page.route("**/training-room.def", (route) =>
    route.fulfill({ contentType: "text/plain", body: BARE_STAGE }),
  );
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

test("a 3D character plays the computer on the floor, which has downed the first by the capture", async ({
  page,
}) => {
  test.setTimeout(480_000);
  await serveMannequin(page);
  await installClock(page);
  await page.goto("/");
  const canvas = page.locator("canvas.app-canvas");
  await expect(canvas).toBeVisible({ timeout: 30_000 });
  await waitForVisualReady(page);
  await pauseClock(page);
  await playFrames(page, FRAMES_MS);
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
