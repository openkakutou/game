import { readFileSync } from "node:fs";
import path from "node:path";
import { expect, test } from "@playwright/test";
import ts from "typescript";

/**
 * Pixel checks of `drawLayerPasses` in a real browser canvas (jsdom has no 2D
 * context). Every expected value is worked out by hand from Ikemen GO's
 * renderer (render.go renderWithBlending @ 54d4148a), not from this code's
 * own formula. The passes of each case are what the game core gives the
 * blend (`game.LayerBlendOf`, pinned in its own test).
 *
 * Behind: B = (200, 100, 50), opaque. Sprite colour C = (100, 200, 40).
 * A is the sprite's alpha / 255, s = src / 255 and d = dst / 255.
 */

const source = readFileSync(
  path.join(
    import.meta.dirname,
    "..",
    "..",
    "src",
    "rendering",
    "layer-blend-draw.ts",
  ),
  "utf-8",
);
// The module is plain TypeScript with a type-only import: stripping types is
// enough to run it in the page.
const moduleCode = `${
  ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.ESNext,
      target: ts.ScriptTarget.ES2022,
    },
  }).outputText
}\nwindow.layerBlend = { drawLayerPasses };`;

type Rgb = [number, number, number];
interface Pass {
  shade: "sprite" | "black" | "grey";
  blend: "normal" | "add" | "sub";
  weight: number;
}
interface Case {
  name: string;
  passes: Pass[];
  sprite: [number, number, number, number];
  expected: Rgb;
}

const sprite = (blend: Pass["blend"], weight: number): Pass => ({
  shade: "sprite",
  blend,
  weight,
});
const black = (weight: number): Pass => ({
  shade: "black",
  blend: "normal",
  weight,
});

const cases: Case[] = [
  // out = C * A + B * (1 - A)
  {
    name: "an opaque sprite replaces what is behind",
    passes: [sprite("normal", 1)],
    sprite: [100, 200, 40, 255],
    expected: [100, 200, 40],
  },
  // A = 128/255: 200*.498 + 100*.502 = 149.8; 100*.498 + 200*.502 = 150.2; 50*.498 + 40*.502 = 45.0
  {
    name: "a half-transparent sprite mixes with what is behind",
    passes: [sprite("normal", 1)],
    sprite: [100, 200, 40, 128],
    expected: [150, 150, 45],
  },
  // A transparent pixel (palette index 0 of a masked layer) leaves what is behind.
  {
    name: "a transparent pixel leaves what is behind",
    passes: [sprite("normal", 1)],
    sprite: [0, 0, 0, 0],
    expected: [200, 100, 50],
  },
  // out = B + C * A = (300, 300, 90), clamped to (255, 255, 90)
  {
    name: "add 255,255 adds and clamps",
    passes: [sprite("add", 1)],
    sprite: [100, 200, 40, 255],
    expected: [255, 255, 90],
  },
  // out = B + C * A, A = 128/255: (250.2, 200.4, 70.1)
  {
    name: "add of a half-transparent sprite adds half of it",
    passes: [sprite("add", 1)],
    sprite: [100, 200, 40, 128],
    expected: [250, 200, 70],
  },
  // out = B + C * s, s = 128/255: (250.2, 200.4, 70.1)
  {
    name: "add at src 128 adds half",
    passes: [sprite("add", 128 / 255)],
    sprite: [100, 200, 40, 255],
    expected: [250, 200, 70],
  },
  // d = 0: out = B * (1 - A) + C * A * s = C * s: (50.2, 100.4, 20.1)
  {
    name: "src 128, dst 0 is half-opaque over black",
    passes: [black(1), sprite("add", 128 / 255)],
    sprite: [100, 200, 40, 255],
    expected: [50, 100, 20],
  },
  // add1: out = B * d + C, d = 128/255: (100.4, 50.2, 25.1) + (100, 200, 40) = (200.4, 250.2, 65.1)
  {
    name: "add1 (src 255, dst 128) darkens what is behind by half before adding",
    passes: [black(127 / 255), sprite("add", 1)],
    sprite: [100, 200, 40, 255],
    expected: [200, 250, 65],
  },
  // s = 100/255, d = 50/255: B * d + C * s = (39.2, 19.6, 9.8) + (39.2, 78.4, 15.7) = (78.4, 98, 25.5)
  {
    name: "src 100, dst 50 darkens and adds",
    passes: [black(205 / 255), sprite("add", 100 / 255)],
    sprite: [100, 200, 40, 255],
    expected: [78, 98, 25],
  },
  // out = max(0, B - C * A) = (100, -100 -> 0, 10)
  {
    name: "sub 255,255 subtracts and stops at 0",
    passes: [sprite("sub", 1)],
    sprite: [100, 200, 40, 255],
    expected: [100, 0, 10],
  },
  // s = 100/255 = .392: (200 - 39.2, 100 - 78.4, 50 - 15.7) = (160.8, 21.6, 34.3)
  {
    name: "sub at src 100 subtracts a part of it",
    passes: [sprite("sub", 100 / 255)],
    sprite: [100, 200, 40, 255],
    expected: [161, 22, 34],
  },
  // A = .502: (200 - 50.2, 100 - 100.4 -> 0, 50 - 20.1) = (149.8, 0, 29.9)
  {
    name: "sub with a half-transparent sprite",
    passes: [sprite("sub", 1)],
    sprite: [100, 200, 40, 128],
    expected: [150, 0, 30],
  },
  // alpha 128,128 on sub: d = 127/255, s = 128/255, A = 1:
  // B * d - C * s = (99.6, 49.8, 24.9) - (50.2, 100.4, 20.1) = (49.4, 0, 4.8)
  {
    name: "sub with an alpha of 128,128 darkens and subtracts",
    passes: [black(128 / 255), sprite("sub", 128 / 255)],
    sprite: [100, 200, 40, 255],
    expected: [49, 0, 5],
  },
  // subadd 255,255: max(0, B - mean(C)) + C, mean(C) = 113.33: (86.7, 0, 0) + (100, 200, 40) = (186.7, 200, 40)
  {
    name: "subadd subtracts the grey of the sprite then adds it",
    passes: [{ shade: "grey", blend: "sub", weight: 1 }, sprite("add", 1)],
    sprite: [100, 200, 40, 255],
    expected: [187, 200, 40],
  },
  // A = 128/255 on subadd: B - 113.33 * .502 = (200 - 56.9, 100 - 56.9, 50 - 56.9 -> 0) = (143.1, 43.1, 0)
  //   then + C * A = (50.2, 100.4, 20.1): (193.3, 143.5, 20.1)
  {
    name: "subadd of a half-transparent sprite",
    passes: [{ shade: "grey", blend: "sub", weight: 1 }, sprite("add", 1)],
    sprite: [100, 200, 40, 128],
    expected: [193, 144, 20],
  },
  // A subtraction of a pixel nothing is drawn on gives back what was behind (inverted twice).
  {
    name: "a subtraction of a transparent pixel leaves what is behind",
    passes: [sprite("sub", 1)],
    sprite: [0, 0, 0, 0],
    expected: [200, 100, 50],
  },
];

