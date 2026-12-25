// Paints the lifebar the core draws (the frame's `lifebar` ops, see
// `native/internal/core/lifebar.go`) on the match canvas, scaled from the
// native 320x240 view like the match scene. The core only places things: the
// sprites of the lifebar's sheet, the fighters' faces and the glyphs of its
// fonts are decoded by the core, baked once into images and cached; one that
// the core cannot give is remembered, reported once and skipped, never asked
// for again. Sprites and glyphs belong to a lifebar, so they are dropped when
// the sheet changes; faces belong to a match and are dropped with it.
import {
  lifebarFace as defaultLifebarFace,
  lifebarGlyph as defaultLifebarGlyph,
  resolveSprites as defaultResolveSprites,
} from "../wasm/core-bridge.ts";
import { LIFEBAR_OP } from "../wasm/core-types.ts";
import type { LifebarFrame, LifebarOp } from "../wasm/core-types.ts";
import type { SpritePixelResult } from "../wasm/types.ts";
import { type Tint, greyOf, tintImage } from "./lifebar-effects.ts";
import { drawPixelText, pixelFont } from "./pixel-font.ts";
import type { ResolveSpritesFn } from "./sprite-pixel-cache.ts";

const NATIVE_VIEW_WIDTH = 320;
const NATIVE_VIEW_HEIGHT = 240;

/** The native built-in font's cell is 6x7 view pixels. */
const TEXT_FONT = "7px monospace";

const {
  SPRITE,
  FACE,
  GLYPH,
  TEXT,
  CLIP,
  NO_CLIP,
  TINT,
  NO_TINT,
  BLEND,
  NO_BLEND,
  SHIFT,
  FILL,
} = LIFEBAR_OP;

/** A text of the lifebar in the built-in font, as the native painter draws it (white, scale 1); in the page's own font while the core's has not arrived. */
function drawBuiltInText(
  ctx: CanvasRenderingContext2D,
  text: string,
  x: number,
  y: number,
): void {
  const font = pixelFont();
  if (font === null) {
    ctx.fillText(text, x, y);
    return;
  }
  drawPixelText(ctx, font, text, x, y, 1, "#fff");
}

/** Recoloured copies kept at most (the oldest used goes first), and their pixels in bytes. */
const MAX_TINTED = 256;
const MAX_TINTED_BYTES = 64 * 1024 * 1024;

export interface LifebarPainterDeps {
  resolveSprites: ResolveSpritesFn;
  lifebarFace(portrait: number): Promise<SpritePixelResult>;
  lifebarGlyph(
    font: number,
    bank: number,
    codepoint: number,
  ): Promise<SpritePixelResult>;
  /** Turns decoded RGBA pixels into something the context draws; null when it cannot. */
  bake(
    pixels: Uint8Array,
    width: number,
    height: number,
  ): CanvasImageSource | null;
  /** A recoloured copy of an image of `width` x `height` pixels; null when it cannot. */
  tint?(
    image: CanvasImageSource,
    width: number,
    height: number,
    tint: Tint,
  ): CanvasImageSource | null;
  /** Told once about each sprite, face or glyph that could not be loaded. */
  onAssetError(message: string): void;
}

export interface LifebarPainter {
  /** Loads what the frame's ops need (sprites, glyphs, faces) and forgets what belongs to another lifebar or match: call it before `paintLayer`. */
  load(lifebar: LifebarFrame, matchKey: string): Promise<void>;
  /** Paints the runs of one layer of a loaded frame (the layers of Ikemen GO's passes over the fight screen, -1 to 2), each with its own clip, tint and blend. */
  paintLayer(
    ctx: CanvasRenderingContext2D,
    lifebar: LifebarFrame,
    layer: number,
  ): void;
  /** Paints the lifebar over what the context shows; `matchKey` changes with the match, whose faces it keys. */
  paint(
    ctx: CanvasRenderingContext2D,
    lifebar: LifebarFrame,
    matchKey: string,
  ): Promise<void>;
}

/** An image with its size in its own pixels. */
interface Baked {
  image: CanvasImageSource;
  width: number;
  height: number;
}

/** The transform that turns a sprite, in the order of a canvas's `transform`: a point x, y goes to a*x + c*y + e, b*x + d*y + f. */
type Turn = readonly [number, number, number, number, number, number];

