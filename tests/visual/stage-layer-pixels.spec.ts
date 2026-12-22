import { readFileSync } from "node:fs";
import path from "node:path";
import { expect, test } from "@playwright/test";
import ts from "typescript";

/**
 * Pixel checks of `drawStageLayer` in a real browser canvas (jsdom has no 2D
 * context): where the copies, the mirrored sprites, the windows and the
 * trapezoid rows land. The sprite is 2 x 4 pixels, red on its left column and
 * green on its right, over a black 8 x 4 canvas; each expectation is worked
 * out by hand from the placement the core gives (the numbers of a
 * `StageLayer`), not from this code's own formulas.
 */

const rendering = path.join(
  import.meta.dirname,
  "..",
  "..",
  "src",
  "rendering",
);
// The modules are plain TypeScript: stripping types and the imports between
// them is enough to run them together in the page.
const moduleCode = `${[
  "sprite-canvas.ts",
  "layer-blend-draw.ts",
  "stage-layer-draw.ts",
]
  .map((file) =>
    ts
      .transpileModule(readFileSync(path.join(rendering, file), "utf-8"), {
        compilerOptions: {
          module: ts.ModuleKind.ESNext,
          target: ts.ScriptTarget.ES2022,
        },
      })
      .outputText.replace(/^import[\s\S]*?from\s+"[^"]+";\n/gm, ""),
  )
  .join("\n")}\nwindow.stageLayer = { drawStageLayer };`;

interface Placement {
  x: number;
  y: number;
  width: number;
  height: number;
  bottomX: number;
  bottomWidth: number;
  firstX: number;
  countX: number;
  stepX: number;
  bottomStepX: number;
  clip: { x: number; y: number; width: number; height: number };
}

/** A layer of the 2 x 4 sprite, drawn once over the canvas, as the core would place it. */
function placed(overrides: Partial<Placement>): Placement {
  return {
    x: 0,
    y: 0,
    width: 2,
    height: 4,
    bottomX: 0,
    bottomWidth: 2,
    firstX: 0,
    countX: 1,
    stepX: 2,
    bottomStepX: 2,
    clip: { x: 0, y: 0, width: 8, height: 4 },
    ...overrides,
  };
}

type Colour = "red" | "green" | "black";
interface Case {
  name: string;
  layer: Placement;
  /** Pixels (x, y) and the colour each must have. */
  pixels: [number, number, Colour][];
}

const cases: Case[] = [
  {
    name: "a sprite drawn at whole pixels stretched 2x: its left column is red, its right green",
    layer: placed({ x: 2, width: 4, bottomX: 2, bottomWidth: 4 }),
    pixels: [
      [1, 0, "black"],
      [2, 0, "red"],
      [3, 3, "red"],
      [4, 0, "green"],
      [5, 3, "green"],
      [6, 0, "black"],
    ],
  },
  {
    name: "a negative width mirrors the sprite: its right column comes first",
    layer: placed({ x: 6, width: -4, bottomX: 6, bottomWidth: -4 }),
    pixels: [
      [2, 0, "green"],
      [3, 3, "green"],
      [4, 0, "red"],
      [5, 3, "red"],
    ],
  },
  {
    name: "tiles are copies a step apart, the first one cut off by the canvas's edge",
    layer: placed({ x: 1, firstX: -1, countX: 4, stepX: 2, bottomStepX: 2 }),
    pixels: [
      [0, 0, "green"],
      [1, 0, "red"],
      [2, 0, "green"],
      [3, 0, "red"],
      [4, 0, "green"],
      [5, 0, "red"],
      [6, 0, "green"],
      [7, 0, "black"],
    ],
  },
  {
    name: "a window cuts the layer to its rectangle",
    layer: placed({
      x: 2,
      width: 4,
      bottomX: 2,
      bottomWidth: 4,
      clip: { x: 3, y: 0, width: 2, height: 2 },
    }),
    pixels: [
      [2, 0, "black"],
      [3, 0, "red"],
      [4, 1, "green"],
      [4, 2, "black"],
      [5, 0, "black"],
    ],
  },
  {
    name: "a trapezoid narrows toward its bottom edge, row by row",
    // Top edge 0 to 8, bottom edge 2 to 6, 4 high: two rows. The first row's
    // quad is 0.5 to 7.5 wide at its middle, the second's 1.5 to 6.5; on whole
    // pixels 1 to 8 and 2 to 7.
    layer: placed({ width: 8, bottomX: 2, bottomWidth: 4 }),
    pixels: [
      [0, 0, "black"],
      [1, 0, "red"],
      [7, 1, "green"],
      [1, 2, "black"],
      [2, 2, "red"],
      [6, 3, "green"],
      [7, 3, "black"],
    ],
  },
];

const colours: Record<Colour, [number, number, number]> = {
  red: [255, 0, 0],
  green: [0, 255, 0],
  black: [0, 0, 0],
};

for (const c of cases) {
  test(`pixel: ${c.name}`, async ({ page }) => {
    await page.setContent("<canvas id=c width=8 height=4></canvas>");
    await page.addScriptTag({ type: "module", content: moduleCode });
    await page.waitForFunction(() => "stageLayer" in window);

    const got = await page.evaluate((input) => {
      const canvas = document.getElementById("c") as HTMLCanvasElement;
      const ctx = canvas.getContext("2d", {
        willReadFrequently: true,
      }) as CanvasRenderingContext2D;
      ctx.fillStyle = "#000";
      ctx.fillRect(0, 0, 8, 4);
      ctx.imageSmoothingEnabled = false;
      const pixels = new Uint8Array(2 * 4 * 4);
      for (let row = 0; row < 4; row++) {
        pixels.set([255, 0, 0, 255, 0, 255, 0, 255], row * 8);
      }
      const { drawStageLayer } = (
        window as unknown as {
          stageLayer: { drawStageLayer: (...args: unknown[]) => void };
        }
      ).stageLayer;
      drawStageLayer(
        ctx,
        {
          ...input.layer,
          group: 0,
          image: 0,
          masked: true,
          y: input.layer.y,
          firstY: 0,
          countY: 1,
          stepY: 4,
          passes: [{ shade: "sprite", blend: "normal", weight: 1 }],
        },
        { pixels, width: 2, height: 4 },
        { width: 8, height: 4 },
      );
      return input.pixels.map(([x, y]) =>
        Array.from(ctx.getImageData(x, y, 1, 1).data.slice(0, 3)),
      );
    }, c);

    c.pixels.forEach(([x, y, colour], i) => {
      expect(got[i], `pixel ${x}, ${y}`).toEqual(colours[colour]);
    });
  });
}
