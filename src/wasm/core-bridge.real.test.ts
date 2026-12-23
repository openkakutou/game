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
  fighterPose,
  frame,
  lifebarFace,
  lifebarGlyph,
  loadCharacter,
  loadStage,
  modelMesh,
  mountFiles,
  packFile,
  packSound,
  portrait,
  resetCoreBridgeForTests,
  resolveFighterSprites,
  resolveSprites,
  resolveUnmaskedSprites,
  startFlow,
} from "./core-bridge.ts";
import type { CoreFile } from "./core-bridge.ts";
import { LIFEBAR_OP } from "./core-types.ts";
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
    expect(shown.match?.fighters[1]).toMatchObject({
      health: 1000,
      facing: -1,
    });
    expect(shown.match?.fighters[0].frame).toEqual({
      group: 0,
      image: 0,
      x: 0,
      y: 0,
      flip: "",
      blend: "",
    });
    const first = shown.match?.tick ?? -1;

    const later = await play({}, 34);

    expect((later.match?.tick ?? 0) - first).toBe(2);
  });

  it("draws the lifebar from the mounted lifebar sheet: its ops name sprites the core decodes", async () => {
    const shown = await playToMatch();

    expect(shown.lifebar?.sheet).toBe("lifebars/default/fight.sff");
    expect(shown.lifebar?.calls).toBe(false);
    expect(shown.lifebar?.texts).toEqual(["fighter", "fighter", "99"]);
    expect(shown.lifebar?.ops[0]).toEqual([0, 1, 0, 8, 8, 132, 12, 0]);
    expect(shown.lifebar?.ops.at(-1)).toEqual([3, 2, 154, 15]);
    const [sprite] = await resolveSprites(
      shown.lifebar?.sheet ?? "",
      [[1, 0]],
      realCore,
    );
    expect(sprite.ok).toBe(true);
  });

  it("accepts a match frame of the full lifebar carrying all six op kinds, with the face and glyph fields the core derives", async () => {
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
      expect([...codes].sort()).toEqual([0, 1, 2, 3, 4, 5]);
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
    expect(glyph).toEqual({ ok: false, error: "no lifebar font 99" });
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

    // arena.def: sky and cloud are static, the torch plays action 200:
    // sprite 2,0 for 10 ticks, then 2,1 for 5 ticks, looping.
    expect(shown.match?.layers.behind).toHaveLength(3);
    for (let i = 0; i < 200 && (shown.match?.tick ?? 0) < 12; i++) {
      shown = await play({}, 16.7);
    }
    expect(shown.match?.tick).toBe(12);
    // The torch follows the camera (delta 1), so its 12 x 20 sprite is drawn at the camera's zoom.
    const zoom = shown.match?.zoom ?? 0;
    expect(shown.match?.layers.behind[2]).toMatchObject({
      group: 2,
      image: 1,
      masked: true,
      passes: [{ shade: "sprite", blend: "normal", weight: 1 }],
    });
    expect(shown.match?.layers.behind[2]?.width).toBeCloseTo(12 * zoom, 9);
    expect(shown.match?.layers.behind[2]?.height).toBeCloseTo(20 * zoom, 9);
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

  it("loads a character's sprite metadata as the fixture's own files declare them", async () => {
    const loaded = await loadCharacter("chars/fighter/fighter.def", realCore);

    expect(loaded.ok).toBe(true);
    if (!loaded.ok) return;
    const { character } = loaded;
    expect(character.name).toBe("fighter");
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

  it("decodes a stage sprite opaque for a layer with mask -1, the same size as the plain decoding", async () => {
    const [torch, missing] = await resolveUnmaskedSprites(
      "stages/stage0.sff",
      [
        [2, 0],
        [9, 9],
      ],
      realCore,
    );

    expect(missing?.ok).toBe(false);
    if (!torch?.ok) throw new Error("the torch sprite did not decode");
    expect([torch.width, torch.height]).toEqual([12, 20]);
    expect([...torch.pixels.slice(0, 4)]).toEqual([240, 130, 30, 255]);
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

  it("sends the mannequin's mesh once and its pose every frame, and refuses a sheet that has no model", async () => {
    await playMannequinMatch();

    const mesh = await modelMesh(0, realCore);
    expect(mesh.ok).toBe(true);
    if (!mesh.ok) return;
    expect(mesh.jointCount).toBeGreaterThan(1);
    expect(mesh.primitives.length).toBeGreaterThan(0);

    const pose = await fighterPose(0, realCore);
    expect(pose.ok).toBe(true);
    if (!pose.ok) return;
    expect(pose.placement).toHaveLength(16);
    expect(pose.skin).toHaveLength(12 * mesh.jointCount);

    expect((await modelMesh(5, realCore)).ok).toBe(false);
    expect((await fighterPose(7, realCore)).ok).toBe(false);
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

    const [one] = await resolveFighterSprites(0, sheet, [[0, 0]], realCore);
    const [two] = await resolveFighterSprites(1, sheet, [[0, 0]], realCore);
    const [plain] = await resolveSprites(sheet, [[0, 0]], realCore);

    if (!one.ok || !two.ok || !plain.ok) throw new Error("a sprite failed");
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
    const sheet = "chars/twin/twin.sff";
    const at = (10 * 57 + 10) * 4;

    const [one] = await resolveFighterSprites(0, sheet, [[0, 0]], realCore);
    const [two] = await resolveFighterSprites(1, sheet, [[0, 0]], realCore);

    // Button b is palette 2 (this character writes no keymap): blue. Player 2
    // confirmed with no button and takes its first default free, 1: red.
    if (!one.ok || !two.ok) throw new Error("a sprite failed");
    expect(Array.from(one.pixels.slice(at, at + 4))).toEqual([0, 0, 200, 255]);
    expect(Array.from(two.pixels.slice(at, at + 4))).toEqual([200, 0, 0, 255]);
  });
});
