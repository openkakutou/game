import { waitForVisualReady } from "@openkakutou/web-ui-kit/testing/visual-preset";
import { type Page, expect, test } from "@playwright/test";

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
 * the same instant. The screenpack's images and fonts load in real time, so
 * the test lets them settle between two advances of the clock.
 */
const ASSETS_MS = 1500;
const FRAMES_MS = 2000;

async function openGame(page: Page) {
  await page.clock.install({ time: 0 });
  await page.goto("/");
  const canvas = page.locator("canvas.app-canvas");
  await expect(canvas).toBeVisible();
  await waitForVisualReady(page);
  await page.clock.runFor(FRAMES_MS);
  await page.waitForTimeout(ASSETS_MS);
  return canvas;
}

/** Plays frames of the page's clock, then lets what they asked to load arrive and draws it. */
async function settle(page: Page) {
  await page.clock.runFor(FRAMES_MS);
  await page.waitForTimeout(ASSETS_MS);
  await page.clock.runFor(FRAMES_MS);
}

test("title screen matches its baseline", async ({ page }) => {
  const canvas = await openGame(page);
  await settle(page);

  await expect(canvas).toHaveScreenshot("title-screen.png");
});

test("character select matches its baseline", async ({ page }) => {
  const canvas = await openGame(page);

  await page.keyboard.press("Enter"); // the title: PRESS START
  await page.clock.runFor(100);
  await page.keyboard.press("Enter"); // the main menu: Arcade, the first mode
  await settle(page);

  await expect(canvas).toHaveScreenshot("character-select.png");
});

/** Presses each key like a player, giving the page's clock a moment after each. */
async function press(page: Page, ...keys: string[]) {
  for (const key of keys) {
    await page.keyboard.press(key);
    await page.clock.runFor(100);
  }
}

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
  await page.clock.runFor(8000);
  await page.waitForTimeout(ASSETS_MS);
  await page.clock.runFor(FRAMES_MS);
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
