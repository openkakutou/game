import { readFileSync } from "node:fs";
import path from "node:path";
import { beforeEach, describe, expect, it, vi } from "vitest";
import {
  characterName,
  coreName,
  dialoguePicture,
  frame,
  lifebarFace,
  lifebarGlyph,
  loadCharacter,
  loadStage,
  loadStageModel,
  matchLoad,
  matchSprites,
  missingFiles,
  modelMesh,
  mountFiles,
  packFile,
  packSound,
  portrait,
  readStageFile,
  resetCoreBridgeForTests,
  resolveSprites,
  sceneSkin,
  sharedSound,
  stageFrame,
  startFlow,
  storyboardGlyph,
  storyboardMusic,
  storyboardSound,
  storyboardSprite,
} from "./core-bridge.ts";
import { MESH_STRIDE, SCENE_OP, SHADE } from "./core-types.ts";
import type { FlowRequest, FrameRequest } from "./core-types.ts";
import type { DecodeJob, DecodedSprite } from "./decode-pool.ts";

// A fake core: the Go runtime glue is replaced by a tiny script whose
// `Go.run` publishes `OpenKakutouCore`, so the bridge's own loading,
// envelope parsing and validation run for real against replies the test
// controls. The real module is exercised by `core-bridge.real.test.ts`.
const emptyWasmModule = new Uint8Array([0, 0x61, 0x73, 0x6d, 1, 0, 0, 0]);

const fakeGlue = `
globalThis.Go = class {
  constructor() { this.importObject = {}; }
  async run() { globalThis.OpenKakutouCore = globalThis.__fakeCore; }
};`;

interface FakeCore {
  mount: ReturnType<typeof vi.fn>;
  startFlow: ReturnType<typeof vi.fn>;
  frame: ReturnType<typeof vi.fn>;
  packFile: ReturnType<typeof vi.fn>;
  packSound: ReturnType<typeof vi.fn>;
  portrait: ReturnType<typeof vi.fn>;
  dialoguePicture: ReturnType<typeof vi.fn>;
  lifebarFace: ReturnType<typeof vi.fn>;
  modelMesh: ReturnType<typeof vi.fn>;
  matchSprites: ReturnType<typeof vi.fn>;
  matchLoad: ReturnType<typeof vi.fn>;
  takeStageJobs: ReturnType<typeof vi.fn>;
  beginStageModel: ReturnType<typeof vi.fn>;
  stepStageModel: ReturnType<typeof vi.fn>;
  stageModel: ReturnType<typeof vi.fn>;
  stageFrame: ReturnType<typeof vi.fn>;
  requeueStageJobs: ReturnType<typeof vi.fn>;
  sceneSkin: ReturnType<typeof vi.fn>;
  lifebarGlyph: ReturnType<typeof vi.fn>;
  loadCharacter: ReturnType<typeof vi.fn>;
  soundData: ReturnType<typeof vi.fn>;
  sharedSound: ReturnType<typeof vi.fn>;
  characterName: ReturnType<typeof vi.fn>;
  missingFiles: ReturnType<typeof vi.fn>;
  loadStage: ReturnType<typeof vi.fn>;
  readStageFile: ReturnType<typeof vi.fn>;
  resolveSprites: ReturnType<typeof vi.fn>;
  storyboardSprite: ReturnType<typeof vi.fn>;
  storyboardGlyph: ReturnType<typeof vi.fn>;
  storyboardSound: ReturnType<typeof vi.fn>;
  storyboardMusic: ReturnType<typeof vi.fn>;
}

function installFakeCore(): FakeCore {
  const fake: FakeCore = {
    mount: vi.fn(() => '{"ok":true}'),
    startFlow: vi.fn(() => '{"ok":true}'),
    frame: vi.fn(),
    packFile: vi.fn(),
    packSound: vi.fn(),
    portrait: vi.fn(),
    dialoguePicture: vi.fn(),
    lifebarFace: vi.fn(),
    modelMesh: vi.fn(),
    matchSprites: vi.fn(),
    matchLoad: vi.fn(() => 0),
    takeStageJobs: vi.fn(() => null),
    beginStageModel: vi.fn(() => ({})),
    stepStageModel: vi.fn(() => ({ done: true, progress: 1 })),
    stageModel: vi.fn(() => null),
    stageFrame: vi.fn(() => null),
    requeueStageJobs: vi.fn(),
    sceneSkin: vi.fn(),
    lifebarGlyph: vi.fn(),
    loadCharacter: vi.fn(),
    soundData: vi.fn(),
    sharedSound: vi.fn(),
    characterName: vi.fn(),
    missingFiles: vi.fn(),
    loadStage: vi.fn(),
    readStageFile: vi.fn(),
    resolveSprites: vi.fn(),
    storyboardSprite: vi.fn(),
    storyboardGlyph: vi.fn(),
    storyboardSound: vi.fn(),
    storyboardMusic: vi.fn(),
  };
  (globalThis as unknown as { __fakeCore: FakeCore }).__fakeCore = fake;
  return fake;
}

const loadOptions = {
  fetchWasmExecSource: async () => fakeGlue,
  fetchWasmBytes: async () => emptyWasmModule,
};

/** The flags of a fighter's own sound: no channel, none of the special kinds. */
const plainCue = {
  channel: -1,
  common: false,
  stop: false,
  lowPriority: false,
  lifebar: false,
  id: 1,
  owner: 0,
  priority: 0,
  freqMul: 1,
  plays: 1,
  loopStart: 0,
  loopEnd: 0,
  startPosition: 0,
  left: 1,
  right: 1,
};

/** A sprite op as the core writes it: sheet 1, group 5, image 2, a quad, white. */
const spriteOp = [1, 1, 5, 2, 0, 0, 10, 20, 50, 20, 50, 60, 10, 60, 1, 1, 1, 1];

/** The scene a frame carries: one sprite, one flat colour, one 3D body. */
function sceneObject(
  overrides: Record<string, unknown> = {},
): Record<string, unknown> {
  return {
    ops: [[0, 0, 0, 320, 0, 320, 240, 0, 240, 0, 0, 0, 0.5], spriteOp, [6, 0]],
    bodies: [[0, ...Array.from({ length: 16 }, (_, i) => i), 80, 120, 0, 12]],
    ...overrides,
  };
}

function snapshotObject(
  overrides: Record<string, unknown> = {},
): Record<string, unknown> {
  return {
    ok: true,
    tick: 3,
    round: 1,
    timer: 5997,
    roundEnded: false,
    outcome: "none",
    over: false,
    winner: -1,
    roundWinner: -1,
    wins: [0, 0],
    fighters: [
      {
        slot: 0,
        side: 0,
        sheet: 0,
        standby: false,
        stateNo: 0,
        health: 1000,
        power: 0,
        lifeMax: 1000,
        powerMax: 3000,
      },
      {
        slot: 1,
        side: 1,
        sheet: 1,
        standby: false,
        stateNo: 0,
        health: 900,
        power: 150,
        lifeMax: 1000,
        powerMax: 3000,
      },
    ],
    cues: [{ slot: 1, group: 5, sample: 0, ...plainCue }],
    soundGains: [[1, 0.7, 1.3]],
    scene: sceneObject(),
    ...overrides,
  };
}

/** What a frame's match adds to the snapshot: the HUD values and the fit in the view. */
const hudValues = {
  roundTimerTicks: 5940,
  roundsToWin: [2, 2],
  paused: false,
  demo: false,
  barsHidden: false,
  matchGen: 1,
  loading: 0,
};

/** A frame's lifebar field with one sprite and one text. */
function lifebarObject(
  overrides: Record<string, unknown> = {},
): Record<string, unknown> {
  return {
    sheet: "lifebars/default/fight.sff",
    calls: false,
    faces: new Array(16).fill(0),
    layers: [],
    owners: [],
    ops: [
      [0, 1, 0, 8, 8, 132, 12, 0],
      [3, 0, 40, 4],
    ],
    texts: ["99"],
    ...overrides,
  };
}

/** A frame's storyboard field: a clear color, a sprite, a music to play and a sound. */
function storyboardObject(
  overrides: Record<string, unknown> = {},
): Record<string, unknown> {
  return {
    id: 1,
    width: 320,
    height: 240,
    ops: [
      [0, 0, 0, 320, 240, 1, 2, 3, 1, 0, 0],
      [1, 9000, 1, 10, 20, 64, 48, 0, 1, 1, 0.5],
    ],
    music: [[1, "chars/a/story/intro.mp3", 1, 80, 0, 0, 0, 1, -1, 0]],
    sounds: [[3, 1, 100, 0, 0]],
    ...overrides,
  };
}

/** A frame reply with the shape the core writes (see `native/internal/core/flowframe.go`). */
function frameObject(
  overrides: Record<string, unknown> = {},
): Record<string, unknown> {
  return {
    ok: true,
    screen: "match",
    pack: "default",
    appearanceGen: 0,
    audio: { master: 100, music: 100, effects: 100 },
    ops: [],
    glyphs: [],
    match: snapshotObject(hudValues),
    defs: ["chars/a/a.def", "chars/b/b.def", "stages/s.def"],
    banner: "",
    lifebar: null,
    storyboard: null,
    cues: [],
    saves: [],
    ...overrides,
  };
}

const sharedFixture = (name: string): string =>
  readFileSync(
    path.resolve(
      import.meta.dirname,
      "../../native/internal/core/testdata",
      name,
    ),
    "utf-8",
  );

const flowRequest: FlowRequest = {
  characters: [{ id: "a", files: { def: "chars/a/a.def" } }],
  stages: [{ id: "s", files: { def: "stages/s.def" } }],
  viewWidth: 960,
  viewHeight: 720,
};

const frameRequest: FrameRequest = {
  menu: {
    up: false,
    down: true,
    left: false,
    right: false,
    confirm: false,
    back: false,
    pause: false,
  },
  p1: { right: true },
  p2: { buttons: { a: true } },
  elapsedMs: 16.7,
};

let core: FakeCore;
beforeEach(() => {
  resetCoreBridgeForTests();
  core = installFakeCore();
});

describe("startFlow", () => {
  it("sends the roster, the stages and the view size as JSON", async () => {
    const result = await startFlow(flowRequest, loadOptions);

    expect(result.ok).toBe(true);
    expect(JSON.parse(core.startFlow.mock.calls[0][0])).toEqual(flowRequest);
  });

  it("returns the core's reason when the flow cannot start", async () => {
    core.startFlow.mockReturnValue(
      '{"ok":false,"error":{"reason":"invalid request: character \\"a\\": no file mounted"}}',
    );

    const result = await startFlow(flowRequest, loadOptions);

    expect(result).toEqual({
      ok: false,
      error: 'invalid request: character "a": no file mounted',
    });
  });
});

