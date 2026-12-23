import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { FlowMatch, MatchDefs, StageLayer } from "../wasm/core-types.ts";
import type { StageSummary } from "../wasm/stage-types.ts";
import type { CharacterSummary } from "../wasm/types.ts";
import {
  createCanvasSceneDrawer,
  createMatchRenderer,
} from "./match-renderer.ts";
import type { MatchRendererOptions, MatchView } from "./match-renderer.ts";
import type { DrawCommand, ImageCommand } from "./scene-composition.ts";

function sprite(group: number, image: number) {
  return {
    group,
    image,
    width: 40,
    height: 80,
    axisX: 20,
    axisY: 79,
    palette: 0,
  };
}

/** `extraSprites` are sprites the character has besides 0,0. */
function character(
  sounds: CharacterSummary["sounds"] = [],
  extraSprites: [number, number][] = [],
): CharacterSummary {
  return {
    name: "Fighter",
    sprites: [
      {
        index: 0,
        sprites: [sprite(0, 0), ...extraSprites.map(([g, i]) => sprite(g, i))],
      },
    ],
    sounds,
  };
}

function stage(overrides: Partial<StageSummary["bgDef"]> = {}): StageSummary {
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
      ...overrides,
    },
    elements: [],
    animations: {},
    musicFile: "theme.mp3",
  };
}

function match(overrides: Partial<FlowMatch> = {}): FlowMatch {
  const snapshot: FlowMatch = {
    roundTimerTicks: 5940,
    roundsToWin: [2, 2],
    stageScale: 1,
    stageShift: 0,
    groundY: 200,
    paused: false,
    demo: false,
    barsHidden: false,
    matchGen: 1,
    tick: 0,
    round: 1,
    timer: 5940,
    roundEnded: false,
    outcome: "none",
    over: false,
    winner: -1,
    roundWinner: -1,
    wins: [0, 0],
    camX: 0,
    camY: 0,
    zoom: 1,
    casts: [],
    fighters: [
      {
        slot: 0,
        side: 0,
        x: -70,
        y: 0,
        facing: 1,
        scale: [1, 1],
        sheet: 0,
        standby: false,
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
        x: 70,
        y: 0,
        facing: -1,
        scale: [1, 1],
        sheet: 1,
        standby: false,
        animOwner: 1,
        frame: { group: 0, image: 0, x: 0, y: 0, flip: "", blend: "" },
        stateNo: 0,
        health: 1000,
        power: 0,
        lifeMax: 1000,
        powerMax: 3000,
      },
    ],
    cues: [],
    layers: { behind: [], front: [] },
    drawn: [],
    ...overrides,
  };
  // The core lists what is on the field: by default each fighter, in slot order.
  if (overrides.drawn === undefined) {
    snapshot.drawn = snapshot.fighters
      .filter((fighter) => !fighter.standby)
      .map((fighter) => ({ fighter: fighter.slot }));
  }
  return snapshot;
}

/** The flags of a fighter's own sound. */
const plainCue = {
  channel: -1,
  common: false,
  stop: false,
  lowPriority: false,
  lifebar: false,
};

const defs: MatchDefs = {
  p1: "chars/a/a.def",
  p2: "chars/b/b.def",
  stage: "stages/s/s.def",
  mates: [],
};

/** A layer drawn plainly: the sprite over what is behind it. */
const plainPass = { shade: "sprite", blend: "normal", weight: 1 } as const;

/** A layer of the stage's sprite (group, image) as the core places it: 12 x 20, drawn once. */
function layerOf(
  group: number,
  image: number,
  overrides: Partial<StageLayer> = {},
): StageLayer {
  return {
    group,
    image,
    masked: true,
    x: 100,
    y: 50,
    width: 12,
    height: 20,
    bottomX: 100,
    bottomWidth: 12,
    firstX: 0,
    countX: 1,
    stepX: 12,
    bottomStepX: 12,
    firstY: 0,
    countY: 1,
    stepY: 20,
    clip: { x: 0, y: 0, width: 320, height: 240 },
    passes: [plainPass],
    ...overrides,
  };
}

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
  imageSmoothingEnabled = true;
  fillStyle = "";
  fillRect(x: number, y: number, w: number, h: number): void {
    this.calls.push(["fillRect", x, y, w, h, this.fillStyle]);
  }
  save(): void {
    this.calls.push(["save"]);
  }
  restore(): void {
    this.calls.push(["restore"]);
  }
  translate(x: number, y: number): void {
    this.calls.push(["translate", x, y]);
  }
  scale(x: number, y: number): void {
    this.calls.push(["scale", x, y]);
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
    setPaused: vi.fn(),
    setVolumes: vi.fn(),
    stop: vi.fn(),
  };
}

interface Harness {
  options: MatchRendererOptions;
  hudRoot: HTMLElement;
  huds: ReturnType<typeof fakeHud>[];
  audios: ReturnType<typeof fakeAudio>[];
  drawScene: ReturnType<typeof vi.fn>;
  drawLayer: ReturnType<typeof vi.fn>;
  onError: ReturnType<typeof vi.fn>;
  fetchBytes: ReturnType<typeof vi.fn>;
  loadStage: ReturnType<typeof vi.fn>;
  createHud: ReturnType<typeof vi.fn>;
}

