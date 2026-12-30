import { beforeEach, describe, expect, it, vi } from "vitest";
import type {
  FlowMatch,
  MatchDefs,
  MatchSprite,
  Scene,
} from "../wasm/core-types.ts";
import { SCENE_OP, SHADE, SHEET_BODY } from "../wasm/core-types.ts";
import type { StageSummary } from "../wasm/stage-types.ts";
import type { CharacterSummary } from "../wasm/types.ts";
import { createMatchRenderer } from "./match-renderer.ts";
import type { MatchRendererOptions, MatchView } from "./match-renderer.ts";

function character(sounds: CharacterSummary["sounds"] = []): CharacterSummary {
  return { name: "Fighter", sounds };
}

function stage(): StageSummary {
  return {
    name: "Stage",
    bgDef: {
      spriteFile: "sheet.sff",
      localCoordWidth: 320,
      localCoordHeight: 240,
      zOffset: 200,
      resolvedZOffset: 200,
      zoomOut: 1,
      zoomIn: 1,
      modelFile: "",
      xScale: 1,
      yScale: 1,
    },
    musicFile: "sound/theme.mp3",
    spriteFiles: ["stages/s/sheet.sff", "sheet.sff"],
    musicFiles: ["stages/s/sound/theme.mp3", "sound/theme.mp3"],
    modelFiles: [],
  };
}

const quad = [10, 20, 30, 20, 30, 40, 10, 40];

function spriteOp(sheet: number) {
  return {
    kind: SCENE_OP.SPRITE,
    sheet,
    group: 0,
    image: 0,
    mirrorH: false,
    mirrorV: false,
    remap: null,
    shade: SHADE.TEXTURE,
    blend: 0,
    quad,
    colour: [1, 1, 1, 1],
    tint: null,
  } as const;
}

function match(overrides: Partial<FlowMatch> = {}): FlowMatch {
  const fighter = (slot: 0 | 1) => ({
    slot,
    side: slot,
    sheet: slot,
    standby: false,
    stateNo: 0,
    health: 1000,
    power: 0,
    lifeMax: 1000,
    powerMax: 3000,
  });
  return {
    roundTimerTicks: 5940,
    roundsToWin: [2, 2],
    paused: false,
    demo: false,
    barsHidden: false,
    matchGen: 1,
    loading: 0,
    tick: 0,
    round: 1,
    timer: 5940,
    roundEnded: false,
    outcome: "none",
    over: false,
    winner: -1,
    roundWinner: -1,
    wins: [0, 0],
    fighters: [fighter(0), fighter(1)],
    cues: [],
    soundGains: [],
    scene: { ops: [spriteOp(0), spriteOp(1)], bodies: [] },
    ...overrides,
  };
}

