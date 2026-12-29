// The quick match the site ships (scripts/prepare-demo-content.mjs) is a mode
// the real game core accepts and lists first: from the title, the first
// entry of the menu reaches a one-round, one-minute match against the computer.
import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import {
  frame,
  mountFiles,
  resetCoreBridgeForTests,
  startFlow,
} from "./core-bridge.ts";
import type { CoreFile } from "./core-bridge.ts";
import type { FlowFrame, MenuInput } from "./core-types.ts";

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

async function play(
  menu: Partial<MenuInput> = {},
  elapsedMs = 0,
): Promise<FlowFrame> {
  const played = await frame(
    { menu: { ...noMenu, ...menu }, p1: {}, p2: {}, elapsedMs },
    realCore,
  );
  if (!played.ok) throw new Error(played.error);
  return played.data;
}

describe("the quick match mode", () => {
  it("is the first entry of the menu and leads to a one-round match of a minute: the fighters, the stage, the fight", async () => {
    resetCoreBridgeForTests();
    const files = [
      ...filesOf(
        path.join(root, "native/testdata/model3d/mannequin"),
        "chars/mannequin/",
      ),
      ...filesOf(path.join(root, "common"), "common/"),
      ...filesOf(path.join(root, "native/testdata/content/stages"), "stages/"),
      {
        name: "modes/quickmatch.jsonc",
        bytes: new Uint8Array(
          readFileSync(path.join(root, "scripts/demo-modes/quickmatch.jsonc")),
        ),
      },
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
    shown = await play({ confirm: true }); // the title: the menu opens on its first entry
    const screens: string[] = [];
    for (const step of [1, 2, 3, 4, 5, 6]) {
      shown = await play({ confirm: true }, step);
      screens.push(shown.screen);
      if (shown.screen === "versus") break;
    }
    for (let i = 0; i < 900 && shown.screen !== "match"; i++)
      shown = await play({}, 16.7);

    expect(shown.screen).toBe("match");
    expect(screens[0]).toBe("characterSelect");
    expect(shown.match?.roundTimerTicks).toBe(60 * 60);
    expect(shown.match?.roundsToWin).toEqual([1, 1]);
  }, 20_000); // a match of the real core: 2 s alone, more on a busy machine
});