describe("frame", () => {
  it("sends the menu inputs, the held inputs and the elapsed time as JSON", async () => {
    core.frame.mockReturnValue(JSON.stringify(frameObject()));

    await frame(frameRequest, loadOptions);

    expect(JSON.parse(core.frame.mock.calls[0][0])).toEqual(frameRequest);
  });

  it("sends the inputs of players 3 and 4 when the request has them", async () => {
    core.frame.mockReturnValue(JSON.stringify(frameObject()));
    const request: FrameRequest = {
      ...frameRequest,
      menu3: { ...frameRequest.menu, down: false, confirm: true },
      p3: { up: true },
      p4: { buttons: { b: true } },
    };

    await frame(request, loadOptions);

    expect(JSON.parse(core.frame.mock.calls[0][0])).toEqual(request);
  });

  it("hands over the files the game wrote, by name and text", async () => {
    core.frame.mockReturnValue(
      JSON.stringify(
        frameObject({ saves: [["save/records.json", '{"formatVersion":1}']] }),
      ),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.saves).toEqual([
      { name: "save/records.json", text: '{"formatVersion":1}' },
    ]);
  });

  it("hands over a file the game removed with an empty text", async () => {
    core.frame.mockReturnValue(
      JSON.stringify(frameObject({ saves: [["save/replays/old.replay", ""]] })),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.saves).toEqual([
      { name: "save/replays/old.replay", text: "" },
    ]);
  });

  it("returns the match, its files and the screen of a match frame", async () => {
    core.frame.mockReturnValue(JSON.stringify(frameObject()));

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.screen).toBe("match");
    expect(result.data.defs).toEqual({
      p1: "chars/a/a.def",
      p2: "chars/b/b.def",
      stage: "stages/s.def",
      mates: [],
    });
    expect(result.data.match?.roundsToWin).toEqual([2, 2]);
    expect(result.data.match?.roundTimerTicks).toBe(5940);
    expect(result.data.audio).toEqual({
      master: 100,
      music: 100,
      effects: 100,
    });
    expect(result.data.match?.fighters[1].health).toBe(900);
    expect(result.data.match?.cues).toEqual([
      { slot: 1, group: 5, sample: 0, ...plainCue },
    ]);
    expect(result.data.match?.paused).toBe(false);
    expect(result.data.match?.demo).toBe(false);
    expect(result.data.match?.barsHidden).toBe(false);
    expect(result.data.match?.matchGen).toBe(1);
    expect(result.data.match?.scene.ops.map((op) => op.kind)).toEqual([
      0, 1, 6,
    ]);
    expect(result.data.match?.scene.bodies).toEqual([
      {
        sheet: 0,
        matrix: Array.from({ length: 16 }, (_, i) => i),
        width: 80,
        height: 120,
        skin: 0,
        skinLength: 12,
      },
    ]);
  });

  it("reports an ended round with its outcome, winner and the match result", async () => {
    core.frame.mockReturnValue(
      JSON.stringify(
        frameObject({
          match: snapshotObject({
            ...hudValues,
            roundEnded: true,
            outcome: "ko",
            roundWinner: 0,
            over: true,
            winner: 0,
            wins: [2, 1],
          }),
        }),
      ),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.match?.outcome).toBe("ko");
    expect(result.data.match?.roundWinner).toBe(0);
    expect(result.data.match?.over).toBe(true);
    expect(result.data.match?.winner).toBe(0);
    expect(result.data.match?.wins).toEqual([2, 1]);
  });

  it.each([
    [
      "a fighter's health is not a number",
      { fighters: [{ slot: 0 }, { slot: 1 }] },
    ],
    ["there is only one fighter", { fighters: [] }],
    ["the outcome is not one the core defines", { outcome: "flawless" }],
    ["the wins are not a pair of numbers", { wins: [1] }],
    [
      "a cue names a fighter slot that does not exist",
      { cues: [{ slot: 8, group: 0, sample: 0, ...plainCue }] },
    ],
    [
      "a cue has no channel",
      {
        cues: [
          { slot: 0, group: 0, sample: 0, ...plainCue, channel: undefined },
        ],
      },
    ],
    [
      "a cue's common flag is not a boolean",
      { cues: [{ slot: 0, group: 0, sample: 0, ...plainCue, common: 1 }] },
    ],
    [
      "a cue has no stop flag",
      {
        cues: [{ slot: 0, group: 0, sample: 0, ...plainCue, stop: undefined }],
      },
    ],
    [
      "a cue's low priority flag is a string",
      {
        cues: [
          { slot: 0, group: 0, sample: 0, ...plainCue, lowPriority: "no" },
        ],
      },
    ],
    [
      "a cue has no lifebar flag",
      {
        cues: [
          { slot: 0, group: 0, sample: 0, ...plainCue, lifebar: undefined },
        ],
      },
    ],
    [
      "a cue has no speed",
      {
        cues: [
          { slot: 0, group: 0, sample: 0, ...plainCue, freqMul: undefined },
        ],
      },
    ],
    ["the sound gains are missing", { soundGains: undefined }],
    ["a sound gain has no right side", { soundGains: [[1, 1]] }],
    ["the pause flag is missing", { paused: undefined }],
    ["the demo flag is missing", { demo: undefined }],
    ["the demo flag is not a boolean", { demo: 1 }],
    ["the hidden bars flag is missing", { barsHidden: undefined }],
    ["the hidden bars flag is not a boolean", { barsHidden: "yes" }],
    ["the match identity is missing", { matchGen: undefined }],
    ["the loading count is missing", { loading: undefined }],
    ["the winner is not a side or -1", { winner: 5 }],
    ["the scene is missing", { scene: undefined }],
    ["the scene is a list", { scene: [] }],
    ["the scene has no ops", { scene: { bodies: [] } }],
    ["the scene has no bodies", { scene: { ops: [] } }],
    ["an op is not a list", { scene: sceneObject({ ops: ["sprite"] }) }],
    ["an op has an unknown code", { scene: sceneObject({ ops: [[9]] }) }],
    [
      "a flat colour is cut short",
      { scene: sceneObject({ ops: [[0, 0, 0, 320, 0]] }) },
    ],
    [
      "a sprite is cut short",
      { scene: sceneObject({ ops: [spriteOp.slice(0, 17)] }) },
    ],
    [
      "a sprite holds a string",
      {
        scene: sceneObject({
          ops: [[...spriteOp.slice(0, 6), "10", ...spriteOp.slice(7)]],
        }),
      },
    ],
    [
      "a sprite's sheet is not a whole number",
      { scene: sceneObject({ ops: [[1, 1.5, ...spriteOp.slice(2)]] }) },
    ],
    [
      "a sprite has unknown flags",
      {
        scene: sceneObject({
          ops: [[...spriteOp.slice(0, 4), 8, ...spriteOp.slice(5)]],
        }),
      },
    ],
    [
      "a sprite has an unknown shade and blend",
      {
        scene: sceneObject({
          ops: [[...spriteOp.slice(0, 5), 16, ...spriteOp.slice(6)]],
        }),
      },
    ],
    [
      "a remapped sprite has no remap numbers",
      {
        scene: sceneObject({
          ops: [[...spriteOp.slice(0, 4), 4, ...spriteOp.slice(5)]],
        }),
      },
    ],
    [
      "a PalFX sprite has no tint",
      {
        scene: sceneObject({
          ops: [[...spriteOp.slice(0, 5), 3, ...spriteOp.slice(6)]],
        }),
      },
    ],
    [
      "a layer tile is cut short",
      { scene: sceneObject({ ops: [[2, -4, 0, 0, 0, 1, 2, 3]] }) },
    ],
    ["a clip is cut short", { scene: sceneObject({ ops: [[3, 0, 8, 320]] }) }],
    ["a no-clip has a number", { scene: sceneObject({ ops: [[4, 0]] }) }],
    [
      "a 3D stage's front flag is not 0 or 1",
      { scene: sceneObject({ ops: [[5, 2]] }) },
    ],
    [
      "an op draws a body the scene lacks",
      {
        scene: sceneObject({
          ops: [[1, -6, 0, 3, 0, 0, ...Array.from({ length: 12 }, () => 1)]],
        }),
      },
    ],
    ["a body is cut short", { scene: sceneObject({ bodies: [[0, 1, 2]] }) }],
    [
      "a body's skin offset is negative",
      {
        scene: sceneObject({
          bodies: [[0, ...Array.from({ length: 16 }, () => 0), 1, 1, -1, 12]],
        }),
      },
    ],
    ["the HUD round timer is missing", { roundTimerTicks: undefined }],
    ["the rounds to win are missing", { roundsToWin: undefined }],
    ["the rounds to win are one number", { roundsToWin: 2 }],
    ["the rounds to win hold a string", { roundsToWin: [2, "2"] }],
    ["the rounds to win are three", { roundsToWin: [2, 2, 2] }],
  ])(
    "returns an error instead of a frame when %s",
    async (_name, overrides) => {
      core.frame.mockReturnValue(
        JSON.stringify(
          frameObject({
            match: snapshotObject({ ...hudValues, ...overrides }),
          }),
        ),
      );

      const result = await frame(frameRequest, loadOptions);

      expect(result.ok).toBe(false);
    },
  );

  describe("a team match", () => {
    const withFighters = (fighters: Record<string, unknown>[]) => {
      const match = snapshotObject(hudValues);
      match.fighters = fighters;
      return JSON.stringify(frameObject({ match }));
    };
    const slotFighter = (slot: number) => {
      const base = (
        snapshotObject(hudValues).fighters as Record<string, unknown>[]
      )[0];
      return { ...base, slot, side: slot % 2, sheet: slot };
    };

    it("returns every fighter of the field with its slot and side", async () => {
      core.frame.mockReturnValue(
        withFighters([0, 1, 2, 3].map((slot) => slotFighter(slot))),
      );
      const result = await frame(frameRequest, loadOptions);
      expect(result.ok).toBe(true);
      if (!result.ok) return;
      const fighters = result.data.match?.fighters ?? [];
      expect(fighters.map((f) => [f.slot, f.side])).toEqual([
        [0, 0],
        [1, 1],
        [2, 0],
        [3, 1],
      ]);
    });

    it("returns each fighter's sheet and standby flag, and the characters of the members after the first", async () => {
      const match = snapshotObject(hudValues);
      match.fighters = [
        slotFighter(0),
        { ...slotFighter(1), sheet: 3 },
        { ...slotFighter(2), standby: true },
      ];
      const defs = [
        "chars/a/a.def",
        "chars/b/b.def",
        "stages/s.def",
        "chars/c/c.def",
        "",
        "chars/d/d.def",
      ];
      core.frame.mockReturnValue(JSON.stringify(frameObject({ match, defs })));
      const result = await frame(frameRequest, loadOptions);
      expect(result.ok).toBe(true);
      if (!result.ok) return;
      expect(
        result.data.match?.fighters.map((f) => [f.sheet, f.standby]),
      ).toEqual([
        [0, false],
        [3, false],
        [2, true],
      ]);
      expect(result.data.defs?.mates).toEqual([
        "chars/c/c.def",
        "",
        "chars/d/d.def",
      ]);
    });

    it.each([
      [
        "a fighter with no sheet",
        [slotFighter(0), { ...slotFighter(1), sheet: undefined }],
        "fighter 1 has no sheet",
      ],
      [
        "a fighter with a sheet beyond 7",
        [slotFighter(0), { ...slotFighter(1), sheet: 8 }],
        "fighter 1 has no sheet",
      ],
      [
        "a fighter with no standby flag",
        [slotFighter(0), { ...slotFighter(1), standby: undefined }],
        "fighter 1 has no standby flag",
      ],
      [
        "more than 8 fighters",
        [0, 1, 2, 3, 4, 5, 6, 7, 7].map((s) => slotFighter(s)),
        "does not have 2 to 8 fighters",
      ],
      [
        "a first pair that is not slots 0 and 1",
        [slotFighter(2), slotFighter(3)],
        "does not start with the fighters of slots 0 and 1",
      ],
      [
        "a fighter whose side is not its slot's",
        [slotFighter(0), { ...slotFighter(1), side: 0 }],
        "fighter 1 has no slot with its side",
      ],
      [
        "a fighter with no slot",
        [slotFighter(0), { ...slotFighter(1), slot: undefined }],
        "fighter 1 has no slot with its side",
      ],
    ])("refuses %s", async (_name, fighters, error) => {
      core.frame.mockReturnValue(withFighters(fighters));
      const result = await frame(frameRequest, loadOptions);
      expect(result.ok).toBe(false);
      if (result.ok) return;
      expect(result.error).toContain(error);
    });
  });

  it("refuses a snapshot whose fighter has no positive lifeMax and powerMax", async () => {
    for (const [key, value] of [
      ["lifeMax", undefined],
      ["lifeMax", 0],
      ["powerMax", -1],
    ] as const) {
      const match = snapshotObject(hudValues);
      (match.fighters as Record<string, unknown>[])[0][key] = value;
      core.frame.mockReturnValue(JSON.stringify(frameObject({ match })));
      const refused = await frame(frameRequest, loadOptions);
      expect(refused.ok).toBe(false);
      if (refused.ok) return;
      expect(refused.error).toContain(key);
    }
  });

  it("returns the core's reason when the core refuses the frame", async () => {
    core.frame.mockReturnValue(
      '{"ok":false,"error":{"reason":"no flow started: call startFlow"}}',
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result).toEqual({
      ok: false,
      error: "no flow started: call startFlow",
    });
  });

  it("returns an error when the core replies with something that is not JSON", async () => {
    core.frame.mockReturnValue("<html>");

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(false);
    if (result.ok) return;
    expect(result.error).toContain("malformed JSON");
  });

  it("returns an error instead of throwing when the core call itself throws", async () => {
    core.frame.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    const result = await frame(frameRequest, loadOptions);

    expect(result).toEqual({
      ok: false,
      error: "game core frame failed: runtime exited",
    });
  });

  it.each([
    ["the screen is missing", { screen: undefined }],
    ["the pack is not a string", { pack: 3 }],
    ["the appearance counter is missing", { appearanceGen: undefined }],
    ["the audio volumes are missing", { audio: undefined }],
    [
      "a volume is not a number",
      { audio: { master: "100", music: 1, effects: 1 } },
    ],
    ["the ops are not a list", { ops: {} }],
    ["an op has an unknown code", { ops: [[9, 0, 0]] }],
    [
      "a rect op is short of its radius",
      { ops: [[0, 0, 0, 1, 1, 1, 1, 1, 1]] },
    ],
    [
      "an image op names no path",
      { ops: [[1, 0, 0, 1, 1, 1, 1, 1, 1, 0, 0, 1, 1, 0, 5]] },
    ],
    [
      "an image op has a source other than 0 or 1",
      { ops: [[1, 0, 0, 1, 1, 1, 1, 1, 1, 0, 0, 1, 1, 2, "a.png"]] },
    ],
    [
      "a text op reads glyphs the frame does not carry",
      { ops: [[2, 0, 0, 1, 1, 1, 1, 0, "f.ttf", 20, 0, 2]], glyphs: [65, 0] },
    ],
    ["the glyphs are not pairs", { glyphs: [65] }],
    ["a cue is not a pair of strings", { cues: [["move"]] }],
    ["the saves are missing", { saves: undefined }],
    ["a save is not a pair", { saves: [["save/records.json"]] }],
    ["a save's text is not a string", { saves: [["save/records.json", 3]] }],
    ["a save has no name", { saves: [["", "{}"]] }],
    ["the defs are not three names", { defs: ["a", "b"] }],
    ["a def is not a name", { defs: ["a", "b", "c", 4] }],
    [
      "the defs name more than 8 characters",
      { defs: ["a", "b", "c", "", "", "", "", "", "", "d"] },
    ],
    [
      "a portrait op is not told whether it is large",
      { ops: [[3, 0, 0, 1, 1, 1, 1, 1, 1, 0, 0, 1, 1, 0, 2]] },
    ],
    [
      "a picture op has no number",
      { ops: [[4, 0, 0, 1, 1, 1, 1, 1, 1, 0, 0, 1, 1]] },
    ],
    ["an op is not a list", { ops: ["rect"] }],
    ["the storyboard key is missing", { storyboard: undefined }],
    ["the storyboard is not an object", { storyboard: "intro" }],
    [
      "the storyboard has no numeric id",
      { storyboard: storyboardObject({ id: "1" }) },
    ],
    [
      "the storyboard's view has no size",
      { storyboard: storyboardObject({ width: 0 }) },
    ],
    [
      "the storyboard's view is under a pixel wide",
      { storyboard: storyboardObject({ width: 0.5 }) },
    ],
    [
      "the storyboard's ops are not a list",
      { storyboard: storyboardObject({ ops: {} }) },
    ],
    [
      "a storyboard op has an unknown code",
      { storyboard: storyboardObject({ ops: [[3]] }) },
    ],
    [
      "a storyboard rect op is short of its alpha",
      { storyboard: storyboardObject({ ops: [[0, 0, 0, 320, 240, 1, 2, 3]] }) },
    ],
    [
      "a storyboard rect op is short of its blend and destination",
      {
        storyboard: storyboardObject({
          ops: [[0, 0, 0, 320, 240, 1, 2, 3, 1]],
        }),
      },
    ],
    [
      "a storyboard rect op has a blend beyond subtract",
      {
        storyboard: storyboardObject({
          ops: [[0, 0, 0, 320, 240, 1, 2, 3, 1, 3, 0]],
        }),
      },
    ],
    [
      "a storyboard rect op has a non-numeric destination",
      {
        storyboard: storyboardObject({
          ops: [[0, 0, 0, 320, 240, 1, 2, 3, 1, 1, "0.5"]],
        }),
      },
    ],
    [
      "a storyboard sprite op has a length no combination of parts has",
      {
        storyboard: storyboardObject({
          ops: [[1, 9000, 1, 10, 20, 64, 48, 0, 1, 1, 0.5, 1, 1, 1, 0, 1, 1]],
        }),
      },
    ],
    [
      "a storyboard sprite op has a non-numeric field",
      {
        storyboard: storyboardObject({
          ops: [[1, 9000, "1", 10, 20, 64, 48, 0, 1, 1, 0.5]],
        }),
      },
    ],
    [
      "a storyboard sprite op has a clip short of a number",
      {
        storyboard: storyboardObject({
          ops: [[1, 9000, 1, 10, 20, 64, 48, 0, 1, 1, 0.5, 1, 2, 3]],
        }),
      },
    ],
    [
      "a storyboard sprite op has a non-numeric clip",
      {
        storyboard: storyboardObject({
          ops: [[1, 9000, 1, 10, 20, 64, 48, 0, 1, 1, 0.5, 1, 2, 3, "4"]],
        }),
      },
    ],
    [
      "a storyboard sprite op has a quad with a number missing",
      {
        storyboard: storyboardObject({
          ops: [
            [1, 9000, 1, 10, 20, 64, 48, 0, 1, 1, 0.5, 0, 0, 1, 0, 1, 1, 0],
          ],
        }),
      },
    ],
    [
      "a storyboard sprite op has a non-finite quad corner",
      {
        storyboard: storyboardObject({
          ops: [
            [
              1,
              9000,
              1,
              10,
              20,
              64,
              48,
              0,
              1,
              1,
              0.5,
              0,
              0,
              1,
              0,
              1,
              1,
              0,
              null,
            ],
          ],
        }),
      },
    ],
    [
      "a storyboard glyph op has a length no glyph op has",
      {
        storyboard: storyboardObject({
          ops: [[2, 0, 20, 65, 1, 2, 3, 4, 255, 255, 255, 1]],
        }),
      },
    ],
    [
      "a storyboard glyph op has a quad short of a number",
      {
        storyboard: storyboardObject({
          ops: [
            [
              2, 0, 20, 65, 1, 2, 3, 4, 255, 255, 255, 1, 1, 0, 0, 1, 0, 1, 1,
              0,
            ],
          ],
        }),
      },
    ],
    [
      "a storyboard glyph op has a non-numeric quad corner",
      {
        storyboard: storyboardObject({
          ops: [
            [
              2,
              0,
              20,
              65,
              1,
              2,
              3,
              4,
              255,
              255,
              255,
              1,
              1,
              0,
              0,
              1,
              0,
              1,
              1,
              0,
              null,
            ],
          ],
        }),
      },
    ],
    [
      "a storyboard glyph op has a clip short of a number",
      {
        storyboard: storyboardObject({
          ops: [[2, 0, 20, 65, 1, 2, 3, 4, 255, 255, 255, 1, 1, 5, 6, 7]],
        }),
      },
    ],
    [
      "a storyboard glyph op has a non-numeric codepoint",
      {
        storyboard: storyboardObject({
          ops: [[2, 0, 20, "A", 1, 2, 3, 4, 255, 255, 255, 1, 1]],
        }),
      },
    ],
    [
      "a storyboard rect op has a clip",
      {
        storyboard: storyboardObject({
          ops: [[0, 0, 0, 320, 240, 1, 2, 3, 1, 1, 2, 3, 4]],
        }),
      },
    ],
    [
      "a storyboard sprite op has a blend beyond subtract",
      {
        storyboard: storyboardObject({
          ops: [[1, 9000, 1, 10, 20, 64, 48, 0, 1, 3, 0.5]],
        }),
      },
    ],
    [
      "a storyboard music command is unknown",
      { storyboard: storyboardObject({ music: [[2]] }) },
    ],
    [
      "a storyboard music command has no path",
      {
        storyboard: storyboardObject({
          music: [[1, 7, 1, 80, 0, 0, 0, 1, -1, 0]],
        }),
      },
    ],
    [
      "a storyboard music command is short of its track options",
      { storyboard: storyboardObject({ music: [[1, "a.ogg", 1, 80]] }) },
    ],
    [
      "a storyboard music command has a non-numeric loop point",
      {
        storyboard: storyboardObject({
          music: [[1, "a.ogg", 1, 80, "1", 0, 0, 1, -1, 0]],
        }),
      },
    ],
    [
      "a storyboard music command has no frequency multiplier",
      {
        storyboard: storyboardObject({
          music: [[1, "a.ogg", 1, 80, 0, 0, 0, 0, -1, 0]],
        }),
      },
    ],
    [
      "a storyboard music command has a negative sample rate",
      {
        storyboard: storyboardObject({
          music: [[1, "a.ogg", 1, 80, 0, 0, 0, 1, -1, -44100]],
        }),
      },
    ],
    [
      "a storyboard sound is short of its pan",
      { storyboard: storyboardObject({ sounds: [[3, 1, 100]] }) },
    ],
    [
      "a storyboard sound has a non-numeric pan",
      { storyboard: storyboardObject({ sounds: [[3, 1, 100, "left", 0]] }) },
    ],
    ["the lifebar key is missing", { lifebar: undefined }],
    ["the lifebar is not an object", { lifebar: "bars" }],
    ["the lifebar has no sheet", { lifebar: lifebarObject({ sheet: 3 }) }],
    [
      "the lifebar has no calls flag",
      { lifebar: lifebarObject({ calls: "no" }) },
    ],
    ["the lifebar ops are not a list", { lifebar: lifebarObject({ ops: {} }) }],
    [
      "a lifebar op has an unknown code",
      { lifebar: lifebarObject({ ops: [[99]] }) },
    ],
    [
      "a lifebar sprite op is short of its flip",
      { lifebar: lifebarObject({ ops: [[0, 1, 0, 8, 8, 132, 12]] }) },
    ],
    [
      "a lifebar tint op is short of its numbers",
      { lifebar: lifebarObject({ ops: [[6, 0.5, 0, 0, 0, 0, 0, 1, 1]] }) },
    ],
    [
      "a lifebar slanted sprite has only one shift",
      { lifebar: lifebarObject({ ops: [[0, 1, 0, 8, 8, 132, 12, 0, 2]] }) },
    ],
    [
      "a lifebar turned sprite is short of its transform",
      {
        lifebar: lifebarObject({
          ops: [[0, 1, 0, 8, 8, 132, 12, 0, 0, 0, 1, 0, 0, 1, 5]],
        }),
      },
    ],
    [
      "a lifebar glyph op ends with a transform",
      {
        lifebar: lifebarObject({
          ops: [[2, 0, 0, 65, 1, 1, 6, 7, 0, 0, 1, 0, 0, 1, 5, 5]],
        }),
      },
    ],
    [
      "a lifebar blend op is short of its alphas",
      { lifebar: lifebarObject({ ops: [[8, 1, 255]] }) },
    ],
    [
      "a lifebar clip op has an extra field",
      { lifebar: lifebarObject({ ops: [[4, 1, 2, 3, 4, 5]] }) },
    ],
    [
      "a lifebar glyph op has a non-numeric field",
      { lifebar: lifebarObject({ ops: [[2, 0, 0, "A", 1, 1, 6, 7]] }) },
    ],
    [
      "a lifebar text op names a text the lifebar lacks",
      { lifebar: lifebarObject({ ops: [[3, 1, 0, 0]], texts: ["only"] }) },
    ],
    [
      "a lifebar text op has a fractional index",
      { lifebar: lifebarObject({ ops: [[3, 0.5, 0, 0]], texts: ["only"] }) },
    ],
    [
      "the lifebar faces are not numbers",
      { lifebar: lifebarObject({ faces: ["0"] }) },
    ],
    [
      "the lifebar layers are not runs of three numbers",
      { lifebar: lifebarObject({ layers: [[0, 1]] }) },
    ],
    [
      "the lifebar owners are not runs of a section and three numbers",
      { lifebar: lifebarObject({ owners: [[0, 0, 0, 1]] }) },
    ],
    [
      "the lifebar texts are not strings",
      { lifebar: lifebarObject({ texts: [1] }) },
    ],
  ])(
    "returns an error instead of a frame when %s",
    async (_name, overrides) => {
      core.frame.mockReturnValue(JSON.stringify(frameObject(overrides)));

      const result = await frame(frameRequest, loadOptions);

      expect(result.ok).toBe(false);
    },
  );
});

