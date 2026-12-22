import { afterEach, describe, expect, it, vi } from "vitest";
import type { Cast } from "../wasm/core-types.ts";
import {
  type CastSprite,
  type CastView,
  bakeShape,
  bakeTint,
  drawCasts,
} from "./cast-draw.ts";

describe("bakeShape", () => {
  it("replaces the colours with the colour and keeps the alpha", () => {
    const pixels = new Uint8Array([10, 20, 30, 200, 1, 2, 3, 0]);
    expect(Array.from(bakeShape(pixels, [1, 0.5, 0]))).toEqual([
      255, 128, 0, 200, 255, 128, 0, 0,
    ]);
  });
});

describe("bakeTint", () => {
  it("multiplies the colours and keeps the alpha", () => {
    const pixels = new Uint8Array([100, 200, 50, 255]);
    expect(Array.from(bakeTint(pixels, [1, 0.5, 0]))).toEqual([
      100, 100, 0, 255,
    ]);
  });
});

describe("drawCasts", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  const sprite: CastSprite = {
    pixels: new Uint8Array(40 * 80 * 4),
    width: 40,
    height: 80,
  };
  // Camera at 100, ground row 200, no zoom.
  const view: CastView = {
    width: 320,
    groundY: 200,
    cameraX: 100,
    zoom: 1,
    zoomGroundY: 200,
  };
  const shadow: Cast = {
    kind: "shadow",
    sheet: 0,
    group: 0,
    image: 0,
    // 40 wide, 80 high, upside down below the ground: the head (top left) is lowest.
    corners: [
      { x: 80, y: 32 },
      { x: 120, y: 32 },
      { x: 120, y: 0 },
      { x: 80, y: 0 },
    ],
    weight: 0.5,
    colour: [0, 0, 0],
    subtracts: false,
    additive: false,
  };

  /** jsdom has no canvas: the baked variants are fake canvases, and the main context records what it is asked. */
  function recording() {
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
    vi.spyOn(document, "createElement").mockImplementation(
      () =>
        ({
          getContext: () => ({ putImageData: () => undefined }),
        }) as never,
    );
    const calls: string[] = [];
    const ctx = {
      globalAlpha: 1,
      globalCompositeOperation: "source-over",
      fillStyle: "",
      save: () => calls.push("save"),
      restore: () => calls.push("restore"),
      translate: () => undefined,
      scale: () => undefined,
      transform: (...m: number[]) => calls.push(`transform ${m.join(" ")}`),
      drawImage: () =>
        calls.push(`draw ${ctx.globalCompositeOperation} ${ctx.globalAlpha}`),
      fillRect: (...r: number[]) =>
        calls.push(`fill ${ctx.globalCompositeOperation} ${r.join(" ")}`),
    };
    return { ctx: ctx as unknown as CanvasRenderingContext2D, calls };
  }

  it("lays the sprite on the corners the core gave, in the camera's space", () => {
    const { ctx, calls } = recording();
    const withPixels = { ...sprite, pixels: new Uint8Array(40 * 80 * 4) };
    drawCasts(ctx, [shadow], () => withPixels, view);
    // x = 160 + 80 - 100 = 140 and y = 200 + 32; the top edge runs 40 right (1 per pixel), the left edge goes 32 up over 80 pixels (-0.4 per pixel).
    expect(calls).toContain("transform 1 0 0 -0.4 140 232");
    expect(calls).toContain("draw source-over 0.5");
  });

  it("subtracts the colour of a shadow by inverting, adding and inverting back", () => {
    const { ctx, calls } = recording();
    const withPixels = { ...sprite, pixels: new Uint8Array(40 * 80 * 4) };
    drawCasts(
      ctx,
      [{ ...shadow, weight: 0, colour: [1, 1, 1], subtracts: true }],
      () => withPixels,
      view,
    );
    const ops = calls.filter(
      (c) => c.startsWith("fill") || c.startsWith("draw"),
    );
    expect(ops.map((c) => c.split(" ").slice(0, 2).join(" "))).toEqual([
      "fill difference",
      "draw lighter",
      "fill difference",
    ]);
  });

  it("draws a reflection at its opacity, additively when the fighter is", () => {
    const { ctx, calls } = recording();
    const withPixels = { ...sprite, pixels: new Uint8Array(40 * 80 * 4) };
    const reflection: Cast = {
      ...shadow,
      kind: "reflection",
      weight: 0.4,
      colour: [1, 1, 1],
      additive: true,
    };
    drawCasts(ctx, [reflection], () => withPixels, view);
    expect(calls).toContain("draw lighter 0.4");
  });

  it("draws nothing for a sprite that is not decoded yet", () => {
    const { ctx, calls } = recording();
    drawCasts(ctx, [shadow], () => undefined, view);
    expect(calls).toEqual([]);
  });
});
