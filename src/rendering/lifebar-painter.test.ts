import { describe, expect, it, vi } from "vitest";
import type { LifebarFrame } from "../wasm/core-types.ts";
import type { SpritePixelResult } from "../wasm/types.ts";
import {
  type LifebarPainterDeps,
  createLifebarPainter,
} from "./lifebar-painter.ts";

/** A baked image the fake canvas "draws": it carries the first byte of the pixels it was baked from. */
interface Baked {
  marker: number;
  width: number;
  height: number;
}

type Call = [string, ...unknown[]];

/** A context that records the calls and property sets the painter makes, in order. */
function fakeContext(): { ctx: CanvasRenderingContext2D; calls: Call[] } {
  const calls: Call[] = [];
  const record =
    (name: string) =>
    (...args: unknown[]) => {
      calls.push([name, ...args]);
    };
  const ctx = {
    save: record("save"),
    restore: record("restore"),
    scale: record("scale"),
    translate: record("translate"),
    transform: record("transform"),
    setTransform: record("setTransform"),
    fillRect: record("fillRect"),
    set globalCompositeOperation(value: string) {
      calls.push(["globalCompositeOperation", value]);
    },
    set globalAlpha(value: number) {
      calls.push(["globalAlpha", value]);
    },
    beginPath: record("beginPath"),
    rect: record("rect"),
    clip: record("clip"),
    drawImage: record("drawImage"),
    fillText: record("fillText"),
    set fillStyle(value: string) {
      calls.push(["fillStyle", value]);
    },
    set font(value: string) {
      calls.push(["font", value]);
    },
    set textBaseline(value: string) {
      calls.push(["textBaseline", value]);
    },
    set imageSmoothingEnabled(value: boolean) {
      calls.push(["imageSmoothingEnabled", value]);
    },
  } as unknown as CanvasRenderingContext2D;
  return { ctx, calls };
}

function pixelsOf(marker: number): SpritePixelResult {
  return {
    ok: true,
    pixels: new Uint8Array([marker, 0, 0, 255]),
    width: 1,
    height: 1,
  };
}

function makeDeps(overrides: Partial<LifebarPainterDeps> = {}): {
  deps: LifebarPainterDeps;
  errors: string[];
  resolveSprites: ReturnType<typeof vi.fn>;
  lifebarFace: ReturnType<typeof vi.fn>;
  lifebarGlyph: ReturnType<typeof vi.fn>;
} {
  const errors: string[] = [];
  const resolveSprites = vi.fn(
    async (_sheet: string, refs: readonly (readonly [number, number])[]) =>
      refs.map(([group, image]) => pixelsOf(group * 10 + image)),
  );
  const lifebarFace = vi.fn(async (portrait: number) =>
    pixelsOf(100 + portrait),
  );
  const lifebarGlyph = vi.fn(
    async (_font: number, _bank: number, codepoint: number) =>
      pixelsOf(codepoint),
  );
  const deps: LifebarPainterDeps = {
    resolveSprites,
    lifebarFace,
    lifebarGlyph,
    bake: (pixels, width, height): CanvasImageSource =>
      ({ marker: pixels[0], width, height }) as unknown as CanvasImageSource,
    onAssetError: (message) => errors.push(message),
    ...overrides,
  };
  return { deps, errors, resolveSprites, lifebarFace, lifebarGlyph };
}

function lifebar(overrides: Partial<LifebarFrame> = {}): LifebarFrame {
  return {
    sheet: "lifebars/default/fight.sff",
    calls: false,
    faces: new Array(16).fill(0),
    layers: [],
    owners: [],
    ops: [],
    texts: [],
    ...overrides,
  };
}

const view = { width: 960, height: 720 };

function drawn(calls: Call[]): Call[] {
  return calls.filter(([name]) => name === "drawImage");
}

function markerOf(call: Call): number {
  return (call[1] as Baked).marker;
}

