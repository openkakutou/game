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

/** A trapezoid is drawn in rows this high (view pixels), at most this many: the native renderer's. */
const TRAPEZOID_ROW_HEIGHT = 2;
const MAX_TRAPEZOID_ROWS = 128;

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
    drawCopies(ctx, layer, shade, pixelsPerUnit),
  );
  ctx.restore();
}

/** Every copy of the layer's sprite, row after row. */
function drawCopies(
  ctx: CanvasRenderingContext2D,
  layer: StageLayer,
  source: HTMLCanvasElement,
  pixelsPerUnit: number,
): void {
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
  const rows = Math.min(
    MAX_TRAPEZOID_ROWS,
    Math.max(1, Math.ceil(Math.abs(height) / TRAPEZOID_ROW_HEIGHT)),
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
    const sourceTop = Math.round(top * source.height);
    const sourceBottom = Math.round(bottom * source.height);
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
