import { beforeEach, describe, expect, it, vi } from "vitest";
import type {
  DrawOp,
  FlowFrame,
  ImageOp,
  PortraitOp,
  RectOp,
  TextOp,
} from "../wasm/core-types.ts";
import { type DrawListDeps, createDrawListPainter } from "./draw-list.ts";

interface Drawn {
  name: string;
  args: unknown[];
  alpha: number;
  fillStyle: unknown;
}

/** A 2D context that records what is drawn, with the alpha and fill style in force at that moment. */
class FakeContext {
  drawn: Drawn[] = [];
  globalAlpha = 1;
  fillStyle: unknown = "#000";
  font = "";
  textBaseline = "";
  textAlign = "";
  globalCompositeOperation = "source-over";
  patterns: { image: unknown; repetition: string }[] = [];

  private record(name: string, args: unknown[]): void {
    this.drawn.push({
      name,
      args,
      alpha: this.globalAlpha,
      fillStyle: this.fillStyle,
    });
  }
  save(): void {
    this.record("save", []);
  }
  restore(): void {
    this.record("restore", []);
  }
  translate(...args: number[]): void {
    this.record("translate", args);
  }
  scale(...args: number[]): void {
    this.record("scale", args);
  }
  beginPath(): void {
    this.record("beginPath", []);
  }
  fill(): void {
    this.record("fill", []);
  }
  roundRect(...args: number[]): void {
    this.record("roundRect", args);
  }
  fillRect(...args: number[]): void {
    this.record("fillRect", args);
  }
  drawImage(...args: unknown[]): void {
    this.record("drawImage", args);
  }
  fillText(...args: unknown[]): void {
    this.record("fillText", args);
  }
  createPattern(image: unknown, repetition: string): unknown {
    this.patterns.push({ image, repetition });
    return { pattern: this.patterns.length };
  }
  calls(name: string): Drawn[] {
    return this.drawn.filter((d) => d.name === name);
  }
}

const asContext = (ctx: FakeContext) =>
  ctx as unknown as CanvasRenderingContext2D;

interface FakeBitmap {
  id: string;
  width: number;
  height: number;
}

function bitmap(id: string, width: number, height: number): FakeBitmap {
  return { id, width, height };
}

const base = { r: 1, g: 1, b: 1, a: 1 };

function rect(overrides: Partial<RectOp> = {}): RectOp {
  return {
    kind: "rect",
    x: 10,
    y: 20,
    w: 30,
    h: 40,
    ...base,
    radius: 0,
    ...overrides,
  };
}

function image(overrides: Partial<ImageOp> = {}): ImageOp {
  return {
    kind: "image",
    x: 10,
    y: 20,
    w: 128,
    h: 64,
    ...base,
    u0: 0,
    v0: 0,
    u1: 1,
    v1: 1,
    source: 0,
    path: "images/logo.png",
    ...overrides,
  };
}

function text(overrides: Partial<TextOp> = {}): TextOp {
  return {
    kind: "text",
    x: 100,
    y: 50,
    ...base,
    source: 0,
    fontPath: "fonts/a.ttf",
    px: 20,
    first: 0,
    n: 2,
    ...overrides,
  };
}

function portraitOp(overrides: Partial<PortraitOp> = {}): PortraitOp {
  return {
    kind: "portrait",
    x: 5,
    y: 6,
    w: 40,
    h: 40,
    ...base,
    u0: 0,
    v0: 0,
    u1: 1,
    v1: 1,
    character: 3,
    large: false,
    ...overrides,
  };
}

function frameOf(ops: DrawOp[], overrides: Partial<FlowFrame> = {}): FlowFrame {
  return {
    screen: "title",
    pack: "default",
    appearanceGen: 0,
    audio: { master: 100, music: 100, effects: 100 },
    ops,
    glyphs: [72, 0, 105, 12.5],
    match: null,
    defs: null,
    banner: "",
    lifebar: null,
    storyboard: null,
    cues: [],
    saves: [],
    ...overrides,
  };
}

/** Lets every pending promise of the painter settle. */
async function settle(): Promise<void> {
  for (let i = 0; i < 10; i++) await Promise.resolve();
}

interface Harness {
  deps: {
    [K in keyof DrawListDeps]: ReturnType<typeof vi.fn> & DrawListDeps[K];
  };
  tintCanvases: {
    ctx: FakeContext;
    width: number;
    height: number;
    canvas: unknown;
  }[];
}

