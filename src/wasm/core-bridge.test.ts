import { readFileSync } from "node:fs";
import path from "node:path";
import { beforeEach, describe, expect, it, vi } from "vitest";
import {
  characterName,
  coreName,
  fighterPose,
  frame,
  lifebarFace,
  lifebarGlyph,
  loadCharacter,
  loadStage,
  missingFiles,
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
  storyboardGlyph,
  storyboardMusic,
  storyboardSound,
  storyboardSprite,
} from "./core-bridge.ts";
import { MESH_STRIDE } from "./core-types.ts";
import type { FlowRequest, FrameRequest } from "./core-types.ts";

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
  lifebarFace: ReturnType<typeof vi.fn>;
  modelMesh: ReturnType<typeof vi.fn>;
  fighterPose: ReturnType<typeof vi.fn>;
  lifebarGlyph: ReturnType<typeof vi.fn>;
  loadCharacter: ReturnType<typeof vi.fn>;
  characterName: ReturnType<typeof vi.fn>;
  missingFiles: ReturnType<typeof vi.fn>;
  loadStage: ReturnType<typeof vi.fn>;
  resolveSprites: ReturnType<typeof vi.fn>;
  resolveFighterSprites: ReturnType<typeof vi.fn>;
  resolveUnmaskedSprites: ReturnType<typeof vi.fn>;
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
    lifebarFace: vi.fn(),
    modelMesh: vi.fn(),
    fighterPose: vi.fn(),
    lifebarGlyph: vi.fn(),
    loadCharacter: vi.fn(),
    characterName: vi.fn(),
    missingFiles: vi.fn(),
    loadStage: vi.fn(),
    resolveSprites: vi.fn(),
    resolveFighterSprites: vi.fn(),
    resolveUnmaskedSprites: vi.fn(),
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
};

/**
 * A layer as the core writes it: its sprite as [group, image, masked], the 17
 * numbers of its placement (a 40 x 30 sprite drawn once at 10, 20, not tiled,
 * not cut: its first copy, its repetition, its window of the 320 x 240 view),
 * then its passes as [shade, blend, weight] triples.
 */
function layerArray(sprite: number[], passes: number[]): number[] {
  return [
    ...sprite,
    ...[10, 20, 40, 30, 10, 40],
    ...[0, 1, 40, 40, 0, 1, 30, 0, 0, 320, 240],
    ...passes,
  ];
}

/** A helper or projectile as the core writes it in `drawn`: drawn like a fighter, from the sheet whose sprites it uses. */
function helperEntry(overrides: Record<string, unknown> = {}) {
  return {
    sheet: 1,
    x: 12.5,
    y: 3,
    scale: [0.6, 0.7],
    facing: -1,
    frame: { group: 7, image: 1, x: 2, y: -4, flip: "H", blend: "" },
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
    camX: 0,
    camY: 0,
    zoom: 1,
    fighters: [
      {
        slot: 0,
        side: 0,
        sheet: 0,
        standby: false,
        x: -70,
        y: 0,
        scale: [1, 1],
        facing: 1,
        animOwner: 0,
        frame: { group: 0, image: 0, x: 0, y: 0, flip: "", blend: "" },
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
        x: 70,
        y: 0,
        scale: [1, 1],
        facing: -1,
        animOwner: 1,
        frame: { group: 0, image: 0, x: 0, y: 0, flip: "", blend: "" },
        stateNo: 0,
        health: 900,
        power: 150,
        lifeMax: 1000,
        powerMax: 3000,
      },
    ],
    drawn: [{ fighter: 1 }, helperEntry(), { fighter: 0 }],
    casts: [castArray()],
    cues: [{ slot: 1, group: 5, sample: 0, ...plainCue }],
    layers: {
      behind: [layerArray([1, 0, 0], [0, 0, 1])],
      front: [layerArray([2, 1, 1], [1, 0, 0.5, 0, 1, 1])],
    },
    ...overrides,
  };
}

