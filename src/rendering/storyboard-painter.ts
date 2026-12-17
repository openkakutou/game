// Paints the storyboard the core plays (the frame's `storyboard` ops, see
// `native/internal/core/storyboard.go`) on the canvas, scaled from the
// storyboard's own view (320x240 unless it says otherwise) to the canvas like
// the lifebar. The core only places things: each sprite of the storyboard's
// sheet is decoded by the core (`storyboardSprite`), baked once into an image
// and cached for the storyboard; one that the core cannot give is remembered,
// reported once and skipped, never asked for again.
import {
  storyboardGlyph as defaultStoryboardGlyph,
  storyboardSprite as defaultStoryboardSprite,
} from "../wasm/core-bridge.ts";
import {
  STORYBOARD_BLEND,
  STORYBOARD_GLYPH,
  STORYBOARD_OP,
  STORYBOARD_SPRITE,
  storyboardGlyphParts,
  storyboardSpriteParts,
} from "../wasm/core-types.ts";
import type { StoryboardFrame } from "../wasm/core-types.ts";
import type { SpritePixelResult } from "../wasm/types.ts";
import { defaultBake } from "./lifebar-painter.ts";

const { RECT, SPRITE, GLYPH } = STORYBOARD_OP;
const { BASE, CLIP, QUAD } = STORYBOARD_SPRITE;
const { ADD, SUBTRACT } = STORYBOARD_BLEND;

export interface StoryboardPainterDeps {
  storyboardSprite(group: number, image: number): Promise<SpritePixelResult>;
  storyboardGlyph(
    font: number,
    variant: number,
    codepoint: number,
  ): Promise<SpritePixelResult>;
  /** Turns decoded RGBA pixels into something the context draws; null when it cannot. */
  bake(
    pixels: Uint8Array,
    width: number,
    height: number,
  ): CanvasImageSource | null;
  /** Told once about each sprite that could not be loaded. */
  onAssetError(message: string): void;
}

export interface StoryboardPainter {
  /** Paints the storyboard's frame over a black backdrop of the whole canvas. */
  paint(ctx: CanvasRenderingContext2D, frame: StoryboardFrame): Promise<void>;
}

function defaultDeps(): StoryboardPainterDeps {
  return {
    storyboardSprite: defaultStoryboardSprite,
    storyboardGlyph: defaultStoryboardGlyph,
    bake: defaultBake,
    onAssetError: (message) => console.warn(message),
  };
}

// A sprite is group and image (16 bits each): a numeric key keeps the
// per-frame lookups free of string building.
function spriteKey(group: number, image: number): number {
  return group * 65536 + image;
}

// A glyph is font, variant (a bank or a raster size, 9 bits) and codepoint (21 bits).
function glyphKey(font: number, variant: number, codepoint: number): number {
  return (font * 512 + variant) * 2097152 + codepoint;
}

/** A glyph's pixels as the core gave them, and its images by the color they are multiplied by. */
interface GlyphEntry {
  pixels: Uint8Array;
  width: number;
  height: number;
  tinted: Map<number, CanvasImageSource | null>;
}

/** The pixels with each color channel multiplied by r, g, b (0 to 255). */
function tintedPixels(
  pixels: Uint8Array,
  r: number,
  g: number,
  b: number,
): Uint8Array {
  const out = new Uint8Array(pixels);
  for (let i = 0; i < out.length; i += 4) {
    out[i] = Math.round((out[i] * r) / 255);
    out[i + 1] = Math.round((out[i + 1] * g) / 255);
    out[i + 2] = Math.round((out[i + 2] * b) / 255);
  }
  return out;
}

/** Where the clip and the quad of a sprite op start, -1 when it has none. */
interface SpriteLayout {
  clip: number;
  quad: number;
}

function spriteLayout(op: readonly number[]): SpriteLayout {
  const parts = storyboardSpriteParts(op.length);
  let at = BASE;
  const layout = { clip: -1, quad: -1 };
  if (parts?.clip) {
    layout.clip = at;
    at += CLIP;
  }
  if (parts?.quad) {
    layout.quad = at;
  }
  return layout;
}