describe("the lifebar painter", () => {
  it("draws a sprite of the sheet at its rect, scaled from the 320x240 view to the canvas", async () => {
    const { deps, resolveSprites } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[0, 1, 2, 8, 9, 132, 12, 0]] }),
      "m1",
    );

    expect(resolveSprites).toHaveBeenCalledWith("lifebars/default/fight.sff", [
      [1, 2],
    ]);
    expect(calls).toContainEqual(["scale", 3, 3]);
    const sprites = drawn(calls);
    expect(sprites).toHaveLength(1);
    expect(markerOf(sprites[0])).toBe(12);
    expect(sprites[0].slice(2)).toEqual([8, 9, 132, 12]);
  });

  it("restores the context it saved, so the scene's transform is untouched", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[0, 1, 2, 8, 9, 132, 12, 0]] }),
      "m1",
    );

    expect(calls.filter(([n]) => n === "save")).toHaveLength(1);
    expect(calls.filter(([n]) => n === "restore")).toHaveLength(1);
    expect(calls[0][0]).toBe("save");
    expect(calls[calls.length - 1][0]).toBe("restore");
  });

  it("mirrors a flipped sprite around the middle of its rect", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[0, 1, 0, 180, 8, 132, 12, 1]] }),
      "m1",
    );

    const mirrored = calls.slice(
      calls.findIndex(([n]) => n === "translate") - 1,
    );
    expect(mirrored.map((c) => c[0])).toEqual([
      "save",
      "translate",
      "scale",
      "drawImage",
      "restore",
      "restore",
    ]);
    expect(mirrored[1]).toEqual(["translate", 312, 8]);
    expect(mirrored[2]).toEqual(["scale", -1, 1]);
    expect(mirrored[3].slice(2)).toEqual([0, 0, 132, 12]);
  });

  it("limits the ops after a clip to its rectangle and lifts it on the lift op", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({
        ops: [
          [0, 3, 0, 10, 10, 128, 8, 0],
          [4, 10, 0, 64, 240],
          [0, 2, 0, 10, 10, 128, 8, 0],
          [5],
          [0, 1, 0, 8, 8, 132, 12, 0],
        ],
      }),
      "m1",
    );

    const names = calls.map((c) => c[0]);
    const clipAt = names.indexOf("clip");
    expect(calls.slice(clipAt - 3, clipAt + 1)).toEqual([
      ["save"],
      ["beginPath"],
      ["rect", 10, 0, 64, 240],
      ["clip"],
    ]);
    const sprites = drawn(calls).map(markerOf);
    expect(sprites).toEqual([30, 20, 10]);
    const order = calls.filter(([n]) =>
      ["drawImage", "clip", "restore"].includes(n),
    );
    expect(order.map((c) => c[0])).toEqual([
      "drawImage",
      "clip",
      "drawImage",
      "restore",
      "drawImage",
      "restore",
    ]);
  });

  it("lifts a clip before the next clip starts, so clips never nest", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({
        ops: [
          [4, 0, 0, 10, 10],
          [0, 1, 0, 8, 8, 132, 12, 0],
          [4, 20, 0, 10, 10],
          [0, 2, 0, 8, 8, 132, 12, 0],
          [5],
        ],
      }),
      "m1",
    );

    const order = calls
      .map((c) => c[0])
      .filter((n) => ["save", "restore", "clip", "drawImage"].includes(n));
    expect(order).toEqual([
      "save",
      "save",
      "clip",
      "drawImage",
      "restore",
      "save",
      "clip",
      "drawImage",
      "restore",
      "restore",
    ]);
  });

  it("lifts a clip the ops left open at the end of the frame", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[4, 0, 0, 10, 10]] }),
      "m1",
    );

    expect(calls.filter(([n]) => n === "save")).toHaveLength(2);
    expect(calls.filter(([n]) => n === "restore")).toHaveLength(2);
  });

  it("draws a text in white monospace from its top left", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[3, 1, 150, 4]], texts: ["x", "99"] }),
      "m1",
    );

    expect(calls).toContainEqual(["fillText", "99", 150, 4]);
    const font = calls.find(([n]) => n === "font");
    expect(String(font?.[1])).toMatch(/7px .*monospace/);
    expect(calls).toContainEqual(["fillStyle", "#fff"]);
    expect(calls).toContainEqual(["textBaseline", "top"]);
  });

  it("does not decode a sprite again on later frames", async () => {
    const { deps, resolveSprites } = makeDeps();
    const painter = createLifebarPainter(view, deps);
    const { ctx, calls } = fakeContext();
    const frame = lifebar({ ops: [[0, 1, 2, 8, 9, 132, 12, 0]] });

    await painter.paint(ctx, frame, "m1");
    await painter.paint(ctx, frame, "m1");

    expect(resolveSprites).toHaveBeenCalledTimes(1);
    expect(drawn(calls)).toHaveLength(2);
  });

  it("asks for all the sprites a frame lacks in one call, each once", async () => {
    const { deps, resolveSprites } = makeDeps();

    await createLifebarPainter(view, deps).paint(
      fakeContext().ctx,
      lifebar({
        ops: [
          [0, 1, 0, 0, 0, 1, 1, 0],
          [0, 3, 0, 0, 0, 1, 1, 0],
          [0, 1, 0, 5, 5, 1, 1, 0],
        ],
      }),
      "m1",
    );

    expect(resolveSprites).toHaveBeenCalledTimes(1);
    expect(resolveSprites.mock.calls[0][1]).toEqual([
      [1, 0],
      [3, 0],
    ]);
  });

  it("clears its sprites and glyphs when the sheet changes", async () => {
    const { deps, resolveSprites, lifebarGlyph } = makeDeps();
    const painter = createLifebarPainter(view, deps);
    const ops = [
      [0, 1, 0, 0, 0, 1, 1, 0],
      [2, 0, 0, 65, 0, 0, 6, 7],
    ];
    const { ctx } = fakeContext();

    await painter.paint(
      ctx,
      lifebar({ sheet: "lifebars/a/fight.sff", ops }),
      "m1",
    );
    await painter.paint(
      ctx,
      lifebar({ sheet: "lifebars/b/fight.sff", ops }),
      "m1",
    );

    expect(resolveSprites.mock.calls.map((c) => c[0])).toEqual([
      "lifebars/a/fight.sff",
      "lifebars/b/fight.sff",
    ]);
    expect(lifebarGlyph).toHaveBeenCalledTimes(2);
  });

  it("draws a failed sprite as nothing and reports it once, never asking again", async () => {
    const failing = vi.fn(async () => [
      { ok: false as const, error: "no sprite 9,9" },
    ]);
    const { deps, errors } = makeDeps({ resolveSprites: failing });
    const painter = createLifebarPainter(view, deps);
    const { ctx, calls } = fakeContext();
    const frame = lifebar({ ops: [[0, 9, 9, 0, 0, 1, 1, 0]] });

    await painter.paint(ctx, frame, "m1");
    await painter.paint(ctx, frame, "m1");

    expect(drawn(calls)).toHaveLength(0);
    expect(errors).toHaveLength(1);
    expect(errors[0]).toContain("no sprite 9,9");
    expect(failing).toHaveBeenCalledTimes(1);
  });

  it("draws the face of a fighter and fetches it once for the match", async () => {
    const { deps, lifebarFace } = makeDeps();
    const painter = createLifebarPainter(view, deps);
    const { ctx, calls } = fakeContext();
    const frame = lifebar({ ops: [[1, 1, 20, 12, 40, 40, 0]] });

    await painter.paint(ctx, frame, "m1");
    await painter.paint(ctx, frame, "m1");

    expect(lifebarFace).toHaveBeenCalledTimes(1);
    expect(lifebarFace).toHaveBeenCalledWith(1);
    const faces = drawn(calls);
    expect(faces.map(markerOf)).toEqual([101, 101]);
    expect(faces[0].slice(2)).toEqual([20, 12, 40, 40]);
  });

  it("fetches each portrait of a team match by its number, once", async () => {
    const { deps, lifebarFace } = makeDeps();
    const painter = createLifebarPainter(view, deps);
    const { ctx, calls } = fakeContext();
    // portrait 3: the second member of side 2; 12: a Turns teammate face of sheet 4
    const frame = lifebar({
      ops: [
        [1, 3, 20, 12, 40, 40, 0],
        [1, 12, 60, 12, 20, 20, 0],
        [1, 3, 90, 12, 40, 40, 0],
      ],
    });

    await painter.paint(ctx, frame, "m1");

    expect(lifebarFace.mock.calls).toEqual([[3], [12]]);
    expect(drawn(calls).map(markerOf)).toEqual([103, 112, 103]);
  });

  it("fetches the faces again for another match", async () => {
    const { deps, lifebarFace } = makeDeps();
    const painter = createLifebarPainter(view, deps);
    const frame = lifebar({ ops: [[1, 0, 0, 0, 8, 8, 0]] });

    await painter.paint(fakeContext().ctx, frame, "m1");
    await painter.paint(fakeContext().ctx, frame, "m2");

    expect(lifebarFace).toHaveBeenCalledTimes(2);
  });

  it("fetches a face again when its fighter's palette changes, and keeps the one it has until then", async () => {
    const { deps, lifebarFace } = makeDeps();
    const painter = createLifebarPainter(view, deps);
    const ops = [[1, 0, 0, 0, 8, 8, 0]];
    const faces = (first: number): number[] => [
      first,
      ...new Array(15).fill(0),
    ];
    const { ctx, calls } = fakeContext();

    await painter.paint(ctx, lifebar({ ops, faces: faces(0) }), "m1");
    await painter.paint(ctx, lifebar({ ops, faces: faces(0) }), "m1");
    expect(lifebarFace).toHaveBeenCalledTimes(1);
    await painter.paint(ctx, lifebar({ ops, faces: faces(65538) }), "m1");

    expect(lifebarFace).toHaveBeenCalledTimes(2);
    expect(drawn(calls)).toHaveLength(3);
  });

  it("skips a face the core cannot give and reports it once", async () => {
    const { deps, errors } = makeDeps({
      lifebarFace: vi.fn(async () => ({
        ok: false as const,
        error: "no face sprite",
      })),
    });
    const painter = createLifebarPainter(view, deps);
    const { ctx, calls } = fakeContext();
    const frame = lifebar({ ops: [[1, 0, 0, 0, 8, 8, 0]] });

    await painter.paint(ctx, frame, "m1");
    await painter.paint(ctx, frame, "m1");

    expect(drawn(calls)).toHaveLength(0);
    expect(errors).toHaveLength(1);
    expect(errors[0]).toContain("no face sprite");
    expect(deps.lifebarFace).toHaveBeenCalledTimes(1);
  });

  it("draws a glyph from the core's pixels at its rect and fetches it once", async () => {
    const { deps, lifebarGlyph } = makeDeps();
    const painter = createLifebarPainter(view, deps);
    const { ctx, calls } = fakeContext();
    const frame = lifebar({ ops: [[2, 1, 2, 65, 30, 4, 6, 9]] });

    await painter.paint(ctx, frame, "m1");
    await painter.paint(ctx, frame, "m1");

    expect(lifebarGlyph).toHaveBeenCalledTimes(1);
    expect(lifebarGlyph).toHaveBeenCalledWith(1, 2, 65);
    const glyphs = drawn(calls);
    expect(glyphs.map(markerOf)).toEqual([65, 65]);
    expect(glyphs[0].slice(2)).toEqual([30, 4, 6, 9]);
  });

  it("skips a glyph the font lacks and reports it once", async () => {
    const { deps, errors } = makeDeps({
      lifebarGlyph: vi.fn(async () => ({
        ok: false as const,
        error: "no glyph 65",
      })),
    });
    const painter = createLifebarPainter(view, deps);
    const frame = lifebar({ ops: [[2, 0, 0, 65, 0, 0, 6, 9]] });

    await painter.paint(fakeContext().ctx, frame, "m1");
    await painter.paint(fakeContext().ctx, frame, "m1");

    expect(errors).toHaveLength(1);
    expect(deps.lifebarGlyph).toHaveBeenCalledTimes(1);
  });

  it("draws the ops in the order the core sent them", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({
        ops: [
          [0, 2, 0, 0, 0, 1, 1, 0],
          [2, 0, 0, 65, 0, 0, 6, 9],
          [0, 1, 0, 0, 0, 1, 1, 0],
        ],
      }),
      "m1",
    );

    expect(drawn(calls).map(markerOf)).toEqual([20, 65, 10]);
  });
});

