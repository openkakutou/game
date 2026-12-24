import { waitForVisualReady } from "@openkakutou/web-ui-kit/testing/visual-preset";
import { type Page, expect, test } from "@playwright/test";
import { installClock, pauseClock, playFrames, press } from "./frames";

/**
 * Baseline screenshots of the game's own screens, drawn on the canvas from
 * the screenpack by the game core (backlog item 065): the title and the
 * character select. Driven through the keyboard the way a player does,
 * against real, committed fixture character/stage data
 * (`tests/visual/fixtures/`, see its README and `.vibe/decisions/008`) -- the
 * real game core parses this data for real, the same way the production app
 * does.
 */

/**
 * The screens animate on the time the animation frames give them (the title
 * fades in, the cursor pulses), so the page runs on Playwright's fake clock:
 * the frames play only when the test advances it, and every screenshot shows
 * the same instant (frames.ts). The screenpack's images and fonts load in real
 * time, so the test lets them settle between two advances of the clock.
 */
const ASSETS_MS = 1500;
const FRAMES_MS = 2000;

// Hundreds of frames, each waiting for the last to be drawn.
test.describe.configure({ timeout: 120_000 });

async function openGame(page: Page) {
  await installClock(page);
  await page.goto("/");
  const canvas = page.locator("canvas.app-canvas");
  // The assertion is that the game opens, not that it opens in 5 s: a loaded
  // machine takes longer to compile the WebAssembly core.
  await expect(canvas).toBeVisible({ timeout: 60_000 });
  await waitForVisualReady(page);
  await pauseClock(page);
  await playFrames(page, FRAMES_MS);
  await page.waitForTimeout(ASSETS_MS);
  return canvas;
}

/** Plays frames of the page's clock, then lets what they asked to load arrive and draws it. */
async function settle(page: Page) {
  await playFrames(page, FRAMES_MS);
  await page.waitForTimeout(ASSETS_MS);
  await playFrames(page, FRAMES_MS);
}

test("title screen matches its baseline", async ({ page }) => {
  const canvas = await openGame(page);
  await settle(page);

  await expect(canvas).toHaveScreenshot("title-screen.png");
});

test("character select matches its baseline", async ({ page }) => {
  const canvas = await openGame(page);

  await page.keyboard.press("Enter"); // the title: PRESS START
  await playFrames(page, 100);
  await page.keyboard.press("Enter"); // the main menu: Arcade, the first mode
  await settle(page);

  await expect(canvas).toHaveScreenshot("character-select.png");
});

/** Versus from the title: nine entries down (after Arcade, Free Battle, Survival, Survival Co-op, Team Arcade, Team Co-op, Team Versus, Time Attack, Training), both fighters, the stage. Ends on the match setup. */
async function openSetup(page: Page) {
  const canvas = await openGame(page);
  await press(
    page,
    "Enter",
    "ArrowDown",
    "ArrowDown",
    "ArrowDown",
    "ArrowDown",
    "ArrowDown",
    "ArrowDown",
    "ArrowDown",
    "ArrowDown",
    "ArrowDown",
    "Enter",
  ); // Versus
  await press(page, "Enter", "Enter"); // both fighters
  await press(page, "Enter"); // the stage
  await settle(page);
  return canvas;
}

/** Starts the match and lets the versus screen and the round's intro play. */
async function openMatch(page: Page) {
  const canvas = await openSetup(page);
  await press(page, "Enter");
  await playFrames(page, 8000);
  await page.waitForTimeout(ASSETS_MS);
  await playFrames(page, FRAMES_MS);
  return canvas;
}

test("match setup matches its baseline", async ({ page }) => {
  const canvas = await openSetup(page);

  await expect(canvas).toHaveScreenshot("match-setup.png");
});

test("match matches its baseline", async ({ page }) => {
  const canvas = await openMatch(page);

  await expect(canvas).toHaveScreenshot("match.png");
});

test("pause over the match matches its baseline", async ({ page }) => {
  const canvas = await openMatch(page);

  await press(page, "Escape");
  await settle(page);

  await expect(canvas).toHaveScreenshot("match-paused.png");
});

// Where the decoding worker cannot load, the match decodes its stage's sprites
// in the page and draws the same picture as with the worker.
test("match without the decoding worker matches the same baseline", async ({
  page,
}) => {
  await page.route("**/decode.wasm", (route) => route.abort());
  const canvas = await openMatch(page);

  await expect(canvas).toHaveScreenshot("match.png");
});
