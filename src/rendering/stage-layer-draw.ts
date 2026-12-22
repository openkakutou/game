// Paints one stage layer where the game core placed it (`game.StageLayers`,
// from the stage library, `.vibe/decisions/052`): every copy of its sprite, cut
// to its window, once per drawing pass. The numbers are the native renderer's
// (`drawTiles` and `trapezoid` in `native/internal/gfx`): a copy is a
// rectangle, or for a parallax layer a trapezoid drawn in rows a couple of
// view pixels high, each row showing the sprite's whole width between the
// quad's edges (Ikemen GO's sprite shader). Nothing about where a layer goes
// is decided here.
import type { StageLayer } from "../wasm/core-types.ts";
import { drawLayerPasses } from "./layer-blend-draw.ts";
import { spriteCanvas } from "./sprite-canvas.ts";

/**
 * A trapezoid is drawn in bands at least this many view pixels high (the
 * native renderer cuts rows of 2, which shows as steps in a magnified sky
 * here), and cut finer until a band's edges move by at most this many canvas
 * pixels from the next band's, so no step shows; never more bands than the
 * sprite has rows or the copy has canvas rows. (Cutting finer, to a band per canvas row, doubled the Forest's frame time and showed no better.)
 */
const TRAPEZOID_BAND_HEIGHT = 1;
const MAX_EDGE_STEP = 0.5;

/** The decoded sprite a layer shows. */
export interface LayerSprite {
  pixels: Uint8Array;
  width: number;
  height: number;
}

/**
 * Paints `layer` with `sprite`, in the view's pixels the context's transform
 * maps to the canvas. The context's state is left as it was.
 */
export function drawStageLayer(
  ctx: CanvasRenderingContext2D,
  layer: StageLayer,
  sprite: LayerSprite,
  view: { width: number; height: number },
): void {
  const source = spriteCanvas(sprite.pixels, sprite.width, sprite.height);
  if (source === null) return;
  const { clip } = layer;
  ctx.save();
  if (
    clip.x !== 0 ||
    clip.y !== 0 ||
    clip.width !== view.width ||
    clip.height !== view.height
  ) {
    ctx.beginPath();
    ctx.rect(clip.x, clip.y, clip.width, clip.height);
    ctx.clip();
  }
  // Edges are snapped to the canvas' pixels, as a rasteriser fills the pixels
  // whose centre is inside: an edge between two pixels would be half drawn.
  const pixelsPerUnit = ctx.getTransform().a;
  drawLayerPasses(ctx, sprite, layer.passes, clip, source, (shade) =>
    drawCopies(ctx, layer, shade, pixelsPerUnit, view),
  );
  ctx.restore();
}

/** Every copy of the layer's sprite, row after row. */
function drawCopies(
  ctx: CanvasRenderingContext2D,
  layer: StageLayer,
  source: HTMLCanvasElement,
  pixelsPerUnit: number,
  view: { width: number; height: number },
): void {
  if (fillTiles(ctx, layer, source, pixelsPerUnit, view)) return;
  const lastY = layer.firstY + layer.countY;
  const lastX = layer.firstX + layer.countX;
  for (let row = layer.firstY; row < lastY; row++) {
    const y = layer.y + row * layer.stepY;
    for (let column = layer.firstX; column < lastX; column++) {
      const x = layer.x + column * layer.stepX;
      const bottomX = layer.bottomX + column * layer.bottomStepX;
      const copy = { x, bottomX, y };
      if (x === bottomX && layer.width === layer.bottomWidth) {
        drawRectangle(ctx, source, layer, copy, pixelsPerUnit);
      } else {
        drawTrapezoid(ctx, source, layer, copy, pixelsPerUnit);
      }
    }
  }
}

/** Whether `value` is a whole number, up to the rounding of the core's arithmetic. */
function isWhole(value: number): boolean {
  return Math.abs(value - Math.round(value)) < 1e-6;
}

/** The sprite and the gap after it at the sprite's own resolution, per source canvas: what a pattern repeats when the copies are apart. */
const paddedTiles = new WeakMap<
  HTMLCanvasElement,
  { width: number; height: number; tile: HTMLCanvasElement | null }
>();

function paddedTile(
  source: HTMLCanvasElement,
  width: number,
  height: number,
): HTMLCanvasElement | null {
  if (width === source.width && height === source.height) return source;
  const cached = paddedTiles.get(source);
  if (
    cached !== undefined &&
    cached.width === width &&
    cached.height === height
  ) {
    return cached.tile;
  }
  const tile = document.createElement("canvas");
  tile.width = width;
  tile.height = height;
  const context = tile.getContext("2d");
  context?.drawImage(source, 0, 0);
  const made = context === null ? null : tile;
  paddedTiles.set(source, { width, height, tile: made });
  return made;
}

/**
 * Paints a tiled layer of plain rectangles in one fill of a repeated pattern,
 * with the pixels drawing the copies one by one gives: on the canvas the
 * copies are whole pixels (width and step are a whole number of them), so each
 * copy is the sprite scaled the same way, a step apart. Returns false, drawing
 * nothing, for any other layer: one copy, a trapezoid, a mirrored sprite,
 * copies that overlap, a width or step that is not whole canvas pixels, or a
 * gap that is not whole sprite pixels.
 */