function harness(bitmaps: Record<string, FakeBitmap> = {}): Harness {
  const tintCanvases: Harness["tintCanvases"] = [];
  const deps = {
    packFile: vi.fn(async (_source: number, path: string) => ({
      ok: true as const,
      data: new TextEncoder().encode(path),
    })),
    portrait: vi.fn(async () => ({
      ok: true as const,
      pixels: new Uint8Array(4),
      width: 1,
      height: 1,
    })),
    dialoguePicture: vi.fn(async () => ({
      ok: true as const,
      pixels: new Uint8Array(4),
      width: 1,
      height: 1,
    })),
    decodeImage: vi.fn(async (data: Uint8Array) => {
      const path = new TextDecoder().decode(data);
      return (bitmaps[path] ?? bitmap(path, 128, 64)) as unknown as ImageBitmap;
    }),
    decodePixels: vi.fn(async () => bitmap("portrait", 1, 1) as never),
    loadFont: vi.fn(async () => {}),
    createCanvas: vi.fn((width: number, height: number) => {
      const ctx = new FakeContext();
      const canvas = {
        width,
        height,
        getContext: () => ctx,
      };
      tintCanvases.push({ ctx, width, height, canvas });
      return canvas as unknown as HTMLCanvasElement;
    }),
    onAssetError: vi.fn(),
  } as unknown as Harness["deps"];
  return { deps, tintCanvases };
}

let ctx: FakeContext;
beforeEach(() => {
  ctx = new FakeContext();
});

describe("rect ops", () => {
  it("fills a plain rect with its color and alpha", () => {
    const painter = createDrawListPainter(harness().deps);

    painter.paint(
      asContext(ctx),
      frameOf([rect({ r: 1, g: 0.36078432, b: 0.21960784, a: 0.5 })]),
    );

    const fill = ctx.calls("fillRect");
    expect(fill).toHaveLength(1);
    expect(fill[0].args).toEqual([10, 20, 30, 40]);
    expect(fill[0].fillStyle).toBe("rgb(255, 92, 56)");
    expect(fill[0].alpha).toBe(0.5);
  });

  it("rounds the corners of a rect that has a radius", () => {
    const painter = createDrawListPainter(harness().deps);

    painter.paint(asContext(ctx), frameOf([rect({ radius: 4.8 })]));

    expect(ctx.calls("roundRect")[0].args).toEqual([10, 20, 30, 40, 4.8]);
    expect(ctx.calls("fill")).toHaveLength(1);
    expect(ctx.calls("fillRect")).toHaveLength(0);
  });

  it("draws nothing for a fully transparent rect", () => {
    const painter = createDrawListPainter(harness().deps);

    painter.paint(asContext(ctx), frameOf([rect({ a: 0 })]));

    expect(ctx.calls("fillRect")).toHaveLength(0);
  });
});