// The same files `native/internal/core/flow_test.go` compares the core's
// replies with: when the Go side changes a reply, these are rewritten and
// these tests show what the web must follow.
describe("frame, on the replies the core writes", () => {
  async function parsedFixture(name: string) {
    core.frame.mockReturnValue(sharedFixture(name));
    const result = await frame(frameRequest, loadOptions);
    if (!result.ok) throw new Error(result.error);
    return result.data;
  }

  it("parses the title: five images, then the shadow and the text of PRESS START", async () => {
    const title = await parsedFixture("frame-title.json");

    expect(title.screen).toBe("title");
    expect(title.pack).toBe("default");
    expect(title.audio).toEqual({ master: 100, music: 100, effects: 100 });
    expect(title.match).toBeNull();
    expect(title.defs).toBeNull();
    expect(title.ops.map((op) => op.kind)).toEqual([
      "image", // the ground, its grid, the two bands, the logo
      "image",
      "image",
      "image",
      "image",
      "text",
      "text",
    ]);
    expect(title.ops[0]).toMatchObject({
      kind: "image",
      path: "images/background.png",
      source: 0,
      w: 1920.0001,
      h: 480.00003,
      u1: 1,
    });
    expect(title.ops[1]).toMatchObject({
      path: "images/grid.png",
      u1: 15.000001,
      v1: 3.7500002,
    });
    const text = title.ops[6];
    expect(text).toMatchObject({
      kind: "text",
      fontPath: "fonts/NotoSans-Bold.ttf",
      px: 26,
      first: 0,
      n: 11,
      source: 0,
    });
    expect(title.glyphs).toHaveLength(22);
    expect(String.fromCodePoint(title.glyphs[0])).toBe("P");
    expect(title.glyphs[1]).toBe(0);
    expect(title.glyphs[3]).toBeCloseTo(16.328125);
  });

  it("parses the main menu: a cursor image and the first six mode names", async () => {
    const menu = await parsedFixture("frame-menu.json");

    const cursors = menu.ops.filter(
      (op) => op.kind === "image" && op.path === "images/cursor-60.png",
    );
    expect(cursors).toHaveLength(1);
    expect(cursors[0]).toMatchObject({ x: 176, w: 288 });
    const texts = menu.ops.flatMap((op) => (op.kind === "text" ? [op] : []));
    expect(texts.map((op) => op.n)).toEqual([6, 11, 8, 14, 11, 10]);
    expect(texts.map((op) => op.first)).toEqual([0, 6, 17, 25, 39, 50]);
  });

  it("parses the character select: portraits of the roster by index", async () => {
    const select = await parsedFixture("frame-select.json");

    expect(select.screen).toBe("characterSelect");
    const portraits = select.ops.flatMap((op) =>
      op.kind === "portrait" ? [op] : [],
    );
    expect(portraits).toHaveLength(2);
    expect(portraits[0]).toMatchObject({ character: 0, large: false, w: 43.2 });
    expect(select.ops.filter((op) => op.kind === "rect")).toHaveLength(30);
  });

  it("parses the match: no op, the snapshot with its HUD values, and the files played", async () => {
    const match = await parsedFixture("frame-match.json");

    expect(match.screen).toBe("match");
    expect(match.ops).toEqual([]);
    expect(match.defs).toEqual({
      p1: "chars/fighter/fighter.def",
      p2: "chars/rival/rival.def",
      stage: "stages/arena.def",
      mates: [],
    });
    expect(match.match).toMatchObject({
      round: 1,
      roundsToWin: [2, 2],
      roundTimerTicks: 5940,
      timer: 5940,
    });
    // The three layers of the fixture stage (the sky, the cloud and the torch, each drawn once), the shadows and the fighters, as the Go test pins them.
    const ops = match.match?.scene.ops ?? [];
    expect(
      ops
        .filter((op) => op.kind === SCENE_OP.TILES)
        .map((op) => [op.sheet, op.group]),
    ).toEqual([
      [-4, 0],
      [-4, 1],
      [-1, 2],
    ]);
    expect(
      ops
        .filter((op) => op.kind === SCENE_OP.SPRITE)
        .map((op) => [op.sheet, op.shade]),
    ).toEqual([
      [1, SHADE.ADD_PASS],
      [0, SHADE.ADD_PASS],
      [1, SHADE.TEXTURE],
      [0, SHADE.TEXTURE],
    ]);
    expect(match.match?.scene.bodies).toEqual([]);
    expect(match.match?.fighters.map((f) => f.health)).toEqual([1000, 1000]);
  });
});

