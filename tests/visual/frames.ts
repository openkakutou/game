import type { Page } from "@playwright/test";

/** The page's fake clock gives an animation frame at every multiple of 16 ms. */
const FRAME_MS = 16;
const PAUSE_AT_MS = 60_000;

declare global {
  interface Window {
    /** How many animation frames the page has asked for. */
    framesAsked: number;
    /** The game core's functions, set by core.wasm when it starts. */
    OpenKakutouCore: { startFlow(requestJSON: string): string };
  }
}

/** The seed of the game's random draws: the game takes it from the clock, which runs until the page has loaded. */
const RAND_SEED = 1;

/** Installs Playwright's fake clock, fixes the game's random seed and counts the frames the page asks for. Call it before the page loads. */
export async function installClock(page: Page) {
  await page.clock.install({ time: 0 });
  await page.addInitScript((randSeed) => {
    const ask = window.requestAnimationFrame.bind(window);
    window.framesAsked = 0;
    window.requestAnimationFrame = (callback) => {
      window.framesAsked++;
      return ask(callback);
    };
    let core: Window["OpenKakutouCore"];
    Object.defineProperty(window, "OpenKakutouCore", {
      get: () => core,
      set: (started: Window["OpenKakutouCore"]) => {
        core = {
          ...started,
          startFlow: (requestJSON) =>
            started.startFlow(
              JSON.stringify({ ...JSON.parse(requestJSON), randSeed }),
            ),
        };
      },
    });
  }, RAND_SEED);
}

/** Pauses the clock, at a time no load reaches: an installed clock follows real time until then. */
export async function pauseClock(page: Page) {
  await page.clock.pauseAt(PAUSE_AT_MS);
}

/**
 * Plays ms of the page's clock, one animation frame at a time. The game draws
 * a frame asynchronously and asks for the next one when it is done, and it
 * catches up at most 5 ticks per frame: advancing the clock while a frame is
 * being drawn loses ticks, and the match ends at another tick on a slower
 * machine. So each frame waits until the game asks for the next.
 */
export async function playFrames(page: Page, ms: number) {
  for (let played = 0; played < ms; played += FRAME_MS) {
    const asked = await page.evaluate(() => window.framesAsked);
    await page.clock.runFor(FRAME_MS);
    await waitForFrameAfter(page, asked);
  }
}

async function waitForFrameAfter(page: Page, asked: number) {
  const deadline = Date.now() + 30_000;
  while ((await page.evaluate(() => window.framesAsked)) <= asked) {
    if (Date.now() > deadline) {
      throw new Error("the game asked for no new frame within 30 s");
    }
    await page.waitForTimeout(1);
  }
}

/** Presses each key like a player, playing 100 ms after each. */
export async function press(page: Page, ...keys: string[]) {
  for (const key of keys) {
    await page.keyboard.press(key);
    await playFrames(page, 100);
  }
}