function fillTiles(
  ctx: CanvasRenderingContext2D,
  layer: StageLayer,
  source: HTMLCanvasElement,
  pixelsPerUnit: number,
  view: { width: number; height: number },
): boolean {
  if (typeof ctx.createPattern !== "function") return false;
  if (layer.countX * layer.countY <= 1) return false;
  const { x, y, width, height, stepX, stepY } = layer;
  const rectangle =
    layer.bottomX === x &&
    layer.bottomWidth === width &&
    layer.bottomStepX === stepX;
  if (!rectangle || width <= 0 || height <= 0) return false;
  if (stepX < width || stepY < height) return false;
  const k = pixelsPerUnit;
  const wholePixels = [width, height, stepX, stepY].every((v) =>
    isWhole(v * k),
  );
  if (!wholePixels) return false;
  const padWidth = (source.width * stepX) / width;
  const padHeight = (source.height * stepY) / height;
  if (!isWhole(padWidth) || !isWhole(padHeight)) return false;
  const tile = paddedTile(source, Math.round(padWidth), Math.round(padHeight));
  if (tile === null) return false;
  const pattern = ctx.createPattern(tile, "repeat");
  if (pattern === null) return false;
  // The first copy's top-left corner on a canvas pixel: the others follow a whole step apart.
  const originX = snap(x, k);
  const originY = snap(y, k);
  pattern.setTransform({
    a: width / source.width,
    d: height / source.height,
    e: originX,
    f: originY,
  });
  const lastX = layer.firstX + layer.countX - 1;
  const lastY = layer.firstY + layer.countY - 1;
  const left = Math.max(0, snap(x + layer.firstX * stepX, k));
  const top = Math.max(0, snap(y + layer.firstY * stepY, k));
  const right = Math.min(view.width, snap(x + lastX * stepX + width, k));
  const bottom = Math.min(view.height, snap(y + lastY * stepY + height, k));
  if (right > left && bottom > top) {
    ctx.fillStyle = pattern;
    ctx.fillRect(left, top, right - left, bottom - top);
  }
  return true;
}

/** Where one copy is: its top-left corner, and the left edge of its bottom. */
interface Copy {
  x: number;
  bottomX: number;
  y: number;
}

function drawRectangle(
  ctx: CanvasRenderingContext2D,
  source: HTMLCanvasElement,
  layer: StageLayer,
  copy: Copy,
  pixelsPerUnit: number,
): void {
  drawPiece(
    ctx,
    source,
    [0, 0, source.width, source.height],
    [copy.x, copy.y, layer.width, layer.height],
    pixelsPerUnit,
  );
}

/** A copy whose bottom edge is not its top edge: each row of the sprite is stretched between the edges of the quad at that row. */
function drawTrapezoid(
  ctx: CanvasRenderingContext2D,
  source: HTMLCanvasElement,
  layer: StageLayer,
  copy: Copy,
  pixelsPerUnit: number,
): void {
  const { x, bottomX, y } = copy;
  const { width, bottomWidth, height } = layer;
  const drift = Math.max(
    Math.abs(bottomX - x),
    Math.abs(bottomX + bottomWidth - x - width),
  );
  const wanted = Math.max(
    Math.ceil(Math.abs(height) / TRAPEZOID_BAND_HEIGHT),
    Math.ceil((drift * pixelsPerUnit) / MAX_EDGE_STEP),
  );
  const rows = Math.max(
    1,
    Math.min(
      source.height,
      Math.ceil(Math.abs(height) * pixelsPerUnit),
      wanted,
    ),
  );
  for (let row = 0; row < rows; row++) {
    const top = row / rows;
    const bottom = (row + 1) / rows;
    const left0 = x + (bottomX - x) * top;
    const left1 = x + (bottomX - x) * bottom;
    const right0 = x + width + (bottomX + bottomWidth - x - width) * top;
    const right1 = x + width + (bottomX + bottomWidth - x - width) * bottom;
    const left = (left0 + left1) / 2;
    const right = (right0 + right1) / 2;
    const sourceTop = Math.min(
      Math.round(top * source.height),
      source.height - 1,
    );
    const sourceBottom = Math.max(
      sourceTop + 1,
      Math.round(bottom * source.height),
    );
    drawPiece(
      ctx,
      source,
      [0, sourceTop, source.width, sourceBottom - sourceTop],
      [left, y + height * top, right - left, height / rows],
      pixelsPerUnit,
    );
  }
}

/**
 * Draws the part `from` (x, y, width, height) of the source over the
 * rectangle `to`, whose width or height is negative for a mirrored sprite.
 */
function drawPiece(
  ctx: CanvasRenderingContext2D,
  source: HTMLCanvasElement,
  from: [number, number, number, number],
  to: [number, number, number, number],
  pixelsPerUnit: number,
): void {
  const [sx, sy, sw, sh] = from;
  if (sw <= 0 || sh <= 0) return;
  const x0 = snap(to[0], pixelsPerUnit);
  const y0 = snap(to[1], pixelsPerUnit);
  const x1 = snap(to[0] + to[2], pixelsPerUnit);
  const y1 = snap(to[1] + to[3], pixelsPerUnit);
  const width = x1 - x0;
  const height = y1 - y0;
  if (width === 0 || height === 0) return;
  if (width > 0 && height > 0) {
    ctx.drawImage(source, sx, sy, sw, sh, x0, y0, width, height);
    return;
  }
  ctx.save();
  ctx.translate(x0, y0);
  ctx.scale(width < 0 ? -1 : 1, height < 0 ? -1 : 1);
  ctx.drawImage(
    source,
    sx,
    sy,
    sw,
    sh,
    0,
    0,
    Math.abs(width),
    Math.abs(height),
  );
  ctx.restore();
}

/** `value` on the nearest pixel edge of the canvas. */
function snap(value: number, pixelsPerUnit: number): number {
  return Math.round(value * pixelsPerUnit) / pixelsPerUnit;
}