describe("frame, lifebar", () => {
  it("parses a lifebar's sheet, calls, ops and texts", async () => {
    core.frame.mockReturnValue(
      JSON.stringify(
        frameObject({
          lifebar: lifebarObject({
            calls: true,
            ops: [
              [0, 1, 0, 8, 8, 132, 12, 1],
              [1, 0, 4, 5, 30, 30, 0],
              [2, 0, 1, 65, 10, 10, 6, 7],
              [3, 0, 40, 4],
              [4, 10, 0, 128, 240],
              [5],
            ],
          }),
        }),
      ),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.lifebar).toEqual({
      sheet: "lifebars/default/fight.sff",
      calls: true,
      faces: new Array(16).fill(0),
      layers: [],
      owners: [],
      ops: [
        [0, 1, 0, 8, 8, 132, 12, 1],
        [1, 0, 4, 5, 30, 30, 0],
        [2, 0, 1, 65, 10, 10, 6, 7],
        [3, 0, 40, 4],
        [4, 10, 0, 128, 240],
        [5],
      ],
      texts: ["99"],
    });
  });

  it("parses the effects of the library: slants, turns, tints, blends and shift sprites", async () => {
    const ops = [
      [6, 0.25, 1, 0.5, 0, 0, 0.1, 1, 1, 0.5],
      [0, 1, 0, 8, 8, 132, 12, 0, -3, 2],
      [0, 1, 0, 8, 8, 132, 12, 0, 0, 0, 0, 1, -1, 0, 30, 40],
      [2, 1, 0, 65, 10, 10, 6, 7, 1, 1],
      [7],
      [8, 1, 128, 0],
      [10, 3, 0, 8, 8, 100, 4, 0],
      [10, 3, 0, 8, 8, 100, 4, 0, 1, 2, 0, 1, -1, 0, 30, 40],
      [9],
    ];
    core.frame.mockReturnValue(
      JSON.stringify(frameObject({ lifebar: lifebarObject({ ops }) })),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.lifebar?.ops).toEqual(ops);
  });

  it("parses the layers and the owners the library writes", async () => {
    const layers = [
      [-1, 0, 1],
      [0, 1, 2],
    ];
    const owners = [
      ["lifebar", 0, 0, 1],
      ["time", -1, 1, 2],
    ];
    core.frame.mockReturnValue(
      JSON.stringify(
        frameObject({
          lifebar: lifebarObject({ ops: [[5], [5]], layers, owners }),
        }),
      ),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.lifebar?.layers).toEqual(layers);
    expect(result.data.lifebar?.owners).toEqual(owners);
  });

  it("parses a frame with no lifebar as null", async () => {
    core.frame.mockReturnValue(JSON.stringify(frameObject()));

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok && result.data.lifebar).toBeNull();
  });

  it("carries the lifebar the core writes for a match, none for the title", async () => {
    core.frame.mockReturnValue(sharedFixture("frame-match.json"));
    const match = await frame(frameRequest, loadOptions);
    core.frame.mockReturnValue(sharedFixture("frame-title.json"));
    const title = await frame(frameRequest, loadOptions);

    expect(title.ok && title.data.lifebar).toBeNull();
    expect(match.ok).toBe(true);
    if (!match.ok) return;
    expect(match.data.lifebar?.sheet).toBe("lifebars/default/fight.sff");
    expect(match.data.lifebar?.ops[0]).toEqual([0, 1, 0, 8, 8, 132, 12, 0]);
  });
});

