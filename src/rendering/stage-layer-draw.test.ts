import { afterEach, describe, expect, it, vi } from "vitest";
import type { StageLayer } from "../wasm/core-types.ts";
import { drawStageLayer } from "./stage-layer-draw.ts";

const view = { width: 320, height: 240 };

/** A layer the core placed: a 40 x 30 sprite drawn once at 10, 20, not cut. */
function layer(overrides: Partial<StageLayer> = {}): StageLayer {
  return {
    group: 1,
    image: 0,
    masked: true,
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
    ...overrides,
  };
}

/** Pixels of a 40 x 6 sprite: three rows of 2 pixels each are 6 rows to take apart. */
const sprite = { pixels: new Uint8Array(40 * 6 * 4), width: 40, height: 6 };

describe("drawStageLayer", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  /** jsdom has no canvas: the sprite is baked on a fake one. */
  function withFakeCanvas() {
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
      return {
        width: 0,
        height: 0,
        getContext: () => ({ putImageData: () => {}, drawImage: () => {} }),
      } as never;
    });
  }

  /** A context that records its calls; `scale` is the canvas pixels each view pixel spans. */
  function recordingContext(scale = 1) {
    const log: unknown[][] = [];
    const record =
      (name: string) =>
      (...args: unknown[]) => {
        log.push([
          name,
          ...args.map((a) => (typeof a === "object" ? "image" : a)),
        ]);
      };
    const context = {
      save: record("save"),
      restore: record("restore"),
      beginPath: record("beginPath"),
      rect: record("rect"),
      clip: record("clip"),
      translate: record("translate"),
      scale: record("scale"),
      drawImage: record("drawImage"),
      fillRect: record("fillRect"),
      getTransform: () => ({ a: scale }),
      createPattern: (tile: { width: number; height: number }) => {
        log.push(["createPattern", tile.width, tile.height]);
        return {
          setTransform: (m: Record<string, number>) =>
            log.push(["patternTransform", m.a, m.d, m.e, m.f]),
        };
      },
      globalAlpha: 1,
      globalCompositeOperation: "source-over",
      fillStyle: "",
    };
    return { log, context: context as unknown as CanvasRenderingContext2D };
  }

  const draws = (log: unknown[][]) =>
    log
      .filter((entry) => entry[0] === "drawImage")
      .map((entry) => entry.slice(1));

  it("draws a sprite once over the rectangle the core gives, whole", () => {
    withFakeCanvas();
    const { log, context } = recordingContext();

    drawStageLayer(context, layer(), sprite, view);

    expect(draws(log)).toEqual([["image", 0, 0, 40, 6, 10, 20, 40, 30]]);
  });

  it("draws a tiled layer's copies row by row, each a step further", () => {
    withFakeCanvas();
    const { log, context } = recordingContext();
    // Copy by copy: the fill of a pattern is another test's.
    (context as unknown as { createPattern?: unknown }).createPattern =
      undefined;

    // Copies -1 to 1 across (3 of them), 0 to 1 down, 50 across and 40 down apart.
    drawStageLayer(
      context,
      layer({
        firstX: -1,
        countX: 3,
        stepX: 50,
        bottomStepX: 50,
        firstY: 0,
        countY: 2,
        stepY: 40,
      }),
      sprite,
      view,
    );

    const origins = draws(log).map((d) => [d[5], d[6]]);
    expect(origins).toEqual([
      [-40, 20],
      [10, 20],
      [60, 20],
      [-40, 60],
      [10, 60],
      [60, 60],
    ]);
  });

  it("draws nothing for a layer that has no copy", () => {
    withFakeCanvas();
    const { log, context } = recordingContext();

    drawStageLayer(context, layer({ countX: 0 }), sprite, view);

    expect(draws(log)).toEqual([]);
  });

  it("cuts the layer to its window, and leaves the context as it found it", () => {
    withFakeCanvas();
    const { log, context } = recordingContext();

    drawStageLayer(
      context,
      layer({ clip: { x: 10, y: 20, width: 101, height: 41 } }),
      sprite,
      view,
    );

    expect(log.map((entry) => entry[0])).toEqual([
      "save",
      "beginPath",
      "rect",
      "clip",
      "drawImage",
      "restore",
    ]);
    expect(log[2]).toEqual(["rect", 10, 20, 101, 41]);
  });

  it("does not cut a layer whose window is the whole view", () => {
    withFakeCanvas();
    const { log, context } = recordingContext();

    drawStageLayer(context, layer(), sprite, view);

    expect(log.some((entry) => entry[0] === "clip")).toBe(false);
  });

  it("mirrors a sprite the core gives a negative width: turned about its left edge", () => {
    withFakeCanvas();
    const { log, context } = recordingContext();

    // From 50 to 10: the sprite's left edge is at 50.
    drawStageLayer(
      context,
      layer({ x: 50, width: -40, bottomX: 50, bottomWidth: -40 }),
      sprite,
      view,
    );

    expect(log.slice(1, -1)).toEqual([
      ["save"],
      ["translate", 50, 20],
      ["scale", -1, 1],
      ["drawImage", "image", 0, 0, 40, 6, 0, 0, 40, 30],
      ["restore"],
    ]);
  });

  it("mirrors a sprite vertically for a negative height", () => {
    withFakeCanvas();
    const { log, context } = recordingContext();

    drawStageLayer(context, layer({ y: 50, height: -30 }), sprite, view);

    expect(log).toContainEqual(["translate", 10, 50]);
    expect(log).toContainEqual(["scale", 1, -1]);
  });

  it("draws a parallax trapezoid in bands, each as wide as the quad is at its middle, one per canvas row here", () => {
    withFakeCanvas();
    const { log, context } = recordingContext();

    // The top edge spans 0 to 48, the bottom edge 12 to 36, over 6 pixels. The
    // edges move 12 pixels over 6 rows, so each of the 6 sprite rows is a band
    // (a band's edges would otherwise move by more than half a pixel). The left
    // edge is at 12 * v and the right at 48 - 12 * v down the quad, so the
    // middles, at v = 1/12, 3/12 ... 11/12, span 1 to 47, 3 to 45 ... 11 to 37.
    drawStageLayer(
      context,
      layer({ x: 0, width: 48, bottomX: 12, bottomWidth: 24, y: 0, height: 6 }),
      sprite,
      view,
    );

    expect(draws(log)).toEqual([
      ["image", 0, 0, 40, 1, 1, 0, 46, 1],
      ["image", 0, 1, 40, 1, 3, 1, 42, 1],
      ["image", 0, 2, 40, 1, 5, 2, 38, 1],
      ["image", 0, 3, 40, 1, 7, 3, 34, 1],
      ["image", 0, 4, 40, 1, 9, 4, 30, 1],
      ["image", 0, 5, 40, 1, 11, 5, 26, 1],
    ]);
  });

  it("places an edge on the nearest pixel of the canvas", () => {
    withFakeCanvas();
    const { log, context } = recordingContext(2);

    // On a canvas twice the view's size, an edge at 10.3 is on the pixel edge 10.5, one at 50.3 on 50.5.
    drawStageLayer(
      context,
      layer({ x: 10.3, bottomX: 10.3, y: 20.2 }),
      sprite,
      view,
    );

    expect(draws(log)).toEqual([["image", 0, 0, 40, 6, 10.5, 20, 40, 30]]);
  });

  it("draws nothing when the browser gives no canvas to bake the sprite on", () => {
    vi.spyOn(document, "createElement").mockImplementation(
      () => ({ getContext: () => null }) as never,
    );
    const { log, context } = recordingContext();

    drawStageLayer(
      context,
      layer(),
      { ...sprite, pixels: new Uint8Array(4) },
      view,
    );

    expect(log).toEqual([]);
  });

  it("subtracts over the layer's window, which covers every copy", () => {
    withFakeCanvas();
    const { log, context } = recordingContext();

    drawStageLayer(
      context,
      layer({
        clip: { x: 10, y: 20, width: 101, height: 41 },
        passes: [{ shade: "sprite", blend: "sub", weight: 1 }],
      }),
      sprite,
      view,
    );

    const fills = log.filter((entry) => entry[0] === "fillRect");
    expect(fills).toEqual([
      ["fillRect", 10, 20, 101, 41],
      ["fillRect", 10, 20, 101, 41],
    ]);
  });

  describe("a tiled layer of rectangles", () => {
    /** 3 x 2 copies of the 40 x 6 sprite, 10 x 10 canvas pixels each at 3 pixels per view pixel, a step of 12 apart: 4 by 4 copies would be a fill too. */
    const tiled = (overrides: Partial<StageLayer> = {}) =>
      layer({
        x: 1.1,
        y: 2.2,
        width: 40,
        height: 6,
        bottomX: 1.1,
        bottomWidth: 40,
        stepX: 40,
        bottomStepX: 40,
        stepY: 6,
        countX: 3,
        countY: 2,
        ...overrides,
      });

    it("fills the copies' extent once with a pattern of the sprite, instead of drawing each copy", () => {
      withFakeCanvas();
      const { log, context } = recordingContext(3);

      drawStageLayer(context, tiled(), sprite, view);

      expect(draws(log)).toEqual([]);
      // The first copy's corner on the canvas pixel nearest 1.1 * 3 and 2.2 * 3; its size is the sprite's drawn 1 to 1.
      expect(log).toContainEqual(["patternTransform", 1, 1, 1, 7 / 3]);
      // From the first corner to the last copy's far edge: x 1 to 121, y 7/3 to 14 + 7/3 (2 copies of 6).
      expect(log).toContainEqual(["fillRect", 1, 7 / 3, 120, 12]);
    });

    it("repeats the sprite and its gap when the copies are apart, at the sprite's own resolution", () => {
      withFakeCanvas();
      const { log, context } = recordingContext(3);

      // 40 wide copies 50 apart: the tile is the sprite and 10 more, 50 sprite pixels wide.
      drawStageLayer(
        context,
        tiled({ stepX: 50, bottomStepX: 50 }),
        sprite,
        view,
      );

      expect(log).toContainEqual(["createPattern", 50, 6]);
      expect(draws(log)).toEqual([]);
    });

    it("draws the copies one by one when the gap is not whole sprite pixels, the copies are mirrored or overlap, or are not whole canvas pixels", () => {
      for (const odd of [
        { stepX: 41.5, bottomStepX: 41.5 },
        { width: -40, bottomWidth: -40 },
        { stepX: 30, bottomStepX: 30 },
        {
          x: 1.1,
          width: 40.1,
          bottomWidth: 40.1,
          stepX: 40.1,
          bottomStepX: 40.1,
        },
      ]) {
        withFakeCanvas();
        const { log, context } = recordingContext(3);

        drawStageLayer(context, tiled(odd), sprite, view);

        expect(log.some((entry) => entry[0] === "createPattern")).toBe(false);
        expect(draws(log).length).toBeGreaterThan(0);
      }
    });
  });
});
