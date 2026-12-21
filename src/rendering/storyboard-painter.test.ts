import { describe, expect, it, vi } from "vitest";
import type { StoryboardFrame } from "../wasm/core-types.ts";
import type { SpritePixelResult } from "../wasm/types.ts";
import {
  type StoryboardPainterDeps,
  createStoryboardPainter,
} from "./storyboard-painter.ts";

interface Baked {
  marker: number;
}

type Call = [string, ...unknown[]];

/** A context that records the calls and the property sets the painter makes, in order. */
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
    beginPath: record("beginPath"),
    rect: record("rect"),
    clip: record("clip"),
    fillRect: record("fillRect"),
    drawImage: record("drawImage"),
    set fillStyle(value: string) {
      calls.push(["fillStyle", value]);
    },
    set globalAlpha(value: number) {
      calls.push(["globalAlpha", value]);
    },
    set globalCompositeOperation(value: string) {
      calls.push(["globalCompositeOperation", value]);
    },
    set imageSmoothingEnabled(value: boolean) {
      calls.push(["imageSmoothingEnabled", value]);
    },
  } as unknown as CanvasRenderingContext2D;
  return { ctx, calls };
}

function makeDeps(overrides: Partial<StoryboardPainterDeps> = {}): {
  deps: StoryboardPainterDeps;
  errors: string[];
  storyboardSprite: ReturnType<typeof vi.fn>;
  storyboardGlyph: ReturnType<typeof vi.fn>;
} {
  const errors: string[] = [];
  const storyboardSprite = vi.fn(
    async (group: number, image: number): Promise<SpritePixelResult> => ({
      ok: true,
      pixels: new Uint8Array([group + image, 0, 0, 255]),
      width: 1,
      height: 1,
    }),
  );
  // A 1x1 white glyph, opaque.
  const storyboardGlyph = vi.fn(
    async (): Promise<SpritePixelResult> => ({
      ok: true,
      pixels: new Uint8Array([255, 255, 255, 255]),
      width: 1,
      height: 1,
    }),
  );
  const deps: StoryboardPainterDeps = {
    storyboardSprite,
    storyboardGlyph,
    bake: (pixels): CanvasImageSource =>
      ({ marker: pixels[0], pixels }) as unknown as CanvasImageSource,
    onAssetError: (message) => errors.push(message),
    ...overrides,
  };
  return { deps, errors, storyboardSprite, storyboardGlyph };
}

function storyboard(overrides: Partial<StoryboardFrame> = {}): StoryboardFrame {
  return {
    id: 1,
    width: 320,
    height: 240,
    ops: [],
    music: [],
    sounds: [],
    ...overrides,
  };
}

const view = { width: 960, height: 720 };

// group 90, image 1 at 10,20, 64x48, not flipped, normal blend, opaque.
const SPRITE = [1, 90, 1, 10, 20, 64, 48, 0, 0, 0, 1];

// Glyph 65 of font 0 at size 20, in 10,20 12x18, color 255,128,0, opacity 0.5.
const GLYPH = [2, 0, 20, 65, 10, 20, 12, 18, 255, 128, 0, 0.5, 1];

function names(calls: Call[], ...kinds: string[]): Call[] {
  return calls.filter(([name]) => kinds.includes(name));
}