describe("frame, the game's own call", () => {
  it("returns the call the core says the page draws itself", async () => {
    core.frame.mockReturnValue(
      JSON.stringify(frameObject({ banner: "Round 2" })),
    );

    const result = await frame(
      { menu: {}, p1: null, p2: null, elapsedMs: 1 } as never,
      loadOptions,
    );

    expect(result.ok && result.data.banner).toBe("Round 2");
  });

  it("refuses a frame that has no text for it", async () => {
    core.frame.mockReturnValue(JSON.stringify(frameObject({ banner: 3 })));

    const result = await frame(
      { menu: {}, p1: null, p2: null, elapsedMs: 1 } as never,
      loadOptions,
    );

    expect(result.ok).toBe(false);
  });
});

describe("frame, storyboard", () => {
  it("parses the id, the view, the ops, the music commands and the sounds", async () => {
    core.frame.mockReturnValue(
      JSON.stringify(
        frameObject({
          screen: "storyboard",
          match: null,
          defs: null,
          storyboard: storyboardObject({
            music: [
              [0],
              [
                1,
                "chars/a/story/intro.mp3",
                0,
                80,
                100,
                900,
                50,
                1.5,
                3,
                22050,
              ],
            ],
          }),
        }),
      ),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.storyboard).toEqual({
      id: 1,
      width: 320,
      height: 240,
      ops: [
        [0, 0, 0, 320, 240, 1, 2, 3, 1, 0, 0],
        [1, 9000, 1, 10, 20, 64, 48, 0, 1, 1, 0.5],
      ],
      music: [
        { kind: "stop" },
        {
          kind: "play",
          path: "chars/a/story/intro.mp3",
          loop: false,
          volume: 80,
          loopStart: 100,
          loopEnd: 900,
          startPosition: 50,
          freqMul: 1.5,
          loopCount: 3,
          sampleRate: 22050,
        },
      ],
      sounds: [{ group: 3, sample: 1, volume: 100, pan: 0, startPosition: 0 }],
    });
  });

  it("parses sprite ops with a clip, a quad, or both", async () => {
    const clipped = [1, 9000, 1, 10, 20, 64, 48, 0, 0, 0, 1, 1, 2, 3, 4];
    const quaded = [
      1, 9000, 1, 10, 20, 64, 48, 0, 0, 0, 1, 0, 0, 1, 0, 1, 1, 0, 1,
    ];
    const both = [...clipped, 0, 0, 1, 0, 1, 1, 0, 1];
    core.frame.mockReturnValue(
      JSON.stringify(
        frameObject({
          screen: "storyboard",
          match: null,
          defs: null,
          storyboard: storyboardObject({ ops: [clipped, quaded, both] }),
        }),
      ),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok && result.data.storyboard?.ops).toEqual([
      clipped,
      quaded,
      both,
    ]);
  });

  it("keeps the glyph ops of a text, with and without a clip", async () => {
    const plain = [2, 0, 20, 65, 10, 20, 12, 18, 255, 128, 0, 1, 1];
    const clipped = [...plain, 5, 6, 55, 84];
    core.frame.mockReturnValue(
      JSON.stringify(
        frameObject({
          storyboard: storyboardObject({ ops: [plain, clipped] }),
        }),
      ),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok && result.data.storyboard?.ops).toEqual([plain, clipped]);
  });

  it("keeps the fractional canvas size of a storyboard wider than 4:3", async () => {
    core.frame.mockReturnValue(
      JSON.stringify(
        frameObject({
          storyboard: storyboardObject({ width: 398.2222, height: 298.6667 }),
        }),
      ),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok && result.data.storyboard?.width).toBe(398.2222);
    expect(result.ok && result.data.storyboard?.height).toBe(298.6667);
  });

  it("parses a frame with no storyboard as null", async () => {
    core.frame.mockReturnValue(JSON.stringify(frameObject()));

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok && result.data.storyboard).toBeNull();
  });
});

describe("storyboardGlyph", () => {
  it("returns the RGBA pixels of a glyph of a font of the storyboard", async () => {
    const pixels = new Uint8Array(16);
    core.storyboardGlyph.mockReturnValue({
      pixels,
      width: 2,
      height: 2,
      error: null,
    });

    const result = await storyboardGlyph(0, 20, 65, loadOptions);

    expect(core.storyboardGlyph).toHaveBeenCalledWith(0, 20, 65);
    expect(result).toEqual({ ok: true, pixels, width: 2, height: 2 });
  });

  it("returns the core's error for a glyph the font lacks", async () => {
    core.storyboardGlyph.mockReturnValue({
      pixels: null,
      width: 0,
      height: 0,
      error: "no glyph",
    });

    expect(await storyboardGlyph(0, 20, 65, loadOptions)).toEqual({
      ok: false,
      error: "no glyph",
    });
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.storyboardGlyph.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    expect(await storyboardGlyph(0, 20, 65, loadOptions)).toEqual({
      ok: false,
      error: "game core storyboardGlyph failed: runtime exited",
    });
  });
});

describe("storyboardSprite", () => {
  it("returns the RGBA pixels of a sprite of the storyboard's sheet", async () => {
    const pixels = new Uint8Array(16);
    core.storyboardSprite.mockReturnValue({
      pixels,
      width: 2,
      height: 2,
      error: null,
    });

    const result = await storyboardSprite(9000, 1, loadOptions);

    expect(core.storyboardSprite).toHaveBeenCalledWith(9000, 1);
    expect(result).toEqual({ ok: true, pixels, width: 2, height: 2 });
  });

  it("returns the core's error for a sprite the sheet lacks", async () => {
    core.storyboardSprite.mockReturnValue({
      pixels: null,
      width: 0,
      height: 0,
      error: "no sprite",
    });

    expect(await storyboardSprite(1, 1, loadOptions)).toEqual({
      ok: false,
      error: "no sprite",
    });
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.storyboardSprite.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    expect(await storyboardSprite(1, 1, loadOptions)).toEqual({
      ok: false,
      error: "game core storyboardSprite failed: runtime exited",
    });
  });
});

describe("storyboardSound", () => {
  const sound = {
    group: 3,
    sample: 1,
    sampleRate: 11025,
    channels: 1,
    bitsPerSample: 16,
    pcm: [1, -2, 3],
  };

  it("returns the decoded sample of the storyboard's sound file", async () => {
    core.storyboardSound.mockReturnValue(JSON.stringify({ ok: true, sound }));

    const result = await storyboardSound(3, 1, loadOptions);

    expect(core.storyboardSound).toHaveBeenCalledWith(3, 1);
    expect(result).toEqual({ ok: true, sound });
  });

  it("returns the core's reason for a sample the file lacks", async () => {
    core.storyboardSound.mockReturnValue(
      JSON.stringify({ ok: false, error: { reason: "no sound 3,2" } }),
    );

    expect(await storyboardSound(3, 2, loadOptions)).toEqual({
      ok: false,
      error: "no sound 3,2",
    });
  });
});

describe("storyboardMusic", () => {
  it("returns the bytes of a music file the core has mounted", async () => {
    const data = new Uint8Array([1, 2, 3]);
    core.storyboardMusic.mockReturnValue({ data, error: null });

    const result = await storyboardMusic(
      "chars/a/story/intro.mp3",
      loadOptions,
    );

    expect(core.storyboardMusic).toHaveBeenCalledWith(
      "chars/a/story/intro.mp3",
    );
    expect(result).toEqual({ ok: true, data });
  });

  it("returns the core's error for a file it has not", async () => {
    core.storyboardMusic.mockReturnValue({ data: null, error: "not mounted" });

    expect(await storyboardMusic("x.mp3", loadOptions)).toEqual({
      ok: false,
      error: "not mounted",
    });
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.storyboardMusic.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    expect(await storyboardMusic("x.mp3", loadOptions)).toEqual({
      ok: false,
      error: "game core storyboardMusic failed: runtime exited",
    });
  });
});

describe("lifebarFace", () => {
  it("returns the RGBA pixels of the fighter's face", async () => {
    const pixels = new Uint8Array(16);
    core.lifebarFace.mockReturnValue({
      pixels,
      width: 2,
      height: 2,
      error: null,
    });

    const result = await lifebarFace(1, loadOptions);

    expect(core.lifebarFace).toHaveBeenCalledWith(1);
    expect(result).toEqual({ ok: true, pixels, width: 2, height: 2 });
  });

  it("returns the core's error for a fighter with no face", async () => {
    core.lifebarFace.mockReturnValue({
      pixels: null,
      width: 0,
      height: 0,
      error: "no face sprite",
    });

    expect(await lifebarFace(0, loadOptions)).toEqual({
      ok: false,
      error: "no face sprite",
    });
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.lifebarFace.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    expect(await lifebarFace(0, loadOptions)).toEqual({
      ok: false,
      error: "game core lifebarFace failed: runtime exited",
    });
  });
});

describe("lifebarGlyph", () => {
  it("returns the RGBA pixels of a glyph of a lifebar font", async () => {
    const pixels = new Uint8Array(8);
    core.lifebarGlyph.mockReturnValue({
      pixels,
      width: 1,
      height: 2,
      error: null,
    });

    const result = await lifebarGlyph(2, 1, 65, loadOptions);

    expect(core.lifebarGlyph).toHaveBeenCalledWith(2, 1, 65);
    expect(result).toEqual({ ok: true, pixels, width: 1, height: 2 });
  });

  it("returns the core's error for a glyph the font lacks", async () => {
    core.lifebarGlyph.mockReturnValue({
      pixels: null,
      width: 0,
      height: 0,
      error: "no glyph",
    });

    expect(await lifebarGlyph(0, 0, 1, loadOptions)).toEqual({
      ok: false,
      error: "no glyph",
    });
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.lifebarGlyph.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    expect(await lifebarGlyph(0, 0, 1, loadOptions)).toEqual({
      ok: false,
      error: "game core lifebarGlyph failed: runtime exited",
    });
  });
});