/** What a frame's match adds to the snapshot: the HUD values and the fit in the view. */
const hudValues = {
  roundTimerTicks: 5940,
  roundsToWin: [2, 2],
  stageScale: 0.25,
  stageShift: 60,
  groundY: 185,
  paused: false,
  demo: false,
  barsHidden: false,
  matchGen: 1,
};

/** A frame's lifebar field with one sprite and one text. */
function lifebarObject(
  overrides: Record<string, unknown> = {},
): Record<string, unknown> {
  return {
    sheet: "lifebars/default/fight.sff",
    calls: false,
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
    lifebar: null,
    storyboard: null,
    cues: [],
    saves: [],
    ...overrides,
  };
}

/** A shadow as the core writes it: kind, sheet, group, image, the four corners, weight, colour, flags. */
function castArray(overrides: Record<number, number> = {}): number[] {
  const cast = [0, 1, 5, 2, -20, 32, 20, 32, 20, 0, -20, 0, 0.5, 0, 0, 0, 1];
  for (const [index, value] of Object.entries(overrides)) {
    cast[Number(index)] = value;
  }
  return cast;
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

const sprite = [1, 0, 1];
const placement = [
  10, 20, 40, 30, 10, 40, 0, 1, 40, 40, 0, 1, 30, 0, 0, 320, 240,
];
const plain = [0, 0, 1];
/** Layers the core never writes, each with the one thing wrong. */
const invalidLayers: [string, unknown][] = [
  ["a layer has no mask flag", [1, 0]],
  ["a layer holds a non-integer group", [1.5, 0, 1, ...placement, ...plain]],
  ["a layer holds a string", ["2", 0, 1, ...placement, ...plain]],
  ["a layer's mask flag is not 0 or 1", [1, 0, 2, ...placement, ...plain]],
  [
    "a layer's width is not finite",
    [...sprite, 10, 20, null, ...placement.slice(3), ...plain],
  ],
  [
    "a layer repeats a non-whole number of times",
    [...sprite, ...placement.slice(0, 7), 1.5, ...placement.slice(8), ...plain],
  ],
  [
    "a layer repeats a negative number of times",
    [...sprite, ...placement.slice(0, 7), -1, ...placement.slice(8), ...plain],
  ],
  ["a layer has a pass cut short", [...sprite, ...placement, 0, 0]],
  [
    "a layer has three passes",
    [...sprite, ...placement, 0, 0, 1, 0, 1, 1, 0, 2, 1],
  ],
  ["a pass has an unknown shade", [...sprite, ...placement, 3, 0, 1]],
  ["a pass has an unknown blend", [...sprite, ...placement, 0, 3, 1]],
  ["a pass's shade is a string", [...sprite, ...placement, "1", 0, 1]],
  ["a pass's blend is a string", [...sprite, ...placement, 0, "length", 1]],
  ["a pass weighs more than 1", [...sprite, ...placement, 0, 0, 1.5]],
  ["a pass weighs less than 0", [...sprite, ...placement, 0, 0, -0.1]],
  ["a pass's weight is a string", [...sprite, ...placement, 0, 0, "1"]],
];

/** The frames those layers make, as the table of invalid snapshots has them. */
const invalidLayerCases: [string, Record<string, unknown>][] =
  invalidLayers.map(([name, layer]) => [
    name,
    { layers: { behind: [], front: [layer] } },
  ]);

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
    expect(result.data.match).toMatchObject({
      stageScale: 0.25,
      stageShift: 60,
      groundY: 185,
    });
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
    expect(result.data.match?.layers).toEqual({
      behind: [
        {
          group: 1,
          image: 0,
          masked: false,
          x: 10,
          y: 20,
          width: 40,
          height: 30,
          bottomX: 10,
          bottomWidth: 40,
          firstX: 0,
          countX: 1,
          stepX: 40,
          bottomStepX: 40,
          firstY: 0,
          countY: 1,
          stepY: 30,
          clip: { x: 0, y: 0, width: 320, height: 240 },
          passes: [{ shade: "sprite", blend: "normal", weight: 1 }],
        },
      ],
      front: [
        expect.objectContaining({
          group: 2,
          image: 1,
          masked: true,
          passes: [
            { shade: "black", blend: "normal", weight: 0.5 },
            { shade: "sprite", blend: "add", weight: 1 },
          ],
        }),
      ],
    });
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

  it("carries the camera's position and height as the core gave them", async () => {
    core.frame.mockReturnValue(
      JSON.stringify(
        frameObject({
          match: snapshotObject({
            ...hudValues,
            camX: 12,
            camY: -7.5,
            zoom: 0.8,
          }),
        }),
      ),
    );

    const result = await frame(frameRequest, loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.match?.camX).toBe(12);
    expect(result.data.match?.camY).toBe(-7.5);
    expect(result.data.match?.zoom).toBe(0.8);
  });

  it.each([
    ["a fighter's health is not a number", { fighters: [{ x: 0 }, { x: 0 }] }],
    ["there is only one fighter", { fighters: [] }],
    ["the outcome is not one the core defines", { outcome: "flawless" }],
    ["the wins are not a pair of numbers", { wins: [1] }],
    ["the camera position is missing", { camX: undefined }],
    ["the camera height is missing", { camY: undefined }],
    ["the camera zoom is missing", { zoom: undefined }],
    ["the camera zoom is not positive", { zoom: 0 }],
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
    ["the pause flag is missing", { paused: undefined }],
    ["the demo flag is missing", { demo: undefined }],
    ["the demo flag is not a boolean", { demo: 1 }],
    ["the hidden bars flag is missing", { barsHidden: undefined }],
    ["the hidden bars flag is not a boolean", { barsHidden: "yes" }],
    ["the match identity is missing", { matchGen: undefined }],
    ["the winner is not a side or -1", { winner: 5 }],
    ["the layers are missing", { layers: undefined }],
    ["the layers are a list", { layers: [] }],
    ["the layers behind are missing", { layers: { front: [] } }],
    ["the layers in front are missing", { layers: { behind: [] } }],
    ["a layer is cut short", { layers: { behind: [[1, 0, 1]], front: [] } }],
    ...invalidLayerCases,
    ["the HUD round timer is missing", { roundTimerTicks: undefined }],
    ["the rounds to win are missing", { roundsToWin: undefined }],
    ["the rounds to win are one number", { roundsToWin: 2 }],
    ["the rounds to win hold a string", { roundsToWin: [2, "2"] }],
    ["the rounds to win are three", { roundsToWin: [2, 2, 2] }],
    ["the stage scale is missing", { stageScale: undefined }],
    ["the stage shift is not a number", { stageShift: "60" }],
    ["the ground row is missing", { groundY: undefined }],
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
      return { ...base, slot, side: slot % 2, sheet: slot, animOwner: slot };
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

  it("returns the slot each fighter's animation is drawn from, and refuses a snapshot without one of 0 to 7", async () => {
    const withOwner = (animOwner: number | undefined) => {
      const match = snapshotObject(hudValues);
      const fighters = match.fighters as Record<string, unknown>[];
      fighters[1].animOwner = animOwner;
      return JSON.stringify(frameObject({ match }));
    };
    core.frame.mockReturnValue(withOwner(0));
    const thrown = await frame(frameRequest, loadOptions);
    expect(thrown.ok).toBe(true);
    if (!thrown.ok) return;
    expect(thrown.data.match?.fighters[1].animOwner).toBe(0);

    for (const animOwner of [undefined, 8, -1, 0.5]) {
      core.frame.mockReturnValue(withOwner(animOwner));
      const refused = await frame(frameRequest, loadOptions);
      expect(refused.ok).toBe(false);
      if (refused.ok) return;
      expect(refused.error).toContain("animOwner");
    }
  });

  it("returns the ratio each fighter's sprite is drawn with, and refuses a snapshot without a positive one", async () => {
    const withScale = (scale: unknown) => {
      const match = snapshotObject(hudValues);
      const fighters = match.fighters as Record<string, unknown>[];
      fighters[1].scale = scale;
      return JSON.stringify(frameObject({ match }));
    };
    core.frame.mockReturnValue(withScale([0.375, 0.45]));
    const wide = await frame(frameRequest, loadOptions);
    expect(wide.ok).toBe(true);
    if (!wide.ok) return;
    expect(wide.data.match?.fighters[1].scale).toEqual([0.375, 0.45]);

    for (const scale of [undefined, 0.5, [0.5], [0, 1], [1, -1]]) {
      core.frame.mockReturnValue(withScale(scale));
      const refused = await frame(frameRequest, loadOptions);
      expect(refused.ok).toBe(false);
      if (refused.ok) return;
      expect(refused.error).toContain("scale");
    }
  });

  it("returns the shadows and reflections the core placed, and refuses a malformed one", async () => {
    const withCasts = (casts: unknown) => {
      const match = snapshotObject(hudValues);
      match.casts = casts;
      return JSON.stringify(frameObject({ match }));
    };
    core.frame.mockReturnValue(
      withCasts([
        castArray(),
        castArray({ 0: 1, 13: 1, 14: 0.5, 15: 0, 16: 2 }),
      ]),
    );
    const result = await frame(frameRequest, loadOptions);
    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.match?.casts).toEqual([
      {
        kind: "shadow",
        sheet: 1,
        group: 5,
        image: 2,
        corners: [
          { x: -20, y: 32 },
          { x: 20, y: 32 },
          { x: 20, y: 0 },
          { x: -20, y: 0 },
        ],
        weight: 0.5,
        colour: [0, 0, 0],
        subtracts: true,
        additive: false,
      },
      expect.objectContaining({
        kind: "reflection",
        colour: [1, 0.5, 0],
        subtracts: false,
        additive: true,
      }),
    ]);

    const malformed = [
      undefined,
      [[1, 2]],
      [castArray({ 0: 2 })],
      [castArray({ 12: 1.5 })],
      [castArray({ 13: -0.1 })],
      [castArray({ 2: 1.5 })],
    ];
    for (const casts of malformed) {
      core.frame.mockReturnValue(withCasts(casts));
      const refused = await frame(frameRequest, loadOptions);
      expect(refused.ok).toBe(false);
    }
  });

  it("returns what is drawn in the order the core decided, a helper like a fighter, and refuses a malformed entry", async () => {
    const withDrawn = (drawn: unknown) => {
      const match = snapshotObject(hudValues);
      match.drawn = drawn;
      return JSON.stringify(frameObject({ match }));
    };
    core.frame.mockReturnValue(withDrawn(undefined));
    const none = await frame(frameRequest, loadOptions);
    expect(none.ok).toBe(false);

    core.frame.mockReturnValue(
      JSON.stringify(frameObject({ match: snapshotObject(hudValues) })),
    );
    const result = await frame(frameRequest, loadOptions);
    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.data.match?.drawn).toEqual([
      { fighter: 1 },
      {
        sheet: 1,
        x: 12.5,
        y: 3,
        scale: [0.6, 0.7],
        facing: -1,
        frame: { group: 7, image: 1, x: 2, y: -4, flip: "H", blend: "" },
      },
      { fighter: 0 },
    ]);

    const malformed = [
      [{ fighter: 9 }],
      [{ fighter: 0.5 }],
      [helperEntry({ scale: [0, 1] })],
      [helperEntry({ facing: 0 })],
      [helperEntry({ x: "1" })],
      [helperEntry({ sheet: -1 })],
      [helperEntry({ frame: { group: 1 } })],
      ["fighter"],
    ];
    for (const drawn of malformed) {
      core.frame.mockReturnValue(withDrawn(drawn));
      const refused = await frame(frameRequest, loadOptions);
      expect(refused.ok).toBe(false);
    }
  });

  it("returns the frame each fighter shows, null for an animation the character lacks, and refuses a malformed one", async () => {
    const withFrame = (frameValue: unknown) => {
      const match = snapshotObject(hudValues);
      const fighters = match.fighters as Record<string, unknown>[];
      fighters[1].frame = frameValue;
      return JSON.stringify(frameObject({ match }));
    };
    const shown = { group: 5, image: 2, x: -3, y: 4, flip: "H", blend: "A" };
    core.frame.mockReturnValue(withFrame(shown));
    const accepted = await frame(frameRequest, loadOptions);
    expect(accepted.ok).toBe(true);
    if (!accepted.ok) return;
    expect(accepted.data.match?.fighters[1].frame).toEqual(shown);

    core.frame.mockReturnValue(withFrame(null));
    const unknown = await frame(frameRequest, loadOptions);
    expect(unknown.ok).toBe(true);
    if (!unknown.ok) return;
    expect(unknown.data.match?.fighters[1].frame).toBeNull();

    const malformed = [
      undefined,
      "frame",
      { ...shown, group: "5" },
      { ...shown, y: undefined },
      { ...shown, flip: 1 },
      { ...shown, blend: null },
    ];
    for (const value of malformed) {
      core.frame.mockReturnValue(withFrame(value));
      const refused = await frame(frameRequest, loadOptions);
      expect(refused.ok).toBe(false);
      if (refused.ok) return;
      expect(refused.error).toContain("fighter 1 has a malformed frame");
    }
  });

  it("returns the pose of a 3D frame and refuses a malformed one", async () => {
    const withFrame = (frameValue: unknown) => {
      const match = snapshotObject(hudValues);
      (match.fighters as Record<string, unknown>[])[0].frame = frameValue;
      return JSON.stringify(frameObject({ match }));
    };
    const threeD = {
      group: -1,
      image: -1,
      x: 0,
      y: 0,
      flip: "",
      blend: "",
      pose: { clip: "Fight_Idle_Loop", tick: 30 },
    };
    core.frame.mockReturnValue(withFrame(threeD));
    const accepted = await frame(frameRequest, loadOptions);
    expect(accepted.ok).toBe(true);
    if (!accepted.ok) return;
    expect(accepted.data.match?.fighters[0].frame?.pose).toEqual({
      clip: "Fight_Idle_Loop",
      tick: 30,
    });

    for (const pose of [null, "idle", { clip: 3, tick: 0 }, { clip: "a" }]) {
      core.frame.mockReturnValue(withFrame({ ...threeD, pose }));
      const refused = await frame(frameRequest, loadOptions);
      expect(refused.ok).toBe(false);
      if (refused.ok) return;
      expect(refused.error).toContain("fighter 0 has a malformed frame");
    }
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
      { lifebar: lifebarObject({ ops: [[6]] }) },
    ],
    [
      "a lifebar sprite op is short of its flip",
      { lifebar: lifebarObject({ ops: [[0, 1, 0, 8, 8, 132, 12]] }) },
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

  it("parses the title: three images, then the shadow and the text of PRESS START", async () => {
    const title = await parsedFixture("frame-title.json");

    expect(title.screen).toBe("title");
    expect(title.pack).toBe("default");
    expect(title.audio).toEqual({ master: 100, music: 100, effects: 100 });
    expect(title.match).toBeNull();
    expect(title.defs).toBeNull();
    expect(title.ops.map((op) => op.kind)).toEqual([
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
    const text = title.ops[4];
    expect(text).toMatchObject({
      kind: "text",
      fontPath: "fonts/NotoSans-Bold.ttf",
      px: 29,
      first: 0,
      n: 11,
      source: 0,
    });
    expect(title.glyphs).toHaveLength(22);
    expect(String.fromCodePoint(title.glyphs[0])).toBe("P");
    expect(title.glyphs[1]).toBe(0);
    expect(title.glyphs[3]).toBeCloseTo(18.21875);
  });

  it("parses the main menu: a rounded cursor rect and the first six mode names", async () => {
    const menu = await parsedFixture("frame-menu.json");

    const rects = menu.ops.filter((op) => op.kind === "rect");
    expect(rects).toHaveLength(1);
    expect(rects[0]).toMatchObject({ x: 176, w: 288, radius: 4.8, r: 1 });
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
      stageScale: 1,
      stageShift: 0,
      groundY: 220,
      layers: {
        behind: [
          {
            group: 0,
            image: 0,
            masked: false,
            width: 320,
            height: 160,
            countX: 1,
            countY: 1,
            clip: { x: 0, y: 0, width: 320, height: 240 },
            passes: [plainPass],
          },
          { group: 1, image: 0, masked: false, passes: [plainPass] },
          { group: 2, image: 0, masked: true, passes: [plainPass] },
        ],
        front: [],
      },
    });
    expect(match.match?.fighters[0]).toMatchObject({ x: -70, facing: 1 });
    expect(match.match?.fighters[1]).toMatchObject({ x: 70, facing: -1 });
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

describe("loadCharacter", () => {
  const character = {
    name: "Kung Fu Man",
    sprites: [{ index: 0, sprites: [] }],
    sounds: [],
  };

  it("asks the core for the mounted .def and returns the character it drew", async () => {
    core.loadCharacter.mockReturnValue(JSON.stringify({ ok: true, character }));

    const result = await loadCharacter("chars/kfm/kfm.def", loadOptions);

    expect(core.loadCharacter).toHaveBeenCalledWith("chars/kfm/kfm.def");
    expect(result).toEqual({ ok: true, character });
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
    bgDef: {
      spriteFile: "stage0.sff",
      localCoordWidth: 320,
      localCoordHeight: 240,
    },
    elements: [{ name: "sky", type: "normal" }],
    animations: { "200": { frames: [], loopStart: 0 } },
  };

  it("returns the stage the core drew, with its animations keyed by action number", async () => {
    core.loadStage.mockReturnValue(
      JSON.stringify({ ok: true, stage: stageReply }),
    );

    const result = await loadStage("stages/arena.def", loadOptions);

    expect(core.loadStage).toHaveBeenCalledWith("stages/arena.def");
    expect(result).toEqual({ ok: true, stage: stageReply });
  });

  it("turns a null element list, a null animation table and a missing music file into empty ones", async () => {
    const { musicFile: _music, ...bare } = stageReply;
    core.loadStage.mockReturnValue(
      JSON.stringify({
        ok: true,
        stage: { ...bare, elements: null, animations: null },
      }),
    );

    const result = await loadStage("stages/quiet.def", loadOptions);

    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(result.stage.elements).toEqual([]);
    expect(result.stage.animations).toEqual({});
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

/** A layer drawn plainly: the sprite over what is behind it. */
const plainPass = { shade: "sprite", blend: "normal", weight: 1 };

describe("resolveUnmaskedSprites", () => {
  it("asks the core's opaque decoding, not the plain one, and returns one result per request", async () => {
    const pixels = new Uint8Array([7, 8, 9, 255]);
    core.resolveUnmaskedSprites.mockReturnValue([
      { pixels, width: 1, height: 1, error: null },
      { pixels: null, width: 0, height: 0, error: "no sprite 9,9" },
    ]);

    const results = await resolveUnmaskedSprites(
      "stages/s.sff",
      [
        [0, 0],
        [9, 9],
      ],
      loadOptions,
    );

    expect(core.resolveUnmaskedSprites).toHaveBeenCalledWith("stages/s.sff", [
      [0, 0],
      [9, 9],
    ]);
    expect(core.resolveSprites).not.toHaveBeenCalled();
    expect(results).toEqual([
      { ok: true, pixels, width: 1, height: 1 },
      { ok: false, error: "no sprite 9,9" },
    ]);
  });

  it("makes every request an error naming its call when the core throws", async () => {
    core.resolveUnmaskedSprites.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    const results = await resolveUnmaskedSprites(
      "a.sff",
      [[0, 0]],
      loadOptions,
    );

    expect(results).toEqual([
      {
        ok: false,
        error: "game core resolveUnmaskedSprites failed: runtime exited",
      },
    ]);
  });
});

describe("resolveFighterSprites", () => {
  it("asks the core for the sprites of a sheet in the palette of the fighter in a slot", async () => {
    const pixels = new Uint8Array([1, 2, 3, 4]);
    core.resolveFighterSprites.mockReturnValue([
      { pixels, width: 1, height: 1, error: null },
    ]);

    const results = await resolveFighterSprites(
      1,
      "chars/a/a.sff",
      [[0, 0]],
      loadOptions,
    );

    expect(core.resolveFighterSprites).toHaveBeenCalledWith(
      1,
      "chars/a/a.sff",
      [[0, 0]],
    );
    expect(core.resolveSprites).not.toHaveBeenCalled();
    expect(results).toEqual([{ ok: true, pixels, width: 1, height: 1 }]);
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

  it("returns the primitives and the joint count of a model", async () => {
    const primitive = cube();
    core.modelMesh.mockReturnValue({
      jointCount: 2,
      primitives: [primitive],
      error: null,
    });

    const result = await modelMesh(1, loadOptions);

    expect(core.modelMesh).toHaveBeenCalledWith(1);
    expect(result).toEqual({
      ok: true,
      jointCount: 2,
      primitives: [{ ...primitive, texture: null, texWidth: 0, texHeight: 0 }],
    });
  });

  it("returns the texture of a primitive with its size, and none for an untextured one", async () => {
    const texture = new Uint8Array(2 * 3 * 4);
    const textured = { ...cube(), texture, texWidth: 2, texHeight: 3 };
    core.modelMesh.mockReturnValue({
      jointCount: 1,
      primitives: [textured, { ...cube(), texture: null }],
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

describe("fighterPose", () => {
  it("splits the placement matrix from the skin matrices", async () => {
    const data = new Float32Array(16 + 24).map((_, i) => i);
    core.fighterPose.mockReturnValue({ data, error: null });

    const result = await fighterPose(1, loadOptions);

    expect(core.fighterPose).toHaveBeenCalledWith(1);
    expect(result.ok).toBe(true);
    if (!result.ok) return;
    expect(Array.from(result.placement)).toEqual(
      Array.from({ length: 16 }, (_, i) => i),
    );
    expect(Array.from(result.skin)).toEqual(
      Array.from({ length: 24 }, (_, i) => 16 + i),
    );
  });

  it("returns the core's reason for a fighter with no 3D body", async () => {
    core.fighterPose.mockReturnValue({
      data: null,
      error: "the fighter in slot 0 shows no 3D body",
    });

    expect(await fighterPose(0, loadOptions)).toEqual({
      ok: false,
      error: "the fighter in slot 0 shows no 3D body",
    });
  });

  it("rejects a reply that is not whole joints after the matrix", async () => {
    for (const data of [
      null,
      new Float32Array(16),
      new Float32Array(16 + 13),
      [1, 2],
    ]) {
      core.fighterPose.mockReturnValue({ data, error: null });
      expect((await fighterPose(0, loadOptions)).ok).toBe(false);
    }
  });

  it("returns an error instead of throwing when the core call throws", async () => {
    core.fighterPose.mockImplementation(() => {
      throw new Error("runtime exited");
    });

    expect(await fighterPose(0, loadOptions)).toEqual({
      ok: false,
      error: "game core fighterPose failed: runtime exited",
    });
  });
});
