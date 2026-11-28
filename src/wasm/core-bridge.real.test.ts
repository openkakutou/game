// The real game core (`public/wasm/core.wasm`, built by `npm run wasm:core`)
// driven through the bridge with the native build's own test content
// (`native/testdata/content`): proves the JSON contract the bridge validates
// is the one the Go side really writes, not just the one the fake core in
// `core-bridge.test.ts` replays.
import { createHash } from "node:crypto";
import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { beforeAll, describe, expect, it } from "vitest";
import {
  characterName,
  closeMatch,
  loadCharacter,
  loadStage,
  mountFiles,
  nextRound,
  resetCoreBridgeForTests,
  resolveSprites,
  startMatch,
  tick,
} from "./core-bridge.ts";
import type { CoreFile } from "./core-bridge.ts";
import type { MatchSnapshot, StartMatchRequest } from "./core-types.ts";

const publicWasmDir = path.resolve(
  import.meta.dirname,
  "..",
  "..",
  "public",
  "wasm",
);
const contentRoot = path.resolve(
  import.meta.dirname,
  "..",
  "..",
  "native",
  "testdata",
  "content",
);
const realCore = {
  fetchWasmExecSource: async () =>
    readFileSync(path.join(publicWasmDir, "core-wasm_exec.js"), "utf-8"),
  fetchWasmBytes: async () =>
    new Uint8Array(readFileSync(path.join(publicWasmDir, "core.wasm"))),
};

function contentFiles(dir: string, prefix = ""): CoreFile[] {
  const files: CoreFile[] = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const name = `${prefix}${entry.name}`;
    if (entry.isDirectory()) {
      files.push(...contentFiles(path.join(dir, entry.name), `${name}/`));
    } else {
      files.push({
        name,
        bytes: new Uint8Array(readFileSync(path.join(dir, entry.name))),
      });
    }
  }
  return files;
}

// The fixture characters cannot walk, so the match is played on a stage
// narrow enough to start the fighters within reach of each other (the same
// trick as `native/cmd/core-wasm/smoke.mjs`).
function closeStage(): CoreFile {
  const arena = readFileSync(
    path.join(contentRoot, "stages", "arena.def"),
    "utf8",
  )
    .replace("leftbound = -160", "leftbound = -6")
    .replace("rightbound = 160", "rightbound = 6");
  // Copied into this realm's Uint8Array: the core only accepts that one.
  const bytes = new Uint8Array(new TextEncoder().encode(arena));
  return { name: "stages/close.def", bytes };
}

const request: StartMatchRequest = {
  p1: "chars/fighter/fighter.def",
  p2: "chars/rival/rival.def",
  stage: "stages/close.def",
  setup: { rounds: 3, timeLimitSeconds: 1 },
  p2cpu: false,
  viewWidth: 320,
};

const idle = { p1: {}, p2: {} };

beforeAll(async () => {
  resetCoreBridgeForTests();
  const mounted = await mountFiles(
    [...contentFiles(contentRoot), closeStage()],
    realCore,
  );
  if (!mounted.ok)
    throw new Error(`cannot mount the content: ${mounted.error}`);
});

