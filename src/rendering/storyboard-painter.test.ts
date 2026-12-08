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
  const deps: StoryboardPainterDeps = {
    storyboardSprite,
    bake: (pixels): CanvasImageSource =>
      ({ marker: pixels[0] }) as unknown as CanvasImageSource,
    onAssetError: (message) => errors.push(message),
    ...overrides,
  };
  return { deps, errors, storyboardSprite };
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
        ops: [[0, 0, 0, 640, 480, 255, 0, 0, 1], SPRITE],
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
      ["globalAlpha", 0.5],
      ["globalCompositeOperation", "lighter"],
    ]);
    expect(effects.slice(draw + 1)).toEqual([
      ["globalCompositeOperation", "source-over"],
      ["globalAlpha", 1],
    ]);
  });

  it("does not draw a subtractive sprite, which a canvas cannot blend", async () => {
    const { deps } = makeDeps();
    const { ctx, calls } = fakeContext();
    const subtracted = [1, 90, 1, 10, 20, 64, 48, 0, 0, 2, 1];

    await createStoryboardPainter(view, deps).paint(
      ctx,
      storyboard({ ops: [subtracted] }),
    );

    expect(names(calls, "drawImage")).toHaveLength(0);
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
});
