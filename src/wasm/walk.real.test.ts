// The mannequin walks when the player holds the key for it, through the
// page's own keyboard path (window key events, the tick input source) into the
// real game core: the core's Go tests give it a held direction directly, this
// one proves the page hands the core the direction the key means.
import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { afterAll, describe, expect, it } from "vitest";
import { createTickInputSource } from "../input/tick-input-source.ts";
import {
  frame,
  mountFiles,
  resetCoreBridgeForTests,
  startFlow,
} from "./core-bridge.ts";
import type { CoreFile } from "./core-bridge.ts";
import type { FlowFrame, MenuInput } from "./core-types.ts";
import { SCENE_OP, SHADE, SHEET_BODY } from "./core-types.ts";

const root = path.resolve(import.meta.dirname, "..", "..");
const realCore = {
  fetchWasmExecSource: async () =>
    readFileSync(path.join(root, "public/wasm/core-wasm_exec.js"), "utf-8"),
  fetchWasmBytes: async () =>
    new Uint8Array(readFileSync(path.join(root, "public/wasm/core.wasm"))),
};
const noMenu: MenuInput = {
  up: false,
  down: false,
  left: false,
  right: false,
  confirm: false,
  back: false,
  pause: false,
};

function filesOf(dir: string, prefix: string): CoreFile[] {
  return readdirSync(dir, { withFileTypes: true })
    .filter((entry) => entry.isFile())
    .map((entry) => ({
      name: `${prefix}${entry.name}`,
      bytes: new Uint8Array(readFileSync(path.join(dir, entry.name))),
    }));
}

const keys = createTickInputSource({
  gamepadTracker: {
    poll: () => [null, null],
    extra: [null, null],
    dispose() {},
  } as never,
});
afterAll(() => keys.dispose());

function press(code: string, down: boolean): void {
  window.dispatchEvent(new KeyboardEvent(down ? "keydown" : "keyup", { code }));
}

async function play(
  menu: Partial<MenuInput> = {},
  elapsedMs = 0,
): Promise<FlowFrame> {
  const [p1, p2] = keys.read();
  const played = await frame(
    { menu: { ...noMenu, ...menu }, p1, p2, elapsedMs },
    realCore,
  );
  if (!played.ok) throw new Error(played.error);
  return played.data;
}

/** The mannequin's match, as the page serves it: the character and the whole common folder. */
async function startMannequinMatch(): Promise<FlowFrame> {
  resetCoreBridgeForTests();
  const files = [
    ...filesOf(
      path.join(root, "native/testdata/model3d/mannequin"),
      "chars/mannequin/",
    ),
    ...filesOf(path.join(root, "common"), "common/"),
    ...filesOf(path.join(root, "native/testdata/content/stages"), "stages/"),
  ];
  const mounted = await mountFiles(files, realCore);
  if (!mounted.ok) throw new Error(mounted.error);
  const started = await startFlow(
    {
      characters: [
        { id: "mannequin", files: { def: "chars/mannequin/mannequin.def" } },
      ],
      stages: [{ id: "arena", files: { def: "stages/arena.def" } }],
      viewWidth: 960,
      viewHeight: 720,
    },
    realCore,
  );
  if (!started.ok) throw new Error(started.error);
  let shown = await play();
  shown = await play({ confirm: true });
  for (let i = 0; i < 9; i++) shown = await play({ down: true }); // Versus
  for (const step of [1, 2, 3, 4, 5])
    shown = await play({ confirm: true }, step);
  for (let i = 0; i < 900 && shown.screen !== "match"; i++)
    shown = await play({}, 16.7);
  expect(shown.screen).toBe("match");
  return shown;
}

/** The x of the first player's body in the view: the left of the sprite its picture is. */
function bodyX(shown: FlowFrame): number {
  const scene = shown.match?.scene;
  for (const op of scene?.ops ?? []) {
    if (op.kind !== SCENE_OP.SPRITE || op.sheet !== SHEET_BODY) continue;
    if (op.shade !== SHADE.TEXTURE) continue;
    if (scene?.bodies[op.image]?.sheet === 0) return op.quad[0] as number;
  }
  return Number.NaN;
}

describe("the first player's direction keys, through the page's keyboard path", () => {
  it("walks the mannequin forward while D is held, across the field", async () => {
    let shown = await startMannequinMatch();
    // the round's intro first: the clock of the round starts when the fight does
    for (
      let i = 0;
      i < 900 &&
      (shown.match?.timer ?? 0) >= (shown.match?.roundTimerTicks ?? 0);
      i++
    ) {
      shown = await play({}, 16.7);
    }
    const before = bodyX(shown);
    press("KeyD", true);
    for (let i = 0; i < 60; i++) shown = await play({}, 16.7);
    press("KeyD", false);
    expect(shown.match?.fighters[0]?.stateNo).toBe(20);
    expect(bodyX(shown) - before).toBeGreaterThan(20);
  }, 20_000); // a match of the real core: 2 s alone, more on a busy machine
});

resetCoreBridgeForTests();