describe("the real game core through the bridge", () => {
  it("starts round 1 with both fighters at their start positions, full health and the HUD values of the setup", async () => {
    const started = await startMatch(request, realCore);

    expect(started.ok).toBe(true);
    if (!started.ok) return;
    expect(started.data.roundsToWin).toBe(2);
    expect(started.data.roundTimerTicks).toBe(60);
    expect(started.data.round).toBe(1);
    expect(started.data.fighters[0]).toMatchObject({
      x: -6,
      facing: 1,
      health: 1000,
      power: 0,
    });
    expect(started.data.fighters[1]).toMatchObject({ x: 6, facing: -1 });
    await closeMatch(started.data.id, realCore);
  });

  it("steps ticks: the timer counts down, an attack hurts the other fighter and triggers its sound cue", async () => {
    const started = await startMatch(request, realCore);
    if (!started.ok) throw new Error(started.error);
    const id = started.data.id;

    // 300 ticks: the round's intros play, then the fight, where the time
    // counts and P1's attack lands.
    const cues: number[] = [];
    let last = started.data;
    for (let i = 0; i < 300; i++) {
      const input =
        i % 2 === 0 ? { p1: { buttons: { a: true } }, p2: {} } : idle;
      const stepped = await tick(id, input, realCore);
      if (!stepped.ok) throw new Error(stepped.error);
      last = { ...started.data, ...stepped.data };
      for (const cue of stepped.data.cues)
        cues.push(cue.group * 100 + cue.sample);
    }

    expect(last.tick).toBe(300);
    expect(last.timer).toBeLessThan(started.data.roundTimerTicks);
    expect(last.fighters[1].health).toBeLessThan(1000);
    expect(last.fighters[0].health).toBe(1000);
    // The fixture's attack state plays sound 5,0 on its first tick.
    expect(cues).toContain(500);
    await closeMatch(id, realCore);
  });

  it("ends the round at the time limit, then starts the next round on request", async () => {
    const started = await startMatch(request, realCore);
    if (!started.ok) throw new Error(started.error);
    const id = started.data.id;

    // The intros, the fight's 60 ticks, then the time over and the poses.
    let last: MatchSnapshot = started.data;
    for (let i = 0; i < 2000 && !last.roundEnded; i++) {
      const stepped = await tick(id, idle, realCore);
      if (!stepped.ok) throw new Error(stepped.error);
      last = stepped.data;
    }
    expect(last.roundEnded).toBe(true);
    expect(last.outcome).toBe("draw");
    expect(last.roundWinner).toBe(-1);
    expect(last.over).toBe(false);

    const refused = await tick(id, idle, realCore);
    expect(refused.ok).toBe(false);
    if (refused.ok) return;
    expect(refused.error).toContain("nextRound");

    const next = await nextRound(id, realCore);
    expect(next.ok).toBe(true);
    if (!next.ok) return;
    expect(next.data.round).toBe(2);
    expect(next.data.tick).toBe(0);
    expect(next.data.roundEnded).toBe(false);
    await closeMatch(id, realCore);
  });

  it("lets the core play player 2 when p2cpu is set: P2 acts on its own, which it never does without", async () => {
    // P2's state number over 600 idle ticks: it leaves standing (state 0)
    // only when something drives it.
    async function p2States(p2cpu: boolean): Promise<Set<number>> {
      const started = await startMatch({ ...request, p2cpu }, realCore);
      if (!started.ok) throw new Error(started.error);
      const states = new Set<number>();
      for (let i = 0; i < 600; i++) {
        const stepped = await tick(started.data.id, idle, realCore);
        if (!stepped.ok) break;
        states.add(stepped.data.fighters[1].stateNo);
        if (stepped.data.roundEnded) break;
      }
      await closeMatch(started.data.id, realCore);
      return states;
    }

    expect([...(await p2States(false))]).toEqual([0]);
    expect([...(await p2States(true))].some((s) => s !== 0)).toBe(true);
  });

  it("refuses a match of a character that was never mounted, with the core's reason", async () => {
    const started = await startMatch(
      { ...request, p1: "chars/nobody/nobody.def" },
      realCore,
    );

    expect(started.ok).toBe(false);
    if (started.ok) return;
    expect(started.error).toContain("chars/nobody/nobody.def");
  });

  it("refuses to tick a match that was closed", async () => {
    const started = await startMatch(request, realCore);
    if (!started.ok) throw new Error(started.error);
    await closeMatch(started.data.id, realCore);

    const stepped = await tick(started.data.id, idle, realCore);

    expect(stepped.ok).toBe(false);
  });
});

