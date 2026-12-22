// Draws a stage layer's sprite with the passes the game core decided
// (`game.LayerBlendOf`, from Ikemen GO's renderWithBlending, render.go
// @ 54d4148a). With A the sprite pixel's alpha, C its colour and B what is
// behind it, the core's passes come to:
//
//   none, add  B * (1 - A * (1 - d)) + C * A * s
//   sub        B * (1 - A * (1 - d)) - C * A * s
//   subadd     B - mean(C) * A * d, then + C * A * s
//
// Canvas 2D has source-over, `lighter` (add) and `globalAlpha`, but no
// subtraction. Each pass is made of those, exactly up to 8-bit rounding (one
// level per pass):
//  - a normal pass is the sprite, or its black shape, source-over at its weight;
//  - an add pass is the sprite, `lighter`, at its weight;
//  - a sub pass is 1 - ((1 - B) + X): invert the layer's area with
//    `difference` and white, draw X `lighter`, invert back. Inverting twice
//    gives B back where nothing was drawn, so the area only has to cover
//    the layer's copies. The canvas behind must be opaque.
// shortcut: the area's edge pixels, when it does not fall on whole pixels
// (the layer's window), are inverted partly and come back off by a few levels;
// upgrade by drawing the subtraction on a canvas of its own.
import type { LayerPass } from "../wasm/core-types.ts";

/** The pixels a pass draws. */
type Shade = LayerPass["shade"];

/** The sprite a layer's passes draw: its decoded RGBA pixels. */
export interface PassTarget {
  pixels: Uint8Array;
  width: number;
  height: number;
}

/** The RGBA bytes of a sprite's shade: its own colours, its black shape, or its grey (the channels' mean). */
export function bakeShadePixels(
  pixels: Uint8Array,
  shade: Shade,
): Uint8ClampedArray<ArrayBuffer> {
  const out = new Uint8ClampedArray(pixels.length);
  for (let i = 0; i < pixels.length; i += 4) {
    const red = pixels[i] as number;
    const green = pixels[i + 1] as number;
    const blue = pixels[i + 2] as number;
    if (shade === "sprite") {
      out[i] = red;
      out[i + 1] = green;
      out[i + 2] = blue;
    } else if (shade === "grey") {
      const mean = Math.round((red + green + blue) / 3);
      out[i] = mean;
      out[i + 1] = mean;
      out[i + 2] = mean;
    }
    out[i + 3] = pixels[i + 3] as number;
  }
  return out;
}

const shadeCache = new WeakMap<Uint8Array, Map<Shade, HTMLCanvasElement>>();

/** A shade of the sprite as a canvas, baked once per pixel buffer: a layer is drawn every frame. */
function shadeCanvas(
  target: PassTarget,
  shade: Shade,
): HTMLCanvasElement | null {
  let shades = shadeCache.get(target.pixels);
  if (shades === undefined) {
    shades = new Map();
    shadeCache.set(target.pixels, shades);
  }
  const cached = shades.get(shade);
  if (cached !== undefined) return cached;
  const canvas = document.createElement("canvas");
  canvas.width = target.width;
  canvas.height = target.height;
  const context = canvas.getContext("2d");
  if (context === null) return null;
  const bytes = bakeShadePixels(target.pixels, shade);
  context.putImageData(new ImageData(bytes, target.width, target.height), 0, 0);
  shades.set(shade, canvas);
  return canvas;
}

/** The rectangle of the context's own space that a layer's copies are drawn in. */
export interface PassArea {
  x: number;
  y: number;
  width: number;
  height: number;
}

/**
 * Draws a layer's sprite once per pass, in the context's own space. `paint`
 * draws every copy of the layer from the canvas it is given: `sprite`, the
 * target's own colours as a canvas, or a baked shade of it. `area` covers the
 * copies, for the subtraction's inversions.
 */
export function drawLayerPasses(
  ctx: CanvasRenderingContext2D,
  target: PassTarget,
  passes: readonly LayerPass[],
  area: PassArea,
  sprite: HTMLCanvasElement,
  paint: (source: HTMLCanvasElement) => void,
): void {
  for (const pass of passes) {
    let source: HTMLCanvasElement | null = sprite;
    if (pass.shade !== "sprite") source = shadeCanvas(target, pass.shade);
    if (source === null) continue;
    if (pass.blend === "sub") {
      invertArea(ctx, area);
      setComposite(ctx, "lighter", pass.weight);
      paint(source);
      invertArea(ctx, area);
      continue;
    }
    let operation: GlobalCompositeOperation = "source-over";
    if (pass.blend === "add") operation = "lighter";
    setComposite(ctx, operation, pass.weight);
    paint(source);
  }
}

function setComposite(
  ctx: CanvasRenderingContext2D,
  operation: GlobalCompositeOperation,
  weight: number,
): void {
  ctx.globalCompositeOperation = operation;
  ctx.globalAlpha = weight;
}

/** What is behind the area, B, becomes 1 - B. */
function invertArea(ctx: CanvasRenderingContext2D, area: PassArea): void {
  ctx.globalCompositeOperation = "difference";
  ctx.globalAlpha = 1;
  ctx.fillStyle = "#fff";
  ctx.fillRect(area.x, area.y, area.width, area.height);
}