for (const c of cases) {
  test(`pixel: ${c.name}`, async ({ page }) => {
    await page.setContent("<canvas id=c width=1 height=1></canvas>");
    await page.addScriptTag({ type: "module", content: moduleCode });
    await page.waitForFunction(() => "layerBlend" in window);

    const pixel = await page.evaluate((input) => {
      const canvas = document.getElementById("c") as HTMLCanvasElement;
      const ctx = canvas.getContext("2d", {
        willReadFrequently: true,
      }) as CanvasRenderingContext2D;
      ctx.fillStyle = "rgb(200,100,50)";
      ctx.fillRect(0, 0, 1, 1);
      const pixels = new Uint8Array(input.sprite);
      const spriteCanvas = document.createElement("canvas");
      spriteCanvas.width = 1;
      spriteCanvas.height = 1;
      spriteCanvas
        .getContext("2d")
        ?.putImageData(
          new ImageData(new Uint8ClampedArray(pixels), 1, 1),
          0,
          0,
        );
      const { drawLayerPasses } = (
        window as unknown as {
          layerBlend: { drawLayerPasses: (...args: unknown[]) => void };
        }
      ).layerBlend;
      drawLayerPasses(
        ctx,
        { pixels, width: 1, height: 1 },
        input.passes,
        { x: 0, y: 0, width: 1, height: 1 },
        spriteCanvas,
        (source: HTMLCanvasElement) => ctx.drawImage(source, 0, 0),
      );
      return Array.from(ctx.getImageData(0, 0, 1, 1).data);
    }, c);

    expect(pixel[3]).toBe(255);
    for (let i = 0; i < 3; i++) {
      // Canvas stores premultiplied 8-bit colour: one level of rounding per pass, two with a half-transparent edge.
      expect(
        Math.abs((pixel[i] as number) - (c.expected[i] as number)),
      ).toBeLessThanOrEqual(1);
    }
  });
}