describe("the real game core's drawing data through the bridge", () => {
  it("reads a mounted character's name without loading its sounds", async () => {
    expect(await characterName("chars/fighter/fighter.def", realCore)).toEqual({
      ok: true,
      name: "fighter",
    });
  });

  it("refuses the name of a character that was never mounted, naming it", async () => {
    const result = await characterName("chars/nobody/nobody.def", realCore);

    expect(result.ok).toBe(false);
    if (result.ok) return;
    expect(result.error).toContain("chars/nobody/nobody.def");
  });

  it("loads a character's animations and sprite metadata as the fixture's own files declare them", async () => {
    const loaded = await loadCharacter("chars/fighter/fighter.def", realCore);

    expect(loaded.ok).toBe(true);
    if (!loaded.ok) return;
    const { character } = loaded;
    expect(character.name).toBe("fighter");
    // fighter.air: action 0 (one frame held forever) and action 200 (one frame, 100 ticks).
    expect(character.animations.map((a) => a.number)).toEqual([0, 200]);
    expect(character.animations[1].frames[0]).toMatchObject({
      group: 0,
      image: 0,
      time: 100,
    });
    expect(character.animations[0].frames[0].clsn1).toEqual([]);
    // The sprite file's own header: 57x103, axis (25, 99).
    expect(character.sprites[0].sprites[0]).toMatchObject({
      width: 57,
      height: 103,
      axisX: 25,
      axisY: 99,
    });
    expect(character.sounds).toEqual([]);
  });

  it("loads a character's decoded sounds with numeric format fields and a PCM array", async () => {
    const kfmDir = path.resolve(contentRoot, "..", "reference", "chars", "kfm");
    await mountFiles(contentFiles(kfmDir, "chars/kfm/"), realCore);

    const loaded = await loadCharacter("chars/kfm/kfm.def", realCore);

    expect(loaded.ok).toBe(true);
    if (!loaded.ok) return;
    const sound = loaded.character.sounds[1].sounds[0];
    expect(sound).toMatchObject({
      group: 1,
      sample: 1,
      sampleRate: 11025,
      channels: 1,
      bitsPerSample: 8,
    });
    expect(Array.isArray(sound.pcm)).toBe(true);
    expect(sound.pcm).toHaveLength(2733);
    expect(sound.pcm.slice(1000, 1004)).toEqual([-3072, -4096, -768, -512]);
  });

  it("loads a stage's name, music file, settings, elements in .def order and animation blocks keyed by action number", async () => {
    const loaded = await loadStage("stages/arena.def", realCore);

    expect(loaded.ok).toBe(true);
    if (!loaded.ok) return;
    const { stage } = loaded;
    expect(stage.name).toBe("Training Room");
    expect(stage.musicFile).toBe("arena.wav");
    expect(stage.bgDef).toMatchObject({
      spriteFile: "stage0.sff",
      localCoordWidth: 320,
      localCoordHeight: 240,
      zOffset: 220,
    });
    expect(stage.elements.map((e) => [e.name, e.type])).toEqual([
      ["sky", "normal"],
      ["cloud", "parallax"],
      ["torch", "anim"],
    ]);
    expect(stage.animations["200"].frames.map((f) => f.time)).toEqual([10, 5]);
  });

  it("refuses a stage that was never mounted, naming it", async () => {
    const result = await loadStage("stages/ghost.def", realCore);

    expect(result.ok).toBe(false);
    if (result.ok) return;
    expect(result.error).toContain("stages/ghost.def");
  });

  it("decodes a fighter's sprite to its size and straight-alpha RGBA pixels", async () => {
    const [sprite] = await resolveSprites(
      "chars/fighter/fighter.sff",
      [[0, 0]],
      realCore,
    );

    expect(sprite.ok).toBe(true);
    if (!sprite.ok) return;
    expect([sprite.width, sprite.height]).toEqual([57, 103]);
    expect(sprite.pixels).toHaveLength(57 * 103 * 4);
    // Pinned from the previous character WASM build on the same file.
    expect(createHash("sha256").update(sprite.pixels).digest("hex")).toBe(
      "447230c4ca030fbb13bada85a3266391ff6cc5989c02097a1dfe9c158f52740c",
    );
    const at = (10 * 57 + 10) * 4;
    expect([...sprite.pixels.slice(at, at + 4)]).toEqual([128, 128, 104, 255]);
    expect(sprite.pixels[3]).toBe(0);
  });

  it("decodes the stage's sprites in request order, and reports a sprite the sheet lacks for that request only", async () => {
    const results = await resolveSprites(
      "stages/stage0.sff",
      [
        [2, 0],
        [9, 9],
        [0, 0],
      ],
      realCore,
    );

    expect(results.map((r) => r.ok)).toEqual([true, false, true]);
    const [torch, , sky] = results;
    if (!torch.ok || !sky.ok) return;
    expect([torch.width, torch.height]).toEqual([12, 20]);
    expect([...torch.pixels.slice(0, 3)]).toEqual([240, 130, 30]);
    expect([sky.width, sky.height]).toEqual([320, 160]);
    expect([...sky.pixels.slice(0, 3)]).toEqual([90, 150, 230]);
  });

  it("makes every request an error naming the sheet when it was never mounted", async () => {
    const results = await resolveSprites(
      "chars/nobody/nobody.sff",
      [
        [0, 0],
        [0, 1],
      ],
      realCore,
    );

    expect(results.map((r) => r.ok)).toEqual([false, false]);
    for (const r of results) {
      if (!r.ok) expect(r.error).toContain("chars/nobody/nobody.sff");
    }
  });

  it("carries, in every snapshot, the sprite each stage element shows: the animated element follows its animation as the ticks pass", async () => {
    const started = await startMatch(request, realCore);
    if (!started.ok) throw new Error(started.error);

    // arena.def: sky and cloud are static, the torch plays action 200:
    // sprite 2,0 for 10 ticks, then 2,1 for 5 ticks, looping.
    expect(started.data.layers).toHaveLength(3);
    expect(started.data.layers[2]).toEqual([2, 0]);
    let last = started.data;
    for (let i = 0; i < 12; i++) {
      const stepped = await tick(started.data.id, idle, realCore);
      if (!stepped.ok) throw new Error(stepped.error);
      last = { ...started.data, ...stepped.data };
    }
    expect(last.tick).toBe(12);
    expect(last.layers[2]).toEqual([2, 1]);
    await closeMatch(started.data.id, realCore);
  });
});
