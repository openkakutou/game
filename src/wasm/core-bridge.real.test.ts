// The real game core (`public/wasm/core.wasm`, built by `npm run wasm:core`)
// driven through the bridge with the native build's own test content
// (`native/testdata/content`): proves the JSON contract the bridge validates
// is the one the Go side really writes, not just the one the fake core in
// `core-bridge.test.ts` replays.
import { createHash } from "node:crypto";
import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { beforeAll, describe, expect, it } from "vitest";
import { PLAYER_COUNT } from "../input/pad-assignment.ts";
import {
  characterName,
  frame,
  lifebarFace,
  lifebarGlyph,
  loadCharacter,
  loadStage,
  matchSprites,
  modelMesh,
  mountFiles,
  packFile,
  packSound,
  portrait,
  readStageFile,
  resetCoreBridgeForTests,
  resolveSprites,
  sceneSkin,
  startFlow,
} from "./core-bridge.ts";
import type { CoreFile } from "./core-bridge.ts";
import { LIFEBAR_OP, SCENE_OP, SHADE, SHEET_BODY } from "./core-types.ts";
import type {
  FlowFrame,
  FrameRequest,
  MenuInput,
  StoryboardButton,
} from "./core-types.ts";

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

/** The text as the test's own `Uint8Array`: jsdom's encoder makes another realm's. */
function bytesOf(text: string): Uint8Array {
  return new Uint8Array(new TextEncoder().encode(text));
}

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