describe("image ops", () => {
  it("skips an image that is not decoded yet, asks for it once and draws it when ready", async () => {
    const { deps } = harness({ "images/logo.png": bitmap("logo", 128, 64) });
    const painter = createDrawListPainter(deps);
    const logo = frameOf([image({ source: 1, v1: 0.5 })]);

    painter.paint(asContext(ctx), logo);
    painter.paint(asContext(ctx), logo);
    expect(ctx.calls("drawImage")).toHaveLength(0);
    expect(deps.packFile).toHaveBeenCalledTimes(1);
    expect(deps.packFile).toHaveBeenCalledWith(1, "images/logo.png");

    await settle();
    painter.paint(asContext(ctx), logo);

    const drawn = ctx.calls("drawImage");
    expect(drawn).toHaveLength(1);
    // The top half of the 128x64 bitmap, stretched on the op's box.
    expect(drawn[0].args.slice(1)).toEqual([0, 0, 128, 32, 10, 20, 128, 64]);
    expect(deps.packFile).toHaveBeenCalledTimes(1);
  });

  it("draws the same file of another source as another image", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);

    painter.paint(
      asContext(ctx),
      frameOf([image({ source: 0 }), image({ source: 1 })]),
    );

    expect(deps.packFile.mock.calls).toEqual([
      [0, "images/logo.png"],
      [1, "images/logo.png"],
    ]);
  });

  it("mirrors an image whose region runs backwards, drawing the same pixels from the other side", async () => {
    const { deps } = harness({ "images/logo.png": bitmap("logo", 128, 64) });
    const painter = createDrawListPainter(deps);
    const mirrored = frameOf([image({ u0: 1, u1: 0, v0: 0, v1: 0.5 })]);
    painter.paint(asContext(ctx), mirrored);
    await settle();

    painter.paint(asContext(ctx), mirrored);

    expect(
      ctx.drawn.map((d) => [
        d.name,
        ...(d.name === "drawImage" ? d.args.slice(1) : d.args),
      ]),
    ).toEqual([
      ["save"],
      ["translate", 10 + 128, 20],
      ["scale", -1, 1],
      ["drawImage", 0, 0, 128, 32, 0, 0, 128, 64],
      ["restore"],
    ]);
  });

  it("flips an image whose region runs upside down", async () => {
    const { deps } = harness({ "images/logo.png": bitmap("logo", 128, 64) });
    const painter = createDrawListPainter(deps);
    const flipped = frameOf([image({ v0: 1, v1: 0 })]);
    painter.paint(asContext(ctx), flipped);
    await settle();

    painter.paint(asContext(ctx), flipped);

    expect(ctx.calls("translate")[0].args).toEqual([10, 20 + 64]);
    expect(ctx.calls("scale")[0].args).toEqual([1, -1]);
    expect(ctx.calls("drawImage")[0].args.slice(1)).toEqual([
      0, 0, 128, 64, 0, 0, 128, 64,
    ]);
  });

  it("mirrors a portrait the same way", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);
    const op = frameOf([portraitOp({ u0: 1, u1: 0 })]);
    painter.paint(asContext(ctx), op);
    await settle();

    painter.paint(asContext(ctx), op);

    expect(ctx.calls("scale")[0].args).toEqual([-1, 1]);
    expect(ctx.calls("translate")[0].args).toEqual([5 + 40, 6]);
  });

  it("repeats an image whose region goes beyond 1 through one cached pattern", async () => {
    const { deps } = harness({ "images/grid.png": bitmap("grid", 64, 32) });
    const painter = createDrawListPainter(deps);
    const grid = frameOf([
      image({
        path: "images/grid.png",
        x: 0,
        y: 0,
        w: 300,
        h: 100,
        u1: 3,
        v1: 2,
      }),
    ]);
    painter.paint(asContext(ctx), grid);
    await settle();

    painter.paint(asContext(ctx), grid);
    painter.paint(asContext(ctx), grid);

    expect(ctx.patterns).toHaveLength(1);
    expect(ctx.patterns[0].repetition).toBe("repeat");
    const fills = ctx.calls("fillRect");
    expect(fills).toHaveLength(2);
    // 3 tiles across 300 px and 2 down 100 px: a tile is 100x50 for a 64x32 bitmap.
    expect(ctx.calls("translate")[0].args).toEqual([0, 0]);
    expect(ctx.calls("scale")[0].args).toEqual([100 / 64, 50 / 32]);
    expect(fills[0].args).toEqual([0, 0, 192, 64]);
    expect(ctx.calls("drawImage")).toHaveLength(0);
  });

  it("makes the pattern from a canvas copy of the image, once, not from the bitmap", async () => {
    const grid64 = bitmap("grid", 64, 32);
    const { deps, tintCanvases } = harness({ "images/grid.png": grid64 });
    const painter = createDrawListPainter(deps);
    const grid = frameOf([
      image({ path: "images/grid.png", w: 300, h: 100, u1: 3, v1: 2 }),
    ]);
    painter.paint(asContext(ctx), grid);
    await settle();

    painter.paint(asContext(ctx), grid);
    painter.paint(asContext(ctx), grid);

    // Chromium takes a 2D canvas off the graphics card for good when it fills a pattern made from an
    // ImageBitmap, which makes every WebGL canvas drawn on it afterwards a read-back (backlog item 208).
    expect(ctx.patterns).toHaveLength(1);
    expect(ctx.patterns[0].image).not.toBe(grid64);
    expect(deps.createCanvas).toHaveBeenCalledTimes(1);
    expect(deps.createCanvas).toHaveBeenCalledWith(64, 32);
    const tile = tintCanvases[0];
    expect(ctx.patterns[0].image).toBe(tile.canvas);
    expect(tile.ctx.calls("drawImage")[0].args).toEqual([grid64, 0, 0]);
  });

  it("starts the pattern at the region's own corner", async () => {
    const { deps } = harness({ "images/grid.png": bitmap("grid", 64, 32) });
    const painter = createDrawListPainter(deps);
    const grid = frameOf([
      image({
        path: "images/grid.png",
        x: 10,
        y: 20,
        w: 100,
        h: 50,
        u0: 0.5,
        v0: 0.5,
        u1: 1.5,
        v1: 1.5,
      }),
    ]);
    painter.paint(asContext(ctx), grid);
    await settle();

    painter.paint(asContext(ctx), grid);

    // One tile is 100x50; the region begins half a tile in.
    expect(ctx.calls("translate")[0].args).toEqual([10 - 50, 20 - 25]);
    expect(ctx.calls("fillRect")[0].args).toEqual([32, 16, 64, 32]);
  });

  it("draws a white tint as is and a coloured one from a tinted copy made once per color", async () => {
    const { deps, tintCanvases } = harness({
      "images/logo.png": bitmap("logo", 128, 64),
    });
    const painter = createDrawListPainter(deps);
    const plain = frameOf([image()]);
    const orange = frameOf([image({ r: 1, g: 0.5, b: 0.25, a: 0.5 })]);
    painter.paint(asContext(ctx), plain);
    await settle();

    painter.paint(asContext(ctx), plain);
    expect(deps.createCanvas).not.toHaveBeenCalled();
    const asIs = ctx.calls("drawImage")[0].args[0] as FakeBitmap;
    expect(asIs.id).toBe("logo");

    painter.paint(asContext(ctx), orange);
    painter.paint(asContext(ctx), orange);
    expect(deps.createCanvas).toHaveBeenCalledTimes(1);
    expect(deps.createCanvas).toHaveBeenCalledWith(128, 64);
    const tinted = ctx.calls("drawImage").slice(1);
    expect(tinted).toHaveLength(2);
    expect(tinted[0].args[0]).toBe(tinted[1].args[0]);
    expect(tinted[0].args[0]).not.toBe(asIs);
    expect(tinted[0].alpha).toBe(0.5);
    const copy = tintCanvases[0].ctx;
    expect(copy.calls("fillRect")[0].fillStyle).toBe("rgb(255, 128, 64)");
    expect(copy.calls("drawImage")).toHaveLength(2); // the image, then its shape as a mask

    painter.paint(
      asContext(ctx),
      frameOf([image({ r: 0.2, g: 0.5, b: 0.25 })]),
    );
    expect(deps.createCanvas).toHaveBeenCalledTimes(2);
  });

  it("reports an image the core cannot read once and never asks for it again", async () => {
    const { deps } = harness();
    deps.packFile.mockResolvedValue({ ok: false, error: "no such file" });
    const painter = createDrawListPainter(deps);
    const logo = frameOf([image()]);

    painter.paint(asContext(ctx), logo);
    await settle();
    painter.paint(asContext(ctx), logo);
    await settle();
    painter.paint(asContext(ctx), logo);

    expect(deps.packFile).toHaveBeenCalledTimes(1);
    expect(deps.onAssetError).toHaveBeenCalledTimes(1);
    expect(deps.onAssetError.mock.calls[0][0]).toContain("images/logo.png");
    expect(deps.onAssetError.mock.calls[0][0]).toContain("no such file");
    expect(ctx.calls("drawImage")).toHaveLength(0);
  });

  it("reports an image that cannot be decoded", async () => {
    const { deps } = harness();
    deps.decodeImage.mockRejectedValue(new Error("bad png"));
    const painter = createDrawListPainter(deps);

    painter.paint(asContext(ctx), frameOf([image()]));
    await settle();

    expect(deps.onAssetError.mock.calls[0][0]).toContain("bad png");
  });
});