/**
 * The corners drawn of the quad an op carries from `at` on: top left, top
 * right, bottom left and the fourth that completes the parallelogram, as a
 * canvas maps an image affinely.
 * shortcut: the quad's own fourth corner is dropped, so a perspective quad
 * (xangle, yangle) is drawn as a parallelogram; upgrade by cutting the image
 * into triangles.
 */
function drawnCorners(op: readonly number[], at: number): [number, number][] {
  const [x0, y0, x1, y1, , , x3, y3] = op.slice(at, at + QUAD);
  return [
    [x0, y0],
    [x1, y1],
    [x3, y3],
    [x1 + x3 - x0, y1 + y3 - y0],
  ];
}

/** The x, y, width and height of the box a sprite op covers: that of the corners drawn, or its own. */
function spriteBounds(
  op: readonly number[],
  layout: SpriteLayout,
): [number, number, number, number] {
  if (layout.quad < 0) return [op[3], op[4], op[5], op[6]];
  const corners = drawnCorners(op, layout.quad);
  const xs = corners.map(([x]) => x);
  const ys = corners.map(([, y]) => y);
  const x = Math.min(...xs);
  const y = Math.min(...ys);
  return [x, y, Math.max(...xs) - x, Math.max(...ys) - y];
}

export function createStoryboardPainter(
  view: { width: number; height: number },
  deps: StoryboardPainterDeps = defaultDeps(),
): StoryboardPainter {
  // An image per sprite of the storyboard `storyboardId`: null once it failed.
  const sprites = new Map<number, CanvasImageSource | null>();
  // The glyphs of the storyboard `storyboardId`: null once the core failed to give one.
  const glyphs = new Map<number, GlyphEntry | null>();
  let storyboardId: number | null = null;

  async function loadGlyph(
    key: number,
    font: number,
    variant: number,
    codepoint: number,
  ): Promise<void> {
    const result = await deps.storyboardGlyph(font, variant, codepoint);
    if (!result.ok) {
      deps.onAssetError(
        `Could not load the storyboard glyph ${codepoint} of font ${font}: ${result.error}`,
      );
      return;
    }
    glyphs.set(key, {
      pixels: result.pixels,
      width: result.width,
      height: result.height,
      tinted: new Map(),
    });
  }

  async function load(group: number, image: number): Promise<void> {
    const key = spriteKey(group, image);
    const result = await deps.storyboardSprite(group, image);
    if (!result.ok) {
      deps.onAssetError(
        `Could not load the storyboard sprite ${group},${image}: ${result.error}`,
      );
      return;
    }
    const baked = deps.bake(result.pixels, result.width, result.height);
    if (baked === null) {
      deps.onAssetError(
        `Could not draw the storyboard sprite ${group},${image}`,
      );
      return;
    }
    sprites.set(key, baked);
  }

  /** Starts the load of each sprite the ops need that is not cached or tried yet. */
  function loadMissing(frame: StoryboardFrame): Promise<void>[] {
    const loads: Promise<void>[] = [];
    for (const op of frame.ops) {
      if (op[0] === GLYPH) {
        const key = glyphKey(op[1], op[2], op[3]);
        if (glyphs.has(key)) continue;
        glyphs.set(key, null);
        loads.push(loadGlyph(key, op[1], op[2], op[3]));
        continue;
      }
      if (op[0] !== SPRITE) continue;
      const key = spriteKey(op[1], op[2]);
      if (sprites.has(key)) continue;
      sprites.set(key, null);
      loads.push(load(op[1], op[2]));
    }
    return loads;
  }

  function fillColor(ctx: CanvasRenderingContext2D, op: readonly number[]) {
    ctx.fillStyle = `rgb(${op[5]},${op[6]},${op[7]})`;
    ctx.fillRect(op[1], op[2], op[3], op[4]);
  }

  function fillRect(
    ctx: CanvasRenderingContext2D,
    op: readonly number[],
  ): void {
    const blend = op[9];
    const alpha = op[8];
    const dst = op[10];
    if (blend === STORYBOARD_BLEND.NORMAL) {
      ctx.globalAlpha = alpha;
      fillColor(ctx, op);
      ctx.globalAlpha = 1;
      return;
    }
    // Add and subtract weigh what is behind by dst first: black at 1-dst.
    if (dst < 1) {
      ctx.globalAlpha = 1 - dst;
      ctx.fillStyle = "#000";
      ctx.fillRect(op[1], op[2], op[3], op[4]);
    }
    if (blend === SUBTRACT) {
      subtractively(ctx, [op[1], op[2], op[3], op[4]], () => {
        ctx.globalAlpha = alpha;
        fillColor(ctx, op);
      });
    } else {
      ctx.globalCompositeOperation = "lighter";
      ctx.globalAlpha = alpha;
      fillColor(ctx, op);
      ctx.globalCompositeOperation = "source-over";
    }
    ctx.globalAlpha = 1;
  }

  /**
   * Subtracts what `paintSource` draws, in "lighter", from what is behind the
   * box, which must be opaque. A canvas has no subtract, but dst - src is the
   * inversion of (1 - dst) + src: per channel in 0..1, a "difference" of white
   * gives |1 - dst| = 1 - dst, "lighter" gives min(1, (1 - dst) + src), and a
   * second "difference" of white gives |min(1, (1 - dst) + src) - 1| =
   * max(0, dst - src), Ikemen GO's reverse subtract (BlendReverseSubtract,
   * render.go:994-1066 @ 54d4148a). Where the source has no alpha the two
   * inversions cancel, so the box may be larger than the source. Exact to the
   * rounding of the source in 8 bits; a box edge that falls inside a device
   * pixel is inverted by its coverage twice, which is not the identity, so
   * an edge pixel can be off.
   * shortcut: a fractional box edge; upgrade by rounding the box to device
   * pixels.
   */
  function subtractively(
    ctx: CanvasRenderingContext2D,
    box: readonly [number, number, number, number],
    paintSource: () => void,
  ): void {
    ctx.globalCompositeOperation = "difference";
    ctx.globalAlpha = 1;
    ctx.fillStyle = "#fff";
    ctx.fillRect(box[0], box[1], box[2], box[3]);
    ctx.globalCompositeOperation = "lighter";
    paintSource();
    ctx.globalCompositeOperation = "difference";
    ctx.globalAlpha = 1;
    ctx.fillStyle = "#fff";
    ctx.fillRect(box[0], box[1], box[2], box[3]);
    ctx.globalCompositeOperation = "source-over";
  }

  /** Draws the image on the quad the op carries from `at` on: its top left, top right and bottom left corners place the unit square. */
  function drawOnQuad(
    ctx: CanvasRenderingContext2D,
    image: CanvasImageSource,
    op: readonly number[],
    at: number,
  ): void {
    const [[x0, y0], [x1, y1], [x3, y3]] = drawnCorners(op, at);
    ctx.save();
    ctx.transform(x1 - x0, y1 - y0, x3 - x0, y3 - y0, x0, y0);
    ctx.drawImage(image, 0, 0, 1, 1);
    ctx.restore();
  }

  function drawFlipped(
    ctx: CanvasRenderingContext2D,
    image: CanvasImageSource,
    op: readonly number[],
  ): void {
    const x = op[3];
    const y = op[4];
    const w = op[5];
    const h = op[6];
    if (op[7] === 0 && op[8] === 0) {
      ctx.drawImage(image, x, y, w, h);
      return;
    }
    ctx.save();
    const flipX = op[7] === 1;
    const flipY = op[8] === 1;
    const originX = flipX ? x + w : x;
    const originY = flipY ? y + h : y;
    ctx.translate(originX, originY);
    ctx.scale(flipX ? -1 : 1, flipY ? -1 : 1);
    ctx.drawImage(image, 0, 0, w, h);
    ctx.restore();
  }

  /** Draws the image where the op puts it, at the op's opacity. */
  function drawImageOf(
    ctx: CanvasRenderingContext2D,
    image: CanvasImageSource,
    op: readonly number[],
    layout: SpriteLayout,
  ): void {
    ctx.globalAlpha = op[10];
    if (layout.quad >= 0) drawOnQuad(ctx, image, op, layout.quad);
    else drawFlipped(ctx, image, op);
  }

  function drawSprite(
    ctx: CanvasRenderingContext2D,
    op: readonly number[],
  ): void {
    const image = sprites.get(spriteKey(op[1], op[2]));
    if (image === null || image === undefined) return;
    const layout = spriteLayout(op);
    if (layout.clip >= 0) {
      ctx.save();
      ctx.beginPath();
      ctx.rect(
        op[layout.clip],
        op[layout.clip + 1],
        op[layout.clip + 2],
        op[layout.clip + 3],
      );
      ctx.clip();
    }
    if (op[9] === SUBTRACT) {
      subtractively(ctx, spriteBounds(op, layout), () =>
        drawImageOf(ctx, image, op, layout),
      );
    } else if (op[9] === ADD) {
      ctx.globalCompositeOperation = "lighter";
      drawImageOf(ctx, image, op, layout);
      ctx.globalCompositeOperation = "source-over";
    } else {
      drawImageOf(ctx, image, op, layout);
    }
    ctx.globalAlpha = 1;
    if (layout.clip >= 0) ctx.restore();
  }

  /** The glyph's image in the color of the op, baked the first time. */
  function glyphImage(
    entry: GlyphEntry,
    op: readonly number[],
  ): CanvasImageSource | null {
    const color = (op[8] * 256 + op[9]) * 256 + op[10];
    const known = entry.tinted.get(color);
    if (known !== undefined) return known;
    const pixels = tintedPixels(entry.pixels, op[8], op[9], op[10]);
    const baked = deps.bake(pixels, entry.width, entry.height);
    if (baked === null) {
      deps.onAssetError(`Could not draw the storyboard glyph ${op[3]}`);
    }
    entry.tinted.set(color, baked);
    return baked;
  }

  function drawGlyph(
    ctx: CanvasRenderingContext2D,
    op: readonly number[],
  ): void {
    const entry = glyphs.get(glyphKey(op[1], op[2], op[3]));
    if (entry === null || entry === undefined) return;
    const image = glyphImage(entry, op);
    if (image === null) return;
    const parts = storyboardGlyphParts(op.length);
    const clipAt = STORYBOARD_GLYPH.BASE;
    const quadAt = clipAt + (parts?.clip ? STORYBOARD_SPRITE.CLIP : 0);
    if (parts?.clip) {
      ctx.save();
      ctx.beginPath();
      ctx.rect(op[clipAt], op[clipAt + 1], op[clipAt + 2], op[clipAt + 3]);
      ctx.clip();
    }
    ctx.globalAlpha = op[11];
    ctx.imageSmoothingEnabled = op[12] === 1;
    if (parts?.quad) drawOnQuad(ctx, image, op, quadAt);
    else ctx.drawImage(image, op[4], op[5], op[6], op[7]);
    ctx.imageSmoothingEnabled = false;
    ctx.globalAlpha = 1;
    if (parts?.clip) ctx.restore();
  }

  return {
    async paint(ctx, frame) {
      if (frame.id !== storyboardId) {
        sprites.clear();
        glyphs.clear();
        storyboardId = frame.id;
      }
      await Promise.all(loadMissing(frame));
      ctx.save();
      ctx.scale(view.width / frame.width, view.height / frame.height);
      ctx.imageSmoothingEnabled = false;
      ctx.fillStyle = "#000";
      ctx.fillRect(0, 0, frame.width, frame.height);
      for (const op of frame.ops) {
        if (op[0] === RECT) fillRect(ctx, op);
        else if (op[0] === GLYPH) drawGlyph(ctx, op);
        else drawSprite(ctx, op);
      }
      ctx.restore();
    },
  };
}
