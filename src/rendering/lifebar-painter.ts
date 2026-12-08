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
import type { ResolveSpritesFn } from "./sprite-pixel-cache.ts";

const NATIVE_VIEW_WIDTH = 320;
const NATIVE_VIEW_HEIGHT = 240;

/** The native built-in font's cell is 6x7 view pixels. */
const TEXT_FONT = "7px monospace";

const { SPRITE, FACE, GLYPH, TEXT, CLIP, NO_CLIP } = LIFEBAR_OP;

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
  /** Told once about each sprite, face or glyph that could not be loaded. */
  onAssetError(message: string): void;
}

export interface LifebarPainter {
  /** Paints the lifebar over what the context shows; `matchKey` changes with the match, whose faces it keys. */
  paint(
    ctx: CanvasRenderingContext2D,
    lifebar: LifebarFrame,
    matchKey: string,
  ): Promise<void>;
}

/** An image of a cache: null once the asset failed (reported, not retried). */
type Cache = Map<number, CanvasImageSource | null>;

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
    cache.set(key, deps.bake(result.pixels, result.width, result.height));
    if (cache.get(key) === null) {
      deps.onAssetError(`Could not draw the lifebar ${what}`);
    }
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
  function loadMissing(ops: readonly LifebarOp[]): Promise<void>[] {
    const loads: Promise<void>[] = [];
    const missing: [number, number][] = [];
    for (const op of ops) {
      if (op[0] === SPRITE) {
        const key = spriteKey(op[1], op[2]);
        if (!sprites.has(key)) {
          sprites.set(key, null);
          missing.push([op[1], op[2]]);
        }
      } else if (op[0] === FACE) {
        if (!faces.has(op[1])) {
          faces.set(op[1], null);
          const portrait = op[1];
          loads.push(
            deps
              .lifebarFace(portrait)
              .then((result) =>
                store(faces, portrait, `portrait ${portrait}`, result),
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

  function drawImage(
    ctx: CanvasRenderingContext2D,
    image: CanvasImageSource | null | undefined,
    x: number,
    y: number,
    w: number,
    h: number,
    flip: number,
  ): void {
    if (image === null || image === undefined) return;
    if (flip === 0) {
      ctx.drawImage(image, x, y, w, h);
      return;
    }
    ctx.save();
    ctx.translate(x + w, y);
    ctx.scale(-1, 1);
    ctx.drawImage(image, 0, 0, w, h);
    ctx.restore();
  }

  function drawOps(
    ctx: CanvasRenderingContext2D,
    lifebar: LifebarFrame,
  ): boolean {
    let clipped = false;
    for (const op of lifebar.ops) {
      switch (op[0]) {
        case SPRITE:
          drawImage(
            ctx,
            sprites.get(spriteKey(op[1], op[2])),
            op[3],
            op[4],
            op[5],
            op[6],
            op[7],
          );
          break;
        case FACE:
          drawImage(ctx, faces.get(op[1]), op[2], op[3], op[4], op[5], op[6]);
          break;
        case GLYPH:
          drawImage(
            ctx,
            glyphs.get(glyphKey(op[1], op[2], op[3])),
            op[4],
            op[5],
            op[6],
            op[7],
            0,
          );
          break;
        case TEXT:
          ctx.fillText(lifebar.texts[op[1]], op[2], op[3]);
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
      }
    }
    return clipped;
  }

  return {
    async paint(ctx, lifebar, matchKey) {
      if (lifebar.sheet !== sheet) {
        sprites.clear();
        glyphs.clear();
        sheet = lifebar.sheet;
      }
      if (matchKey !== faceKey) {
        faces.clear();
        faceKey = matchKey;
      }
      await Promise.all(loadMissing(lifebar.ops));
      ctx.save();
      ctx.scale(
        view.width / NATIVE_VIEW_WIDTH,
        view.height / NATIVE_VIEW_HEIGHT,
      );
      ctx.imageSmoothingEnabled = false;
      ctx.font = TEXT_FONT;
      ctx.fillStyle = "#fff";
      ctx.textBaseline = "top";
      if (drawOps(ctx, lifebar)) ctx.restore();
      ctx.restore();
    },
  };
}