function harness(overrides: Partial<MatchRendererOptions> = {}): Harness {
  const hudRoot = document.createElement("div");
  const huds: Harness["huds"] = [];
  const audios: Harness["audios"] = [];
  const drawScene = vi.fn();
  const drawLayer = vi.fn();
  const onError = vi.fn();
  const fetchBytes = vi.fn(async () => new Uint8Array([1, 2, 3]));
  const loadStage = vi.fn(async () => ({ ok: true as const, stage: stage() }));
  const createHud = vi.fn(() => {
    const hud = fakeHud();
    huds.push(hud);
    return hud;
  });
  const options = {
    content: {
      characterSheets: new Map([
        ["chars/a/a.def", "chars/a/a.sff"],
        ["chars/b/b.def", "chars/b/b.sff"],
        ["chars/c/c.def", "chars/c/c.sff"],
        ["chars/d/d.def", "chars/d/d.sff"],
      ]),
      stageDefPaths: new Map([["stages/s/s.def", "./stages/s/s.def"]]),
    },
    view: { width: 640, height: 480 },
    hudRoot,
    fetchBytes,
    onError,
    loadCharacter: vi.fn(async () => ({
      ok: true as const,
      character: character(),
    })),
    loadStage,
    // A fighter's sprite is 40x80, a stage sprite 12x20.
    resolveSprites: vi.fn(async (sheet: string, requests) => {
      const [width, height] =
        sheet === "stages/s/sheet.sff" ? [12, 20] : [40, 80];
      return requests.map(() => ({
        ok: true as const,
        pixels: new Uint8Array(width * height * 4),
        width,
        height,
      }));
    }),
    // A stage sprite decoded opaque is 12x20 too.
    resolveUnmaskedSprites: vi.fn(async (_sheet: string, requests) =>
      requests.map(() => ({
        ok: true as const,
        pixels: new Uint8Array(12 * 20 * 4).fill(255),
        width: 12,
        height: 20,
      })),
    ),
    drawScene,
    drawLayer,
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
    drawScene,
    drawLayer,
    onError,
    fetchBytes,
    loadStage,
    createHud,
  };
}

async function settle(): Promise<void> {
  for (let i = 0; i < 20; i++) await Promise.resolve();
}

/** The commands of each scene drawn, as the image commands the tests read the coordinates of. */
function plansOf(h: Harness): ImageCommand[][] {
  return h.drawScene.mock.calls.map((call) => call[1] as ImageCommand[]);
}

/** The calls that place the stage on the canvas, without the flat backdrop's. */
function transforms(c: FakeContext) {
  return c.calls.filter(([name]) => name !== "fillRect");
}

let ctx: FakeContext;
beforeEach(() => {
  ctx = new FakeContext();
});

const asContext = (c: FakeContext) => c as unknown as CanvasRenderingContext2D;

describe("starting a match", () => {
  it("draws nothing until the match's files are loaded, then draws it", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);

    await renderer.draw(asContext(ctx), viewOf());
    expect(h.drawScene).not.toHaveBeenCalled();

    await settle();
    await renderer.draw(asContext(ctx), viewOf());
    expect(h.drawScene).toHaveBeenCalledTimes(1);
    expect(plansOf(h)[0].map((c) => c.kind)).toEqual(["sprite", "sprite"]);
  });

  it("loads the match once, whatever the number of frames", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();

    await renderer.draw(asContext(ctx), viewOf());
    await renderer.draw(asContext(ctx), viewOf());

    expect(h.options.loadCharacter).toHaveBeenCalledTimes(2);
    expect(h.options.loadCharacter).toHaveBeenCalledWith("chars/a/a.def");
    expect(h.options.loadCharacter).toHaveBeenCalledWith("chars/b/b.def");
    expect(h.loadStage).toHaveBeenCalledTimes(1);
    expect(h.audios).toHaveLength(1);
    expect(h.huds).toHaveLength(1);
  });

  it("plays the stage's music, fetched beside its .def", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);

    await renderer.draw(asContext(ctx), viewOf());
    await settle();

    expect(h.fetchBytes).toHaveBeenCalledWith("./stages/s/theme.mp3");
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
      pcm: [0],
    };
    const h = harness({
      loadCharacter: vi.fn(async () => ({
        ok: true as const,
        character: character([{ index: 0, sounds: [punch] }] as never),
      })),
    });
    const renderer = createMatchRenderer(h.options);
    const view = viewOf({
      match: match({
        demo: true,
        cues: [{ slot: 0, group: 5, sample: 0, ...plainCue }],
      }),
    });

    await renderer.draw(asContext(ctx), view);
    await settle();
    await renderer.draw(asContext(ctx), view);

    expect(h.fetchBytes).not.toHaveBeenCalledWith("./stages/s/theme.mp3");
    expect(h.audios[0].playMusic).not.toHaveBeenCalled();
    expect(h.audios[0].playSound).toHaveBeenCalledWith(punch);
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
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();

    await renderer.draw(asContext(ctx), viewOf());
    expect(h.drawScene).toHaveBeenCalledTimes(1);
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
    const renderer = createMatchRenderer(h.options);

    await renderer.draw(asContext(ctx), viewOf());
    await settle();
    await renderer.draw(asContext(ctx), viewOf());

    expect(h.audios[0].playMusic).toHaveBeenCalledWith(null);
    expect(h.onError).not.toHaveBeenCalled();
    expect(h.drawScene).toHaveBeenCalledTimes(1);
  });

  it("shows the HUD of the match under the HUD root, best of three rounds for two to win", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);

    await renderer.draw(asContext(ctx), viewOf());
    await settle();
    await renderer.draw(asContext(ctx), viewOf());

    expect(h.createHud).toHaveBeenCalledWith({ bestOf: 3 });
    expect(h.hudRoot.contains(h.huds[0].element)).toBe(true);
    expect(h.huds[0].update).toHaveBeenCalledWith(viewOf().match);
  });

  it("hides the HUD's bars, and keeps updating it so rounds stay announced, while the core's lifebar is drawn", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();

    await renderer.draw(asContext(ctx), viewOf({ lifebarShown: true }));

    expect(h.huds[0].setBarsHidden).toHaveBeenLastCalledWith(true);
    expect(h.huds[0].update).toHaveBeenCalledTimes(1);
  });

  it("shows the HUD again when a later frame has no lifebar", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();
    await renderer.draw(asContext(ctx), viewOf({ lifebarShown: true }));

    await renderer.draw(asContext(ctx), viewOf({ lifebarShown: false }));

    expect(h.huds[0].setBarsHidden).toHaveBeenLastCalledWith(false);
    expect(h.huds[0].update).toHaveBeenCalledTimes(2);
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
    [
      "a character is not in the roster",
      {
        content: {
          characterSheets: new Map(),
          stageDefPaths: new Map(),
        },
      },
      "roster",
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
      expect(h.drawScene).not.toHaveBeenCalled();
    },
  );
});

