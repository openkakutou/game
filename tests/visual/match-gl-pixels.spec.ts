import { readFileSync } from "node:fs";
import path from "node:path";
import { expect, test } from "@playwright/test";
import ts from "typescript";

/**
 * Pixel checks of the match's WebGL2 painter (`match-gl.ts`) in a real
 * browser (jsdom has no WebGL): where a sprite's quad lands, what the mirror
 * flags read, the blends the native renderer has (subtract, add, darken), the
 * palette effects of the PalFX shade, a layer's trapezoid, the clip window and
 * a 3D body's picture. The canvas is the 320 x 240 view itself, over the
 * painter's backdrop (18, 20, 32); each expectation is worked out by hand from
 * the op, not from this code's own formulas.
 */

const rendering = path.join(import.meta.dirname, "..", "..", "src");
// The modules are plain TypeScript: stripping types and the imports between
// them is enough to run them together in the page.
const moduleCode = `${[
  path.join("wasm", "core-types.ts"),
  path.join("rendering", "match-batch.ts"),
  path.join("rendering", "match-gl.ts"),
]
  .map((file) =>
    ts
      .transpileModule(readFileSync(path.join(rendering, file), "utf-8"), {
        compilerOptions: {
          module: ts.ModuleKind.ESNext,
          target: ts.ScriptTarget.ES2022,
        },
      })
      .outputText.replace(/^import[\s\S]*?from\s+"[^"]+";\n/gm, "")
      .replace(/^export /gm, ""),
  )
  .join(
    "\n",
  )}\nwindow.matchGl = { createMatchGl, SCENE_OP, SHADE, SHEET_BODY, BLEND };`;

type Rgb = [number, number, number];
const BACKDROP: Rgb = [18, 20, 32];
const RED: Rgb = [255, 0, 0];
const GREEN: Rgb = [0, 255, 0];
const BLUE: Rgb = [0, 0, 255];
const WHITE: Rgb = [255, 255, 255];

/** What a case draws: ops written with the codes of the page's module (see `scene()`), and the pixels it must give. */
interface Case {
  name: string;
  /** A function body of (m, sprites, ops) → scene; `m` is `window.matchGl`. */
  build: string;
  pixels: [number, number, Rgb][];
  /** The largest difference allowed in a channel, out of 255. */
  tolerance?: number;
}

/** The four-texel sprite: red, green over blue, white; and a solid red one. */
const prelude = `
  const quadAt = (x, y, w, h) => [x, y, x + w, y, x + w, y + h, x, y + h];
  const sprite = (over) => ({ kind: m.SCENE_OP.SPRITE, sheet: 0, group: 0, image: 0, mirrorH: false, mirrorV: false, remap: null,
    shade: m.SHADE.TEXTURE, blend: m.BLEND.NORMAL, quad: quadAt(10, 10, 4, 4), colour: [1, 1, 1, 1], tint: null, ...over });
`;

