// The sound of a blow through the page's own path: what the page mounts of
// common/ (`mountCommonEffects`), the real core's cues, the sound it then
// gives. A hit's `hitsound` with no prefix or F is in common/common.snd, which
// the page did not load: the mannequin's blows were silent.
import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { mountCommonEffects } from "../effects/mount.ts";
import {
  frame,
  mountFiles,
  resetCoreBridgeForTests,
  sharedSound,
  startFlow,
} from "./core-bridge.ts";
import type { CoreFile } from "./core-bridge.ts";
import type {
  FlowFrame,
  FrameRequest,
  MenuInput,
  SoundCue,
} from "./core-types.ts";

const root = path.resolve(import.meta.dirname, "..", "..");
const realCore = {
  fetchWasmExecSource: async () =>
    readFileSync(path.join(root, "public/wasm/core-wasm_exec.js"), "utf-8"),
  fetchWasmBytes: async () =>
    new Uint8Array(readFileSync(path.join(root, "public/wasm/core.wasm"))),
};
const TICK_MS = 16.7;
const noMenu: MenuInput = {
  up: false,
  down: false,
  left: false,
  right: false,
  confirm: false,
  back: false,
  pause: false,
};

async function bytesOf(file: string): Promise<Uint8Array> {
  return new Uint8Array(readFileSync(path.join(root, file)));
}

async function filesOf(
  dir: string,
  prefix: string,
  keep: (name: string) => boolean = () => true,
): Promise<CoreFile[]> {
  const names = readdirSync(path.join(root, dir)).filter(keep);
  return Promise.all(
    names.map(async (name) => ({
      name: `${prefix}${name}`,
      bytes: await bytesOf(path.join(dir, name)),
    })),
  );
}

async function play(
  request: Partial<Omit<FrameRequest, "menu">> & {
    menu?: Partial<MenuInput>;
  } = {},
): Promise<FlowFrame> {
  const { menu, ...inputs } = request;
  const played = await frame(
    {
      p1: {},
      p2: {},
      elapsedMs: TICK_MS,
      ...inputs,
      menu: { ...noMenu, ...menu },
    },
    realCore,
  );
  if (!played.ok) throw new Error(played.error);
  return played.data;
}

/** Player 1's mannequin against another, as the page serves them. */
async function startMatch(): Promise<void> {
  resetCoreBridgeForTests();
  const mounted = await mountFiles(
    [
      ...(await filesOf(
        "native/testdata/model3d/mannequin",
        "chars/mannequin/",
      )),
      ...(await filesOf("common", "common/", (name) => name.endsWith(".zss"))),
      ...(await filesOf("native/testdata/content/stages", "stages/")),
    ],
    realCore,
  );
  if (!mounted.ok) throw new Error(mounted.error);
  const effects = await mountCommonEffects({
    fetchBytes: bytesOf,
    mountFiles: (files) => mountFiles(files, realCore),
  });
  expect(effects).toEqual({ sparks: "", sounds: "" });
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
  await play();
  let shown = await play({ menu: { confirm: true } });
  for (let i = 0; i < 9; i++) shown = await play({ menu: { down: true } }); // Versus
  for (let i = 0; i < 5; i++) shown = await play({ menu: { confirm: true } });
  for (let i = 0; i < 900 && shown.screen !== "match"; i++)
    shown = await play();
  expect(shown.screen).toBe("match");
}

describe("a blow of the mannequin", () => {
  it("asks for a sound of the common file, which the page has to give", async () => {
    await startMatch();
    const cues: SoundCue[] = [];
    for (let i = 0; i < 700; i++) {
      // Walk up to the opponent, then jab.
      const jab = i > 450 && i % 30 < 3;
      const shown = await play({
        p1: jab ? { buttons: { x: true } } : { right: true },
      });
      cues.push(...(shown.match?.cues ?? []));
    }

    const hits = cues.filter((cue) => cue.common && cue.group === 5);
    expect(hits.length).toBeGreaterThan(0);
    for (const cue of hits) {
      const sound = sharedSound("common", cue.group, cue.sample);
      expect(sound.pcm.length).toBeGreaterThan(0);
      expect(sound.sampleRate).toBeGreaterThan(0);
    }
  }, 20_000); // 700 frames of the real core: 2 s alone, more on a busy machine
});

resetCoreBridgeForTests();