describe("drawing a frame", () => {
  /** A prepared renderer and the frame it draws once. */
  async function drawn(h: Harness, view: MatchView = viewOf()) {
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), view);
    await settle();
    await renderer.draw(asContext(ctx), view);
    return renderer;
  }

  it("scales the native 320x240 view the match is laid out in to the canvas", async () => {
    await drawn(harness());

    // 640 px over a 320 unit view: 2x.
    expect(transforms(ctx)).toEqual([["save"], ["scale", 2, 2], ["restore"]]);
    expect(ctx.imageSmoothingEnabled).toBe(false);
  });

  it("places the fighters from the camera, which the core gives in view pixels, on the snapshot's ground row", async () => {
    const h = harness();

    await drawn(h, viewOf({ match: match({ camX: 100, groundY: 185 }) }));

    // A 320 unit wide view: fighter 1 stands at -70 and the camera looks at 100.
    const [first, second] = plansOf(h)[0];
    expect(first.canvasX).toBe(160 + (-70 - 100));
    expect(second.canvasX).toBe(160 + (70 - 100));
    expect(first.canvasY).toBe(185);
  });

  it("draws a zoomed-out snapshot's fighters closer to the middle and smaller", async () => {
    const h = harness();

    await drawn(
      h,
      viewOf({ match: match({ zoom: 0.5, groundY: 200, camY: -20 }) }),
    );

    const [first, second] = plansOf(h)[0];
    // Fighters at -70 and 70: 160 + 0.5 * -70 and 160 + 0.5 * 70, on the ground row 200 + 0.5 * 20 (the camera 20 up lowers it first).
    expect(first.canvasX).toBe(125);
    expect(second.canvasX).toBe(195);
    expect(first.canvasY).toBe(210);
    expect(first.scale).toEqual({ x: 0.5, y: 0.5 });
  });

  describe("a stage with layers", () => {
    const fogPasses = [
      { shade: "black", blend: "normal", weight: 0.5 },
      { shade: "sprite", blend: "sub", weight: 1 },
    ] as const;

    /** A stage with art: its elements are the core's business, the renderer only needs some. */
    function artStage() {
      const withArt = stage();
      withArt.elements = [{ name: "sky" } as never];
      return harness({
        loadStage: vi.fn(async () => ({ ok: true as const, stage: withArt })),
      });
    }

    const stageCalls = (fn: ReturnType<typeof vi.fn>) =>
      fn.mock.calls
        .filter(([sheet]) => sheet === "stages/s/sheet.sff")
        .flatMap(([, refs]) => refs);

    it("draws the layers behind the fighters, then the fighters, then the layers in front, each as the core placed it", async () => {
      const h = artStage();
      const sky = layerOf(0, 0, { x: 1 });
      const fence = layerOf(0, 1, { x: 2 });
      const view = viewOf({
        match: match({ layers: { behind: [sky], front: [fence] } }),
      });

      await drawn(h, view);

      expect(h.drawLayer.mock.calls.map(([, layer]) => layer)).toEqual([
        sky,
        fence,
      ]);
      const [skyOrder, fenceOrder] = h.drawLayer.mock.invocationCallOrder;
      const [sceneOrder] = h.drawScene.mock.invocationCallOrder;
      expect(skyOrder).toBeLessThan(sceneOrder as number);
      expect(sceneOrder).toBeLessThan(fenceOrder as number);
    });

    it("draws a layer with its decoded sprite, on the 320 x 240 view", async () => {
      const h = artStage();
      const view = viewOf({
        match: match({ layers: { behind: [layerOf(0, 0)], front: [] } }),
      });

      await drawn(h, view);

      const [, , decoded, area] = h.drawLayer.mock.calls[0] ?? [];
      expect(decoded).toMatchObject({ width: 12, height: 20 });
      expect(area).toEqual({ width: 320, height: 240 });
    });

    it("decodes the sprite of a layer with mask -1 opaque and the others plainly", async () => {
      const h = artStage();
      const view = viewOf({
        match: match({
          layers: {
            behind: [layerOf(0, 0, { masked: false })],
            front: [layerOf(0, 1)],
          },
        }),
      });

      await drawn(h, view);

      const plain = h.options.resolveSprites as ReturnType<typeof vi.fn>;
      const opaque = h.options.resolveUnmaskedSprites as ReturnType<
        typeof vi.fn
      >;
      expect(stageCalls(plain)).toEqual([[0, 1]]);
      expect(stageCalls(opaque)).toEqual([[0, 0]]);
    });

    it("draws nothing for a layer whose sprite cannot be decoded, and the others still", async () => {
      const h = artStage();
      h.options.resolveSprites = vi.fn(
        async (
          sheet: string,
          requests: readonly (readonly [number, number])[],
        ) =>
          requests.map(([group]) =>
            sheet === "stages/s/sheet.sff" && group === 9
              ? { ok: false as const, error: "no such sprite" }
              : {
                  ok: true as const,
                  pixels: new Uint8Array(40 * 80 * 4),
                  width: 40,
                  height: 80,
                },
          ),
      );
      const kept = layerOf(0, 0);
      const view = viewOf({
        match: match({
          layers: { behind: [layerOf(9, 9), kept], front: [] },
        }),
      });

      await drawn(h, view);

      expect(h.drawLayer.mock.calls.map(([, layer]) => layer)).toEqual([kept]);
    });

    it("draws over an opaque black when a layer subtracts, which reads what is behind it", async () => {
      const h = artStage();
      const view = viewOf({
        match: match({
          layers: {
            behind: [layerOf(0, 0)],
            front: [layerOf(0, 1, { passes: [...fogPasses] })],
          },
        }),
      });

      await drawn(h, view);

      expect(ctx.calls.filter(([name]) => name === "fillRect")).toEqual([
        ["fillRect", 0, 0, 320, 240, "#000"],
      ]);
    });

    it("leaves the canvas as it is when no layer subtracts", async () => {
      const h = artStage();
      const view = viewOf({
        match: match({
          layers: {
            behind: [layerOf(0, 0)],
            front: [
              layerOf(0, 1, {
                passes: [{ shade: "sprite", blend: "add", weight: 1 }],
              }),
            ],
          },
        }),
      });

      await drawn(h, view);

      expect(ctx.calls.filter(([name]) => name === "fillRect")).toEqual([]);
    });
  });

  it("lowers the ground row by the height the camera is raised, which the core gives in view pixels", async () => {
    const h = harness();

    await drawn(h, viewOf({ match: match({ camY: -20, groundY: 185 }) }));

    const [first, second] = plansOf(h)[0];
    expect(first.canvasY).toBe(205);
    expect(second.canvasY).toBe(205);
    const fills = ctx.calls.filter(([name]) => name === "fillRect");
    expect(fills).toEqual([
      ["fillRect", 0, 0, 320, 205, "rgb(50, 70, 110)"],
      ["fillRect", 0, 205, 320, 35, "rgb(70, 60, 50)"],
    ]);
  });

  it("draws the flat sky and floor backdrop of a stage with no art, split at the snapshot's ground row", async () => {
    await drawn(harness(), viewOf({ match: match({ groundY: 185 }) }));

    const fills = ctx.calls.filter(([name]) => name === "fillRect");
    expect(fills).toEqual([
      ["fillRect", 0, 0, 320, 185, "rgb(50, 70, 110)"],
      ["fillRect", 0, 185, 320, 55, "rgb(70, 60, 50)"],
    ]);
  });

  it("splits the flat backdrop where a zoomed fighter's feet stand", async () => {
    // The camera 20 up lowers the ground row 200 to 220, and at zoom 0.5 about 200 the feet stand on 210.
    await drawn(
      harness(),
      viewOf({ match: match({ groundY: 200, camY: -20, zoom: 0.5 }) }),
    );

    const fills = ctx.calls.filter(([name]) => name === "fillRect");
    expect(fills).toEqual([
      ["fillRect", 0, 0, 320, 210, "rgb(50, 70, 110)"],
      ["fillRect", 0, 210, 320, 30, "rgb(70, 60, 50)"],
    ]);
  });

  it("draws no flat backdrop over a stage that has art", async () => {
    const withArt = stage();
    withArt.elements = [
      {
        name: "sky",
        type: "normal",
        sprite: { group: 0, image: 0 },
        startX: 0,
        startY: 0,
        deltaX: 1,
        layerNo: 0,
      } as never,
    ];
    await drawn(
      harness({
        loadStage: vi.fn(async () => ({ ok: true as const, stage: withArt })),
      }),
    );

    expect(ctx.calls.filter(([name]) => name === "fillRect")).toEqual([]);
  });

  it("draws a helper where the core puts it in the order, at the size the core gives, from its sheet", async () => {
    const h = harness({
      resolveSprites: vi.fn(async (_sheet: string, requests) =>
        requests.map(() => ({
          ok: true as const,
          pixels: new Uint8Array(40 * 80 * 4),
          width: 40,
          height: 80,
        })),
      ),
      loadCharacter: vi.fn(async () => ({
        ok: true as const,
        character: character([], [[7, 1]]),
      })),
    });
    const helper = {
      sheet: 1,
      x: 30,
      y: 10,
      scale: [0.5, 0.25] as [number, number],
      facing: -1 as const,
      frame: {
        group: 7,
        image: 1,
        x: 0,
        y: 0,
        flip: "" as const,
        blend: "" as const,
      },
    };

    await drawn(
      h,
      viewOf({
        match: match({
          camX: 100,
          groundY: 185,
          drawn: [{ fighter: 1 }, helper, { fighter: 0 }],
        }),
      }),
    );

    const plan = plansOf(h)[0];
    // The camera looks at 100: fighter 1 at 70, the helper at 30, fighter 0 at -70, in the core's order.
    expect(plan.map((command) => command.canvasX)).toEqual([130, 90, -10]);
    expect(plan[1]).toMatchObject({
      canvasY: 175,
      scale: { x: 0.5, y: 0.25 },
      flipH: true,
    });
    const resolveSprites = h.options.resolveSprites as ReturnType<typeof vi.fn>;
    expect(
      resolveSprites.mock.calls.flatMap(([, refs]) => refs),
    ).toContainEqual([7, 1]);
  });

  it("draws two fighters of one character, sharing a sprite file, each with the pixels resolved for its own slot", async () => {
    // The mirror match: both fighters are chars/a. The decoder marks the first byte of what it returns with the slot asked (+1), as a palette per fighter would colour it.
    const h = harness({
      resolveSprites: vi.fn(async (_sheet: string, requests, slot?: number) =>
        requests.map(() => ({
          ok: true as const,
          pixels: new Uint8Array(40 * 80 * 4).fill((slot ?? -1) + 1),
          width: 40,
          height: 80,
        })),
      ),
    });
    const renderer = createMatchRenderer(h.options);
    const view = viewOf({
      defs: { ...defs, p2: "chars/a/a.def" },
    });
    await renderer.draw(asContext(ctx), view);
    await settle();

    await renderer.draw(asContext(ctx), view);

    const [first, second] = plansOf(h)[0];
    expect(first.pixels?.[0]).toBe(1);
    expect(second.pixels?.[0]).toBe(2);
  });

  it("draws a fighter thrown by the other from the thrower's sprite and sheet, not its own", async () => {
    // A.sff is 40x80 and holds sprite 5,2; B.sff is 50x90 and has no such sprite.
    const h = harness({
      loadCharacter: vi.fn(async (def: string) => ({
        ok: true as const,
        character: character([], def === "chars/a/a.def" ? [[5, 2]] : []),
      })),
      resolveSprites: vi.fn(async (sheet: string, requests) => {
        const [width, height] = sheet === "chars/a/a.sff" ? [40, 80] : [50, 90];
        return requests.map(() => ({
          ok: true as const,
          pixels: new Uint8Array(width * height * 4),
          width,
          height,
        }));
      }),
    });
    const renderer = createMatchRenderer(h.options);
    const thrown = {
      ...match().fighters[1],
      facing: 1 as const,
      animOwner: 0 as const,
      frame: {
        group: 5,
        image: 2,
        x: 0,
        y: 0,
        flip: "H" as const,
        blend: "" as const,
      },
    };
    const view = viewOf({
      match: match({ fighters: [match().fighters[0], thrown] }),
    });
    await renderer.draw(asContext(ctx), view);
    await settle();

    await renderer.draw(asContext(ctx), view);

    const [own, drawnThrown] = plansOf(h)[0];
    expect(own).toMatchObject({ kind: "sprite", width: 40, height: 80 });
    expect(drawnThrown).toMatchObject({
      kind: "sprite",
      width: 40,
      height: 80,
      flipH: true,
    });
    const resolveSprites = h.options.resolveSprites as ReturnType<typeof vi.fn>;
    const requested = (sheet: string) =>
      resolveSprites.mock.calls
        .filter(([name]) => name === sheet)
        .flatMap(([, refs]) => refs);
    expect(requested("chars/a/a.sff")).toContainEqual([5, 2]);
    expect(requested("chars/b/b.sff")).toEqual([]);
  });

  describe("a team match", () => {
    const teamDefs: MatchDefs = {
      ...defs,
      mates: ["chars/c/c.def", "chars/d/d.def"],
    };
    /** Each character's sprite has its own size: a (40x80), b (50x90), c (30x60), d (20x50). */
    const sizes: Record<string, [number, number]> = {
      "chars/a/a.sff": [40, 80],
      "chars/b/b.sff": [50, 90],
      "chars/c/c.sff": [30, 60],
      "chars/d/d.sff": [20, 50],
    };
    function sizedSprites() {
      return vi.fn(async (sheet: string, requests) => {
        const [width, height] = sizes[sheet] ?? [12, 20];
        return requests.map(() => ({
          ok: true as const,
          pixels: new Uint8Array(width * height * 4),
          width,
          height,
        }));
      });
    }
    function fighterAt(slot: number, x: number, extra = {}) {
      return {
        ...match().fighters[0],
        slot,
        side: (slot % 2) as 0 | 1,
        sheet: slot,
        animOwner: slot,
        x,
        ...extra,
      };
    }
    function fourFighters() {
      return [
        fighterAt(0, -70),
        fighterAt(1, 70),
        fighterAt(2, -95),
        fighterAt(3, 95),
      ];
    }
    async function drawnTeam(
      h: Harness,
      fighters: ReturnType<typeof fourFighters>,
    ) {
      const renderer = createMatchRenderer(h.options);
      const view = viewOf({ defs: teamDefs, match: match({ fighters }) });
      await renderer.draw(asContext(ctx), view);
      await settle();
      await renderer.draw(asContext(ctx), view);
    }

    it("draws the four fighters, each from its own character's sprite sheet", async () => {
      const h = harness({ resolveSprites: sizedSprites() });

      await drawnTeam(h, fourFighters());

      // Slot order; x is the view's middle (160) plus the fighter's x, no camera.
      const plan = plansOf(h)[0];
      expect(plan.map((c) => [c.kind, c.canvasX, c.width, c.height])).toEqual([
        ["sprite", 90, 40, 80],
        ["sprite", 230, 50, 90],
        ["sprite", 65, 30, 60],
        ["sprite", 255, 20, 50],
      ]);
      const resolve = h.options.resolveSprites as ReturnType<typeof vi.fn>;
      expect(resolve).toHaveBeenCalledWith("chars/c/c.sff", [[0, 0]], 2);
      expect(resolve).toHaveBeenCalledWith("chars/d/d.sff", [[0, 0]], 3);
    });

    it("does not draw a fighter waiting on standby, nor load its sprites", async () => {
      const h = harness({ resolveSprites: sizedSprites() });
      const fighters = fourFighters();
      fighters[2] = fighterAt(2, -95, { standby: true });

      await drawnTeam(h, fighters);

      expect(plansOf(h)[0].map((c) => c.canvasX)).toEqual([90, 230, 255]);
      const resolve = h.options.resolveSprites as ReturnType<typeof vi.fn>;
      expect(resolve.mock.calls.map(([sheet]) => sheet)).not.toContain(
        "chars/c/c.sff",
      );
    });

    it("draws a Turns member that entered a slot from its own sheet", async () => {
      const h = harness({ resolveSprites: sizedSprites() });
      // Slot 1 now holds member 2 of side 2 (sheet 3, the d character).
      const fighters = [
        fighterAt(0, -70),
        fighterAt(1, 70, { sheet: 3, animOwner: 1 }),
      ];

      await drawnTeam(h, fighters);

      expect(plansOf(h)[0].map((c) => [c.width, c.height])).toEqual([
        [40, 80],
        [20, 50],
      ]);
    });

    it("draws a placeholder, not a crash, for a fighter whose sheet has no character", async () => {
      const h = harness({ resolveSprites: sizedSprites() });
      const fighters = [
        fighterAt(0, -70),
        fighterAt(1, 70),
        fighterAt(2, -95, { sheet: 5, animOwner: 5 }),
      ];

      await drawnTeam(h, fighters);

      expect(plansOf(h)[0].map((c) => c.kind)).toEqual([
        "sprite",
        "sprite",
        "placeholder",
      ]);
    });

    it("plays a teammate's sound from its own character's sounds", async () => {
      const own = {
        group: 5,
        sample: 0,
        sampleRate: 8000,
        channels: 1,
        pcm: [1],
      };
      const mate = { ...own, pcm: [2] };
      const h = harness({
        resolveSprites: sizedSprites(),
        loadCharacter: vi.fn(async (def: string) => ({
          ok: true as const,
          character: character([
            { index: 0, sounds: [def === "chars/c/c.def" ? mate : own] },
          ] as never),
        })),
      });
      const renderer = createMatchRenderer(h.options);
      const view = viewOf({
        defs: teamDefs,
        match: match({
          fighters: fourFighters(),
          cues: [{ slot: 2, group: 5, sample: 0, ...plainCue }],
        }),
      });
      await renderer.draw(asContext(ctx), view);
      await settle();

      await renderer.draw(asContext(ctx), view);

      expect(h.audios[0].playSound).toHaveBeenCalledTimes(1);
      expect(h.audios[0].playSound).toHaveBeenCalledWith(mate);
    });

    it("draws a placeholder, not a crash, for a fighter whose animation owner is in no snapshot slot", async () => {
      const h = harness({ resolveSprites: sizedSprites() });
      // Slot 1 shows the animation of slot 3, which the snapshot lacks.
      const fighters = [fighterAt(0, -70), fighterAt(1, 70, { animOwner: 3 })];

      await drawnTeam(h, fighters);

      expect(plansOf(h)[0].map((c) => c.kind)).toEqual([
        "sprite",
        "placeholder",
      ]);
    });

    it("plays nothing for a cue whose slot matches no fighter", async () => {
      const h = harness({ resolveSprites: sizedSprites() });
      const renderer = createMatchRenderer(h.options);
      const view = viewOf({
        defs: teamDefs,
        match: match({
          fighters: [fighterAt(0, -70), fighterAt(1, 70)],
          cues: [{ slot: 5, group: 5, sample: 0, ...plainCue }],
        }),
      });
      await renderer.draw(asContext(ctx), view);
      await settle();

      await renderer.draw(asContext(ctx), view);

      expect(h.audios[0].playSound).not.toHaveBeenCalled();
    });
  });

  it("draws a placeholder for a fighter whose animation the core has no frame for", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    const view = viewOf({
      match: match({
        fighters: [
          { ...match().fighters[0], frame: null },
          match().fighters[1],
        ],
      }),
    });
    await renderer.draw(asContext(ctx), view);
    await settle();

    await renderer.draw(asContext(ctx), view);

    expect(plansOf(h)[0].map((c) => c.kind)).toEqual(["placeholder", "sprite"]);
    expect(h.options.resolveSprites).not.toHaveBeenCalledWith(
      "chars/a/a.sff",
      [[0, 0]],
      0,
    );
  });

  it("asks for each sprite once, however many frames show it", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();

    await renderer.draw(asContext(ctx), viewOf());
    await renderer.draw(asContext(ctx), viewOf());

    expect(h.options.resolveSprites).toHaveBeenCalledTimes(2); // one per fighter's sheet
  });

  it("plays the sounds the frame's cues name, from the fighter's own sounds", async () => {
    const punch = {
      group: 5,
      sample: 0,
      sampleRate: 8000,
      channels: 1,
      pcm: [0],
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
    const renderer = createMatchRenderer(h.options);
    const view = viewOf({
      match: match({
        cues: [
          { slot: 1, group: 5, sample: 0, ...plainCue },
          { slot: 0, group: 5, sample: 0, ...plainCue },
        ],
      }),
    });
    await renderer.draw(asContext(ctx), view);
    await settle();

    await renderer.draw(asContext(ctx), view);

    expect(h.audios[0].playSound).toHaveBeenCalledTimes(1);
    expect(h.audios[0].playSound).toHaveBeenCalledWith(punch);
  });

  it("hides the web's own bars where the core says the match shows none, with no lifebar of its own to draw", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);

    await renderer.draw(
      asContext(ctx),
      viewOf({ lifebarShown: false, match: match({ barsHidden: true }) }),
    );
    await settle();
    await renderer.draw(
      asContext(ctx),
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

  it("plays only a fighter's own sound: a stop, a common sound and an announcer sound are not played yet", async () => {
    const punch = {
      group: 5,
      sample: 0,
      sampleRate: 8000,
      channels: 1,
      pcm: [0],
    };
    const h = harness({
      loadCharacter: vi.fn(async () => ({
        ok: true as const,
        character: character([{ index: 0, sounds: [punch] }] as never),
      })),
    });
    const cue = { slot: 0 as const, group: 5, sample: 0, ...plainCue };

    await drawn(
      h,
      viewOf({
        match: match({
          cues: [
            { ...cue, stop: true },
            { ...cue, common: true },
            { ...cue, lifebar: true },
            cue,
          ],
        }),
      }),
    );

    // Only the plain one: skipped kinds would play the fighter's sample 5,0 by mistake.
    expect(h.audios[0].playSound).toHaveBeenCalledTimes(1);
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
  it("stops the audio and removes the HUD, once", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();

    renderer.end();
    renderer.end();

    expect(h.audios[0].stop).toHaveBeenCalledTimes(1);
    expect(h.huds[0].dispose).toHaveBeenCalledTimes(1);
    expect(h.hudRoot.children).toHaveLength(0);
  });

  it("prepares a new match when the flow starts another, after ending the first", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();
    await renderer.draw(asContext(ctx), viewOf());

    const rival = { ...defs, p2: "chars/a/a.def" };
    await renderer.draw(asContext(ctx), viewOf({ defs: rival }));
    await settle();

    expect(h.audios[0].stop).toHaveBeenCalledTimes(1);
    expect(h.audios).toHaveLength(2);
    expect(h.hudRoot.contains(h.huds[0].element)).toBe(false);
    expect(h.hudRoot.contains(h.huds[1].element)).toBe(true);
    await renderer.draw(asContext(ctx), viewOf({ defs: rival }));
    expect(h.drawScene).toHaveBeenCalledTimes(2);
  });

  it("shows the best of the larger number of rounds a side needs when the sides need different ones", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    const unequal = viewOf({ match: match({ roundsToWin: [1, 3] }) });

    await renderer.draw(asContext(ctx), unequal);
    await settle();
    await renderer.draw(asContext(ctx), unequal);

    expect(h.createHud).toHaveBeenCalledWith({ bestOf: 5 });
  });

  it("restarts the match when the flow starts another over the same files: new audio and HUD, the old released", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();
    await renderer.draw(asContext(ctx), viewOf());

    const rematch = viewOf({
      match: match({ matchGen: 2, roundsToWin: [3, 3] }),
    });
    await renderer.draw(asContext(ctx), rematch);
    await settle();
    await renderer.draw(asContext(ctx), rematch);

    expect(h.audios).toHaveLength(2);
    expect(h.audios[0].stop).toHaveBeenCalledTimes(1);
    expect(h.audios[1].playMusic).toHaveBeenCalledWith(
      new Uint8Array([1, 2, 3]),
    );
    expect(h.createHud.mock.calls).toEqual([[{ bestOf: 3 }], [{ bestOf: 5 }]]);
    expect(h.hudRoot.contains(h.huds[0].element)).toBe(false);
    expect(h.hudRoot.contains(h.huds[1].element)).toBe(true);
  });

  it("keeps the match across frames that carry the same identity", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());
    await settle();

    await renderer.draw(asContext(ctx), viewOf({ match: match({ tick: 5 }) }));
    await renderer.draw(asContext(ctx), viewOf({ match: match({ tick: 9 }) }));

    expect(h.audios).toHaveLength(1);
    expect(h.audios[0].stop).not.toHaveBeenCalled();
  });

  it("drops a match whose files arrive after the flow left it", async () => {
    const h = harness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf());

    renderer.end();
    await settle();

    expect(h.audios[0].stop).toHaveBeenCalledTimes(1);
    expect(h.hudRoot.children).toHaveLength(0);
  });
});

