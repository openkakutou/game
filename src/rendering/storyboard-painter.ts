// Paints the storyboard the core plays (the frame's `storyboard` ops, see
// `native/internal/core/storyboard.go`) on the canvas, scaled from the
// storyboard's own view (320x240 unless it says otherwise) to the canvas like
// the lifebar. The core only places things: each sprite of the storyboard's
// sheet is decoded by the core (`storyboardSprite`), baked once into an image
// and cached for the storyboard; one that the core cannot give is remembered,
// reported once and skipped, never asked for again.
import { storyboardSprite as defaultStoryboardSprite } from "../wasm/core-bridge.ts";
import { STORYBOARD_BLEND, STORYBOARD_OP } from "../wasm/core-types.ts";
import type { StoryboardFrame } from "../wasm/core-types.ts";
import type { SpritePixelResult } from "../wasm/types.ts";
import { defaultBake } from "./lifebar-painter.ts";

const { RECT, SPRITE } = STORYBOARD_OP;

export interface StoryboardPainterDeps {
  storyboardSprite(group: number, image: number): Promise<SpritePixelResult>;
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
    bake: defaultBake,
    onAssetError: (message) => console.warn(message),
  };
}

// A sprite is group and image (16 bits each): a numeric key keeps the
// per-frame lookups free of string building.
function spriteKey(group: number, image: number): number {
  return group * 65536 + image;
}

export function createStoryboardPainter(
  view: { width: number; height: number },
  deps: StoryboardPainterDeps = defaultDeps(),
): StoryboardPainter {
  // An image per sprite of the storyboard `storyboardId`: null once it failed.
  const sprites = new Map<number, CanvasImageSource | null>();
  let storyboardId: number | null = null;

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
      if (op[0] !== SPRITE) continue;
      const key = spriteKey(op[1], op[2]);
      if (sprites.has(key)) continue;
      sprites.set(key, null);
      loads.push(load(op[1], op[2]));
    }
    return loads;
  }

  function fillRect(
    ctx: CanvasRenderingContext2D,
    op: readonly number[],
  ): void {
    ctx.fillStyle = `rgb(${op[5]},${op[6]},${op[7]})`;
    ctx.globalAlpha = op[8];
    ctx.fillRect(op[1], op[2], op[3], op[4]);
    ctx.globalAlpha = 1;
  }

  function drawSprite(
    ctx: CanvasRenderingContext2D,
    op: readonly number[],
  ): void {
    const image = sprites.get(spriteKey(op[1], op[2]));
    if (image === null || image === undefined) return;
    // shortcut: a canvas has no subtractive blend, so a subtractive sprite is
    // not drawn; upgrade by baking its darkening into a second image.
    if (op[9] === STORYBOARD_BLEND.SUBTRACT) return;
    const [x, y, w, h] = [op[3], op[4], op[5], op[6]];
    ctx.globalAlpha = op[10];
    if (op[9] === STORYBOARD_BLEND.ADD)
      ctx.globalCompositeOperation = "lighter";
    if (op[7] === 0 && op[8] === 0) {
      ctx.drawImage(image, x, y, w, h);
    } else {
      ctx.save();
      ctx.translate(x + (op[7] === 1 ? w : 0), y + (op[8] === 1 ? h : 0));
      ctx.scale(op[7] === 1 ? -1 : 1, op[8] === 1 ? -1 : 1);
      ctx.drawImage(image, 0, 0, w, h);
      ctx.restore();
    }
    if (op[9] === STORYBOARD_BLEND.ADD) {
      ctx.globalCompositeOperation = "source-over";
    }
    ctx.globalAlpha = 1;
  }

  return {
    async paint(ctx, frame) {
      if (frame.id !== storyboardId) {
        sprites.clear();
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
        else drawSprite(ctx, op);
      }
      ctx.restore();
    },
  };
}