/** Where a sprite or glyph lands: its box in view pixels, its mirror, the shifts of its top and bottom edges, and the transform that turns it. */
interface Quad {
  x: number;
  y: number;
  w: number;
  h: number;
  flip: number;
  top: number;
  bottom: number;
  /** Moves the upright, slanted box where it is drawn; null when it is not turned. */
  turn: Turn | null;
  /** The size of the image, in its own pixels. */
  iw: number;
  ih: number;
}

/** An upright rectangle of the view. */
interface Box {
  x: number;
  y: number;
  w: number;
  h: number;
}

interface Blend {
  type: number;
  src: number;
  dst: number;
}

/** An image of a cache: null once the asset failed (reported, not retried). */
type Cache = Map<number, Baked | null>;

const BLACK: Tint = {
  hue: 0,
  invert: false,
  gray: 0,
  add: [0, 0, 0],
  mul: [0, 0, 0],
};

function tintOfOp(op: LifebarOp): Tint {
  return {
    hue: op[1],
    invert: op[2] === 1,
    gray: op[3],
    add: [op[4], op[5], op[6]],
    mul: [op[7], op[8], op[9]],
  };
}

/** A tint as a cache key: the numbers to a thousandth, which no eye tells apart. */
function tintKey(t: Tint): string {
  const nums = [t.hue, t.gray, ...t.add, ...t.mul].map((n) =>
    (Math.round(n * 1000) / 1000).toString(),
  );
  return `${t.invert ? 1 : 0},${nums.join(",")}`;
}

/** The turn a sprite op ends with, after its slant; null for a sprite that is not turned. */
function turnOf(op: LifebarOp): Turn | null {
  if (op.length < 16) return null;
  return [op[10], op[11], op[12], op[13], op[14], op[15]];
}

/** The upright box that holds `box` once turned. */
function turnedBox(box: Box, [a, b, c, d, e, f]: Turn): Box {
  const xs: number[] = [];
  const ys: number[] = [];
  for (const x of [box.x, box.x + box.w]) {
    for (const y of [box.y, box.y + box.h]) {
      xs.push(a * x + c * y + e);
      ys.push(b * x + d * y + f);
    }
  }
  const left = Math.min(...xs);
  const top = Math.min(...ys);
  return {
    x: left,
    y: top,
    w: Math.max(...xs) - left,
    h: Math.max(...ys) - top,
  };
}

/** Puts an image in its quad: plain, mirrored, slanted or turned. */
function placeImage(
  ctx: CanvasRenderingContext2D,
  image: CanvasImageSource,
  q: Quad,
): void {
  if (q.turn === null) {
    placeUpright(ctx, image, q);
    return;
  }
  ctx.save();
  ctx.transform(...q.turn);
  placeUpright(ctx, image, q);
  ctx.restore();
}

/** Puts an image in its quad before any turn. */
function placeUpright(
  ctx: CanvasRenderingContext2D,
  image: CanvasImageSource,
  q: Quad,
): void {
  if (q.top === 0 && q.bottom === 0) {
    if (q.flip === 0) {
      ctx.drawImage(image, q.x, q.y, q.w, q.h);
      return;
    }
    ctx.save();
    ctx.translate(q.x + q.w, q.y);
    ctx.scale(-1, 1);
    ctx.drawImage(image, 0, 0, q.w, q.h);
    ctx.restore();
    return;
  }
  ctx.save();
  const slope = (q.bottom - q.top) / q.ih;
  if (q.flip === 0) {
    ctx.transform(q.w / q.iw, 0, slope, q.h / q.ih, q.x + q.top, q.y);
  } else {
    ctx.transform(-q.w / q.iw, 0, slope, q.h / q.ih, q.x + q.top + q.w, q.y);
  }
  ctx.drawImage(image, 0, 0);
  ctx.restore();
}

export function defaultBake(
  pixels: Uint8Array,
  width: number,
  height: number,
): CanvasImageSource | null {
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext("2d");
  if (context === null) return null;
  const clamped = new Uint8ClampedArray(pixels);
  context.putImageData(new ImageData(clamped, width, height), 0, 0);
  return canvas;
}

function defaultDeps(): LifebarPainterDeps {
  return {
    resolveSprites: defaultResolveSprites,
    lifebarFace: defaultLifebarFace,
    lifebarGlyph: defaultLifebarGlyph,
    bake: defaultBake,
    onAssetError: (message) => console.warn(message),
  };
}

// Numeric keys keep the per-frame lookups free of string building: a sprite is
// group and image (16 bits each); a glyph is font, bank (8 bits each) and codepoint.
function spriteKey(group: number, image: number): number {
  return group * 65536 + image;
}