describe("the canvas scene drawer", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  /** Records the calls the drawer makes on a context, and bakes sprites on fake canvases. */
  function recordingContext() {
    const calls: unknown[][] = [];
    const record =
      (name: string) =>
      (...args: unknown[]) => {
        calls.push([name, ...args]);
      };
    const context = {
      save: record("save"),
      restore: record("restore"),
      translate: record("translate"),
      scale: record("scale"),
      drawImage: record("drawImage"),
      fillRect: record("fillRect"),
    };
    return { calls, context: context as unknown as CanvasRenderingContext2D };
  }

  function sprite(overrides: Partial<ImageCommand> = {}): ImageCommand {
    return {
      kind: "sprite",
      canvasX: 100,
      canvasY: 50,
      axisX: 10,
      axisY: 30,
      width: 40,
      height: 80,
      pixels: new Uint8Array(40 * 80 * 4),
      flipH: false,
      flipV: false,
      ...overrides,
    };
  }

  /** jsdom has no canvas: the drawer bakes each sprite on a fake one, whose identity the calls name. */
  function withFakeCanvases() {
    const baked: unknown[] = [];
    vi.stubGlobal(
      "ImageData",
      class {
        constructor(
          public data: Uint8ClampedArray,
          public width: number,
          public height: number,
        ) {}
      },
    );
    vi.spyOn(document, "createElement").mockImplementation(() => {
      const canvas = {
        width: 0,
        height: 0,
        getContext: () => ({ putImageData: () => {} }),
      };
      baked.push(canvas);
      return canvas as never;
    });
    return baked;
  }

  it("lands the axis pixel of a sprite on the command's point, mirrored around that axis when facing left", () => {
    const baked = withFakeCanvases();
    const draw = createCanvasSceneDrawer();
    const { calls, context } = recordingContext();

    draw(context, [sprite({ flipH: true })]);

    // Mirrored by scale(-1, 1) at (100, 50): the pixel at x = 10 is drawn from -10, so it stays on 100.
    expect(calls).toEqual([
      ["save"],
      ["translate", 100, 50],
      ["scale", -1, 1],
      ["drawImage", baked[0], -10, -30],
      ["restore"],
    ]);
  });

  it("mirrors a sprite turned upside down around its axis row the same way", () => {
    const baked = withFakeCanvases();
    const { calls, context } = recordingContext();

    createCanvasSceneDrawer()(context, [sprite({ flipV: true })]);

    expect(calls[2]).toEqual(["scale", 1, -1]);
    expect(calls[3]).toEqual(["drawImage", baked[0], -10, -30]);
  });

  it("draws a model between two sprites at its place in the order", () => {
    withFakeCanvases();
    const log: string[] = [];
    const { context } = recordingContext();
    const logged = context as unknown as Record<string, unknown>;
    logged.drawImage = () => log.push("sprite");
    const model: DrawCommand = { kind: "model", model: { slot: 1, sheet: 7 } };

    createCanvasSceneDrawer()(
      context,
      [sprite(), model, sprite({ pixels: new Uint8Array(40 * 80 * 4) })],
      (command) => log.push(`model ${command.model.sheet}`),
    );

    expect(log).toEqual(["sprite", "model 7", "sprite"]);
  });

  it("skips a model command without a model drawer and still draws the sprites", () => {
    withFakeCanvases();
    const log: string[] = [];
    const { context } = recordingContext();
    const logged = context as unknown as Record<string, unknown>;
    logged.drawImage = () => log.push("sprite");
    const model: DrawCommand = { kind: "model", model: { slot: 1, sheet: 7 } };

    createCanvasSceneDrawer()(context, [
      sprite(),
      model,
      sprite({ pixels: new Uint8Array(40 * 80 * 4) }),
    ]);

    expect(log).toEqual(["sprite", "sprite"]);
  });

  it("draws a sprite that faces right from its axis, unmirrored", () => {
    const baked = withFakeCanvases();
    const { calls, context } = recordingContext();

    createCanvasSceneDrawer()(context, [sprite()]);

    expect(calls).toEqual([
      ["save"],
      ["translate", 100, 50],
      ["scale", 1, 1],
      ["drawImage", baked[0], -10, -30],
      ["restore"],
    ]);
  });
});