describe("the lifebar painter's effects", () => {
  const sprite = [0, 1, 2, 8, 9, 132, 12, 0];

  it("slants a sprite with one transform, its box and shifts as the library gave them", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[...sprite.slice(0, 8), -3, 2]] }),
      "m1",
    );

    // The 1x1 image is stretched to 132x12 (x scale 132, y scale 12), its rows
    // moving along x by (bottom - top) = 5 over its height of 1, from x 8-3, y 9.
    const at = calls.findIndex(([name]) => name === "transform");
    expect(calls[at]).toEqual(["transform", 132, 0, 5, 12, 5, 9]);
    expect(calls[at + 1]?.[0]).toBe("drawImage");
    expect(calls[at + 1]?.slice(2)).toEqual([0, 0]);
  });

  it("moves a turned sprite with the transform its op ends with, then draws it upright inside it", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[...sprite, 0, 0, 0, 1, -1, 0, 30, 40], sprite] }),
      "m1",
    );

    const at = calls.findIndex(([name]) => name === "transform");
    expect(calls.slice(at - 1, at + 3)).toEqual([
      ["save"],
      ["transform", 0, 1, -1, 0, 30, 40],
      ["drawImage", expect.anything(), 8, 9, 132, 12],
      ["restore"],
    ]);
    // The next sprite is not turned.
    expect(calls.filter(([name]) => name === "transform")).toHaveLength(1);
  });

  it("turns every pass of a blend, and a shift sprite as well", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    const turn = [0, 1, -1, 0, 30, 40];

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({
        ops: [
          [8, 1, 128, 128],
          [10, ...sprite.slice(1), 0, 0, ...turn],
        ],
      }),
      "m1",
    );

    // The backdrop darkened, then the sprite added: both in the same place.
    expect(calls.filter(([name]) => name === "transform")).toEqual([
      ["transform", ...turn],
      ["transform", ...turn],
    ]);
    expect(drawn(calls)).toHaveLength(2);
  });

  it("subtracts a turned sprite inside the bounds of its four moved corners", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    // A quarter turn: x,y goes to 200-y, x+40. The box 8..140 by 9..21 lands
    // on 179..191 by 48..180, three canvas pixels to a view pixel.
    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({
        ops: [
          [8, 2, 255, 255],
          [...sprite, 0, 0, 0, 1, -1, 0, 200, 40],
        ],
      }),
      "m1",
    );

    expect(calls.filter(([name]) => name === "fillRect")).toEqual([
      ["fillRect", 537, 144, 36, 397],
      ["fillRect", 537, 144, 36, 397],
    ]);
  });

  it("draws the sprites after a tint in a recoloured copy, until the tint is lifted", async () => {
    const tint = vi.fn(
      (image: CanvasImageSource, width: number, height: number) =>
        ({
          marker: 99,
          width,
          height,
          from: image,
        }) as unknown as CanvasImageSource,
    );
    const { deps } = makeDeps({ tint });
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({
        ops: [
          [6, 0.25, 1, 0.5, 0, 0, 0.1, 1, 1, 0.5],
          sprite,
          [7],
          [0, 1, 2, 8, 30, 132, 12, 0],
        ],
      }),
      "m1",
    );

    expect(tint).toHaveBeenCalledTimes(1);
    expect(tint.mock.calls[0]?.slice(1)).toEqual([
      1,
      1,
      {
        hue: 0.25,
        invert: true,
        gray: 0.5,
        add: [0, 0, 0.1],
        mul: [1, 1, 0.5],
      },
    ]);
    expect(drawn(calls).map(markerOf)).toEqual([99, 12]);
  });

  it("recolours a face under a tint, and again for another match's face of the same number", async () => {
    const tint = vi.fn(() => ({ marker: 99 }) as unknown as CanvasImageSource);
    const { deps } = makeDeps({ tint });
    const { ctx, calls } = fakeContext();
    const painter = createLifebarPainter(view, deps);
    const frame = lifebar({
      ops: [
        [6, 0, 0, 0, 0, 0, 0, 0.5, 0.5, 0.5],
        [1, 1, 20, 12, 40, 40, 0],
        [7],
        [1, 1, 80, 12, 40, 40, 0],
      ],
    });

    await painter.paint(ctx, frame, "m1");
    await painter.paint(ctx, frame, "m2");

    expect(drawn(calls).map(markerOf)).toEqual([99, 101, 99, 101]);
    expect(tint).toHaveBeenCalledTimes(2);
  });

  it("adds a sprite under an add blend and returns to plain drawing after it", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[8, 1, 255, 255], sprite, [9], sprite] }),
      "m1",
    );

    const names = calls
      .filter(([n]) => ["globalCompositeOperation", "drawImage"].includes(n))
      .map(([n, v]) => (n === "drawImage" ? n : v));
    expect(names).toEqual(["lighter", "drawImage", "source-over", "drawImage"]);
  });

  it("adds a half source over a backdrop it leaves whole", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[8, 1, 255, 0], sprite, [8, 1, 128, 255], sprite] }),
      "m1",
    );

    // src 255 dst 0 is the plain draw (no pass); src 128 dst 255 only adds, at 128/255.
    const alphas = calls.filter(([n]) => n === "globalAlpha").map(([, v]) => v);
    expect(alphas).toEqual([128 / 255, 1]);
  });

  it("subtracts by inverting, adding and inverting the box again", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({ ops: [[8, 2, 255, 255], sprite] }),
      "m1",
    );

    const composites = calls
      .filter(([n]) => n === "globalCompositeOperation")
      .map(([, v]) => v);
    expect(composites).toEqual([
      "difference",
      "lighter",
      "source-over",
      "difference",
    ]);
  });

  it("draws a shift sprite only under a blend, and skips a code it does not know", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createLifebarPainter(view, deps).paint(
      ctx,
      lifebar({
        ops: [
          [10, 3, 0, 8, 8, 100, 4, 0],
          [99, 1, 2],
          [8, 1, 255, 255],
          [10, 3, 0, 8, 8, 100, 4, 0],
        ],
      }),
      "m1",
    );

    expect(drawn(calls).map(markerOf)).toEqual([30]);
  });
});