describe("caches by screenpack", () => {
  it("loads the same path of two screenpacks as two images, and each again when its pack comes back", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);
    const logo = [image()];

    painter.paint(asContext(ctx), frameOf(logo, { pack: "a" }));
    painter.paint(asContext(ctx), frameOf(logo, { pack: "b" }));
    await settle();
    painter.paint(asContext(ctx), frameOf(logo, { pack: "a" }));
    painter.paint(asContext(ctx), frameOf(logo, { pack: "b" }));

    expect(deps.packFile).toHaveBeenCalledTimes(2);
    expect(ctx.calls("drawImage")).toHaveLength(2);
  });

  it("loads the font of a pack again once the appearance changed", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);
    const hi = [text()];
    painter.paint(asContext(ctx), frameOf(hi, { appearanceGen: 0 }));
    await settle();

    painter.paint(asContext(ctx), frameOf(hi, { appearanceGen: 1 }));
    await settle();
    painter.paint(asContext(ctx), frameOf(hi, { appearanceGen: 1 }));

    expect(deps.loadFont).toHaveBeenCalledTimes(2);
    expect(ctx.calls("fillText")).toHaveLength(2);
  });
});

describe("text ops", () => {
  it("draws each glyph from its left edge, whatever alignment another painter left on the context", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);
    ctx.textAlign = "center"; // the loading indicator centres its label and leaves it so
    painter.paint(asContext(ctx), frameOf([text()]));
    await settle();
    painter.paint(asContext(ctx), frameOf([text()]));

    expect(ctx.calls("fillText").length).toBeGreaterThan(0);
    expect(ctx.textAlign).toBe("left");
  });

  it("skips a text whose font is not loaded, loads the font once, then draws each glyph at its pen offset", async () => {
    const { deps } = harness();
    let finishLoading: () => void = () => {};
    deps.loadFont.mockReturnValue(
      new Promise<void>((resolve) => {
        finishLoading = resolve;
      }),
    );
    const painter = createDrawListPainter(deps);
    const hi = frameOf([text({ r: 0.5, g: 0.25, b: 0, a: 0.75 })]);

    painter.paint(asContext(ctx), hi);
    await settle();
    painter.paint(asContext(ctx), hi);
    expect(ctx.calls("fillText")).toHaveLength(0);
    expect(deps.packFile).toHaveBeenCalledTimes(1);
    expect(deps.packFile).toHaveBeenCalledWith(0, "fonts/a.ttf");
    expect(deps.loadFont).toHaveBeenCalledTimes(1);

    finishLoading();
    await settle();
    painter.paint(asContext(ctx), hi);

    const drawn = ctx.calls("fillText");
    expect(drawn.map((d) => d.args)).toEqual([
      ["H", 100, 50],
      ["i", 112.5, 50],
    ]);
    expect(drawn[0].fillStyle).toBe("rgb(128, 64, 0)");
    expect(drawn[0].alpha).toBe(0.75);
    expect(deps.loadFont).toHaveBeenCalledTimes(1);
    expect(ctx.font).toMatch(/^20px /);
    expect(ctx.font).toContain(deps.loadFont.mock.calls[0][0]);
  });

  it("gives the loaded font the bytes the core returned", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);

    painter.paint(asContext(ctx), frameOf([text()]));
    await settle();

    const [, bytes] = deps.loadFont.mock.calls[0];
    expect(new TextDecoder().decode(bytes as Uint8Array)).toBe("fonts/a.ttf");
  });

  it("draws only the glyphs of its own range", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);
    const range = frameOf([text({ first: 1, n: 1 })], {
      glyphs: [72, 0, 105, 12.5, 33, 20],
    });
    painter.paint(asContext(ctx), range);
    await settle();

    painter.paint(asContext(ctx), range);

    expect(ctx.calls("fillText").map((d) => d.args)).toEqual([
      ["i", 112.5, 50],
    ]);
  });

  it("draws nothing, and loads nothing, for a text whose pack has no font", () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);

    painter.paint(asContext(ctx), frameOf([text({ fontPath: "" })]));

    expect(deps.packFile).not.toHaveBeenCalled();
    expect(ctx.calls("fillText")).toHaveLength(0);
  });

  it("reports a font file the core cannot read once and never asks for it again", async () => {
    const { deps } = harness();
    deps.packFile.mockResolvedValue({ ok: false, error: "no such font" });
    const painter = createDrawListPainter(deps);
    const hi = frameOf([text()]);

    painter.paint(asContext(ctx), hi);
    await settle();
    painter.paint(asContext(ctx), hi);

    expect(deps.packFile).toHaveBeenCalledTimes(1);
    expect(deps.loadFont).not.toHaveBeenCalled();
    expect(deps.onAssetError).toHaveBeenCalledTimes(1);
    expect(deps.onAssetError.mock.calls[0][0]).toContain("fonts/a.ttf");
    expect(deps.onAssetError.mock.calls[0][0]).toContain("no such font");
  });

  it("reports a font that fails to load once and never retries it", async () => {
    const { deps } = harness();
    deps.loadFont.mockRejectedValue(new Error("bad font"));
    const painter = createDrawListPainter(deps);
    const hi = frameOf([text()]);

    painter.paint(asContext(ctx), hi);
    await settle();
    painter.paint(asContext(ctx), hi);

    expect(deps.onAssetError).toHaveBeenCalledTimes(1);
    expect(deps.packFile).toHaveBeenCalledTimes(1);
    expect(ctx.calls("fillText")).toHaveLength(0);
  });
});