describe("a 3D fighter", () => {
  const surface = { fake: "off-screen canvas" } as unknown as HTMLCanvasElement;
  const placement = new Float32Array(16).fill(1);
  const skin = new Float32Array(24).fill(2);
  const meshPrimitive = {
    vertices: new Float32Array(20 * 3),
    indices: new Uint32Array([0, 1, 2]),
    baseColor: new Float32Array([1, 1, 1, 1]),
    texture: null,
    texWidth: 0,
    texHeight: 0,
  };
  const mesh = {
    ok: true as const,
    jointCount: 2,
    primitives: [meshPrimitive],
  };

  /** Slot 0 shows a 3D frame, slot 1 a sprite. */
  function threeDMatch(overrides: Partial<FlowMatch["fighters"][number]> = {}) {
    const base = match();
    const [first, second] = base.fighters;
    if (first === undefined || second === undefined) throw new Error("fixture");
    return match({
      fighters: [
        {
          ...first,
          frame: {
            group: -1,
            image: -1,
            x: 0,
            y: 0,
            flip: "",
            blend: "",
            pose: { clip: "Fight_Idle_Loop", tick: 4 },
          },
          ...overrides,
        },
        second,
      ],
    });
  }

  class ModelContext extends FakeContext {
    setTransform(...args: number[]): void {
      this.calls.push(["setTransform", ...args]);
    }
    drawImage(...args: unknown[]): void {
      this.calls.push(["drawImage", ...args]);
    }
  }

  function modelHarness(
    options: {
      mesh?: unknown;
      pose?: unknown;
      hasModel?: boolean;
    } = {},
  ) {
    const added = new Set<number>();
    const painter = {
      addModel: vi.fn((sheet: number) => {
        const accepted = options.hasModel ?? true;
        if (accepted) added.add(sheet);
        return accepted;
      }),
      hasModel: vi.fn((sheet: number) => added.has(sheet)),
      draw: vi.fn(() => surface),
      clear: vi.fn(),
    };
    const shownMesh = options.mesh ?? mesh;
    const modelMesh = vi.fn(async () => shownMesh);
    const fighterPose = vi.fn(
      async () => options.pose ?? { ok: true as const, placement, skin },
    );
    const onProblem = vi.fn();
    const h = harness({
      modelMesh,
      fighterPose,
      onProblem,
      createModelPainter: () => painter,
    } as unknown as Partial<MatchRendererOptions>);
    // The scene drawer paints the 3D bodies when its turn comes, in order.
    const order: string[] = [];
    h.drawScene.mockImplementation(
      (_ctx, commands: DrawCommand[], drawModel) => {
        for (const c of commands) {
          order.push(c.kind);
          if (c.kind === "model") drawModel(c);
        }
      },
    );
    return { h, painter, modelMesh, fighterPose, onProblem, order };
  }

  async function drawFrames(
    h: Harness,
    shown: FlowMatch,
    frames = 1,
  ): Promise<ModelContext> {
    const context = new ModelContext();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(
      context as unknown as CanvasRenderingContext2D,
      viewOf({ match: shown }),
    );
    await settle();
    for (let i = 0; i < frames; i++) {
      await renderer.draw(
        context as unknown as CanvasRenderingContext2D,
        viewOf({ match: shown }),
      );
    }
    return context;
  }

  it("uploads the mesh of each sheet once, when the match is prepared, not in the frames", async () => {
    const { h, painter, modelMesh } = modelHarness();

    await drawFrames(h, threeDMatch(), 3);

    expect(modelMesh.mock.calls).toEqual([[0], [1]]);
    expect(painter.addModel).toHaveBeenCalledWith(0, mesh);
  });

  it("draws the 3D body through the painter, in the fighters' order, over the match canvas", async () => {
    const { h, painter, fighterPose, order } = modelHarness();

    const context = await drawFrames(h, threeDMatch());

    expect(order).toEqual(["model", "sprite"]);
    expect(fighterPose).toHaveBeenCalledWith(0);
    expect(painter.draw).toHaveBeenCalledWith(0, placement, skin);
    expect(
      context.calls.filter(
        ([name]) => name === "setTransform" || name === "drawImage",
      ),
    ).toEqual([
      ["setTransform", 1, 0, 0, 1, 0, 0],
      ["drawImage", surface, 0, 0],
    ]);
  });

  it("draws a fighter that shows its thrower's animation with the thrower's model", async () => {
    const { h, painter, fighterPose } = modelHarness();
    const shown = threeDMatch({ slot: 0, animOwner: 1, sheet: 0 });

    await drawFrames(h, shown);

    expect(fighterPose).toHaveBeenCalledWith(0);
    expect(painter.draw).toHaveBeenCalledWith(1, placement, skin);
  });

  it("asks for no pose and draws no model for sprite fighters", async () => {
    const { h, painter, fighterPose, onProblem, order } = modelHarness({
      mesh: { ok: false, error: "sheet 0 has no model" },
    });

    await drawFrames(h, match(), 2);

    expect(fighterPose).not.toHaveBeenCalled();
    expect(painter.draw).not.toHaveBeenCalled();
    expect(onProblem).not.toHaveBeenCalled();
    expect(order).toEqual(["sprite", "sprite", "sprite", "sprite"]);
  });

  it("shows the placeholder and reports once when the model could not be fetched", async () => {
    const { h, painter, onProblem, order } = modelHarness({
      mesh: { ok: false, error: "model not loaded: bad glb" },
    });

    await drawFrames(h, threeDMatch(), 3);

    expect(painter.draw).not.toHaveBeenCalled();
    expect(order.slice(0, 2)).toEqual(["placeholder", "sprite"]);
    expect(onProblem).toHaveBeenCalledTimes(1);
    expect(onProblem.mock.calls[0]?.[0]).toContain("model not loaded: bad glb");
  });

  it("shows the placeholder and reports once when the pose cannot be had", async () => {
    const { h, painter, onProblem, order } = modelHarness({
      pose: { ok: false, error: "unknown clip" },
    });

    await drawFrames(h, threeDMatch(), 3);

    expect(painter.draw).not.toHaveBeenCalled();
    expect(order.slice(0, 2)).toEqual(["placeholder", "sprite"]);
    expect(onProblem).toHaveBeenCalledTimes(1);
    expect(onProblem.mock.calls[0]?.[0]).toContain("unknown clip");
  });

  it("shows the placeholder when the painter accepted no model", async () => {
    const { h, fighterPose, order } = modelHarness({ hasModel: false });

    await drawFrames(h, threeDMatch());

    expect(fighterPose).not.toHaveBeenCalled();
    expect(order.slice(0, 2)).toEqual(["placeholder", "sprite"]);
  });

  it("shows the placeholder without reporting while the models are still being fetched", async () => {
    const { h, onProblem, order } = modelHarness();
    h.options.modelMesh = () => new Promise(() => {});

    await drawFrames(h, threeDMatch(), 2);

    expect(order.slice(0, 2)).toEqual(["placeholder", "sprite"]);
    expect(onProblem).not.toHaveBeenCalled();
  });

  it("frees the models when the match ends", async () => {
    const { h, painter } = modelHarness();
    const renderer = createMatchRenderer(h.options);
    await renderer.draw(asContext(ctx), viewOf({ match: threeDMatch() }));
    await settle();

    renderer.end();

    expect(painter.clear).toHaveBeenCalled();
  });
});
