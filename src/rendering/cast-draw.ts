// Draws the fighters' shadows and reflections the game core placed
// (`game.Match.Casts`, Ikemen GO's ShadowSprite and ReflectionSprite): the
// page computes nothing, it lays each sprite on the canvas by the corners the
// core gives. With A the sprite pixel's alpha, B what is behind it, C the
// cast's colour and w its weight:
//
//   shadow     B * (1 - A * w) + C * A * w, then, when the stage asks for a
//              colour, B - C * A
//   reflection B * (1 - A * w) + sprite * C * A * w   (`lighter`: B + ... when
//              the fighter is additive)
//
// A shadow's shape is the sprite's alpha in the colour, so a pass is the
// baked shape drawn source-over at the weight; the subtraction is made, as the
// stage layers' is, by inverting the area, adding, and inverting back (canvas
// 2D has no subtraction), which needs the canvas behind to be opaque.
import type { Cast } from "../wasm/core-types.ts";

/** The pixels of a decoded sprite. */
export interface CastSprite {
  pixels: Uint8Array;
  width: number;
  height: number;
}

/** The view's placement of the match: the row of the ground, where the camera looks and its zoom about the zoom's ground row. */
export interface CastView {
  width: number;
  groundY: number;
  cameraX: number;
  zoom: number;
  zoomGroundY: number;
}

/** The sprite's shape in `colour` (0 to 1 each): its alpha kept, its colours replaced. */
export function bakeShape(
  pixels: Uint8Array,
  colour: readonly [number, number, number],
): Uint8ClampedArray<ArrayBuffer> {
  const out = new Uint8ClampedArray(pixels.length);
  for (let i = 0; i < pixels.length; i += 4) {
    out[i] = Math.round(colour[0] * 255);
    out[i + 1] = Math.round(colour[1] * 255);
    out[i + 2] = Math.round(colour[2] * 255);
    out[i + 3] = pixels[i + 3] as number;
  }
  return out;
}

/** The sprite's colours times `colour` (0 to 1 each), its alpha kept. */
export function bakeTint(
  pixels: Uint8Array,
  colour: readonly [number, number, number],
): Uint8ClampedArray<ArrayBuffer> {
  const out = new Uint8ClampedArray(pixels.length);
  for (let i = 0; i < pixels.length; i += 4) {
    out[i] = Math.round((pixels[i] as number) * colour[0]);
    out[i + 1] = Math.round((pixels[i + 1] as number) * colour[1]);
    out[i + 2] = Math.round((pixels[i + 2] as number) * colour[2]);
    out[i + 3] = pixels[i + 3] as number;
  }
  return out;
}

const baked = new WeakMap<Uint8Array, Map<string, HTMLCanvasElement>>();

/** A baked variant of the sprite as a canvas, made once per sprite and colour: a cast is drawn every frame. */
function variant(
  sprite: CastSprite,
  kind: "shape" | "tint",
  colour: readonly [number, number, number],
): HTMLCanvasElement | null {
  const key = `${kind}${colour.join(",")}`;
  let variants = baked.get(sprite.pixels);
  if (variants === undefined) {
    variants = new Map();
    baked.set(sprite.pixels, variants);
  }
  const cached = variants.get(key);
  if (cached !== undefined) return cached;
  const canvas = document.createElement("canvas");
  canvas.width = sprite.width;
  canvas.height = sprite.height;
  const context = canvas.getContext("2d");
  if (context === null) return null;
  let bytes = bakeShape(sprite.pixels, colour);
  if (kind === "tint") bytes = bakeTint(sprite.pixels, colour);
  context.putImageData(new ImageData(bytes, sprite.width, sprite.height), 0, 0);
  variants.set(key, canvas);
  return canvas;
}

/** Lays the sprite on the canvas so that its top left, top right and bottom left corners land on the cast's. */
function layOn(
  ctx: CanvasRenderingContext2D,
  cast: Cast,
  sprite: CastSprite,
  view: CastView,
): void {
  const at = (i: number) => ({
    x: view.width / 2 + (cast.corners[i]?.x ?? 0) - view.cameraX,
    y: view.groundY + (cast.corners[i]?.y ?? 0),
  });
  const topLeft = at(0);
  const topRight = at(1);
  const bottomLeft = at(3);
  ctx.transform(
    (topRight.x - topLeft.x) / sprite.width,
    (topRight.y - topLeft.y) / sprite.width,
    (bottomLeft.x - topLeft.x) / sprite.height,
    (bottomLeft.y - topLeft.y) / sprite.height,
    topLeft.x,
    topLeft.y,
  );
}

/** The area a cast covers, in the canvas's pixels, for the inversion of the subtraction. */
function area(cast: Cast, view: CastView) {
  const xs = cast.corners.map((c) => view.width / 2 + c.x - view.cameraX);
  const ys = cast.corners.map((c) => view.groundY + c.y);
  const left = Math.floor(Math.min(...xs)) - 1;
  const top = Math.floor(Math.min(...ys)) - 1;
  return {
    x: left,
    y: top,
    width: Math.ceil(Math.max(...xs)) + 1 - left,
    height: Math.ceil(Math.max(...ys)) + 1 - top,
  };
}

/** Draws the casts in order, each from its sheet's decoded sprites; a cast whose sprite is not decoded yet is skipped. */
export function drawCasts(
  ctx: CanvasRenderingContext2D,
  casts: readonly Cast[],
  spriteOf: (cast: Cast) => CastSprite | undefined,
  view: CastView,
): void {
  for (const cast of casts) {
    const sprite = spriteOf(cast);
    if (sprite === undefined) continue;
    ctx.save();
    // The camera's zoom scales the picture about the ground line it does not move.
    ctx.translate(view.width / 2, view.zoomGroundY);
    ctx.scale(view.zoom, view.zoom);
    ctx.translate(-view.width / 2, -view.zoomGroundY);
    if (cast.kind === "shadow") drawShadow(ctx, cast, sprite, view);
    else drawReflection(ctx, cast, sprite, view);
    ctx.restore();
  }
}

function drawShadow(
  ctx: CanvasRenderingContext2D,
  cast: Cast,
  sprite: CastSprite,
  view: CastView,
): void {
  const shape = variant(sprite, "shape", cast.colour);
  if (shape === null) return;
  if (cast.weight > 0) {
    ctx.save();
    layOn(ctx, cast, sprite, view);
    ctx.globalAlpha = cast.weight;
    ctx.drawImage(shape, 0, 0);
    ctx.restore();
  }
  if (!cast.subtracts) return;
  const box = area(cast, view);
  ctx.save();
  ctx.fillStyle = "#fff";
  ctx.globalCompositeOperation = "difference";
  ctx.fillRect(box.x, box.y, box.width, box.height);
  ctx.globalCompositeOperation = "lighter";
  layOn(ctx, cast, sprite, view);
  ctx.drawImage(shape, 0, 0);
  ctx.restore();
  ctx.save();
  ctx.fillStyle = "#fff";
  ctx.globalCompositeOperation = "difference";
  ctx.fillRect(box.x, box.y, box.width, box.height);
  ctx.restore();
}

function drawReflection(
  ctx: CanvasRenderingContext2D,
  cast: Cast,
  sprite: CastSprite,
  view: CastView,
): void {
  const image = variant(sprite, "tint", cast.colour);
  if (image === null) return;
  ctx.save();
  layOn(ctx, cast, sprite, view);
  ctx.globalAlpha = cast.weight;
  if (cast.additive) ctx.globalCompositeOperation = "lighter";
  ctx.drawImage(image, 0, 0);
  ctx.restore();
}