const flowRequest = {
  characters: [
    { id: "fighter", files: { def: "chars/fighter/fighter.def" } },
    { id: "rival", files: { def: "chars/rival/rival.def" } },
  ],
  stages: [{ id: "arena", files: { def: "stages/arena.def" } }],
  viewWidth: 640,
  viewHeight: 480,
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

async function play(
  menu: Partial<MenuInput> = {},
  elapsedMs = 0,
  buttons: StoryboardButton[] = [],
): Promise<FlowFrame> {
  const request: FrameRequest = {
    menu: { ...noMenu, ...menu },
    p1: {},
    p2: {},
    elapsedMs,
  };
  if (buttons.length > 0) request.storyboardButtons = buttons;
  const played = await frame(request, realCore);
  if (!played.ok) throw new Error(played.error);
  return played.data;
}

/** Starts a flow and walks it from the title through Versus to the first frame of the match. */
async function playToMatch(
  request = flowRequest,
  firstFighterButton?: StoryboardButton,
): Promise<FlowFrame> {
  const started = await startFlow(request, realCore);
  if (!started.ok) throw new Error(started.error);
  const steps: Partial<MenuInput>[] = [
    { confirm: true }, // the title
    { down: true },
    { down: true },
    { down: true },
    { down: true },
    { down: true },
    { down: true },
    { down: true },
    { down: true },
    { down: true },
    { confirm: true }, // Versus is the tenth mode
    { confirm: true }, // both fighters
    { confirm: true },
    { confirm: true }, // the stage
    { confirm: true }, // the setup
  ];
  let shown = await play();
  for (const [i, step] of steps.entries()) {
    // The button a player confirms a character with chooses its palette.
    if (i === 11 && firstFighterButton !== undefined) {
      shown = await play({}, 0, [firstFighterButton]);
    } else {
      shown = await play(step);
    }
  }
  for (let i = 0; i < 600 && shown.screen === "versus"; i++) {
    shown = await play({}, 16.7);
  }
  return shown;
}

beforeAll(async () => {
  resetCoreBridgeForTests();
  const mounted = await mountFiles(contentFiles(contentRoot), realCore);
  if (!mounted.ok)
    throw new Error(`cannot mount the content: ${mounted.error}`);
});

describe("the real game core's screen flow through the bridge", () => {
  it("refuses a frame before a flow was started", async () => {
    const played = await frame(
      { menu: noMenu, p1: {}, p2: {}, elapsedMs: 0 },
      realCore,
    );

    expect(played.ok).toBe(false);
    if (played.ok) return;
    expect(played.error).toContain("startFlow");
  });

  it("takes the input of exactly as many players as the web has (PLAYER_COUNT) and refuses a further one", async () => {
    await startFlow(flowRequest, realCore);
    const players = Array.from({ length: PLAYER_COUNT + 1 }, (_, i) => i + 1);
    const results = [];
    for (const player of players) {
      const request = {
        menu: noMenu,
        p1: {},
        p2: {},
        elapsedMs: 0,
        [`p${player}`]: {},
        ...(player >= 3 ? { [`menu${player}`]: noMenu } : {}),
      };
      const played = await frame(request as FrameRequest, realCore);
      results.push(played.ok);
    }

    expect(results).toEqual([
      ...players.slice(0, PLAYER_COUNT).map(() => true),
      false,
    ]);
  });

  it("refuses a flow over a character that was never mounted, with the core's reason", async () => {
    const started = await startFlow(
      {
        ...flowRequest,
        characters: [
          { id: "nobody", files: { def: "chars/nobody/nobody.def" } },
        ],
      },
      realCore,
    );

    expect(started.ok).toBe(false);
    if (started.ok) return;
    expect(started.error).toContain("chars/nobody/nobody.def");
  });

  it("draws the title from the screenpack, whose files the core hands over", async () => {
    await startFlow(flowRequest, realCore);

    const title = await play();

    expect(title.screen).toBe("title");
    expect(title.match).toBeNull();
    expect(title.ops.length).toBeGreaterThan(0);
    const logo = title.ops.find(
      (op) => op.kind === "image" && op.path === "images/logo.png",
    );
    expect(logo).toBeDefined();
    if (logo?.kind !== "image") return;
    const file = await packFile(logo.source, logo.path, realCore);
    expect(file.ok).toBe(true);
    if (!file.ok) return;
    expect([...file.data.slice(1, 4)]).toEqual([0x50, 0x4e, 0x47]); // "PNG"
    const font = title.ops.find((op) => op.kind === "text");
    expect(font).toMatchObject({ fontPath: "fonts/NotoSans-Bold.ttf" });
  });

  it("refuses a screenpack file it does not have, naming it", async () => {
    await startFlow(flowRequest, realCore);
    await play();

    const file = await packFile(0, "images/none.png", realCore);

    expect(file.ok).toBe(false);
    if (file.ok) return;
    expect(file.error).toContain("none.png");
  });

  it("hands over the file of a menu sound the title plays, and none for a sound no file names", async () => {
    await startFlow(flowRequest, realCore);
    await play();

    const confirm = await packSound("title", "confirm", realCore);
    const unknown = await packSound("title", "nosuchsound", realCore);

    expect(confirm.ok).toBe(true);
    if (!confirm.ok) return;
    expect(String.fromCharCode(...(confirm.data?.slice(0, 4) ?? []))).toMatch(
      /^(RIFF|OggS)$/,
    );
    expect(unknown).toEqual({ ok: true, data: null });
  });

  it("reports a character with no portrait sprite as an error for that portrait only", async () => {
    await startFlow(flowRequest, realCore);

    const small = await portrait(0, false, realCore);

    expect(small.ok).toBe(false);
  });

  it("opens the main menu on a confirm", async () => {
    await startFlow(flowRequest, realCore);
    await play();

    const menu = await play({ confirm: true });

    expect(menu.screen).toBe("title");
    expect(menu.cues).toEqual([{ sound: "confirm", screen: "title" }]);
  });

  it("plays Versus from the title to the match, and the match runs on the elapsed time", async () => {
    const shown = await playToMatch();

    expect(shown.screen).toBe("match");
    expect(shown.defs).toEqual({
      p1: "chars/fighter/fighter.def",
      p2: "chars/fighter/fighter.def",
      mates: [],
      stage: "stages/arena.def",
    });
    expect(shown.match?.round).toBe(1);
    expect(shown.match?.roundsToWin).toEqual([2, 2]);
    expect(shown.match?.fighters[1]).toMatchObject({ health: 1000 });
    // The scene draws both fighters' stand sprite, player 2's under player 1's.
    const fighterSprites = (shown.match?.scene.ops ?? []).flatMap((op) =>
      op.kind === SCENE_OP.SPRITE && op.sheet >= 0 && op.shade === SHADE.TEXTURE
        ? [[op.sheet, op.group, op.image]]
        : [],
    );
    expect(fighterSprites).toEqual([
      [1, 0, 0],
      [0, 0, 0],
    ]);
    const first = shown.match?.tick ?? -1;

    const later = await play({}, 34);

    expect((later.match?.tick ?? 0) - first).toBe(2);
  });

  it("hands the stage's queued sprites to a decoder with their sheets as signed numbers", async () => {
    await playToMatch();
    const core = (
      globalThis as unknown as {
        OpenKakutouCore: { takeStageJobs(): { jobs: Int32Array } | null };
      }
    ).OpenKakutouCore;

    const taken = core.takeStageJobs();

    // The stage's sprites the first frames named wait: nothing has taken them (no loading step runs here).
    expect(taken).not.toBeNull();
    if (taken === null) return;
    expect(taken.jobs).toBeInstanceOf(Int32Array);
    const sheets = Array.from(taken.jobs).filter((_, i) => i % 3 === 0);
    expect(sheets.length).toBeGreaterThan(0);
    for (const sheet of sheets) expect([-1, -4]).toContain(sheet);
  });

  it("draws the lifebar from the mounted lifebar sheet: its ops name sprites the core decodes", async () => {
    const shown = await playToMatch();

    expect(shown.lifebar?.sheet).toBe("lifebars/default/fight.sff");
    expect(shown.lifebar?.calls).toBe(false);
    expect(shown.lifebar?.texts).toEqual(["fighter", "fighter", "99"]);
    expect(shown.lifebar?.ops[0]).toEqual([0, 1, 0, 8, 8, 132, 12, 0]);
    // The first ticks of a round are under the lifebar's fade in: a fill over everything, last.
    expect(shown.lifebar?.ops.at(-1)?.[0]).toBe(LIFEBAR_OP.FILL);
    expect(
      shown.lifebar?.ops.filter((op) => op[0] !== LIFEBAR_OP.FILL).at(-1),
    ).toEqual([3, 2, 154, 15]);
    const [sprite] = await resolveSprites(
      shown.lifebar?.sheet ?? "",
      [[1, 0]],
      realCore,
    );
    expect(sprite.ok).toBe(true);
  });

  it("accepts a match frame of the full lifebar carrying all six op kinds and the round's fade, with the face and glyph fields the core derives", async () => {
    const appearance = {
      name: "config/appearance.json",
      bytes: new Uint8Array(
        Buffer.from('{"screenpack":"default","lifebar":"full"}'),
      ),
    };
    const set = await mountFiles([appearance], realCore);
    if (!set.ok) throw new Error(set.error);
    try {
      const shown = await playToMatch();

      expect(shown.lifebar?.sheet).toBe("lifebars/full/fight.sff");
      expect(shown.lifebar?.calls).toBe(true);
      const codes = new Set(shown.lifebar?.ops.map((op) => op[0]));
      expect([...codes].sort((a, b) => a - b)).toEqual([0, 1, 2, 3, 4, 5, 11]);
      const ofCode = (code: number) =>
        shown.lifebar?.ops.filter((op) => op[0] === code) ?? [];
      expect(ofCode(LIFEBAR_OP.FACE)[0]).toEqual([1, 0, 5, 11, 57, 103, 0]);
      expect(ofCode(LIFEBAR_OP.GLYPH)[0]).toEqual([
        2, 1, 0, 57, 150.5, 10, 9, 13,
      ]);
    } finally {
      // The bridge mounts a name once per page: a fresh core drops the appearance.
      resetCoreBridgeForTests();
      await mountFiles(contentFiles(contentRoot), realCore);
    }
  });

  it("has no lifebar on the title, where the web's own bars are never wanted", async () => {
    await startFlow(flowRequest, realCore);

    const title = await play();

    expect(title.lifebar).toBeNull();
  });

  it("answers for a face and a glyph the test lifebar lacks with the core's reason, without throwing", async () => {
    await playToMatch();

    const face = await lifebarFace(0, realCore);
    const glyph = await lifebarGlyph(99, 0, 65, realCore);

    expect(face).toEqual({
      ok: false,
      error: "the lifebar names no face sprite",
    });
    expect(glyph).toEqual({
      ok: false,
      error: "font 99 has no glyph 'A' in bank 0",
    });
  });

  it("pauses the match on back and holds its ticks", async () => {
    await playToMatch();

    const paused = await play({ back: true });
    const later = await play({}, 100);

    expect(paused.screen).toBe("pause");
    expect(paused.match).not.toBeNull();
    expect(later.match?.tick).toBe(paused.match?.tick);
  });

  it("carries, in every frame, the sprite each stage element shows: the animated element follows its animation as the ticks pass", async () => {
    let shown = await playToMatch();
    const tiles = (frame: FlowFrame) =>
      (frame.match?.scene.ops ?? []).flatMap((op) =>
        op.kind === SCENE_OP.TILES ? [op] : [],
      );

    // arena.def: sky and cloud are static, the torch plays action 200:
    // sprite 2,0 for 10 ticks, then 2,1 for 5 ticks, looping. Only the copies
    // the view shows are sent, so the torch is checked in the frames it shows.
    expect(tiles(shown)).toHaveLength(3);
    const seen: number[][] = [];
    for (let i = 0; i < 200 && (shown.match?.tick ?? 0) < 30; i++) {
      const torch = tiles(shown).find((op) => op.group === 2);
      if (torch !== undefined) {
        expect([torch.sheet, torch.group]).toEqual([-1, 2]);
        expect(torch.colour).toEqual([1, 1, 1, 1]);
        seen.push([shown.match?.tick ?? -1, torch.image]);
      }
      shown = await play({}, 16.7);
    }
    expect(seen.length).toBeGreaterThan(0);
    for (const [tick, image] of seen) {
      expect(image, `torch image at tick ${tick}`).toBe(
        (tick % 15) / 10 < 1 ? 0 : 1,
      );
    }
  });

  it("hands over each sprite the match draws once, decoded, and none again for the next frame", async () => {
    await playToMatch();
    const first = await matchSprites(realCore);

    expect(first.ok).toBe(true);
    if (!first.ok) return;
    const keys = first.sprites.map((s) => `${s.sheet},${s.group},${s.image}`);
    expect(keys).toContain("0,0,0");
    expect(keys).toContain("1,0,0");
    expect(new Set(keys).size).toBe(keys.length);
    const fighter = first.sprites.find((s) => s.sheet === 0);
    expect([fighter?.width, fighter?.height]).toEqual([57, 103]);
    expect(fighter?.pixels).toHaveLength(57 * 103 * 4);

    await play({}, 16.7);
    const again = await matchSprites(realCore);
    expect(again).toEqual({ ok: true, sprites: [] });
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

  it("loads a character's name and sounds as the fixture's own files declare them", async () => {
    const loaded = await loadCharacter("chars/fighter/fighter.def", realCore);

    expect(loaded.ok).toBe(true);
    if (!loaded.ok) return;
    const { character } = loaded;
    expect(character.name).toBe("fighter");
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
    expect(sound.pcm).toBeInstanceOf(Int16Array);
    expect(sound.pcm).toHaveLength(2733);
    expect(Array.from(sound.pcm.slice(1000, 1004))).toEqual([
      -3072, -4096, -768, -512,
    ]);
  });

  it("loads a stage's name, music file and settings", async () => {
    const loaded = await loadStage("stages/arena.def", realCore);

    expect(loaded.ok).toBe(true);
    if (!loaded.ok) return;
    const { stage } = loaded;
    expect(stage.name).toBe("Training Room");
    expect(stage.musicFile).toBe("arena.wav");
    expect(stage.spriteFiles).toEqual(["stages/stage0.sff", "stage0.sff"]);
    expect(stage.musicFiles).toEqual(["stages/arena.wav", "arena.wav"]);
    expect(stage.bgDef).toMatchObject({
      spriteFile: "stage0.sff",
      localCoordWidth: 320,
      localCoordHeight: 240,
      zOffset: 220,
    });
  });

  it("reads a stage's definition without mounting it", async () => {
    const def = bytesOf(
      "\ufeff[Info]\nname = x\n[BGDef] ; the background\nspr = stages\\x.sff\n",
    );
    expect(await readStageFile("stages/x.def", def, realCore)).toEqual({
      ok: true,
      data: {
        isStage: true,
        spriteFile: "stages\\x.sff",
        spriteFiles: ["stages/stages/x.sff", "stages/x.sff"],
      },
    });
    expect((await loadStage("stages/x.def", realCore)).ok).toBe(false);
  });

  it("tells a definition that only mentions a stage's section in a comment", async () => {
    const def = bytesOf("; [BGDef]\n[Info]\nname = x\n");
    expect(await readStageFile("stages/x.def", def, realCore)).toEqual({
      ok: true,
      data: { isStage: false, spriteFile: "", spriteFiles: [] },
    });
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
});

describe("the real game core's 3D character through the bridge", () => {
  const mannequinRoot = path.resolve(
    import.meta.dirname,
    "..",
    "..",
    "native",
    "testdata",
    "model3d",
    "mannequin",
  );
  const commonRoot = path.resolve(import.meta.dirname, "..", "..", "common");

  async function playMannequinMatch(): Promise<void> {
    const files = contentFiles(mannequinRoot, "chars/mannequin/");
    files.push({
      name: "common/common1.cns.zss",
      bytes: new Uint8Array(
        readFileSync(path.join(commonRoot, "common1.cns.zss")),
      ),
    });
    const mounted = await mountFiles(files, realCore);
    if (!mounted.ok) throw new Error(mounted.error);
    const started = await startFlow(
      {
        ...flowRequest,
        characters: [
          {
            id: "mannequin",
            files: { def: "chars/mannequin/mannequin.def" },
          },
        ],
      },
      realCore,
    );
    if (!started.ok) throw new Error(started.error);
    let shown = await play();
    shown = await play({ confirm: true });
    for (let i = 0; i < 9; i++) shown = await play({ down: true });
    for (const step of [1, 2, 3, 4, 5]) {
      shown = await play({ confirm: true }, step);
    }
    for (let i = 0; i < 900 && shown.screen !== "match"; i++) {
      shown = await play({}, 16.7);
    }
    expect(shown.screen).toBe("match");
  }

  it("sends the mannequin's mesh once and its bodies in the scene every frame, and refuses a sheet that has no model", async () => {
    await playMannequinMatch();

    const mesh = await modelMesh(0, realCore);
    expect(mesh.ok).toBe(true);
    if (!mesh.ok) return;
    expect(mesh.jointCount).toBeGreaterThan(1);
    expect(mesh.primitives.length).toBeGreaterThan(0);
    expect(mesh.vertexShader).toContain("gl_Position");
    expect(mesh.fragmentShader).toContain("frag");

    const shown = await play({}, 16.7);
    const scene = shown.match?.scene;
    expect(scene?.bodies).toHaveLength(2);
    const skin = await sceneSkin(realCore);
    for (const body of scene?.bodies ?? []) {
      expect(body.matrix).toHaveLength(16);
      expect(body.skinLength).toBe(12 * mesh.jointCount);
      expect(body.skin + body.skinLength).toBeLessThanOrEqual(skin.length);
    }
    expect(
      (scene?.ops ?? []).filter(
        (op) =>
          op.kind === SCENE_OP.SPRITE &&
          op.sheet === SHEET_BODY &&
          op.shade === SHADE.TEXTURE,
      ),
    ).toHaveLength(2);

    expect((await modelMesh(5, realCore)).ok).toBe(false);
  });
});

/** A character of the fixtures' sprite sheet with two palettes: every colour red in the first, blue in the second. */
function twinCharacter(): CoreFile[] {
  const act = (r: number, g: number, b: number): Uint8Array => {
    const bytes = new Uint8Array(768);
    for (let i = 0; i < 256; i++) bytes.set([r, g, b], i * 3);
    return bytes;
  };
  const dir = path.join(contentRoot, "chars", "fighter");
  const read = (ext: string): Uint8Array =>
    new Uint8Array(readFileSync(path.join(dir, `fighter.${ext}`)));
  const def = `${Buffer.from(read("def")).toString()}\npal1 = red.act\npal2 = blue.act\n`;
  const file = (name: string, bytes: Uint8Array): CoreFile => ({
    name: `chars/twin/${name}`,
    bytes,
  });
  return [
    file(
      "twin.def",
      new Uint8Array(Buffer.from(def.replace(/fighter\./g, "twin."))),
    ),
    file("twin.cmd", read("cmd")),
    file("twin.cns", read("cns")),
    file("twin.sff", read("sff")),
    file("twin.air", read("air")),
    file("red.act", act(200, 0, 0)),
    file("blue.act", act(0, 0, 200)),
  ];
}

describe("a mirror match: two fighters of one character with two palettes", () => {
  it("draws each fighter's sheet in its own palette, and a plain request in the sheet's own", async () => {
    const mounted = await mountFiles(twinCharacter(), realCore);
    expect(mounted.ok).toBe(true);
    const shown = await playToMatch({
      ...flowRequest,
      characters: [{ id: "twin", files: { def: "chars/twin/twin.def" } }],
    });
    expect(shown.screen).toBe("match");
    const sheet = "chars/twin/twin.sff";
    const at = (10 * 57 + 10) * 4;

    const taken = await matchSprites(realCore);
    if (!taken.ok) throw new Error(taken.error);
    const one = taken.sprites.find((s) => s.sheet === 0 && s.group === 0);
    const two = taken.sprites.find((s) => s.sheet === 1 && s.group === 0);
    const [plain] = await resolveSprites(sheet, [[0, 0]], realCore);

    if (!one || !two || !plain.ok) throw new Error("a sprite is missing");
    expect(Array.from(one.pixels.slice(at, at + 4))).toEqual([200, 0, 0, 255]);
    expect(Array.from(two.pixels.slice(at, at + 4))).toEqual([0, 0, 200, 255]);
    expect(Array.from(plain.pixels.slice(at, at + 4))).toEqual([
      128, 128, 104, 255,
    ]);
  });

  it("gives the palette of the button a player confirmed with, and the other fighter the next free one", async () => {
    const mounted = await mountFiles(twinCharacter(), realCore);
    expect(mounted.ok).toBe(true);
    const shown = await playToMatch(
      {
        ...flowRequest,
        characters: [{ id: "twin", files: { def: "chars/twin/twin.def" } }],
      },
      "b",
    );
    expect(shown.screen).toBe("match");
    const at = (10 * 57 + 10) * 4;

    const taken = await matchSprites(realCore);
    if (!taken.ok) throw new Error(taken.error);
    const one = taken.sprites.find((s) => s.sheet === 0 && s.group === 0);
    const two = taken.sprites.find((s) => s.sheet === 1 && s.group === 0);

    // Button b is palette 2 (this character writes no keymap): blue. Player 2
    // confirmed with no button and takes its first default free, 1: red.
    if (!one || !two) throw new Error("a sprite is missing");
    expect(Array.from(one.pixels.slice(at, at + 4))).toEqual([0, 0, 200, 255]);
    expect(Array.from(two.pixels.slice(at, at + 4))).toEqual([200, 0, 0, 255]);
  });
});