/** A portrait in the palette its fighter's last remap draws it with (the frame's `faces`). */
function faceImageKey(lifebar: LifebarFrame, portrait: number): number {
  return portrait + 16 * (lifebar.faces[portrait] ?? 0);
}

function glyphKey(font: number, bank: number, codepoint: number): number {
  return (font * 256 + bank) * 2097152 + codepoint;
}

export function createLifebarPainter(
  view: { width: number; height: number },
  deps: LifebarPainterDeps = defaultDeps(),
): LifebarPainter {
  const sprites: Cache = new Map();
  const glyphs: Cache = new Map();
  const faces: Cache = new Map();
  /** Recoloured copies, oldest used first. */
  const tinted = new Map<string, { image: CanvasImageSource; bytes: number }>();
  let tintedBytes = 0;
  let sheet: string | null = null;
  let faceKey: string | null = null;

  function store(
    cache: Cache,
    key: number,
    what: string,
    result: SpritePixelResult,
  ): void {
    if (!result.ok) {
      cache.set(key, null);
      deps.onAssetError(`Could not load the lifebar ${what}: ${result.error}`);
      return;
    }
    const image = deps.bake(result.pixels, result.width, result.height);
    if (image === null) {
      cache.set(key, null);
      deps.onAssetError(`Could not draw the lifebar ${what}`);
      return;
    }
    cache.set(key, { image, width: result.width, height: result.height });
  }

  async function loadSprites(missing: [number, number][]): Promise<void> {
    const results = await deps.resolveSprites(sheet ?? "", missing);
    missing.forEach(([group, image], index) => {
      const key = spriteKey(group, image);
      const result = results[index];
      if (result === undefined) {
        store(sprites, key, `sprite ${group},${image}`, {
          ok: false,
          error: "the core did not answer",
        });
        return;
      }
      store(sprites, key, `sprite ${group},${image}`, result);
    });
  }

  /** Starts the loads of everything the ops need that is not cached or tried yet. */
  function loadMissing(lifebar: LifebarFrame): Promise<void>[] {
    const ops = lifebar.ops;
    const loads: Promise<void>[] = [];
    const missing: [number, number][] = [];
    for (const op of ops) {
      if (op[0] === SPRITE || op[0] === SHIFT) {
        const key = spriteKey(op[1], op[2]);
        if (!sprites.has(key)) {
          sprites.set(key, null);
          missing.push([op[1], op[2]]);
        }
      } else if (op[0] === FACE) {
        const portrait = op[1];
        const key = faceImageKey(lifebar, portrait);
        if (!faces.has(key)) {
          faces.set(key, null);
          loads.push(
            deps
              .lifebarFace(portrait)
              .then((result) =>
                store(faces, key, `portrait ${portrait}`, result),
              ),
          );
        }
      } else if (op[0] === GLYPH) {
        const key = glyphKey(op[1], op[2], op[3]);
        if (!glyphs.has(key)) {
          glyphs.set(key, null);
          const [, font, bank, codepoint] = op;
          loads.push(
            deps
              .lifebarGlyph(font, bank, codepoint)
              .then((result) =>
                store(
                  glyphs,
                  key,
                  `glyph ${codepoint} of font ${font}`,
                  result,
                ),
              ),
          );
        }
      }
    }
    if (missing.length > 0) loads.push(loadSprites(missing));
    return loads;
  }

  /** The recoloured copy of an image, made once and kept while it is among the latest used. */
  function recoloured(id: string, baked: Baked, tint: Tint): CanvasImageSource {
    const key = `${id}|${tintKey(tint)}`;
    const known = tinted.get(key);
    if (known !== undefined) {
      tinted.delete(key);
      tinted.set(key, known);
      return known.image;
    }
    const make = deps.tint ?? tintImage;
    const image = make(baked.image, baked.width, baked.height, tint);
    if (image === null) return baked.image;
    const bytes = baked.width * baked.height * 4;
    tinted.set(key, { image, bytes });
    tintedBytes += bytes;
    for (const [oldest, entry] of tinted) {
      if (tinted.size <= MAX_TINTED && tintedBytes <= MAX_TINTED_BYTES) break;
      if (oldest === key) break;
      tinted.delete(oldest);
      tintedBytes -= entry.bytes;
    }
    return image;
  }

  /** One pass of an image over the canvas, with a composite operation and an alpha. */
  function pass(
    ctx: CanvasRenderingContext2D,
    image: CanvasImageSource,
    q: Quad,
    composite: GlobalCompositeOperation,
    alpha: number,
  ): void {
    ctx.globalCompositeOperation = composite;
    ctx.globalAlpha = alpha;
    placeImage(ctx, image, q);
    ctx.globalCompositeOperation = "source-over";
    ctx.globalAlpha = 1;
  }

  /** Inverts the colours of the canvas under a quad's box, or the bounds of its corners once turned, inside the clip in force. */
  function invertBox(ctx: CanvasRenderingContext2D, q: Quad): void {
    const scale = view.width / NATIVE_VIEW_WIDTH;
    const slantLeft = Math.min(q.top, q.bottom, 0);
    const slantRight = Math.max(q.top, q.bottom, 0);
    let box: Box = {
      x: q.x + slantLeft,
      y: q.y,
      w: q.w + slantRight - slantLeft,
      h: q.h,
    };
    if (q.turn !== null) box = turnedBox(box, q.turn);
    const left = Math.floor(box.x * scale);
    const right = Math.ceil((box.x + box.w) * scale);
    ctx.save();
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.globalCompositeOperation = "difference";
    ctx.fillStyle = "#fff";
    ctx.fillRect(
      left,
      Math.floor(box.y * scale),
      right - left,
      Math.ceil(box.h * scale) + 1,
    );
    ctx.restore();
  }

  /**
   * Takes `alpha` of the image's colours off the backdrop, which a canvas has
   * no operation for: `b - c` is `1 - ((1 - b) + c)`, so the box is inverted
   * (`difference` with white), the image is added (`lighter`) and the box is
   * inverted again. Where the image does not cover, the two inversions cancel.
   */
  function subtractPass(
    ctx: CanvasRenderingContext2D,
    image: CanvasImageSource,
    q: Quad,
    alpha: number,
  ): void {
    invertBox(ctx, q);
    pass(ctx, image, q, "lighter", alpha);
    invertBox(ctx, q);
  }

  /** Draws a sprite or glyph through the tint and the blend in force (the library's decision 007 table, as Ikemen GO's renderWithBlending). */
  function drawEffect(
    ctx: CanvasRenderingContext2D,
    id: string,
    baked: Baked,
    q: Quad,
    tint: Tint | null,
    blend: Blend | null,
  ): void {
    const colours = (t: Tint | null): CanvasImageSource =>
      t === null ? baked.image : recoloured(id, baked, t);
    const type = blend === null ? 0 : blend.type;
    if (blend === null || type === 0) {
      // No blend, or one with no type: the plain draw (its destination share is 0).
      if (blend !== null && blend.src === 0 && blend.dst === 255) return;
      placeImage(ctx, colours(tint), q);
      return;
    }
    const s = blend.src / 255;
    const d = blend.dst / 255;
    if (type === 1) {
      if (s === 0 && d === 1) return;
      if (s === 1 && d === 0) {
        placeImage(ctx, colours(tint), q);
        return;
      }
      if (s === 1 && d === 1) {
        pass(ctx, colours(tint), q, "lighter", 1);
        return;
      }
      if (d < 1)
        pass(ctx, recoloured(id, baked, BLACK), q, "source-over", 1 - d);
      if (s > 0) pass(ctx, colours(tint), q, "lighter", s);
      return;
    }
    if (type === 2) {
      if (s === 0 && d === 1) return;
      if (d < 1)
        pass(ctx, recoloured(id, baked, BLACK), q, "source-over", 1 - d);
      if (s > 0) subtractPass(ctx, colours(tint), q, s);
      return;
    }
    // type 3: subtract the sprite in grey by the destination share, then add it.
    if (d > 0) {
      const grey = greyOf(tint ?? { ...BLACK, mul: [1, 1, 1] });
      subtractPass(ctx, recoloured(id, baked, grey), q, d);
    }
    if (s > 0) pass(ctx, colours(tint), q, "lighter", s);
  }

  function drawOps(
    ctx: CanvasRenderingContext2D,
    lifebar: LifebarFrame,
    from: number,
    to: number,
  ): boolean {
    let clipped = false;
    let tint: Tint | null = null;
    let blend: Blend | null = null;

    function drawBaked(
      baked: Baked | null | undefined,
      id: string,
      op: LifebarOp,
      at: number,
      flip: number,
      top: number,
      bottom: number,
      turn: Turn | null,
    ): void {
      if (baked === null || baked === undefined) return;
      const q: Quad = {
        x: op[at],
        y: op[at + 1],
        w: op[at + 2],
        h: op[at + 3],
        flip,
        top,
        bottom,
        turn,
        iw: baked.width,
        ih: baked.height,
      };
      if (tint === null && blend === null) {
        placeImage(ctx, baked.image, q);
        return;
      }
      drawEffect(ctx, id, baked, q, tint, blend);
    }

    for (const op of lifebar.ops.slice(from, to)) {
      switch (op[0]) {
        case SPRITE:
          drawBaked(
            sprites.get(spriteKey(op[1], op[2])),
            `s${op[1]},${op[2]}`,
            op,
            3,
            op[7],
            op[8] ?? 0,
            op[9] ?? 0,
            turnOf(op),
          );
          break;
        case FILL:
          // The round's fade: a colour over a box, drawn over what came before it.
          ctx.save();
          ctx.globalAlpha = op[8] / 255;
          ctx.fillStyle = `rgb(${op[5]},${op[6]},${op[7]})`;
          ctx.fillRect(op[1], op[2], op[3], op[4]);
          ctx.restore();
          break;
        case SHIFT:
          // Only meant to be drawn under a blend: without one it would cover the bar.
          if (blend === null) break;
          drawBaked(
            sprites.get(spriteKey(op[1], op[2])),
            `s${op[1]},${op[2]}`,
            op,
            3,
            op[7],
            op[8] ?? 0,
            op[9] ?? 0,
            turnOf(op),
          );
          break;
        case FACE: {
          const face = faces.get(faceImageKey(lifebar, op[1]));
          if (face === null || face === undefined) break;
          placeImage(ctx, face.image, {
            x: op[2],
            y: op[3],
            w: op[4],
            h: op[5],
            flip: op[6],
            top: 0,
            bottom: 0,
            turn: null,
            iw: face.width,
            ih: face.height,
          });
          break;
        }
        case GLYPH:
          drawBaked(
            glyphs.get(glyphKey(op[1], op[2], op[3])),
            `g${op[1]},${op[2]},${op[3]}`,
            op,
            4,
            0,
            op[8] ?? 0,
            op[9] ?? 0,
            null,
          );
          break;
        case TEXT:
          drawBuiltInText(ctx, lifebar.texts[op[1]], op[2], op[3]);
          break;
        case CLIP:
          if (clipped) ctx.restore();
          ctx.save();
          ctx.beginPath();
          ctx.rect(op[1], op[2], op[3], op[4]);
          ctx.clip();
          clipped = true;
          break;
        case NO_CLIP:
          if (clipped) ctx.restore();
          clipped = false;
          break;
        case TINT:
          tint = tintOfOp(op);
          break;
        case NO_TINT:
          tint = null;
          break;
        case BLEND:
          blend = { type: op[1], src: op[2], dst: op[3] };
          break;
        case NO_BLEND:
          blend = null;
          break;
        default:
          // A code a later version of the library adds: skipped (its decision 006).
          break;
      }
    }
    return clipped;
  }

  async function load(lifebar: LifebarFrame, matchKey: string): Promise<void> {
    if (lifebar.sheet !== sheet) {
      sprites.clear();
      glyphs.clear();
      tinted.clear();
      tintedBytes = 0;
      sheet = lifebar.sheet;
    }
    if (matchKey !== faceKey) {
      faces.clear();
      faceKey = matchKey;
    }
    await Promise.all(loadMissing(lifebar));
  }

  /** Sets the context up as the lifebar's view and paints ops from to to. */
  function paintRange(
    ctx: CanvasRenderingContext2D,
    lifebar: LifebarFrame,
    from: number,
    to: number,
  ): void {
    ctx.save();
    ctx.scale(view.width / NATIVE_VIEW_WIDTH, view.height / NATIVE_VIEW_HEIGHT);
    ctx.imageSmoothingEnabled = false;
    ctx.font = TEXT_FONT;
    ctx.fillStyle = "#fff";
    ctx.textBaseline = "top";
    if (drawOps(ctx, lifebar, from, to)) ctx.restore();
    ctx.restore();
  }

  return {
    load,
    paintLayer(ctx, lifebar, layer) {
      for (const [runLayer, from, to] of lifebar.layers) {
        if (runLayer === layer) paintRange(ctx, lifebar, from, to);
      }
    },
    async paint(ctx, lifebar, matchKey) {
      await load(lifebar, matchKey);
      paintRange(ctx, lifebar, 0, lifebar.ops.length);
    },
  };
}