const cases: Case[] = [
  {
    name: "a sprite's texels land on the pixels of its quad, two pixels to a texel",
    build: `${prelude} return { ops: [sprite({})], bodies: [] };`,
    pixels: [
      [10, 10, RED],
      [11, 11, RED],
      [12, 10, GREEN],
      [10, 12, BLUE],
      [13, 13, WHITE],
      [9, 10, BACKDROP],
      [14, 10, BACKDROP],
      [10, 14, BACKDROP],
    ],
  },
  {
    name: "a sprite read right to left shows its right texel first, its corners where they were",
    build: `${prelude} return { ops: [sprite({ mirrorH: true })], bodies: [] };`,
    pixels: [
      [10, 10, GREEN],
      [12, 10, RED],
      [10, 12, WHITE],
      [12, 12, BLUE],
    ],
  },
  {
    name: "a sprite read bottom to top shows its bottom texel first",
    build: `${prelude} return { ops: [sprite({ mirrorV: true })], bodies: [] };`,
    pixels: [
      [10, 10, BLUE],
      [12, 10, WHITE],
      [10, 12, RED],
      [12, 12, GREEN],
    ],
  },
  {
    name: "a half-transparent sprite mixes with what is behind it",
    build: `${prelude} return { ops: [sprite({ colour: [1, 1, 1, 0.5] })], bodies: [] };`,
    // 255 * 0.5 + 18 * 0.5 = 136.5; 0 * 0.5 + 20 * 0.5 = 10; 0 * 0.5 + 32 * 0.5 = 16.
    pixels: [[10, 10, [136, 10, 16]]],
    tolerance: 2,
  },
  {
    name: "a subtracting pass takes its colour off what is behind and stops at 0",
    build: `${prelude} return { ops: [sprite({ shade: m.SHADE.ADD_PASS, blend: m.BLEND.SUB, colour: [10 / 255, 30 / 255, 5 / 255, 1] })], bodies: [] };`,
    // (18, 20, 32) less (10, 30, 5).
    pixels: [
      [10, 10, [8, 0, 27]],
      [12, 12, [8, 0, 27]],
      [9, 9, BACKDROP],
    ],
  },
  {
    name: "an adding pass adds its colour to what is behind",
    build: `${prelude} return { ops: [sprite({ shade: m.SHADE.ADD_PASS, blend: m.BLEND.ADD, colour: [100 / 255, 100 / 255, 100 / 255, 1] })], bodies: [] };`,
    pixels: [[11, 11, [118, 120, 132]]],
  },
  {
    name: "a darkening pass keeps (1 - its alpha) of what is behind where the sprite is, and adds nothing",
    build: `${prelude} return { ops: [sprite({ shade: m.SHADE.ADD_PASS, blend: m.BLEND.DARKEN, colour: [0, 0, 0, 0.5] })], bodies: [] };`,
    // Half of (18, 20, 32).
    pixels: [
      [11, 11, [9, 10, 16]],
      [9, 11, BACKDROP],
    ],
    tolerance: 1,
  },
  {
    name: "after a lifebar layer, an adding pass adds its light to what is under the lifebar's layer, and its black adds nothing",
    build: `${prelude} return { ops: [
      { kind: m.SCENE_OP.LIFEBAR, layer: 0 },
      sprite({ quad: quadAt(10, 10, 4, 4), shade: m.SHADE.ADD_PASS, blend: m.BLEND.ADD, colour: [100 / 255, 100 / 255, 100 / 255, 1] }),
      sprite({ quad: quadAt(20, 10, 4, 4), blend: m.BLEND.ADD, colour: [0, 0, 0, 1] }),
    ], bodies: [] };`,
    pixels: [
      [11, 11, [118, 120, 132]],
      [21, 11, BACKDROP],
    ],
    tolerance: 1,
  },
  {
    name: "after a lifebar layer, a darkening pass keeps (1 - its alpha) of what is under the lifebar's layer",
    build: `${prelude} return { ops: [
      { kind: m.SCENE_OP.LIFEBAR, layer: 0 },
      sprite({ shade: m.SHADE.ADD_PASS, blend: m.BLEND.DARKEN, colour: [0, 0, 0, 0.5] }),
    ], bodies: [] };`,
    // Half of (18, 20, 32).
    pixels: [[11, 11, [9, 10, 16]]],
    tolerance: 1,
  },
  {
    name: "a PalFX sprite is inverted, then grey is mixed in, then added to and multiplied",
    build: `${prelude} return { ops: [
      sprite({ quad: quadAt(10, 10, 4, 4), shade: m.SHADE.PAL_FX, tint: { mul: [1, 1, 1], add: [0, 0, 0], gray: 0, hue: 0, invert: true } }),
      sprite({ quad: quadAt(20, 10, 4, 4), shade: m.SHADE.PAL_FX, tint: { mul: [1, 1, 1], add: [0, 0, 0], gray: 1, hue: 0, invert: false } }),
      sprite({ quad: quadAt(30, 10, 4, 4), shade: m.SHADE.PAL_FX, tint: { mul: [0.5, 1, 1], add: [0, 0.2, 0], gray: 0, hue: 0, invert: false } }),
    ], bodies: [] };`,
    pixels: [
      // Red inverted is cyan.
      [10, 10, [0, 255, 255]],
      // Fully grey: the mean of (255, 0, 0).
      [20, 10, [85, 85, 85]],
      // Red: add 0.2 to green, then halve the red.
      [30, 10, [128, 51, 0]],
    ],
    tolerance: 2,
  },
  {
    name: "a grey layer pass paints the mean of the texel's channels",
    build: `${prelude} return { ops: [{ kind: m.SCENE_OP.TILES, sheet: 0, group: 0, image: 0, shade: m.SHADE.GREY, blend: m.BLEND.NORMAL, run: { x: 10, y: 10, stepX: 0, stepY: 0, bottomX: 10, bottomStepX: 0, firstX: 0, countX: 1, firstY: 0, countY: 1, width: 4, bottomWidth: 4, height: 4, shift: 0 }, colour: [1, 1, 1, 1] }], bodies: [] };`,
    // A 4 x 4 tile of the sprite: its red texel over the left 2 columns, grey 85.
    pixels: [[10, 10, [85, 85, 85]]],
    tolerance: 1,
  },
  {
    name: "a layer's trapezoid narrows toward its bottom edge, row by row",
    // Top edge 100 to 108, bottom edge 102 to 106, 4 high: the left edge runs 100 to 102.
    build: `${prelude} return { ops: [{ kind: m.SCENE_OP.TILES, sheet: 1, group: 0, image: 0, shade: m.SHADE.TEXTURE, blend: m.BLEND.NORMAL, run: { x: 100, y: 100, stepX: 0, stepY: 0, bottomX: 102, bottomStepX: 0, firstX: 0, countX: 1, firstY: 0, countY: 1, width: 8, bottomWidth: 4, height: 4, shift: 0 }, colour: [1, 1, 1, 1] }], bodies: [] };`,
    pixels: [
      [100, 100, RED],
      [107, 100, RED],
      [100, 103, BACKDROP],
      [104, 103, RED],
      [107, 103, BACKDROP],
      [99, 100, BACKDROP],
    ],
  },
  {
    name: "each row of a trapezoid shows the texture's whole width between its edges",
    // Top edge 100 to 140, bottom edge 130 to 140, 20 high, two texels wide. Through the middle of row 104 the shape runs
    // from 106.75 to 140, its texels meeting at 123.4; through the middle of row 114, from 121.75 to 140, meeting at 130.9.
    build: `${prelude} return { ops: [{ kind: m.SCENE_OP.TILES, sheet: 0, group: 0, image: 0, shade: m.SHADE.TEXTURE, blend: m.BLEND.NORMAL, run: { x: 100, y: 100, stepX: 0, stepY: 0, bottomX: 130, bottomStepX: 0, firstX: 0, countX: 1, firstY: 0, countY: 1, width: 40, bottomWidth: 10, height: 20, shift: 0 }, colour: [1, 1, 1, 1] }], bodies: [] };`,
    pixels: [
      [107, 104, RED],
      [122, 104, RED],
      [124, 104, GREEN],
      [139, 104, GREEN],
      [122, 114, BLUE],
      [129, 114, BLUE],
      [132, 114, WHITE],
      [139, 114, WHITE],
    ],
  },
  {
    name: "a clip window cuts what follows it to its rectangle until it is lifted",
    build: `${prelude} return { ops: [
      { kind: m.SCENE_OP.CLIP, x: 25, y: 20, width: 10, height: 40 },
      sprite({ sheet: 1, quad: quadAt(20, 20, 20, 20) }),
      { kind: m.SCENE_OP.NO_CLIP },
      sprite({ sheet: 1, quad: quadAt(20, 50, 20, 4) }),
    ], bodies: [] };`,
    pixels: [
      [24, 30, BACKDROP],
      [25, 30, RED],
      [34, 30, RED],
      [35, 30, BACKDROP],
      [22, 51, RED],
    ],
  },
  {
    name: "a flat rectangle covers what is behind it with its colour",
    build: `${prelude} return { ops: [{ kind: m.SCENE_OP.RECT, quad: quadAt(50, 50, 10, 10), colour: [0, 0, 1, 1] }], bodies: [] };`,
    pixels: [
      [50, 50, BLUE],
      [59, 59, BLUE],
      [60, 60, BACKDROP],
    ],
  },
  {
    name: "a sprite the page has no texture for is left out",
    build: `${prelude} return { ops: [sprite({ sheet: 9 }), sprite({ quad: quadAt(40, 10, 4, 4) })], bodies: [] };`,
    pixels: [
      [10, 10, BACKDROP],
      [40, 10, RED],
    ],
  },
  {
    name: "a 3D body's picture is drawn as a sprite, its colours premultiplied, in order with the others",
    build: `${prelude}
      const body = (over) => sprite({ sheet: m.SHEET_BODY, quad: quadAt(70, 70, 11, 10), ...over });
      return { ops: [
        sprite({ sheet: 1, quad: quadAt(70, 70, 4, 4) }),
        body(),
        sprite({ sheet: 1, quad: quadAt(76, 70, 4, 4), colour: [0, 0, 1, 1] }),
        body({ quad: quadAt(100, 70, 11, 10), mirrorH: true }),
        body({ quad: quadAt(130, 70, 11, 10), shade: m.SHADE.ADD_PASS, colour: [0, 0, 1, 1] }),
      ], bodies: [{ sheet: 0, matrix: [], width: 11, height: 10, skin: 0, skinLength: 0 }] };`,
    pixels: [
      [65, 65, BACKDROP],
      // The body's green square is over the first sprite.
      [71, 71, GREEN],
      [75, 75, GREEN],
      // Half of the green over the backdrop, in the first row only.
      [80, 70, [9, 138, 16]],
      [80, 71, BACKDROP],
      // The sprite after the body is over the body (red times blue is black).
      [77, 71, [0, 0, 0]],
      // Mirrored, the half-covered pixel is on the left.
      [100, 70, [9, 138, 16]],
      [101, 70, GREEN],
      // Its shape alone, as a shadow is.
      [131, 71, BLUE],
      [140, 70, [9, 10, 144]],
    ],
    tolerance: 1,
  },
];