describe("packFile", () => {
  it("returns the bytes of a screenpack file by source and path", async () => {
    const bytes = new Uint8Array([0x89, 0x50]);
    core.packFile.mockReturnValue({ data: bytes, error: null });

    const result = await packFile(1, "images/logo.png", loadOptions);

    expect(core.packFile).toHaveBeenCalledWith(1, "images/logo.png");
    expect(result).toEqual({ ok: true, data: bytes });
  });

  it("returns the core's error for a file it cannot read", async () => {
    core.packFile.mockReturnValue({ data: null, error: "no such file" });

    const result = await packFile(0, "x.png", loadOptions);

    expect(result).toEqual({ ok: false, error: "no such file" });
  });

  it("returns an error when the core answers with neither data nor an error", async () => {
    core.packFile.mockReturnValue({ data: null, error: null });

    const result = await packFile(0, "x.png", loadOptions);

    expect(result.ok).toBe(false);
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.packFile.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    const result = await packFile(0, "x.png", loadOptions);

    expect(result).toEqual({
      ok: false,
      error: "game core packFile failed: runtime exited",
    });
  });
});

describe("packSound", () => {
  it("returns the file of a menu sound on a screen", async () => {
    const bytes = new Uint8Array([0x52, 0x49]);
    core.packSound.mockReturnValue({ data: bytes, error: null });

    const result = await packSound("title", "confirm", loadOptions);

    expect(core.packSound).toHaveBeenCalledWith("title", "confirm");
    expect(result).toEqual({ ok: true, data: bytes });
  });

  it("returns no data, and no error, for a sound the pack has no file for", async () => {
    core.packSound.mockReturnValue({ data: null, error: null });

    const result = await packSound("title", "tick", loadOptions);

    expect(result).toEqual({ ok: true, data: null });
  });

  it("returns the core's error for a file it cannot read", async () => {
    core.packSound.mockReturnValue({ data: null, error: "unreadable" });

    const result = await packSound("title", "move", loadOptions);

    expect(result).toEqual({ ok: false, error: "unreadable" });
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.packSound.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    const result = await packSound("title", "move", loadOptions);

    expect(result).toEqual({
      ok: false,
      error: "game core packSound failed: runtime exited",
    });
  });
});

describe("dialoguePicture", () => {
  it("returns the RGBA pixels of a portrait of a character dialogue", async () => {
    const pixels = new Uint8Array(4 * 2 * 3);
    core.dialoguePicture.mockReturnValue({
      pixels,
      width: 2,
      height: 3,
      error: null,
    });

    const result = await dialoguePicture(4, loadOptions);

    expect(core.dialoguePicture).toHaveBeenCalledWith(4);
    expect(result).toEqual({ ok: true, pixels, width: 2, height: 3 });
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.dialoguePicture.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    const result = await dialoguePicture(0, loadOptions);

    expect(result).toEqual({
      ok: false,
      error: "game core dialoguePicture failed: runtime exited",
    });
  });
});

describe("portrait", () => {
  it("returns the RGBA pixels of a character's large or small portrait", async () => {
    const pixels = new Uint8Array(4 * 2 * 3);
    core.portrait.mockReturnValue({ pixels, width: 2, height: 3, error: null });

    const result = await portrait(4, true, loadOptions);

    expect(core.portrait).toHaveBeenCalledWith(4, true);
    expect(result).toEqual({ ok: true, pixels, width: 2, height: 3 });
  });

  it("returns the core's error for a character with no portrait", async () => {
    core.portrait.mockReturnValue({
      pixels: null,
      width: 0,
      height: 0,
      error: "no sprite",
    });

    const result = await portrait(4, false, loadOptions);

    expect(result).toEqual({ ok: false, error: "no sprite" });
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.portrait.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    const result = await portrait(0, false, loadOptions);

    expect(result).toEqual({
      ok: false,
      error: "game core portrait failed: runtime exited",
    });
  });
});

describe("mountFiles", () => {
  it("mounts each file under its name with its bytes", async () => {
    const bytes = new Uint8Array([1, 2, 3]);

    const result = await mountFiles(
      [{ name: "chars/a/a.def", bytes }],
      loadOptions,
    );

    expect(result.ok).toBe(true);
    expect(core.mount).toHaveBeenCalledWith("chars/a/a.def", bytes);
  });

  it("mounts a name only once per page, even when asked again", async () => {
    const file = { name: "chars/a/a.sff", bytes: new Uint8Array([9]) };

    await mountFiles([file], loadOptions);
    await mountFiles(
      [file, { name: "chars/a/a.air", bytes: file.bytes }],
      loadOptions,
    );

    expect(core.mount.mock.calls.map((c) => c[0])).toEqual([
      "chars/a/a.sff",
      "chars/a/a.air",
    ]);
  });

  it("stops at the first file the core refuses and returns its reason", async () => {
    core.mount.mockReturnValueOnce(
      '{"ok":false,"error":{"reason":"invalid file name"}}',
    );

    const result = await mountFiles(
      [
        { name: "../x", bytes: new Uint8Array() },
        { name: "ok.def", bytes: new Uint8Array() },
      ],
      loadOptions,
    );

    expect(result).toEqual({ ok: false, error: "invalid file name" });
    expect(core.mount).toHaveBeenCalledTimes(1);
  });

  it("mounts a refused name again on a later call, since it never reached the core's file system", async () => {
    core.mount.mockReturnValueOnce('{"ok":false,"error":{"reason":"nope"}}');
    const file = { name: "a.def", bytes: new Uint8Array() };

    await mountFiles([file], loadOptions);
    const second = await mountFiles([file], loadOptions);

    expect(second.ok).toBe(true);
    expect(core.mount).toHaveBeenCalledTimes(2);
  });
});

describe("loading the core", () => {
  it("returns a clear error instead of rejecting when the WASM assets cannot be fetched", async () => {
    const result = await startFlow(flowRequest, {
      fetchWasmExecSource: async () => {
        throw new Error(
          "failed to fetch ./wasm/core-wasm_exec.js: 404 Not Found",
        );
      },
      fetchWasmBytes: async () => emptyWasmModule,
    });

    expect(result).toEqual({
      ok: false,
      error:
        "game core WASM module failed to load: failed to fetch ./wasm/core-wasm_exec.js: 404 Not Found",
    });
  });

  it("loads the module once for any number of calls", async () => {
    const fetchWasmBytes = vi.fn(async () => emptyWasmModule);

    await startFlow(flowRequest, { ...loadOptions, fetchWasmBytes });
    await startFlow(flowRequest, { ...loadOptions, fetchWasmBytes });

    expect(fetchWasmBytes).toHaveBeenCalledTimes(1);
  });
});

describe("sharedSound", () => {
  it.each([
    ["common", false],
    ["lifebar", true],
  ] as const)(
    "decodes a sound of the %s file in the core when it is first read, once",
    async (file, lifebar) => {
      await startFlow(flowRequest, loadOptions);
      core.sharedSound.mockReturnValue({
        sampleRate: 22050,
        channels: 2,
        bitsPerSample: 16,
        pcm: new Uint8Array([1, 0, 2, 0]),
      });

      const sound = sharedSound(file, 5, 3);

      expect(core.sharedSound).not.toHaveBeenCalled();
      expect([sound.group, sound.sample]).toEqual([5, 3]);
      expect(Array.from(sound.pcm)).toEqual([1, 2]);
      expect(sound.sampleRate).toBe(22050);
      expect(core.sharedSound.mock.calls).toEqual([[lifebar, 5, 3]]);
    },
  );

  it("is silent when the file lacks it", async () => {
    await startFlow(flowRequest, loadOptions);
    core.sharedSound.mockReturnValue({ error: "no such sample" });

    expect(sharedSound("common", 5, 99).pcm).toHaveLength(0);
  });
});

describe("loadCharacter", () => {
  const character = {
    name: "Kung Fu Man",
    sounds: [],
  };

  it("asks the core for the mounted .def and returns the character it drew", async () => {
    core.loadCharacter.mockReturnValue(JSON.stringify({ ok: true, character }));

    const result = await loadCharacter("chars/kfm/kfm.def", loadOptions);

    expect(core.loadCharacter).toHaveBeenCalledWith("chars/kfm/kfm.def");
    expect(result).toEqual({ ok: true, character });
  });

  it("decodes a sound in the core the first time its samples or format are read, once", async () => {
    core.soundData.mockReturnValue({
      sampleRate: 11025,
      channels: 1,
      bitsPerSample: 16,
      pcm: new Uint8Array([0xfe, 0xff, 0x00, 0x01, 0xff, 0x7f]),
    });
    core.loadCharacter.mockReturnValue(
      JSON.stringify({
        ok: true,
        character: {
          name: "K",
          sounds: [{ index: 1, sounds: [{ group: 1, sample: 7 }] }],
        },
      }),
    );

    const result = await loadCharacter("chars/k/k.def", loadOptions);

    if (!result.ok) throw new Error(result.error);
    const [sound] = result.character.sounds[0].sounds;
    expect(core.soundData).not.toHaveBeenCalled();
    expect(sound.group).toBe(1);
    expect(sound.sample).toBe(7);
    expect(Array.from(sound.pcm)).toEqual([-2, 256, 32767]);
    expect(sound.sampleRate).toBe(11025);
    expect(sound.channels).toBe(1);
    expect(core.soundData).toHaveBeenCalledTimes(1);
    expect(core.soundData).toHaveBeenCalledWith("chars/k/k.def", 1, 7);
  });

  it("gives a sound the core could not decode no samples and no format", async () => {
    core.soundData.mockReturnValue({ error: "group 1, sample 7: bad wav" });
    core.loadCharacter.mockReturnValue(
      JSON.stringify({
        ok: true,
        character: {
          name: "K",
          sounds: [{ index: 1, sounds: [{ group: 1, sample: 7 }] }],
        },
      }),
    );

    const result = await loadCharacter("chars/k/k.def", loadOptions);

    if (!result.ok) throw new Error(result.error);
    const [sound] = result.character.sounds[0].sounds;
    expect(sound.pcm).toHaveLength(0);
    expect(sound.sampleRate).toBe(0);
  });

  it("returns the core's reason when the character cannot be loaded", async () => {
    core.loadCharacter.mockReturnValue(
      '{"ok":false,"error":{"reason":"cannot load character \\"x\\": gone"}}',
    );

    const result = await loadCharacter("x", loadOptions);

    expect(result).toEqual({
      ok: false,
      error: 'cannot load character "x": gone',
    });
  });

  it("returns an error when a success reply carries no character", async () => {
    core.loadCharacter.mockReturnValue('{"ok":true}');

    const result = await loadCharacter("x", loadOptions);

    expect(result.ok).toBe(false);
    if (result.ok) return;
    expect(result.error).toContain("character");
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.loadCharacter.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    const result = await loadCharacter("x", loadOptions);

    expect(result).toEqual({
      ok: false,
      error: "game core loadCharacter failed: runtime exited",
    });
  });
});

describe("characterName", () => {
  it("returns the name the core read from the mounted .def", async () => {
    core.characterName.mockReturnValue('{"ok":true,"name":"Kung Fu Man"}');

    const result = await characterName("chars/kfm/kfm.def", loadOptions);

    expect(core.characterName).toHaveBeenCalledWith("chars/kfm/kfm.def");
    expect(result).toEqual({ ok: true, name: "Kung Fu Man" });
  });

  it("returns the core's reason when the character is broken", async () => {
    core.characterName.mockReturnValue(
      '{"ok":false,"error":{"reason":"cannot load character"}}',
    );

    expect(await characterName("x", loadOptions)).toEqual({
      ok: false,
      error: "cannot load character",
    });
  });

  it("returns an error when the reply carries no string name", async () => {
    core.characterName.mockReturnValue('{"ok":true,"name":3}');

    const result = await characterName("x", loadOptions);

    expect(result.ok).toBe(false);
  });
});