/** The flags of a fighter's own sound. */
const plainCue = {
  channel: -1,
  common: false,
  goFx: false,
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

const defs: MatchDefs = {
  p1: "chars/a/a.def",
  p2: "chars/b/b.def",
  stage: "stages/s/s.def",
  mates: [],
};

function viewOf(overrides: Partial<MatchView> = {}): MatchView {
  return {
    match: match(),
    defs,
    audio: { master: 100, music: 100, effects: 100 },
    lifebarShown: false,
    ...overrides,
  };
}

class FakeContext {
  calls: [string, ...unknown[]][] = [];
  drawImage(...args: unknown[]): void {
    this.calls.push(["drawImage", ...args]);
  }
}

function fakeHud() {
  return {
    element: document.createElement("div"),
    update: vi.fn(),
    setBarsHidden: vi.fn(),
    dispose: vi.fn(),
  };
}

function fakeAudio() {
  return {
    playMusic: vi.fn(async () => {}),
    playSound: vi.fn(),
    stopSound: vi.fn(),
    setSoundGains: vi.fn(),
    setPaused: vi.fn(),
    setVolumes: vi.fn(),
    stop: vi.fn(),
  };
}

const picture = {
  fake: "the painter's canvas",
} as unknown as HTMLCanvasElement;

function sprite(sheet: number, group = 0): MatchSprite {
  return {
    sheet,
    group,
    image: 0,
    remapGroup: -1,
    remapItem: -1,
    width: 2,
    height: 2,
    pixels: new Uint8Array(16),
  };
}

interface Harness {
  options: MatchRendererOptions;
  hudRoot: HTMLElement;
  huds: ReturnType<typeof fakeHud>[];
  audios: ReturnType<typeof fakeAudio>[];
  gl: {
    setStage: ReturnType<typeof vi.fn>;
    context: ReturnType<typeof vi.fn>;
    addSprite: ReturnType<typeof vi.fn>;
    clearSprites: ReturnType<typeof vi.fn>;
    paint: ReturnType<typeof vi.fn>;
  };
  matchSprites: ReturnType<typeof vi.fn>;
  onError: ReturnType<typeof vi.fn>;
  fetchBytes: ReturnType<typeof vi.fn>;
  loadStage: ReturnType<typeof vi.fn>;
  createHud: ReturnType<typeof vi.fn>;
}

function harness(overrides: Partial<MatchRendererOptions> = {}): Harness {
  const hudRoot = document.createElement("div");
  const huds: Harness["huds"] = [];
  const audios: Harness["audios"] = [];
  const onError = vi.fn();
  const fetchBytes = vi.fn(async () => new Uint8Array([1, 2, 3]));
  const loadStage = vi.fn(async () => ({ ok: true as const, stage: stage() }));
  const createHud = vi.fn(() => {
    const hud = fakeHud();
    huds.push(hud);
    return hud;
  });
  const gl = {
    ready: true,
    setStage: vi.fn(),
    context: vi.fn(() => ({ getParameter: () => 4096 })),
    addSprite: vi.fn(),
    clearSprites: vi.fn(),
    hasSprite: vi.fn(() => true),
    paint: vi.fn(() => picture),
    dispose: vi.fn(),
  };
  const matchSprites = vi.fn(async () => ({
    ok: true as const,
    sprites: [] as MatchSprite[],
  }));
  const options = {
    view: { width: 640, height: 480 },
    hudRoot,
    fetchBytes,
    onError,
    loadCharacter: vi.fn(async () => ({
      ok: true as const,
      character: character(),
    })),
    loadStage,
    matchSprites,
    sceneSkin: vi.fn(async () => new Float32Array(0)),
    createMatchGl: vi.fn(() => gl),
    createAudio: vi.fn(() => {
      const audio = fakeAudio();
      audios.push(audio);
      return audio;
    }),
    createHud,
    ...overrides,
  } as unknown as MatchRendererOptions;
  return {
    options,
    hudRoot,
    huds,
    audios,
    gl,
    matchSprites,
    onError,
    fetchBytes,
    loadStage,
    createHud,
  };
}

async function settle(): Promise<void> {
  for (let i = 0; i < 20; i++) await Promise.resolve();
}

let ctx: FakeContext;
beforeEach(() => {
  ctx = new FakeContext();
});

const asContext = (c: FakeContext) => c as unknown as CanvasRenderingContext2D;

/** A renderer whose match is prepared and has drawn once. */
async function drawn(h: Harness, view: MatchView = viewOf()) {
  const renderer = createMatchRenderer(h.options);
  await renderer.draw(asContext(ctx), view);
  await settle();
  await renderer.draw(asContext(ctx), view);
  return renderer;
}

describe("a match on a stage with a 3D model", () => {
  const model = {
    vertices: new Float32Array(18),
    indices: new Uint32Array(3),
    groups: new Float32Array(11),
    backCount: 1,
    textures: [
      {
        offset: 2,
        length: 3,
        mag: 9729,
        min: 9987,
        wrapS: 10497,
        wrapT: 10497,
      },
    ],
    matrixRows: 1,
    vertexShader: "v",
    fragmentShader: "f",
  };
  const withModel = () => ({
    ...stage(),
    modelFiles: ["stages/s/hall.glb", "hall.glb"],
  });
  const modelHarness = (extra: Partial<MatchRendererOptions> = {}) => {
    let waiting = 0;
    const painter = {
      pending: vi.fn(() => waiting),
      uploadNext: vi.fn(() => {
        waiting = Math.max(0, waiting - 1);
      }),
      beginFrame: vi.fn(),
      draw: vi.fn(),
      dispose: vi.fn(),
      waitFor: (n: number) => {
        waiting = n;
      },
    };
    const images = [{ close: vi.fn() }];
    const parts = {
      loadStage: vi.fn(async () => ({ ok: true as const, stage: withModel() })),
      loadStageModel: vi.fn(async () => ({ ok: true as const, data: model })),
      decodeImage: vi.fn(async () => images[0] as unknown as ImageBitmap),
      createStagePainter: vi.fn(() => painter),
      stageFrame: vi.fn(() => null),
      fetchBytes: vi.fn(async (name: string) => {
        if (name === "stages/s/hall.glb") throw new Error("404");
        return new Uint8Array([10, 11, 12, 13, 14, 15]);
      }),
      ...extra,
    };
    return {
      h: harness(parts as Partial<MatchRendererOptions>),
      parts,
      painter,
    };
  };

  it("fetches the model when the match is prepared, gives it to the core, decodes its images off the page and hands the painter to the GL", async () => {
    const { h, parts, painter } = modelHarness();
    expect(h.fetchBytes).not.toHaveBeenCalled();

    await drawn(h);

    expect(parts.fetchBytes).toHaveBeenCalledWith("stages/s/hall.glb");
    expect(parts.loadStageModel).toHaveBeenCalledWith(
      "hall.glb",
      new Uint8Array([10, 11, 12, 13, 14, 15]),
      { onProgress: expect.any(Function) },
    );
    // The image is the texture's range of the file.
    expect(parts.decodeImage).toHaveBeenCalledWith(
      new Uint8Array([12, 13, 14]),
      4096,
      4096,
    );
    expect(parts.createStagePainter).toHaveBeenCalledWith(
      expect.anything(),
      model,
      [expect.anything()],
    );
    expect(h.gl.setStage).toHaveBeenCalledWith(painter, parts.stageFrame);
  });

  it("is preparing until the loading steps have uploaded every texture of the stage, one a step", async () => {
    const { h, painter } = modelHarness();
    painter.waitFor(2);
    const renderer = createMatchRenderer(h.options);
    renderer.prepare(viewOf());
    await settle();
    expect(renderer.isPreparing()).toBe(true);
    expect(painter.uploadNext).not.toHaveBeenCalled();

    await renderer.takeSprites();
    expect(painter.uploadNext).toHaveBeenCalledTimes(1);
    expect(renderer.isPreparing()).toBe(true);

    await renderer.takeSprites();
    expect(painter.uploadNext).toHaveBeenCalledTimes(2);
    expect(renderer.isPreparing()).toBe(false);
  });

  it("tells how far the loading is: the model's reading first, then its textures one a step", async () => {
    let report: (fraction: number) => void = () => {};
    let finish: () => void = () => {};
    const reading = new Promise<void>((resolve) => {
      finish = resolve;
    });
    const loadStageModel = vi.fn(
      async (
        _name: string,
        _bytes: Uint8Array,
        options?: { onProgress?: (fraction: number) => void },
      ) => {
        report = options?.onProgress ?? report;
        await reading;
        return { ok: true as const, data: model };
      },
    );
    const { h, painter } = modelHarness({ loadStageModel });
    painter.waitFor(2);
    const renderer = createMatchRenderer(h.options);
    expect(renderer.loadProgress()).toBe(0);
    renderer.prepare(viewOf());
    await settle();

    report(0.5);
    expect(renderer.loadProgress()).toBeCloseTo(0.35);

    finish();
    await settle();
    expect(renderer.loadProgress()).toBeCloseTo(0.7);

    await renderer.takeSprites();
    expect(renderer.loadProgress()).toBeCloseTo(0.85);

    await renderer.takeSprites();
    expect(renderer.loadProgress()).toBe(1);
  });

  it("starts no model for a stage that has none", async () => {
    const { h, parts } = modelHarness({
      loadStage: vi.fn(async () => ({ ok: true as const, stage: stage() })),
    });

    await drawn(h);

    expect(parts.loadStageModel).not.toHaveBeenCalled();
    expect(h.gl.setStage).not.toHaveBeenCalled();
  });

  it("reports a model the core cannot read once and draws the match without it", async () => {
    const onProblem = vi.fn();
    const { h } = modelHarness({
      onProblem,
      loadStageModel: vi.fn(async () => ({
        ok: false as const,
        error: "bad glb",
      })),
    });

    await drawn(h);

    expect(onProblem).toHaveBeenCalledWith("bad glb");
    expect(h.gl.setStage).not.toHaveBeenCalled();
    expect(h.gl.paint).toHaveBeenCalled();
  });

  it("says it is preparing while the model is being had, and not after", async () => {
    let arrive: (bytes: Uint8Array) => void = () => {};
    const { h } = modelHarness({
      fetchBytes: vi.fn(
        () =>
          new Promise<Uint8Array>((resolve) => {
            arrive = resolve;
          }),
      ),
    });
    const renderer = createMatchRenderer(h.options);
    renderer.prepare(viewOf());
    await settle();
    expect(renderer.isPreparing()).toBe(true);

    arrive(new Uint8Array([1, 2, 3, 4, 5, 6]));
    await settle();

    expect(renderer.isPreparing()).toBe(false);
  });
});

describe("starting a match", () => {
  it("draws nothing until the match's files are loaded, then paints its scene", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    const scene: Scene = { ops: [spriteOp(0)], bodies: [] };
    const view = viewOf({ match: match({ scene }) });

    await renderer.draw(asContext(ctx), view);
    expect(h.gl.paint).not.toHaveBeenCalled();

    await settle();
    await renderer.draw(asContext(ctx), view);
    expect(h.gl.paint).toHaveBeenCalledTimes(1);
    expect(h.gl.paint.mock.calls[0][0]).toBe(scene);
  });

  it("loads the match's files when told to prepare it, so the first frame can paint at once", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);

    renderer.prepare(viewOf());
    renderer.prepare(viewOf());
    await settle();
    expect(h.gl.paint).not.toHaveBeenCalled();
    expect(h.options.loadCharacter).toHaveBeenCalledTimes(2);

    await renderer.draw(asContext(ctx), viewOf());
    expect(h.gl.paint).toHaveBeenCalledTimes(1);
    expect(h.options.loadCharacter).toHaveBeenCalledTimes(2);
  });

  it("loads the match once, whatever the number of frames", async () => {
    const h = harness();
    const renderer = await drawn(h);

    await renderer.draw(asContext(ctx), viewOf());
    await renderer.draw(asContext(ctx), viewOf());

    expect(h.options.loadCharacter).toHaveBeenCalledTimes(2);
    expect(h.options.loadCharacter).toHaveBeenCalledWith("chars/a/a.def");
    expect(h.options.loadCharacter).toHaveBeenCalledWith("chars/b/b.def");
    expect(h.loadStage).toHaveBeenCalledTimes(1);
    expect(h.audios).toHaveLength(1);
    expect(h.huds).toHaveLength(1);
  });

  it("plays the stage's music, fetched under the first name the core gives it", async () => {
    const h = harness();
    await drawn(h);

    expect(h.fetchBytes).toHaveBeenCalledWith("stages/s/sound/theme.mp3");
    expect(h.audios[0].playMusic).toHaveBeenCalledWith(
      new Uint8Array([1, 2, 3]),
    );
  });

  it("plays no stage music in the title's demo, but still its sounds (Ikemen GO's fight.playbgm = 0)", async () => {
    const punch = {
      group: 5,
      sample: 0,
      sampleRate: 8000,
      channels: 1,
      pcm: new Int16Array([0]),
    };
    const h = harness({
      loadCharacter: vi.fn(async () => ({
        ok: true as const,
        character: character([{ index: 0, sounds: [punch] }] as never),
      })),
    });
    await drawn(
      h,
      viewOf({
        match: match({
          demo: true,
          cues: [{ slot: 0, group: 5, sample: 0, ...plainCue }],
        }),
      }),
    );

    expect(h.fetchBytes).not.toHaveBeenCalledWith("stages/s/sound/theme.mp3");
    expect(h.audios[0].playMusic).not.toHaveBeenCalled();
    expect(h.audios[0].playSound).toHaveBeenCalledWith(
      punch,
      expect.objectContaining({ slot: 0 }),
    );
  });

  it("falls back to the content root for a music file that is not beside the .def", async () => {
    const h = harness({
      fetchBytes: vi.fn(async (name: string) => {
        if (name !== "sound/theme.mp3") throw new Error("404");
        return new Uint8Array([7]);
      }),
    });
    await drawn(h);

    expect(h.audios[0].playMusic).toHaveBeenCalledWith(new Uint8Array([7]));
  });

  it("draws the match while the music is still being fetched, and starts it when it arrives", async () => {
    let arrive: (bytes: Uint8Array) => void = () => {};
    const h = harness({
      fetchBytes: vi.fn(
        () =>
          new Promise<Uint8Array>((resolve) => {
            arrive = resolve;
          }),
      ),
    });
    await drawn(h);
    expect(h.gl.paint).toHaveBeenCalledTimes(1);
    expect(h.audios[0].playMusic).not.toHaveBeenCalled();

    arrive(new Uint8Array([9]));
    await settle();
    expect(h.audios[0].playMusic).toHaveBeenCalledWith(new Uint8Array([9]));
  });

  it("does not start the music of a match the flow already left", async () => {
    let arrive: (bytes: Uint8Array) => void = () => {};
    const h = harness({
      fetchBytes: vi.fn(
        () =>
          new Promise<Uint8Array>((resolve) => {
            arrive = resolve;
          }),
      ),
    });
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();

    renderer.end();
    arrive(new Uint8Array([9]));
    await settle();

    expect(h.audios[0].playMusic).not.toHaveBeenCalled();
  });

  it("plays the match without music when the music cannot be fetched", async () => {
    const h = harness({
      fetchBytes: vi.fn(async () => {
        throw new Error("404");
      }),
    });
    await drawn(h);

    expect(h.audios[0].playMusic).toHaveBeenCalledWith(null);
    expect(h.onError).not.toHaveBeenCalled();
    expect(h.gl.paint).toHaveBeenCalledTimes(1);
  });

  it("shows the HUD of the match under the HUD root, best of three rounds for two to win", async () => {
    const h = harness();
    await drawn(h);

    expect(h.createHud).toHaveBeenCalledWith({ bestOf: 3 });
    expect(h.hudRoot.contains(h.huds[0].element)).toBe(true);
    expect(h.huds[0].update).toHaveBeenCalledWith(viewOf().match);
  });

  it("hides the HUD's bars, and keeps updating it so rounds stay announced, while the core's lifebar is drawn", async () => {
    const h = harness();
    const renderer = await drawn(h);

    await renderer.draw(asContext(ctx), viewOf({ lifebarShown: true }));

    expect(h.huds[0].setBarsHidden).toHaveBeenLastCalledWith(true);
    expect(h.huds[0].update).toHaveBeenCalledTimes(2);
  });

  it("shows the HUD again when a later frame has no lifebar", async () => {
    const h = harness();
    const renderer = await drawn(h);
    await renderer.draw(asContext(ctx), viewOf({ lifebarShown: true }));

    await renderer.draw(asContext(ctx), viewOf({ lifebarShown: false }));

    expect(h.huds[0].setBarsHidden).toHaveBeenLastCalledWith(false);
  });

  it.each([
    [
      "a character fails to load",
      {
        loadCharacter: vi.fn(async () => ({
          ok: false as const,
          error: "no def",
        })),
      },
      "no def",
    ],
    [
      "the stage fails to load",
      {
        loadStage: vi.fn(async () => ({
          ok: false as const,
          error: "no stage",
        })),
      },
      "no stage",
    ],
  ])(
    "reports once, and draws nothing, when %s",
    async (_name, overrides, reason) => {
      const h = harness(overrides as Partial<MatchRendererOptions>);
      const renderer = createMatchRenderer(h.options);

      await renderer.draw(asContext(ctx), viewOf());
      await settle();
      await renderer.draw(asContext(ctx), viewOf());
      await renderer.draw(asContext(ctx), viewOf());

      expect(h.onError).toHaveBeenCalledTimes(1);
      expect(h.onError.mock.calls[0][0]).toContain(reason);
      expect(h.gl.paint).not.toHaveBeenCalled();
    },
  );
});