for (const c of cases) {
  test(`pixel: ${c.name}`, async ({ page }) => {
    await page.setContent("<body></body>");
    await page.addScriptTag({ type: "module", content: moduleCode });
    await page.waitForFunction(() => "matchGl" in window);

    const got = await page.evaluate(
      async ({ build, pixels }) => {
        const m = (window as unknown as { matchGl: Record<string, unknown> })
          .matchGl as {
          createMatchGl: (o: unknown) => {
            ready: boolean;
            context: () => unknown;
            addSprite: (s: unknown) => void;
            paint: (
              scene: unknown,
              body: () => unknown,
              lifebar: (layer: number, canvas: HTMLCanvasElement) => boolean,
            ) => HTMLCanvasElement | null;
          };
          SCENE_OP: unknown;
          SHADE: unknown;
          SHEET_BODY: unknown;
          BLEND: unknown;
        };
        const problems: string[] = [];
        const gl = m.createMatchGl({
          view: { width: 320, height: 240 },
          onProblem: (message: string) => problems.push(message),
        });
        if (!gl.ready) return { problems, values: [] as number[][] };
        // The four-texel sprite and a solid red one, which the cases name by sheet.
        const four = new Uint8Array([
          255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255, 255, 255, 255, 255,
        ]);
        gl.addSprite({
          sheet: 0,
          group: 0,
          image: 0,
          remapGroup: -1,
          remapItem: -1,
          width: 2,
          height: 2,
          pixels: four,
        });
        gl.addSprite({
          sheet: 1,
          group: 0,
          image: 0,
          remapGroup: -1,
          remapItem: -1,
          width: 1,
          height: 1,
          pixels: new Uint8Array([255, 0, 0, 255]),
        });
        const scene = new Function("m", `${build}`)(m);
        // A green square of 10 x 10, and right of its first row a half-covered pixel of premultiplied colour.
        const body = () => {
          const context = gl.context() as WebGL2RenderingContext;
          const texels = new Uint8Array(4 * 11 * 10);
          for (let y = 0; y < 10; y++)
            for (let x = 0; x < 10; x++)
              texels.set([0, 255, 0, 255], 4 * (11 * y + x));
          texels.set([0, 128, 0, 128], 4 * 10);
          const texture = context.createTexture();
          context.bindTexture(context.TEXTURE_2D, texture);
          context.texStorage2D(context.TEXTURE_2D, 1, context.RGBA8, 11, 10);
          for (const filter of [
            context.TEXTURE_MIN_FILTER,
            context.TEXTURE_MAG_FILTER,
          ])
            context.texParameteri(context.TEXTURE_2D, filter, context.NEAREST);
          context.texSubImage2D(
            context.TEXTURE_2D,
            0,
            0,
            0,
            11,
            10,
            context.RGBA,
            context.UNSIGNED_BYTE,
            texels,
          );
          return texture;
        };
        const read = document.createElement("canvas");
        read.width = 320;
        read.height = 240;
        const ctx = read.getContext("2d", {
          willReadFrequently: true,
        }) as CanvasRenderingContext2D;
        // As the page does: the picture so far is copied at the marker of a lifebar layer, the rest over it.
        const canvas = gl.paint(scene, body, (_layer, drawnSoFar) => {
          ctx.drawImage(drawnSoFar, 0, 0);
          return true;
        });
        if (canvas === null) return { problems, values: [] as number[][] };
        ctx.drawImage(canvas, 0, 0);
        const values = pixels.map(([x, y]: [number, number, number[]]) =>
          Array.from(ctx.getImageData(x, y, 1, 1).data),
        );
        return { problems, values };
      },
      { build: c.build, pixels: c.pixels },
    );

    expect(got.problems).toEqual([]);
    expect(got.values).toHaveLength(c.pixels.length);
    const tolerance = c.tolerance ?? 0;
    for (const [i, [x, y, want]] of c.pixels.entries()) {
      const have = got.values[i] as number[];
      for (let channel = 0; channel < 3; channel++) {
        expect(
          Math.abs((have[channel] as number) - (want[channel] as number)),
          `pixel (${x}, ${y}) is ${have.slice(0, 3)}, want ${want} (+-${tolerance})`,
        ).toBeLessThanOrEqual(tolerance);
      }
    }
  });
}