describe("the storyboard painter", () => {
  it("paints a black backdrop, then each op in order, scaled from the storyboard's view to the canvas", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({
        width: 640,
        height: 480,
        ops: [[0, 0, 0, 640, 480, 255, 0, 0, 1, 0, 0], SPRITE],
      }),
    );

    expect(calls).toContainEqual(["scale", 1.5, 1.5]);
    const painted = names(calls, "fillRect", "drawImage");
    expect(painted.map(([name]) => name)).toEqual([
      "fillRect",
      "fillRect",
      "drawImage",
    ]);
    expect(painted[0].slice(1)).toEqual([0, 0, 640, 480]);
    expect(painted[1].slice(1)).toEqual([0, 0, 640, 480]);
    expect(calls).toContainEqual(["fillStyle", "rgb(255,0,0)"]);
    expect(painted[2].slice(2)).toEqual([10, 20, 64, 48]);
  });

  it("scales a wide storyboard's fractional canvas uniformly to the 4:3 canvas and cuts to its picture", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    // 1280x720 as the core sends it: the 1280x960 canvas, a sprite and the
    // clear color placed 120 down, the sprite cut to the picture.
    const clipped = [1, 90, 1, 10, 140, 64, 48, 0, 0, 0, 1, 0, 120, 1280, 720];

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({
        width: 1280,
        height: 960,
        ops: [[0, 0, 120, 1280, 720, 255, 0, 0, 1, 0, 0], clipped],
      }),
    );

    expect(calls).toContainEqual(["scale", 0.75, 0.75]);
    expect(names(calls, "rect")).toContainEqual(["rect", 0, 120, 1280, 720]);
  });

  it("scales by the fractional canvas size as it is, not rounded", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ width: 398.2222, height: 298.6667, ops: [SPRITE] }),
    );

    // 960 / 398.2222 and 720 / 298.6667 on the 960x720 canvas, rounded sizes
    // 398 and 299 would give 2.4121 and 2.4080.
    const [, scaleX, scaleY] = calls.find((call) => call[0] === "scale") ?? [];
    expect(scaleX).toBeCloseTo(2.4107, 3);
    expect(scaleY).toBeCloseTo(2.4107, 3);
  });

  it("restores the context it saved, so nothing drawn after it is scaled", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [SPRITE] }),
    );

    expect(names(calls, "save")).toHaveLength(names(calls, "restore").length);
  });

  it("asks the core for each sprite once, however many ops and frames use it", async () => {
    const { deps, storyboardSprite } = makeDeps();
    const painter = createStoryboardPainter(view, deps);
    const { ctx, calls } = fakeContext();

    await painter.paint(ctx, storyboard({ ops: [SPRITE, SPRITE] }));
    await painter.paint(ctx, storyboard({ ops: [SPRITE] }));

    expect(storyboardSprite).toHaveBeenCalledTimes(1);
    expect(storyboardSprite).toHaveBeenCalledWith(90, 1);
    const sprites = names(calls, "drawImage");
    expect(sprites).toHaveLength(3);
    expect((sprites[0][1] as Baked).marker).toBe(91);
  });

  it("asks again for the sprites of the next storyboard", async () => {
    const { deps, storyboardSprite } = makeDeps();
    const painter = createStoryboardPainter(view, deps);
    const { ctx } = fakeContext();

    await painter.paint(ctx, storyboard({ id: 1, ops: [SPRITE] }));
    await painter.paint(ctx, storyboard({ id: 2, ops: [SPRITE] }));

    expect(storyboardSprite).toHaveBeenCalledTimes(2);
  });

  it("reports a sprite the core cannot give once, draws nothing for it and never asks again", async () => {
    const { deps, errors, storyboardSprite } = makeDeps({
      storyboardSprite: vi.fn(async () => ({
        ok: false as const,
        error: "no sprite 90,1",
      })),
    });
    const painter = createStoryboardPainter(view, deps);
    const { ctx, calls } = fakeContext();

    await painter.paint(ctx, storyboard({ ops: [SPRITE] }));
    await painter.paint(ctx, storyboard({ ops: [SPRITE] }));

    expect(errors).toHaveLength(1);
    expect(errors[0]).toContain("no sprite 90,1");
    expect(names(calls, "drawImage")).toHaveLength(0);
    expect(storyboardSprite).not.toHaveBeenCalled();
  });

  it("mirrors a flipped sprite around its own box", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    const flipped = [1, 90, 1, 10, 20, 64, 48, 1, 1, 0, 1];

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [flipped] }),
    );

    const from = calls.findIndex(([name]) => name === "translate");
    expect(calls.slice(from, from + 2)).toEqual([
      ["translate", 74, 68],
      ["scale", -1, -1],
    ]);
    const image = names(calls, "drawImage")[0];
    expect(image.slice(2)).toEqual([0, 0, 64, 48]);
  });

  it("cuts a windowed sprite to its clip and lifts the clip after it", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    const windowed = [...SPRITE, 5, 6, 7, 8];

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [windowed, SPRITE] }),
    );

    // The clip is set inside a save and restored before the next op.
    const steps = names(calls, "save", "rect", "clip", "drawImage", "restore");
    expect(steps.map(([name]) => name)).toEqual([
      "save",
      "save",
      "rect",
      "clip",
      "drawImage",
      "restore",
      "drawImage",
      "restore",
    ]);
    expect(names(calls, "rect")[0].slice(1)).toEqual([5, 6, 7, 8]);
  });

  it("clips a window of no width to nothing", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [[...SPRITE, 5, 6, 0, 8]] }),
    );

    expect(names(calls, "rect")[0].slice(1)).toEqual([5, 6, 0, 8]);
  });

  it("maps the unit square of the image onto a turned quad from three of its corners", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    // Turned 90 degrees counter-clockwise: top left (70,110), top right
    // (70,80), bottom right (100,80), bottom left (100,110).
    const turned = [...SPRITE, 70, 110, 70, 80, 100, 80, 100, 110];

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [turned] }),
    );

    // The x axis of the image goes to (0,-30) and its y axis to (30,0).
    expect(names(calls, "transform")).toEqual([
      ["transform", 0, -30, 30, 0, 70, 110],
    ]);
    expect(names(calls, "drawImage")[0].slice(2)).toEqual([0, 0, 1, 1]);
  });

  it("puts a clip and a quad together", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    const both = [...SPRITE, 5, 6, 7, 8, 0, 0, 10, 0, 10, 10, 0, 10];

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [both] }),
    );

    expect(names(calls, "clip")).toHaveLength(1);
    expect(names(calls, "transform")).toEqual([
      ["transform", 10, 0, 0, 10, 0, 0],
    ]);
  });

  it("draws with the op's opacity, an added sprite lightened, and puts both back", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    const added = [1, 90, 1, 10, 20, 64, 48, 0, 0, 1, 0.5];

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [added] }),
    );

    const effects = names(
      calls,
      "globalAlpha",
      "globalCompositeOperation",
      "drawImage",
    );
    const draw = effects.findIndex(([name]) => name === "drawImage");
    expect(effects.slice(0, draw)).toEqual([
      ["globalCompositeOperation", "lighter"],
      ["globalAlpha", 0.5],
    ]);
    expect(effects.slice(draw + 1)).toEqual([
      ["globalCompositeOperation", "source-over"],
      ["globalAlpha", 1],
    ]);
  });

  it("draws a translucent rectangle with its opacity, then puts the opacity back", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [[0, 0, 0, 320, 240, 0, 0, 0, 0.25]] }),
    );

    const alphas = names(calls, "globalAlpha");
    expect(alphas).toEqual([
      ["globalAlpha", 0.25],
      ["globalAlpha", 1],
    ]);
  });

  describe("subtractive blending", () => {
    // A canvas has no subtract: dst - src is the inversion of (1-dst) + src, so
    // the painter inverts the box with a "difference" of white, adds the source
    // with "lighter", and inverts the box back. Per channel, with dst and src in
    // 0..1 on an opaque canvas: |1-dst| = 1-dst; min(1, (1-dst)+src);
    // |min(1,(1-dst)+src) - 1| = max(0, dst-src), Ikemen GO's reverse subtract
    // (render.go BlendReverseSubtract, 994-1066 @ 54d4148a).
    it("draws a subtractive sprite as an inversion, an addition and an inversion back", async () => {
      const { deps } = makeDeps();
      const { ctx, calls } = fakeContext();
      const subtracted = [1, 90, 1, 10, 20, 64, 48, 0, 0, 2, 0.5];

      await createStoryboardPainter(view, deps).paint(
        ctx,
        storyboard({ ops: [subtracted] }),
      );

      const steps = names(
        calls,
        "globalCompositeOperation",
        "fillRect",
        "drawImage",
      ).slice(1); // the black backdrop's fill
      expect(steps).toEqual([
        ["globalCompositeOperation", "difference"],
        ["fillRect", 10, 20, 64, 48],
        ["globalCompositeOperation", "lighter"],
        ["drawImage", expect.anything(), 10, 20, 64, 48],
        ["globalCompositeOperation", "difference"],
        ["fillRect", 10, 20, 64, 48],
        ["globalCompositeOperation", "source-over"],
      ]);
      // The sprite is added at the op's opacity and both inversions are opaque.
      const alphas = names(calls, "globalAlpha").map(([, value]) => value);
      expect(alphas).toEqual([1, 0.5, 1, 1]);
    });

    it("inverts the box of the parallelogram a perspective quad is drawn as", async () => {
      const { deps } = makeDeps();
      const { ctx, calls } = fakeContext();
      // TL(0,0) TR(100,0) BL(20,100) BR(80,100): drawn from TL, TR, BL, so
      // its fourth corner is (120,100), outside the box of the four corners.
      const trapezoid = [
        1, 90, 1, 0, 0, 100, 100, 0, 0, 2, 1, 0, 0, 100, 0, 80, 100, 20, 100,
      ];

      await createStoryboardPainter(view, deps).paint(
        ctx,
        storyboard({ ops: [trapezoid] }),
      );

      const inversions = names(calls, "fillRect").slice(1); // the black backdrop's fill
      expect(inversions).toEqual([
        ["fillRect", 0, 0, 120, 100],
        ["fillRect", 0, 0, 120, 100],
      ]);
    });

    it("leaves what is behind the box as it was where the sprite adds nothing", async () => {
      const { deps } = makeDeps({
        bake: () => ({ color: [0, 0, 0] }) as unknown as CanvasImageSource,
      });
      const { ctx, pixel } = pixelContext(0.6);

      await createStoryboardPainter(view, deps).paint(
        ctx,
        storyboard({ ops: [[1, 90, 1, 0, 0, 1, 1, 0, 0, 2, 1]] }),
      );

      expect(pixel.value).toBeCloseTo(0.6, 10);
    });

    it.each([
      // [behind, source color, alpha, result = max(0, behind - color*alpha)]
      [0.6, 0.25, 1, 0.35],
      [0.6, 0.5, 0.5, 0.35],
      [0.2, 0.9, 1, 0],
      [1, 1, 1, 0],
    ])(
      "subtracts a sprite from what is behind: %f minus %f at %f gives %f",
      async (behind, color, alpha, want) => {
        const { deps } = makeDeps({
          bake: () =>
            ({ color: [color, 0, 0] }) as unknown as CanvasImageSource,
        });
        const { ctx, pixel } = pixelContext(behind);

        await createStoryboardPainter(view, deps).paint(
          ctx,
          storyboard({ ops: [[1, 90, 1, 0, 0, 1, 1, 0, 0, 2, alpha]] }),
        );

        expect(pixel.value).toBeCloseTo(want, 10);
      },
    );

    it("subtracts a rectangle after weighing what is behind it by its destination", async () => {
      const { deps } = makeDeps();
      // back*dst - color*alpha = 0.8*0.5 - 0.5*0.5 = 0.15 (red channel 127.5/255).
      const { ctx, pixel } = pixelContext(0.8);

      await createStoryboardPainter(view, deps).paint(
        ctx,
        storyboard({ ops: [[0, 0, 0, 1, 1, 128, 0, 0, 0.5, 2, 0.5]] }),
      );

      expect(pixel.value).toBeCloseTo(0.4 - (128 / 255) * 0.5, 10);
    });
  });

  it("adds a rectangle to what is behind it, which it weighs by its destination first", async () => {
    const { deps } = makeDeps();
    const { ctx, pixel } = pixelContext(0.5);

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [[0, 0, 0, 1, 1, 51, 0, 0, 0.5, 1, 0.5]] }),
    );

    // back*dst + color*alpha = 0.5*0.5 + 0.2*0.5
    expect(pixel.value).toBeCloseTo(0.35, 10);
  });

  it("adds a rectangle of destination 1 without darkening what is behind it", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [[0, 0, 0, 320, 240, 255, 0, 0, 1, 1, 1]] }),
    );

    expect(names(calls, "fillRect")).toHaveLength(2); // the backdrop and the rectangle
    expect(calls).not.toContainEqual(["fillStyle", "rgb(0,0,0)"]);
  });
});