describe("the lifebar painter's layers", () => {
  const ops = [
    [0, 1, 0, 8, 8, 10, 10, 0],
    [0, 2, 0, 20, 8, 10, 10, 0],
    [0, 3, 0, 30, 8, 10, 10, 0],
  ];
  const layers: [number, number, number][] = [
    [0, 0, 1],
    [2, 1, 2],
    [0, 2, 3],
  ];

  it("paints the runs of one layer only, in order, once its sprites are loaded", async () => {
    const { deps } = makeDeps();
    const painter = createLifebarPainter(view, deps);
    const frame = lifebar({ ops, layers });
    await painter.load(frame, "m1");

    const zero = fakeContext();
    painter.paintLayer(zero.ctx, frame, 0);
    expect(drawn(zero.calls).map(markerOf)).toEqual([10, 30]);

    const two = fakeContext();
    painter.paintLayer(two.ctx, frame, 2);
    expect(drawn(two.calls).map(markerOf)).toEqual([20]);

    const none = fakeContext();
    painter.paintLayer(none.ctx, frame, 1);
    expect(drawn(none.calls)).toEqual([]);
  });

  it("keeps a clip a run opens inside the run", async () => {
    const { deps } = makeDeps();
    const painter = createLifebarPainter(view, deps);
    const frame = lifebar({
      ops: [
        [4, 0, 0, 100, 100],
        [0, 1, 0, 8, 8, 10, 10, 0],
        [0, 2, 0, 8, 8, 10, 10, 0],
      ],
      layers: [
        [0, 0, 2],
        [1, 2, 3],
      ],
    });
    await painter.load(frame, "m1");
    const run = fakeContext();
    painter.paintLayer(run.ctx, frame, 0);
    const saves = run.calls.filter(([n]) => n === "save").length;
    const restores = run.calls.filter(([n]) => n === "restore").length;
    expect(saves).toBe(restores);
    const other = fakeContext();
    painter.paintLayer(other.ctx, frame, 1);
    expect(other.calls.some(([n]) => n === "clip")).toBe(false);
  });
});