describe("missingFiles", () => {
  it("returns the paths the core's loader probed and found absent", async () => {
    core.missingFiles.mockReturnValue(
      '{"ok":true,"files":["chars/kfm/common1.cns","common/common1.cns.zss"]}',
    );

    const result = await missingFiles("chars/kfm/kfm.def", loadOptions);

    expect(core.missingFiles).toHaveBeenCalledWith("chars/kfm/kfm.def");
    expect(result).toEqual({
      ok: true,
      data: { files: ["chars/kfm/common1.cns", "common/common1.cns.zss"] },
    });
  });

  it("returns the core's reason when the .def name is invalid", async () => {
    core.missingFiles.mockReturnValue(
      '{"ok":false,"error":{"reason":"invalid def name"}}',
    );

    expect(await missingFiles("../x", loadOptions)).toEqual({
      ok: false,
      error: "invalid def name",
    });
  });

  it("returns an error when files is not an array", async () => {
    core.missingFiles.mockReturnValue('{"ok":true,"files":"a.cns"}');

    expect((await missingFiles("x", loadOptions)).ok).toBe(false);
  });

  it("returns an error when files holds a non-string", async () => {
    core.missingFiles.mockReturnValue('{"ok":true,"files":["a.cns",3]}');

    expect((await missingFiles("x", loadOptions)).ok).toBe(false);
  });
});

describe("loadStage", () => {
  const stageReply = {
    name: "Training Room",
    musicFile: "arena.wav",
    spriteFiles: ["stages/stage0.sff", "stage0.sff"],
    musicFiles: ["stages/arena.wav", "arena.wav"],
    bgDef: {
      spriteFile: "stage0.sff",
      localCoordWidth: 320,
      localCoordHeight: 240,
    },
  };

  it("returns the stage the core drew: its name, music and sheet", async () => {
    core.loadStage.mockReturnValue(
      JSON.stringify({ ok: true, stage: stageReply }),
    );

    const result = await loadStage("stages/arena.def", loadOptions);

    expect(core.loadStage).toHaveBeenCalledWith("stages/arena.def");
    expect(result).toEqual({ ok: true, stage: stageReply });
  });

  it("turns a missing music file into an empty one", async () => {
    const { musicFile: _music, ...bare } = stageReply;
    core.loadStage.mockReturnValue(JSON.stringify({ ok: true, stage: bare }));

    const result = await loadStage("stages/quiet.def", loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.stage.musicFile).toBe("");
  });

  it("returns the core's reason when the stage cannot be loaded", async () => {
    core.loadStage.mockReturnValue(
      '{"ok":false,"error":{"reason":"cannot load stage \\"s\\""}}',
    );

    expect(await loadStage("s", loadOptions)).toEqual({
      ok: false,
      error: 'cannot load stage "s"',
    });
  });

  it("returns an error when a success reply carries no stage", async () => {
    core.loadStage.mockReturnValue('{"ok":true}');

    const result = await loadStage("s", loadOptions);

    expect(result.ok).toBe(false);
  });
});

describe("readStageFile", () => {
  const bytes = new Uint8Array([91]);

  it("hands the core the definition's name and bytes and returns what it says", async () => {
    const file = {
      isStage: true,
      spriteFile: "x.sff",
      spriteFiles: ["stages/x.sff", "x.sff"],
    };
    core.readStageFile.mockReturnValue(JSON.stringify({ ok: true, file }));

    expect(await readStageFile("stages/x.def", bytes, loadOptions)).toEqual({
      ok: true,
      data: file,
    });
    expect(core.readStageFile).toHaveBeenCalledWith("stages/x.def", bytes);
  });

  it.each([
    ["no file", "{}"],
    [
      "no answer to whether it is a stage",
      '{"spriteFile":"","spriteFiles":[]}',
    ],
    [
      "sprite files that are not names",
      '{"isStage":true,"spriteFile":"","spriteFiles":[1]}',
    ],
  ])("returns an error for a reply with %s", async (_what, file) => {
    core.readStageFile.mockReturnValue(`{"ok":true,"file":${file}}`);

    const result = await readStageFile("stages/x.def", bytes, loadOptions);

    expect(result.ok).toBe(false);
  });
});

describe("resolveSprites", () => {
  const pixels = new Uint8Array([1, 2, 3, 4]);

  it("asks for each [group, image] of a sheet by name and returns one result per request, in order", async () => {
    core.resolveSprites.mockReturnValue([
      { pixels, width: 1, height: 1, error: null },
      { pixels: null, width: 0, height: 0, error: "no sprite 9,9" },
    ]);

    const results = await resolveSprites(
      "chars/a/a.sff",
      [
        [0, 0],
        [9, 9],
      ],
      loadOptions,
    );

    expect(core.resolveSprites).toHaveBeenCalledWith("chars/a/a.sff", [
      [0, 0],
      [9, 9],
    ]);
    expect(results).toEqual([
      { ok: true, pixels, width: 1, height: 1 },
      { ok: false, error: "no sprite 9,9" },
    ]);
  });

  it("turns a result with neither pixels nor an error into an error for that request only", async () => {
    core.resolveSprites.mockReturnValue([
      { pixels: null, width: 0, height: 0, error: null },
      { pixels, width: 1, height: 1, error: null },
    ]);

    const results = await resolveSprites(
      "a.sff",
      [
        [0, 0],
        [0, 1],
      ],
      loadOptions,
    );

    expect(results[0].ok).toBe(false);
    expect(results[1].ok).toBe(true);
  });

  it.each([
    ["null", null],
    ["a list shorter than the requests", []],
  ])(
    "makes every request an error when the core returns %s",
    async (_n, reply) => {
      core.resolveSprites.mockReturnValue(reply);

      const results = await resolveSprites(
        "a.sff",
        [
          [0, 0],
          [0, 1],
        ],
        loadOptions,
      );

      expect(results.map((r) => r.ok)).toEqual([false, false]);
    },
  );

  it("makes every request an error instead of throwing when the core call throws", async () => {
    core.resolveSprites.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    const results = await resolveSprites("a.sff", [[0, 0]], loadOptions);

    expect(results).toEqual([
      { ok: false, error: "game core resolveSprites failed: runtime exited" },
    ]);
  });

  it("makes every request an error when the module cannot be loaded", async () => {
    const results = await resolveSprites("a.sff", [[0, 0]], {
      fetchWasmExecSource: async () => {
        throw new Error("404");
      },
      fetchWasmBytes: async () => emptyWasmModule,
    });

    expect(results).toEqual([
      { ok: false, error: "game core WASM module failed to load: 404" },
    ]);
  });
});

describe("coreName", () => {
  it.each([
    ["./chars/a/a.def", "chars/a/a.def"],
    ["/chars/a/a.def", "chars/a/a.def"],
    ["chars/a/a.def", "chars/a/a.def"],
  ])(
    "turns the manifest path %s into the core's file name %s",
    (path, name) => {
      expect(coreName(path)).toBe(name);
    },
  );
});

describe("modelMesh", () => {
  const cube = () => ({
    vertices: new Float32Array(3 * MESH_STRIDE),
    indices: new Uint32Array([0, 1, 2]),
    baseColor: new Float32Array([1, 0.5, 0.25, 1]),
  });

  const look = {
    cartoon: true,
    outline: 0.5,
    vertexShader: "v",
    fragmentShader: "f",
  };

  it("returns the primitives, the look and the joint count of a model", async () => {
    const primitive = cube();
    core.modelMesh.mockReturnValue({
      jointCount: 2,
      primitives: [primitive],
      ...look,
      error: null,
    });

    const result = await modelMesh(1, loadOptions);

    expect(core.modelMesh).toHaveBeenCalledWith(1);
    expect(result).toEqual({
      ok: true,
      jointCount: 2,
      primitives: [{ ...primitive, texture: null, texWidth: 0, texHeight: 0 }],
      ...look,
    });
  });

  it("returns the texture of a primitive with its size, and none for an untextured one", async () => {
    const texture = new Uint8Array(2 * 3 * 4);
    const textured = { ...cube(), texture, texWidth: 2, texHeight: 3 };
    core.modelMesh.mockReturnValue({
      jointCount: 1,
      primitives: [textured, { ...cube(), texture: null }],
      ...look,
      error: null,
    });

    const result = await modelMesh(0, loadOptions);

    expect(result.ok).toBe(true);
    const primitives = result.ok ? result.primitives : [];
    expect(primitives[0]?.texture).toBe(texture);
    expect([primitives[0]?.texWidth, primitives[0]?.texHeight]).toEqual([2, 3]);
    expect(primitives[1]?.texture).toBeNull();
  });

  it("rejects a texture whose pixels do not fill its size", async () => {
    const short = {
      ...cube(),
      texture: new Uint8Array(2 * 3 * 4 - 1),
      texWidth: 2,
      texHeight: 3,
    };
    const flat = {
      ...cube(),
      texture: new Uint8Array(0),
      texWidth: 0,
      texHeight: 0,
    };
    for (const primitive of [short, flat]) {
      core.modelMesh.mockReturnValue({
        jointCount: 1,
        primitives: [primitive],
        ...look,
        error: null,
      });
      const result = await modelMesh(0, loadOptions);
      expect(result.ok).toBe(false);
      expect(result.ok === false && result.error).toContain("texture");
    }
  });

  it("returns the core's reason for a sheet without model", async () => {
    core.modelMesh.mockReturnValue({
      jointCount: 0,
      primitives: null,
      error: "sheet 0 has no model",
    });

    expect(await modelMesh(0, loadOptions)).toEqual({
      ok: false,
      error: "sheet 0 has no model",
    });
  });

  it("rejects a mesh whose arrays cannot be uploaded as they are", async () => {
    const outOfRange = { ...cube(), indices: new Uint32Array([0, 1, 3]) };
    const ragged = { ...cube(), vertices: new Float32Array(MESH_STRIDE + 1) };
    const badColour = { ...cube(), baseColor: new Float32Array(3) };
    const notTyped = { ...cube(), indices: [0, 1, 2] };
    for (const [primitive, problem] of [
      [outOfRange, "an index past its vertices"],
      [ragged, "malformed vertices"],
      [badColour, "a base colour"],
      [notTyped, "malformed indices"],
    ] as const) {
      core.modelMesh.mockReturnValue({
        jointCount: 2,
        primitives: [primitive],
        ...look,
        error: null,
      });
      const result = await modelMesh(0, loadOptions);
      expect(result.ok).toBe(false);
      expect(result.ok === false && result.error).toContain(problem);
    }
  });

  it("rejects a mesh without joint or without primitive", async () => {
    core.modelMesh.mockReturnValue({
      jointCount: 0,
      primitives: [cube()],
      ...look,
      error: null,
    });
    expect((await modelMesh(0, loadOptions)).ok).toBe(false);
    core.modelMesh.mockReturnValue({
      jointCount: 1,
      primitives: [],
      error: null,
    });
    expect((await modelMesh(0, loadOptions)).ok).toBe(false);
  });

  it("rejects a mesh that does not say how it looks", async () => {
    core.modelMesh.mockReturnValue({
      jointCount: 1,
      primitives: [cube()],
      ...look,
      vertexShader: undefined,
      error: null,
    });

    expect(await modelMesh(0, loadOptions)).toEqual({
      ok: false,
      error: "game core modelMesh returned no look",
    });
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.modelMesh.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    expect(await modelMesh(0, loadOptions)).toEqual({
      ok: false,
      error: "game core modelMesh failed: runtime exited",
    });
  });
});