/**
 * A context over one opaque pixel of grey `start`, applying the composite
 * operations the painter uses to every fill and image it draws at the origin:
 * source-over, lighter (plus), difference. The first fill is the painter's
 * black backdrop: the pixel then holds `start`, what earlier ops painted. A fill or image is the color it
 * names (`rgb(r,g,b)`, or the `color` of a baked image) at the global alpha.
 * Only the red channel is kept, which is enough to check the arithmetic.
 */
function pixelContext(start: number): {
  ctx: CanvasRenderingContext2D;
  pixel: { value: number };
} {
  const pixel = { value: start };
  let operation = "source-over";
  let alpha = 1;
  let fill = 0;
  let backdropDone = false;
  const apply = (color: number) => {
    const behind = pixel.value;
    if (operation === "lighter") {
      pixel.value = Math.min(1, behind + color * alpha);
    } else if (operation === "difference") {
      pixel.value = behind * (1 - alpha) + Math.abs(behind - color) * alpha;
    } else {
      pixel.value = behind * (1 - alpha) + color * alpha;
    }
  };
  const ctx = {
    save() {},
    restore() {},
    scale() {},
    translate() {},
    transform() {},
    beginPath() {},
    rect() {},
    clip() {},
    fillRect() {
      if (!backdropDone) {
        backdropDone = true;
        pixel.value = start;
        return;
      }
      apply(fill);
    },
    drawImage(image: { color: number[] }) {
      apply(image.color[0]);
    },
    set fillStyle(value: string) {
      if (value === "#000") fill = 0;
      else if (value === "#fff") fill = 1;
      else fill = Number(/rgb\((\d+)/.exec(value)?.[1]) / 255;
    },
    set globalAlpha(value: number) {
      alpha = value;
    },
    set globalCompositeOperation(value: string) {
      operation = value;
    },
    set imageSmoothingEnabled(_value: boolean) {},
  } as unknown as CanvasRenderingContext2D;
  return { ctx, pixel };
}

describe("the storyboard painter's text", () => {
  it("asks the core for each glyph once however many ops and frames use it", async () => {
    const { deps, storyboardGlyph } = makeDeps();
    const painter = createStoryboardPainter(view, deps);
    const { ctx } = fakeContext();

    await painter.paint(ctx, storyboard({ ops: [GLYPH, GLYPH] }));
    await painter.paint(
      ctx,
      storyboard({
        ops: [GLYPH, [2, 0, 20, 65, 0, 0, 1, 1, 255, 255, 255, 1]],
      }),
    );

    expect(storyboardGlyph).toHaveBeenCalledTimes(1);
    expect(storyboardGlyph).toHaveBeenCalledWith(0, 20, 65);
  });

  it("asks again for the same codepoint of another size or font", async () => {
    const { deps, storyboardGlyph } = makeDeps();
    const { ctx } = fakeContext();

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({
        ops: [
          GLYPH,
          [2, 0, 40, 65, 0, 0, 1, 1, 255, 255, 255, 1, 1],
          [2, 1, 20, 65, 0, 0, 1, 1, 255, 255, 255, 1, 1],
        ],
      }),
    );

    expect(storyboardGlyph.mock.calls).toEqual([
      [0, 20, 65],
      [0, 40, 65],
      [1, 20, 65],
    ]);
  });

  it("draws the glyph in its box at its opacity, multiplied by its color", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [GLYPH] }),
    );

    expect(calls).toContainEqual(["globalAlpha", 0.5]);
    const [, image, x, y, w, h] = names(calls, "drawImage")[0];
    expect([x, y, w, h]).toEqual([10, 20, 12, 18]);
    expect(
      Array.from((image as unknown as { pixels: Uint8Array }).pixels),
    ).toEqual([255, 128, 0, 255]);
  });

  it("smooths a TrueType glyph and not a bitmap one, as Ikemen GO filters their textures", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    const bitmap = [2, 1, 0, 65, 0, 0, 1, 1, 255, 255, 255, 1, 0];

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [GLYPH, bitmap] }),
    );

    const smoothing = names(calls, "imageSmoothingEnabled", "drawImage").map(
      ([name, value]) => (name === "drawImage" ? "draw" : value),
    );
    expect(smoothing).toEqual([
      false,
      true,
      "draw",
      false,
      false,
      "draw",
      false,
    ]);
  });

  it("draws a turned glyph on its quad, from three of its corners, cut by its clip first", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    const corners = [30, 40, 30, 52, 12, 52, 12, 40];

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [[...GLYPH, 5, 6, 55, 84, ...corners]] }),
    );

    // The top left, top right and bottom left corners place the unit square.
    expect(names(calls, "transform")[0].slice(1)).toEqual([
      0, 12, -18, 0, 30, 40,
    ]);
    expect(names(calls, "drawImage")[0].slice(2)).toEqual([0, 0, 1, 1]);
    expect(names(calls, "rect")[0].slice(1)).toEqual([5, 6, 55, 84]);
    expect(names(calls, "save")).toHaveLength(names(calls, "restore").length);
  });

  it("bakes a glyph once for each color it is drawn in", async () => {
    const bake = vi.fn(
      (pixels: Uint8Array): CanvasImageSource =>
        ({ pixels }) as unknown as CanvasImageSource,
    );
    const { deps } = makeDeps({ bake });
    const painter = createStoryboardPainter(view, deps);
    const { ctx } = fakeContext();
    const blue = [2, 0, 20, 65, 0, 0, 1, 1, 0, 0, 255, 1, 1];

    await painter.paint(ctx, storyboard({ ops: [GLYPH, GLYPH, blue] }));
    await painter.paint(ctx, storyboard({ ops: [GLYPH, blue] }));

    expect(bake).toHaveBeenCalledTimes(2);
  });

  it("cuts a glyph with a clip to it and restores the context", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [[...GLYPH, 5, 6, 55, 84]] }),
    );

    expect(names(calls, "rect")[0].slice(1)).toEqual([5, 6, 55, 84]);
    expect(names(calls, "save")).toHaveLength(names(calls, "restore").length);
  });

  it("skips a glyph the core cannot give, reports it once and does not ask again", async () => {
    const storyboardGlyph = vi.fn(
      async (): Promise<SpritePixelResult> => ({
        ok: false,
        error: "no glyph",
      }),
    );
    const { deps, errors } = makeDeps({ storyboardGlyph });
    const painter = createStoryboardPainter(view, deps);
    const { ctx, calls } = fakeContext();

    await painter.paint(ctx, storyboard({ ops: [GLYPH] }));
    await painter.paint(ctx, storyboard({ ops: [GLYPH] }));

    expect(names(calls, "drawImage")).toHaveLength(0);
    expect(storyboardGlyph).toHaveBeenCalledTimes(1);
    expect(errors).toHaveLength(1);
    expect(errors[0]).toContain("no glyph");
  });

  it("forgets its glyphs when another storyboard starts", async () => {
    const { deps, storyboardGlyph } = makeDeps();
    const painter = createStoryboardPainter(view, deps);
    const { ctx } = fakeContext();

    await painter.paint(ctx, storyboard({ id: 1, ops: [GLYPH] }));
    await painter.paint(ctx, storyboard({ id: 2, ops: [GLYPH] }));

    expect(storyboardGlyph).toHaveBeenCalledTimes(2);
  });
});