describe("drawing a frame", () => {
  it("paints the frame's scene as the core sent it and lays the painter's canvas over the match canvas, unscaled", async () => {
    const h = harness();
    const scene: Scene = { ops: [spriteOp(0)], bodies: [] };
    await drawn(h, viewOf({ match: match({ scene }) }));

    expect(h.gl.paint.mock.calls[0][0]).toBe(scene);
    expect(ctx.calls).toEqual([["drawImage", picture, 0, 0]]);
  });

  it("copies what the painter drew so far where the scene marks a lifebar layer that has a run, paints the layer there, skips a layer with none, and draws the rest of the picture after", async () => {
    const h = harness();
    const part = { part: "so far" } as unknown as CanvasImageSource;
    h.gl.paint.mockImplementation(
      (
        _scene: unknown,
        _body: unknown,
        lifebar?: (l: number, c: unknown) => void,
      ) => {
        lifebar?.(0, part);
        lifebar?.(2, part);
        return picture;
      },
    );
    const painted: number[] = [];
    const paintLifebar = vi.fn((c: CanvasRenderingContext2D, layer: number) => {
      painted.push(layer);
      void c;
    });
    const scene: Scene = { ops: [spriteOp(0)], bodies: [] };
    await drawn(h, {
      ...viewOf({ match: match({ scene }) }),
      paintLifebar,
      hasLifebarLayer: (layer: number) => layer !== -1,
    });

    expect(painted.slice(0, 2)).toEqual([0, 2]);
    expect(ctx.calls.slice(0, 2)).toEqual([
      ["drawImage", part, 0, 0],
      ["drawImage", part, 0, 0],
    ]);
    expect(ctx.calls.at(-1)).toEqual(["drawImage", picture, 0, 0]);
  });

  it("hands the painter each sprite the core decoded since the last frame, before it paints", async () => {
    const h = harness();
    const first = [sprite(0), sprite(1)];
    h.matchSprites.mockResolvedValueOnce({ ok: true, sprites: first });
    const order: string[] = [];
    h.gl.addSprite.mockImplementation(() => order.push("add"));
    h.gl.paint.mockImplementation(() => {
      order.push("paint");
      return picture;
    });
    await drawn(h);

    expect(h.gl.addSprite.mock.calls.map((c) => c[0])).toEqual(first);
    expect(order).toEqual(["add", "add", "paint"]);
  });

  it("gives the painter the sprites decoded so far when asked, while the match still loads, so the textures are uploaded a few at a time", async () => {
    const h = harness();
    const decoded = [sprite(0), sprite(1)];
    h.matchSprites.mockResolvedValueOnce({ ok: true, sprites: decoded });
    const renderer = createMatchRenderer(h.options);

    await renderer.takeSprites();

    expect(h.gl.addSprite.mock.calls.map((c) => c[0])).toEqual(decoded);
    expect(h.gl.paint).not.toHaveBeenCalled();
  });

  it("reports a failure to take the sprites without stopping the match", async () => {
    const onProblem = vi.fn();
    const h = harness({ onProblem });
    h.matchSprites.mockResolvedValue({ ok: false, error: "no sprites" });
    await drawn(h);

    expect(onProblem).toHaveBeenCalledWith("no sprites");
    expect(h.gl.paint).toHaveBeenCalled();
    expect(h.onError).not.toHaveBeenCalled();
  });

  it("draws no picture, and still updates the HUD and the sounds, when the painter cannot draw", async () => {
    const h = harness();
    h.gl.paint.mockReturnValue(null);
    await drawn(h);

    expect(ctx.calls).toEqual([]);
    expect(h.huds[0].update).toHaveBeenCalled();
  });

  it("plays the sounds the frame's cues name, from the fighter's own sounds", async () => {
    const punch = {
      group: 5,
      sample: 0,
      sampleRate: 8000,
      channels: 1,
      pcm: new Int16Array([0]),
    };
    const h = harness({
      loadCharacter: vi.fn(async (def: string) => ({
        ok: true as const,
        character:
          def === "chars/b/b.def"
            ? character([{ index: 0, sounds: [punch] }] as never)
            : character(),
      })),
    });
    await drawn(
      h,
      viewOf({
        match: match({
          cues: [
            { slot: 1, group: 5, sample: 0, ...plainCue },
            { slot: 0, group: 5, sample: 0, ...plainCue },
          ],
        }),
      }),
    );

    expect(h.audios[0].playSound).toHaveBeenCalledTimes(1);
    expect(h.audios[0].playSound).toHaveBeenCalledWith(
      punch,
      expect.objectContaining({ slot: 1 }),
    );
  });

  it("hides the web's own bars where the core says the match shows none, with no lifebar of its own to draw", async () => {
    const h = harness();
    await drawn(
      h,
      viewOf({ lifebarShown: false, match: match({ barsHidden: true }) }),
    );

    expect(h.huds[0].setBarsHidden).toHaveBeenLastCalledWith(true);
  });

  it("gives the match's audio the volumes of the settings", async () => {
    const h = harness();
    const audio = { master: 50, music: 60, effects: 70 };
    await drawn(h, viewOf({ audio }));

    expect(h.audios[0].setVolumes).toHaveBeenCalledWith(audio);
  });

  it("plays each cue from its own file: the fighter's, the common one, the lifebar's", async () => {
    const soundOf = (name: string, group: number, sample: number) => ({
      name,
      group,
      sample,
      sampleRate: 8000,
      channels: 1,
      bitsPerSample: 16,
      pcm: new Int16Array([0]),
    });
    const punch = soundOf("own", 5, 0);
    const sharedSound = vi.fn(soundOf);
    const h = harness({
      sharedSound,
      loadCharacter: vi.fn(async () => ({
        ok: true as const,
        character: character([{ index: 5, sounds: [punch] }] as never),
      })),
    });
    const cue = { slot: 0 as const, group: 5, sample: 0, ...plainCue };
    const cues = [
      { ...cue, common: true, channel: 2, lowPriority: true },
      { ...cue, lifebar: true },
      cue,
      { ...cue, common: true },
      { ...cue, goFx: true },
    ];
    await drawn(h, viewOf({ match: match({ cues }) }));

    const { calls } = h.audios[0].playSound.mock;
    expect(calls.map(([sound]) => sound.name)).toEqual([
      "common",
      "lifebar",
      "own",
      "common",
      "goFx",
    ]);
    expect(calls[0][1]).toEqual(cues[0]);
    // The same sound again: the audio keeps one buffer for each.
    expect(calls[3][0]).toBe(calls[0][0]);
    expect(sharedSound).toHaveBeenCalledTimes(3);
  });

  it("stops the fighter's sound a stop names, and plays nothing for it", async () => {
    const h = harness();
    const stop = { slot: 1 as const, group: 0, sample: 0, ...plainCue };
    await drawn(
      h,
      viewOf({
        match: match({
          cues: [{ ...stop, stop: true, channel: 3 }],
          soundGains: [[4, 0.7, 1.3, 1, 0]],
        }),
      }),
    );

    expect(h.audios[0].stopSound).toHaveBeenCalledWith(
      expect.objectContaining({ slot: 1, channel: 3 }),
    );
    expect(h.audios[0].setSoundGains).toHaveBeenCalledWith([
      [4, 0.7, 1.3, 1, 0],
    ]);
    expect(h.audios[0].playSound).not.toHaveBeenCalled();
  });

  it("holds the audio where the flow is paused, whichever screen is shown", async () => {
    const h = harness();
    const renderer = await drawn(h);

    await renderer.draw(
      asContext(ctx),
      viewOf({ match: match({ paused: true }) }),
    );
    await renderer.draw(
      asContext(ctx),
      viewOf({ match: match({ paused: false }) }),
    );

    expect(h.audios[0].setPaused.mock.calls).toEqual([
      [false],
      [true],
      [false],
    ]);
  });
});