describe("matchSprites", () => {
  const raw = (overrides: Record<string, unknown> = {}) => ({
    sheet: 1,
    group: 5,
    image: 2,
    remapGroup: -1,
    remapItem: -1,
    width: 2,
    height: 1,
    pixels: new Uint8Array(8),
    ...overrides,
  });

  it("hands over the sprites the core decoded since the last call, with their size and remap", async () => {
    core.matchSprites.mockReturnValue([
      raw(),
      raw({ group: 6, remapGroup: 1, remapItem: 3 }),
    ]);

    const result = await matchSprites(loadOptions);

    expect(result).toEqual({
      ok: true,
      sprites: [
        {
          sheet: 1,
          group: 5,
          image: 2,
          remapGroup: -1,
          remapItem: -1,
          width: 2,
          height: 1,
          pixels: new Uint8Array(8),
        },
        {
          sheet: 1,
          group: 6,
          image: 2,
          remapGroup: 1,
          remapItem: 3,
          width: 2,
          height: 1,
          pixels: new Uint8Array(8),
        },
      ],
    });
  });

  it("hands over nothing when the core has no new sprite", async () => {
    core.matchSprites.mockReturnValue([]);

    expect(await matchSprites(loadOptions)).toEqual({ ok: true, sprites: [] });
  });

  it.each([
    ["pixels of the wrong length", { pixels: new Uint8Array(7) }],
    ["pixels that are not bytes", { pixels: [1, 2, 3] }],
    ["a zero width", { width: 0, pixels: new Uint8Array(0) }],
    ["a sheet that is not a whole number", { sheet: 0.5 }],
  ])("refuses a sprite with %s", async (_name, overrides) => {
    core.matchSprites.mockReturnValue([raw(overrides)]);

    expect((await matchSprites(loadOptions)).ok).toBe(false);
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.matchSprites.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    expect(await matchSprites(loadOptions)).toEqual({
      ok: false,
      error: "game core matchSprites failed: runtime exited",
    });
  });
});

describe("sceneSkin", () => {
  it("returns the joint matrices of the last frame's bodies", async () => {
    const skin = new Float32Array([1, 2, 3]);
    core.sceneSkin.mockReturnValue(skin);

    expect(await sceneSkin(loadOptions)).toBe(skin);
  });

  it("returns no matrices when the core returns something else", async () => {
    core.sceneSkin.mockReturnValue(null);

    expect((await sceneSkin(loadOptions)).length).toBe(0);
  });
});

describe("matchLoad with a decode worker", () => {
  const job = { sheet: -1, group: 3, image: 1 };
  const taken = () => ({
    jobs: new Int32Array([-1, 3, 1, -4, 3, 1]),
    sheet: new Uint8Array([9, 9]),
  });

  /** A pool the test drives: what was submitted, and what it has finished or lost. */
  function fakePool(ready = true) {
    const state = {
      submitted: [] as { sheet: Uint8Array; jobs: readonly unknown[] }[],
      outstanding: 0,
      decoded: [] as DecodedSprite[],
      failed: [] as DecodeJob[],
    };
    const pool = {
      ready: () => ready,
      submit: (sheet: Uint8Array, jobs: readonly unknown[]) => {
        state.submitted.push({ sheet, jobs });
        state.outstanding = jobs.length;
      },
      outstanding: () => state.outstanding,
      take: () => state.decoded.splice(0),
      takeFailed: () => state.failed.splice(0),
      progress: async () => {},
      dispose: () => {},
    };
    return { pool, state };
  }

  it("hands the queued stage sprites and the sheet to the worker, and says they wait", async () => {
    const { pool, state } = fakePool();
    core.takeStageJobs.mockReturnValueOnce(taken());

    const result = await matchLoad(80, {
      ...loadOptions,
      createDecodePool: () => pool,
    });

    expect(state.submitted).toHaveLength(1);
    expect(state.submitted[0].sheet).toEqual(new Uint8Array([9, 9]));
    expect(state.submitted[0].jobs).toEqual([job, { ...job, sheet: -4 }]);
    expect(result).toEqual({ ok: true, data: 2 });
  });

  it("reads the sheets of the jobs as signed numbers whatever array the core made (a stage's are -1 and -4)", async () => {
    const { pool, state } = fakePool();
    core.takeStageJobs.mockReturnValueOnce({
      jobs: new Uint32Array([4294967295, 3, 1, 4294967292, 3, 1]),
      sheet: new Uint8Array([9]),
    });

    await matchLoad(80, { ...loadOptions, createDecodePool: () => pool });

    expect(state.submitted[0].jobs).toEqual([
      { sheet: -1, group: 3, image: 1 },
      { sheet: -4, group: 3, image: 1 },
    ]);
  });

  it("gives the sprites the worker decoded to the page with the core's own", async () => {
    const { pool, state } = fakePool();
    core.takeStageJobs.mockReturnValueOnce(taken());
    await matchLoad(80, { ...loadOptions, createDecodePool: () => pool });
    state.outstanding = 0;
    state.decoded.push({
      ...job,
      width: 2,
      height: 1,
      pixels: new Uint8Array(8),
    });
    core.matchSprites.mockReturnValue([]);

    const done = await matchLoad(80, {
      ...loadOptions,
      createDecodePool: () => pool,
    });
    const sprites = await matchSprites(loadOptions);

    expect(done).toEqual({ ok: true, data: 0 });
    expect(sprites).toEqual({
      ok: true,
      sprites: [
        {
          ...job,
          remapGroup: -1,
          remapItem: -1,
          width: 2,
          height: 1,
          pixels: new Uint8Array(8),
        },
      ],
    });
  });

  it("takes back the jobs of a worker that failed and decodes them in the core", async () => {
    const { pool, state } = fakePool();
    core.takeStageJobs.mockReturnValueOnce(taken());
    await matchLoad(80, { ...loadOptions, createDecodePool: () => pool });
    state.outstanding = 0;
    state.failed.push(job);

    await matchLoad(80, { ...loadOptions, createDecodePool: () => pool });

    expect(core.requeueStageJobs).toHaveBeenCalledWith([-1, 3, 1]);
    expect(core.matchLoad).toHaveBeenCalled();
  });

  it("decodes in the core when the worker is not ready or there is none", async () => {
    const { pool, state } = fakePool(false);
    core.takeStageJobs.mockReturnValue(taken());
    core.matchLoad.mockReturnValue(3);

    const result = await matchLoad(80, {
      ...loadOptions,
      createDecodePool: () => pool,
    });

    expect(core.takeStageJobs).not.toHaveBeenCalled();
    expect(state.submitted).toEqual([]);
    expect(result).toEqual({ ok: true, data: 3 });
  });
});

describe("the 3D stage's model", () => {
  const rawModel = () => ({
    vertices: new Float32Array(18 * 3),
    indices: new Uint32Array([0, 1, 2]),
    groups: new Float32Array(11),
    backCount: 1,
    textures: [
      {
        offset: 4,
        length: 8,
        mag: 9729,
        min: 9987,
        wrapS: 10497,
        wrapT: 10497,
      },
    ],
    matrixRows: 1,
    vertexShader: "v",
    fragmentShader: "f",
  });

  it("mounts the file under its own name each time, reads it in the core and returns the model to upload", async () => {
    core.stageModel.mockReturnValue(rawModel());
    const bytes = new Uint8Array([1, 2, 3]);

    await loadStageModel("stages/a/a.glb", bytes, loadOptions);
    const again = await loadStageModel("stages/a/a.glb", bytes, loadOptions);

    expect(core.mount).toHaveBeenCalledTimes(2);
    expect(core.mount).toHaveBeenCalledWith("stages/a/a.glb", bytes);
    expect(core.beginStageModel).toHaveBeenCalledWith("stages/a/a.glb");
    expect(again.ok).toBe(true);
    if (!again.ok) return;
    expect(again.data.backCount).toBe(1);
    expect(again.data.textures[0].length).toBe(8);
  });

  it("returns the core's reason when it cannot read the model", async () => {
    core.stepStageModel.mockReturnValue({ error: "model3d: bad magic" });

    const result = await loadStageModel(
      "stages/a/a.glb",
      new Uint8Array(1),
      loadOptions,
    );

    expect(result).toEqual({
      ok: false,
      error: "game core stepStageModel: model3d: bad magic",
    });
  });

  it("reads the model in steps, giving the page the turn between two of them and its progress", async () => {
    core.stageModel.mockReturnValue(rawModel());
    core.stepStageModel
      .mockReturnValueOnce({ done: false, progress: 0.25 })
      .mockReturnValueOnce({ done: false, progress: 0.75 })
      .mockReturnValueOnce({ done: true, progress: 1 });
    const turns: string[] = [];
    const progress: number[] = [];

    const result = await loadStageModel("stages/a/a.glb", new Uint8Array(1), {
      ...loadOptions,
      yieldToPage: async () => {
        turns.push("page");
      },
      onProgress: (fraction) => progress.push(fraction),
    });

    expect(result.ok).toBe(true);
    expect(core.stepStageModel).toHaveBeenCalledTimes(3);
    expect(core.stepStageModel).toHaveBeenCalledWith(16);
    expect(turns).toHaveLength(2);
    expect(progress).toEqual([0.25, 0.75, 1]);
  });

  it("refuses a model that is not whole", async () => {
    core.stageModel.mockReturnValue({ ...rawModel(), indices: [0, 1, 2] });

    expect(
      (await loadStageModel("a.glb", new Uint8Array(1), loadOptions)).ok,
    ).toBe(false);
  });

  it("returns the frame the core gives, and null without a model or a valid reply", async () => {
    await matchLoad(1, loadOptions); // the core is up
    expect(stageFrame()).toBeNull();
    const frame = {
      viewProj: new Float32Array(16),
      worlds: null,
      rows: [],
      morphs: [],
      mul: new Float32Array([1, 1, 1]),
      add: new Float32Array(3),
    };
    core.stageFrame.mockReturnValue(frame);
    expect(stageFrame()).toEqual(frame);

    core.stageFrame.mockReturnValue({ ...frame, viewProj: [1] });
    expect(stageFrame()).toBeNull();
    core.stageFrame.mockReturnValue({ ...frame, rows: undefined });
    expect(stageFrame()).toBeNull();
  });
});
