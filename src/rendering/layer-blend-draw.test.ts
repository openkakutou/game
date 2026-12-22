import { afterEach, describe, expect, it, vi } from "vitest";
import type { LayerPass } from "../wasm/core-types.ts";
import { bakeShadePixels, drawLayerPasses } from "./layer-blend-draw.ts";

describe("bakeShadePixels", () => {
  const pixels = new Uint8Array([10, 20, 31, 200, 1, 2, 3, 0]);

  it("keeps the sprite's own colours for the sprite shade", () => {
    expect(Array.from(bakeShadePixels(pixels, "sprite"))).toEqual([
      10, 20, 31, 200, 1, 2, 3, 0,
    ]);
  });

  it("keeps only the shape, in black, for the black shade", () => {
    expect(Array.from(bakeShadePixels(pixels, "black"))).toEqual([
      0, 0, 0, 200, 0, 0, 0, 0,
    ]);
  });

  it("gives each pixel the rounded mean of its three channels for the grey shade", () => {
    // (10 + 20 + 31) / 3 = 20.33, (1 + 2 + 3) / 3 = 2.
    expect(Array.from(bakeShadePixels(pixels, "grey"))).toEqual([
      20, 20, 20, 200, 2, 2, 2, 0,
    ]);
  });
});

describe("drawLayerPasses", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  /** jsdom has no canvas: each variant is baked on a fake one that keeps the bytes put on it. */
  function withFakeCanvases() {
    const baked: { bytes: number[] | null }[] = [];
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
      const canvas: { bytes: number[] | null; getContext: () => unknown } = {
        bytes: null,
        getContext: () => ({
          putImageData: (image: { data: Uint8ClampedArray }) => {
            canvas.bytes = Array.from(image.data);
          },
        }),
      };
      baked.push(canvas);
      return canvas as never;
    });
    return baked;
  }

  /** A context that records what is drawn and the state each call is made in. */
  function recordingContext() {
    const log: unknown[][] = [];
    const state = {
      globalAlpha: 1,
      globalCompositeOperation: "source-over",
      fillStyle: "",
    };
    const context = {
      drawImage: (canvas: unknown, x: number, y: number) => {
        log.push([
          "draw",
          canvas,
          x,
          y,
          state.globalCompositeOperation,
          state.globalAlpha,
        ]);
      },
      fillRect: (x: number, y: number, w: number, h: number) => {
        log.push([
          "fill",
          x,
          y,
          w,
          h,
          state.globalCompositeOperation,
          state.globalAlpha,
          state.fillStyle,
        ]);
      },
      get globalAlpha() {
        return state.globalAlpha;
      },
      set globalAlpha(value: number) {
        state.globalAlpha = value;
      },
      get globalCompositeOperation() {
        return state.globalCompositeOperation;
      },
      set globalCompositeOperation(value: string) {
        state.globalCompositeOperation = value;
      },
      get fillStyle() {
        return state.fillStyle;
      },
      set fillStyle(value: string) {
        state.fillStyle = value;
      },
    };
    return { log, context: context as unknown as CanvasRenderingContext2D };
  }

  const target = () => ({
    pixels: new Uint8Array([10, 20, 30, 200]),
    width: 1,
    height: 1,
  });
  const spriteCanvas = { id: "sprite" } as unknown as HTMLCanvasElement;

  it("draws a plain pass as the sprite, source-over at its weight", () => {
    withFakeCanvases();
    const { log, context } = recordingContext();
    const passes: LayerPass[] = [
      { shade: "sprite", blend: "normal", weight: 1 },
    ];

    drawLayerPasses(context, target(), passes, 5, 6, spriteCanvas);

    expect(log).toEqual([["draw", spriteCanvas, 5, 6, "source-over", 1]]);
  });

  it("darkens with a black copy of the sprite, source-over, then adds the sprite with lighter", () => {
    const baked = withFakeCanvases();
    const { log, context } = recordingContext();
    const passes: LayerPass[] = [
      { shade: "black", blend: "normal", weight: 0.25 },
      { shade: "sprite", blend: "add", weight: 0.5 },
    ];

    drawLayerPasses(context, target(), passes, 5, 6, spriteCanvas);

    expect(baked).toHaveLength(1);
    expect(baked[0]?.bytes).toEqual([0, 0, 0, 200]);
    expect(log).toEqual([
      ["draw", baked[0], 5, 6, "source-over", 0.25],
      ["draw", spriteCanvas, 5, 6, "lighter", 0.5],
    ]);
  });

  it("subtracts by inverting the sprite's rectangle, adding with lighter and inverting back", () => {
    withFakeCanvases();
    const { log, context } = recordingContext();
    const passes: LayerPass[] = [
      { shade: "sprite", blend: "sub", weight: 0.5 },
    ];

    drawLayerPasses(
      context,
      { ...target(), width: 3, height: 2 },
      passes,
      5,
      6,
      spriteCanvas,
    );

    expect(log).toEqual([
      ["fill", 5, 6, 3, 2, "difference", 1, "#fff"],
      ["draw", spriteCanvas, 5, 6, "lighter", 0.5],
      ["fill", 5, 6, 3, 2, "difference", 1, "#fff"],
    ]);
  });

  it("takes the grey of the sprite off, then adds the sprite, for a subadd", () => {
    const baked = withFakeCanvases();
    const { log, context } = recordingContext();
    const passes: LayerPass[] = [
      { shade: "grey", blend: "sub", weight: 1 },
      { shade: "sprite", blend: "add", weight: 1 },
    ];

    drawLayerPasses(context, target(), passes, 0, 0, spriteCanvas);

    expect(baked[0]?.bytes).toEqual([20, 20, 20, 200]);
    expect(log.map((entry) => entry[0])).toEqual([
      "fill",
      "draw",
      "fill",
      "draw",
    ]);
    expect(log[1]).toEqual(["draw", baked[0], 0, 0, "lighter", 1]);
    expect(log[3]).toEqual(["draw", spriteCanvas, 0, 0, "lighter", 1]);
  });

  it("bakes each shade of a sprite once, however many frames draw it", () => {
    const baked = withFakeCanvases();
    const { context } = recordingContext();
    const same = target();
    const passes: LayerPass[] = [
      { shade: "black", blend: "normal", weight: 1 },
    ];

    drawLayerPasses(context, same, passes, 0, 0, spriteCanvas);
    drawLayerPasses(context, same, passes, 0, 0, spriteCanvas);

    expect(baked).toHaveLength(1);
  });
});