describe("portrait ops", () => {
  it("asks the core for the portrait once, then draws its bitmap", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);
    const op = frameOf([portraitOp({ character: 3, large: true })]);

    painter.paint(asContext(ctx), op);
    painter.paint(asContext(ctx), op);
    expect(ctx.calls("drawImage")).toHaveLength(0);
    expect(deps.portrait).toHaveBeenCalledTimes(1);
    expect(deps.portrait).toHaveBeenCalledWith(3, true);

    await settle();
    painter.paint(asContext(ctx), op);

    const drawn = ctx.calls("drawImage");
    expect(drawn).toHaveLength(1);
    expect(drawn[0].args.slice(1)).toEqual([0, 0, 1, 1, 5, 6, 40, 40]);
  });

  it("asks for a picture of a dialogue once by its number and mirrors it", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);
    const box = portraitOp({ u0: 1, u1: 0 });
    const op = frameOf([{ ...box, kind: "picture", number: 7 }]);

    painter.paint(asContext(ctx), op);
    await settle();
    painter.paint(asContext(ctx), op);

    expect(deps.dialoguePicture.mock.calls).toEqual([[7]]);
    expect(deps.portrait).not.toHaveBeenCalled();
    expect(ctx.calls("scale")[0].args).toEqual([-1, 1]);
    expect(ctx.calls("drawImage")).toHaveLength(1);

    const [[shown]] = ctx.calls("drawImage").map((d) => d.args);
    const close = vi.fn();
    Object.assign(shown as object, { close });
    painter.paint(asContext(ctx), frameOf([]));
    painter.paint(asContext(ctx), frameOf([]));
    expect(close).toHaveBeenCalledTimes(1);
  });

  it("keeps the large and the small portrait of a character apart", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);

    painter.paint(
      asContext(ctx),
      frameOf([portraitOp({ large: false }), portraitOp({ large: true })]),
    );

    expect(deps.portrait.mock.calls).toEqual([
      [3, false],
      [3, true],
    ]);
  });

  it("forgets the portraits and the images when the appearance changes", async () => {
    const { deps } = harness();
    const painter = createDrawListPainter(deps);
    const ops = [portraitOp(), image()];
    painter.paint(asContext(ctx), frameOf(ops, { appearanceGen: 0 }));
    await settle();

    painter.paint(asContext(ctx), frameOf(ops, { appearanceGen: 1 }));

    expect(deps.portrait).toHaveBeenCalledTimes(2);
    expect(deps.packFile).toHaveBeenCalledTimes(2);
    expect(ctx.calls("drawImage")).toHaveLength(0);
  });

  it("reports a portrait whose pixels cannot be decoded once and never asks again", async () => {
    const { deps } = harness();
    deps.decodePixels.mockRejectedValue(new Error("bad pixels"));
    const painter = createDrawListPainter(deps);
    const op = frameOf([portraitOp()]);

    painter.paint(asContext(ctx), op);
    await settle();
    painter.paint(asContext(ctx), op);

    expect(deps.portrait).toHaveBeenCalledTimes(1);
    expect(deps.onAssetError).toHaveBeenCalledTimes(1);
    expect(deps.onAssetError.mock.calls[0][0]).toContain("bad pixels");
    expect(ctx.calls("drawImage")).toHaveLength(0);
  });

  it("reports a portrait the core has none of, once", async () => {
    const { deps } = harness();
    deps.portrait.mockResolvedValue({ ok: false, error: "no sprite" });
    const painter = createDrawListPainter(deps);
    const op = frameOf([portraitOp()]);

    painter.paint(asContext(ctx), op);
    await settle();
    painter.paint(asContext(ctx), op);

    expect(deps.portrait).toHaveBeenCalledTimes(1);
    expect(deps.onAssetError).toHaveBeenCalledTimes(1);
    expect(ctx.calls("drawImage")).toHaveLength(0);
  });
});
