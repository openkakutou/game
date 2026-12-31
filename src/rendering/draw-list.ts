// Paints a frame's draw list (the screenpack screens the game core lays out,
// see `native/internal/ui`) on a 2D canvas context. The core only names the
// files an op uses (images, fonts) and the portraits it shows: they are fetched
// through the core once, decoded asynchronously, and an op whose asset is not
// ready yet is skipped for that frame. The loop is allocation-light: caches
// are looked up without building keys, colors and font strings are cached.
import { dialoguePicture, packFile, portrait } from "../wasm/core-bridge.ts";
import type {
  DrawOp,
  FlowFrame,
  ImageOp,
  PackSource,
  PictureOp,
  PortraitOp,
  RectOp,
  TextOp,
} from "../wasm/core-types.ts";
import type { SpritePixelResult } from "../wasm/types.ts";

export interface DrawListDeps {
  packFile: typeof packFile;
  portrait: typeof portrait;
  dialoguePicture: typeof dialoguePicture;
  decodeImage(data: Uint8Array): Promise<ImageBitmap>;
  decodePixels(
    pixels: Uint8Array,
    width: number,
    height: number,
  ): Promise<ImageBitmap>;
  /** Registers a font under `family`, resolving once it can draw. */
  loadFont(family: string, data: Uint8Array): Promise<void>;
  createCanvas(width: number, height: number): HTMLCanvasElement;
  /** Told once about each asset that could not be loaded. */
  onAssetError(message: string): void;
}

export interface DrawListPainter {
  /** Paints the frame's ops over what the context shows. */
  paint(ctx: CanvasRenderingContext2D, frame: FlowFrame): void;
}

/** An asset's place in a cache: `value` is null while it loads, and for good when it failed (reported once). */
interface Slot<T> {
  value: T | null;
}

interface ImageAsset {
  bitmap: ImageBitmap;
  /** Copies of the bitmap multiplied by a color, by packed 8-bit color. */
  tinted: Map<number, HTMLCanvasElement>;
}

interface FontAsset {
  family: string;
  /** The CSS font of each size, built once. */
  css: Map<number, string>;
}

/** What one screenpack's files and portraits have been loaded as. */
interface PackAssets {
  /** By source, then path. */
  images: [Map<string, Slot<ImageAsset>>, Map<string, Slot<ImageAsset>>];
  fonts: [Map<string, Slot<FontAsset>>, Map<string, Slot<FontAsset>>];
  /** By roster index, for the small and the large portraits. */
  portraits: [Map<number, Slot<ImageAsset>>, Map<number, Slot<ImageAsset>>];
  /** The portraits of the character dialogues, by number. */
  pictures: Map<number, Slot<ImageAsset>>;
}

// shortcut: a flashing tint makes one copy per color it passes through; the
// copies of an image are dropped together past this many, until a tint
// animation needs something better.
const MAX_TINTED_COPIES = 64;

function newPackAssets(): PackAssets {
  return {
    images: [new Map(), new Map()],
    fonts: [new Map(), new Map()],
    portraits: [new Map(), new Map()],
    pictures: new Map(),
  };
}

function channel(value: number): number {
  return Math.round(Math.min(1, Math.max(0, value)) * 255);
}

function isWhite(op: { r: number; g: number; b: number }): boolean {
  return op.r >= 1 && op.g >= 1 && op.b >= 1;
}

function defaultDeps(): DrawListDeps {
  return {
    packFile,
    portrait,
    dialoguePicture,
    decodeImage: (data) => createImageBitmap(new Blob([data as BlobPart])),
    decodePixels: (pixels, width, height) =>
      createImageBitmap(
        new ImageData(
          new Uint8ClampedArray(
            pixels.buffer as ArrayBuffer,
            pixels.byteOffset,
            pixels.byteLength,
          ),
          width,
          height,
        ),
      ),
    async loadFont(family, data) {
      const face = new FontFace(family, data as BufferSource);
      await face.load();
      document.fonts.add(face);
    },
    createCanvas(width, height) {
      const canvas = document.createElement("canvas");
      canvas.width = width;
      canvas.height = height;
      return canvas;
    },
    onAssetError: (message) => console.warn(message),
  };
}