describe("leaving a match", () => {
  it("stops the audio, frees the sprites and removes the HUD, once", async () => {
    const h = harness();
    const renderer = await drawn(h);

    renderer.end();
    renderer.end();

    expect(h.audios[0].stop).toHaveBeenCalledTimes(1);
    expect(h.huds[0].dispose).toHaveBeenCalledTimes(1);
    expect(h.gl.clearSprites).toHaveBeenCalledTimes(1);
    expect(h.hudRoot.children).toHaveLength(0);
  });

  it("prepares a new match when the flow starts another, after ending the first", async () => {
    const h = harness();
    const renderer = await drawn(h);

    const rival = { ...defs, p2: "chars/a/a.def" };
    await renderer.draw(asContext(ctx), viewOf({ defs: rival }));
    await settle();

    expect(h.audios[0].stop).toHaveBeenCalledTimes(1);
    expect(h.audios).toHaveLength(2);
    expect(h.gl.clearSprites).toHaveBeenCalledTimes(1);
    expect(h.hudRoot.contains(h.huds[0].element)).toBe(false);
    expect(h.hudRoot.contains(h.huds[1].element)).toBe(true);
    await renderer.draw(asContext(ctx), viewOf({ defs: rival }));
    expect(h.gl.paint).toHaveBeenCalledTimes(2);
  });

  it("shows the best of the larger number of rounds a side needs when the sides need different ones", async () => {
    const h = harness();
    await drawn(h, viewOf({ match: match({ roundsToWin: [2, 3] }) }));

    expect(h.createHud).toHaveBeenCalledWith({ bestOf: 5 });
  });

  it("restarts the match when the flow starts another over the same files: new audio and HUD, the old released", async () => {
    const h = harness();
    const renderer = await drawn(h);

    await renderer.draw(
      asContext(ctx),
      viewOf({ match: match({ matchGen: 2 }) }),
    );
    await settle();

    expect(h.audios).toHaveLength(2);
    expect(h.audios[0].stop).toHaveBeenCalledTimes(1);
    expect(h.gl.clearSprites).toHaveBeenCalledTimes(1);
  });

  it("keeps the match across frames that carry the same identity", async () => {
    const h = harness();
    const renderer = await drawn(h);

    await renderer.draw(asContext(ctx), viewOf({ match: match({ tick: 5 }) }));

    expect(h.audios).toHaveLength(1);
    expect(h.gl.clearSprites).not.toHaveBeenCalled();
  });

  it("drops a match whose files arrive after the flow left it", async () => {
    let finish: (value: { ok: true; stage: StageSummary }) => void = () => {};
    const h = harness({
      loadStage: vi.fn(
        () =>
          new Promise<{ ok: true; stage: StageSummary }>((resolve) => {
            finish = resolve;
          }),
      ),
    });
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());

    renderer.end();
    finish({ ok: true, stage: stage() });
    await settle();

    expect(h.audios).toHaveLength(1);
    expect(h.audios[0].stop).toHaveBeenCalledTimes(1);
    expect(h.hudRoot.children).toHaveLength(0);
  });
});