export function createDrawListPainter(
  deps: DrawListDeps = defaultDeps(),
): DrawListPainter {
  const packs = new Map<string, PackAssets>();
  const colors = new Map<number, string>();
  const glyphs = new Map<number, string>();
  const patterns = new WeakMap<object, CanvasPattern>();
  let generation = 0;
  let fontCount = 0;

  function assetsOf(pack: string): PackAssets {
    let assets = packs.get(pack);
    if (assets === undefined) {
      assets = newPackAssets();
      packs.set(pack, assets);
    }
    return assets;
  }

  function colorCss(r: number, g: number, b: number): string {
    const packed = (channel(r) << 16) | (channel(g) << 8) | channel(b);
    let css = colors.get(packed);
    if (css === undefined) {
      css = `rgb(${channel(r)}, ${channel(g)}, ${channel(b)})`;
      colors.set(packed, css);
    }
    return css;
  }

  function glyphText(code: number): string {
    let text = glyphs.get(code);
    if (text === undefined) {
      text = String.fromCodePoint(code);
      glyphs.set(code, text);
    }
    return text;
  }

  function fail(what: string, reason: string): void {
    deps.onAssetError(`${what}: ${reason}`);
  }

  function errorText(err: unknown): string {
    return err instanceof Error ? err.message : String(err);
  }

  async function loadImage(
    slot: Slot<ImageAsset>,
    source: PackSource,
    path: string,
  ): Promise<void> {
    const file = await deps.packFile(source, path);
    if (!file.ok) {
      fail(`screenpack image ${path}`, file.error);
      return;
    }
    try {
      slot.value = {
        bitmap: await deps.decodeImage(file.data),
        tinted: new Map(),
      };
    } catch (err: unknown) {
      fail(`screenpack image ${path}`, errorText(err));
    }
  }

  async function loadFontFile(
    slot: Slot<FontAsset>,
    source: PackSource,
    path: string,
  ): Promise<void> {
    const file = await deps.packFile(source, path);
    if (!file.ok) {
      fail(`screenpack font ${path}`, file.error);
      return;
    }
    fontCount++;
    const family = `screenpack-font-${fontCount}`;
    try {
      await deps.loadFont(family, file.data);
      slot.value = { family, css: new Map() };
    } catch (err: unknown) {
      fail(`screenpack font ${path}`, errorText(err));
    }
  }

  async function loadPixels(
    slot: Slot<ImageAsset>,
    what: string,
    asked: Promise<SpritePixelResult>,
  ): Promise<void> {
    const pixels = await asked;
    if (!pixels.ok) {
      fail(what, pixels.error);
      return;
    }
    try {
      const bitmap = await deps.decodePixels(
        pixels.pixels,
        pixels.width,
        pixels.height,
      );
      slot.value = { bitmap, tinted: new Map() };
    } catch (err: unknown) {
      fail(what, errorText(err));
    }
  }

  /** The asset of `key`, started loading when it is new. */
  function slotOf<K, T>(
    map: Map<K, Slot<T>>,
    key: K,
    start: (slot: Slot<T>) => Promise<void>,
  ): Slot<T> {
    let slot = map.get(key);
    if (slot === undefined) {
      slot = { value: null };
      map.set(key, slot);
      void start(slot);
    }
    return slot;
  }

  /** The bitmap itself for a white tint, else its copy multiplied by the color. */
  function tintedSource(
    asset: ImageAsset,
    op: { r: number; g: number; b: number },
  ): CanvasImageSource {
    if (isWhite(op)) return asset.bitmap;
    const packed = (channel(op.r) << 16) | (channel(op.g) << 8) | channel(op.b);
    let copy = asset.tinted.get(packed);
    if (copy === undefined) {
      if (asset.tinted.size >= MAX_TINTED_COPIES) asset.tinted.clear();
      copy = tintedCopy(asset.bitmap, op);
      asset.tinted.set(packed, copy);
    }
    return copy;
  }

  function tintedCopy(
    bitmap: ImageBitmap,
    op: { r: number; g: number; b: number },
  ): HTMLCanvasElement {
    const canvas = deps.createCanvas(bitmap.width, bitmap.height);
    const copy = canvas.getContext("2d");
    if (copy === null) return canvas;
    copy.drawImage(bitmap, 0, 0);
    copy.globalCompositeOperation = "multiply";
    copy.fillStyle = colorCss(op.r, op.g, op.b);
    copy.fillRect(0, 0, canvas.width, canvas.height);
    // The multiply fills the transparent pixels too: keep the image's own shape.
    copy.globalCompositeOperation = "destination-in";
    copy.drawImage(bitmap, 0, 0);
    return canvas;
  }

  function paintRect(ctx: CanvasRenderingContext2D, op: RectOp): void {
    ctx.globalAlpha = op.a;
    ctx.fillStyle = colorCss(op.r, op.g, op.b);
    if (op.radius <= 0) {
      ctx.fillRect(op.x, op.y, op.w, op.h);
      return;
    }
    ctx.beginPath();
    ctx.roundRect(op.x, op.y, op.w, op.h, op.radius);
    ctx.fill();
  }

  /**
   * Draws the (u0,v0)-(u1,v1) region of an asset's image on the op's box. A
   * region that runs backwards (u0 > u1, v0 > v1: a mirrored portrait) draws
   * the same pixels flipped, since `drawImage` would take the region as given.
   */
  function paintRegion(
    ctx: CanvasRenderingContext2D,
    op: ImageOp | PortraitOp | PictureOp,
    asset: ImageAsset,
  ): void {
    const source = tintedSource(asset, op);
    ctx.globalAlpha = op.a;
    const flipX = op.u0 > op.u1;
    const flipY = op.v0 > op.v1;
    if (!flipX && !flipY) {
      paintForward(
        ctx,
        source,
        asset.bitmap,
        op,
        op.x,
        op.y,
        op.u0,
        op.v0,
        op.u1,
        op.v1,
      );
      return;
    }
    ctx.save();
    ctx.translate(flipX ? op.x + op.w : op.x, flipY ? op.y + op.h : op.y);
    ctx.scale(flipX ? -1 : 1, flipY ? -1 : 1);
    paintForward(
      ctx,
      source,
      asset.bitmap,
      op,
      0,
      0,
      Math.min(op.u0, op.u1),
      Math.min(op.v0, op.v1),
      Math.max(op.u0, op.u1),
      Math.max(op.v0, op.v1),
    );
    ctx.restore();
  }

  /** A region that runs forwards, on the op's size from (x, y): drawn as is within the image, repeated through a cached pattern beyond it. */
  function paintForward(
    ctx: CanvasRenderingContext2D,
    source: CanvasImageSource,
    bitmap: ImageBitmap,
    box: { w: number; h: number },
    x: number,
    y: number,
    u0: number,
    v0: number,
    u1: number,
    v1: number,
  ): void {
    const width = bitmap.width;
    const height = bitmap.height;
    if (u0 >= 0 && v0 >= 0 && u1 <= 1 && v1 <= 1) {
      ctx.drawImage(
        source,
        u0 * width,
        v0 * height,
        (u1 - u0) * width,
        (v1 - v0) * height,
        x,
        y,
        box.w,
        box.h,
      );
      return;
    }
    let pattern = patterns.get(source);
    if (pattern === undefined) {
      // The pattern is made from a canvas copy, once per image (the cache below), and never from the
      // ImageBitmap itself: Chromium takes a 2D canvas off the graphics card for good when it fills a
      // pattern whose image is not a texture, and every WebGL canvas drawn on it afterwards is then
      // copied back to main memory each frame (about 10 ms a frame, backlog item 208).
      const tile = deps.createCanvas(width, height);
      tile.getContext("2d")?.drawImage(source, 0, 0);
      pattern = ctx.createPattern(tile, "repeat") ?? undefined;
      if (pattern === undefined) return;
      patterns.set(source, pattern);
    }
    // One tile of the image spans tileW x tileH on the box.
    const tileW = box.w / (u1 - u0);
    const tileH = box.h / (v1 - v0);
    ctx.save();
    ctx.translate(x - u0 * tileW, y - v0 * tileH);
    ctx.scale(tileW / width, tileH / height);
    ctx.fillStyle = pattern;
    ctx.fillRect(
      u0 * width,
      v0 * height,
      (u1 - u0) * width,
      (v1 - v0) * height,
    );
    ctx.restore();
  }

  function paintImage(
    ctx: CanvasRenderingContext2D,
    op: ImageOp,
    assets: PackAssets,
  ): void {
    const slot = slotOf(assets.images[op.source], op.path, (s) =>
      loadImage(s, op.source, op.path),
    );
    if (slot.value !== null) paintRegion(ctx, op, slot.value);
  }

  function paintPortrait(
    ctx: CanvasRenderingContext2D,
    op: PortraitOp,
    assets: PackAssets,
  ): void {
    const slot = slotOf(assets.portraits[op.large ? 1 : 0], op.character, (s) =>
      loadPixels(
        s,
        `portrait ${op.character}`,
        deps.portrait(op.character, op.large),
      ),
    );
    if (slot.value !== null) paintRegion(ctx, op, slot.value);
  }

  function paintPicture(
    ctx: CanvasRenderingContext2D,
    op: PictureOp,
    assets: PackAssets,
  ): void {
    const slot = slotOf(assets.pictures, op.number, (s) =>
      loadPixels(
        s,
        `dialogue picture ${op.number}`,
        deps.dialoguePicture(op.number),
      ),
    );
    if (slot.value !== null) paintRegion(ctx, op, slot.value);
  }

  function fontCss(font: FontAsset, px: number): string {
    let css = font.css.get(px);
    if (css === undefined) {
      css = `${px}px "${font.family}"`;
      font.css.set(px, css);
    }
    return css;
  }

  function paintText(
    ctx: CanvasRenderingContext2D,
    op: TextOp,
    assets: PackAssets,
    pairs: readonly number[],
  ): void {
    if (op.fontPath === "") return;
    const slot = slotOf(assets.fonts[op.source], op.fontPath, (s) =>
      loadFontFile(s, op.source, op.fontPath),
    );
    if (slot.value === null) return;
    ctx.globalAlpha = op.a;
    ctx.fillStyle = colorCss(op.r, op.g, op.b);
    ctx.font = fontCss(slot.value, op.px);
    for (let i = op.first; i < op.first + op.n; i++) {
      ctx.fillText(glyphText(pairs[2 * i]), op.x + pairs[2 * i + 1], op.y);
    }
  }

  /** Frees the pictures of a dialogue that is over: a number never comes back. */
  function releasePictures(assets: PackAssets, frame: FlowFrame): void {
    if (assets.pictures.size === 0) return;
    if (frame.ops.some((op) => op.kind === "picture")) return;
    for (const slot of assets.pictures.values()) slot.value?.bitmap.close();
    assets.pictures.clear();
  }

  function paintOp(
    ctx: CanvasRenderingContext2D,
    op: DrawOp,
    assets: PackAssets,
    pairs: readonly number[],
  ): void {
    if (op.kind === "rect") paintRect(ctx, op);
    else if (op.kind === "image") paintImage(ctx, op, assets);
    else if (op.kind === "text") paintText(ctx, op, assets, pairs);
    else if (op.kind === "picture") paintPicture(ctx, op, assets);
    else paintPortrait(ctx, op, assets);
  }

  return {
    paint(ctx, frame) {
      if (frame.appearanceGen !== generation) {
        generation = frame.appearanceGen;
        packs.clear();
      }
      const assets = assetsOf(frame.pack);
      releasePictures(assets, frame);
      ctx.textBaseline = "alphabetic";
      ctx.textAlign = "left"; // the loading indicator leaves its label centred
      for (const op of frame.ops) {
        if (op.a > 0) paintOp(ctx, op, assets, frame.glyphs);
      }
      ctx.globalAlpha = 1;
    },
  };
}