describe("a 3D body", () => {
  const surface = { fake: "off-screen canvas" } as unknown as HTMLCanvasElement;
  const matrix = Array.from({ length: 16 }, (_, i) => i + 1);
  const mesh = {
    ok: true as const,
    jointCount: 2,
    primitives: [
      {
        vertices: new Float32Array(60),
        indices: new Uint32Array([0, 1, 2]),
        baseColor: new Float32Array([1, 1, 1, 1]),
        texture: null,
        texWidth: 0,
        texHeight: 0,
      },
    ],
    cartoon: false,
    outline: 0,
    vertexShader: "v",
    fragmentShader: "f",
  };
  const bodyScene: Scene = {
    ops: [spriteOp(1), { ...spriteOp(SHEET_BODY), group: 0, image: 0 }],
    bodies: [
      { sheet: 0, matrix, width: 80, height: 120, skin: 12, skinLength: 24 },
    ],
  };

  function modelHarness(options: { mesh?: unknown; hasModel?: boolean } = {}) {
    const added = new Set<number>();
    const painter = {
      addModel: vi.fn((sheet: number) => {
        if (options.hasModel ?? true) added.add(sheet);
        return options.hasModel ?? true;
      }),
      hasModel: vi.fn((sheet: number) => added.has(sheet)),
      startFrame: vi.fn(),
      draw: vi.fn(() => surface),
      clear: vi.fn(),
    };
    const skin = Float32Array.from({ length: 36 }, (_, i) => i);
    const onProblem = vi.fn();
    const h = harness({
      modelMesh: vi.fn(async () => options.mesh ?? mesh),
      sceneSkin: vi.fn(async () => skin),
      onProblem,
      createModelPainter: () => painter,
    } as unknown as Partial<MatchRendererOptions>);
    // The painter asks for the picture of each body of the scene.
    h.gl.paint.mockImplementation(
      (scene: Scene, body: (index: number) => unknown) => {
        for (const index of scene.bodies.keys()) body(index);
        return picture;
      },
    );
    return { h, painter, onProblem, skin };
  }

  it("uploads the mesh of each sheet once, when the match is prepared, not in the frames", async () => {
    const { h, painter } = modelHarness();
    await drawn(h, viewOf({ match: match({ scene: bodyScene }) }));

    expect(
      (h.options.modelMesh as ReturnType<typeof vi.fn>).mock.calls.map(
        (c) => c[0],
      ),
    ).toEqual([0, 1]);
    expect(painter.addModel).toHaveBeenCalledTimes(2);
  });

  it("draws the body through the model painter with its slice of the skin", async () => {
    const { h, painter, skin } = modelHarness();
    await drawn(h, viewOf({ match: match({ scene: bodyScene }) }));

    expect(painter.startFrame).toHaveBeenCalledTimes(1);
    expect(painter.draw).toHaveBeenCalledTimes(1);
    const [slot, body, joints] = painter.draw.mock.calls[0] as unknown as [
      number,
      unknown,
      Float32Array,
    ];
    expect(slot).toBe(0);
    expect(body).toBe(bodyScene.bodies[0]);
    expect(Array.from(joints)).toEqual(Array.from(skin.subarray(12, 36)));
  });

  it("asks for no skin and draws no model for a scene with no body", async () => {
    const { h, painter } = modelHarness();
    await drawn(h);

    expect(h.options.sceneSkin).not.toHaveBeenCalled();
    expect(painter.draw).not.toHaveBeenCalled();
  });

  it("leaves the body out and reports once when the model could not be fetched", async () => {
    const { h, painter, onProblem } = modelHarness({
      mesh: { ok: false, error: "no model" },
    });
    const renderer = await drawn(
      h,
      viewOf({ match: match({ scene: bodyScene }) }),
    );
    await renderer.draw(
      asContext(ctx),
      viewOf({ match: match({ scene: bodyScene }) }),
    );

    expect(painter.draw).not.toHaveBeenCalled();
    expect(onProblem).toHaveBeenCalledTimes(1);
    expect(onProblem.mock.calls[0][0]).toContain("no model");
  });

  it("leaves the body out without reporting while the models are still being fetched", async () => {
    let arrive: (mesh: unknown) => void = () => {};
    const { h, painter, onProblem } = modelHarness();
    (h.options as { modelMesh: unknown }).modelMesh = vi.fn(
      () =>
        new Promise((resolve) => {
          arrive = resolve;
        }),
    );
    await drawn(h, viewOf({ match: match({ scene: bodyScene }) }));

    expect(painter.draw).not.toHaveBeenCalled();
    expect(onProblem).not.toHaveBeenCalled();
    arrive(mesh);
  });

  it("frees the models when the match ends", async () => {
    const { h, painter } = modelHarness();
    const renderer = await drawn(
      h,
      viewOf({ match: match({ scene: bodyScene }) }),
    );

    renderer.end();

    expect(painter.clear).toHaveBeenCalledTimes(1);
  });
});
