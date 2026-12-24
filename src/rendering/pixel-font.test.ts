import { describe, expect, it } from "vitest";
import { type PixelFont, drawPixelText, pixelTextWidth } from "./pixel-font.ts";

// "A" of the native font: ".###. #...# #...# ##### #...# #...# #...#".
const font: PixelFont = {
  width: 6,
  height: 7,
  glyphs: { A: [14, 17, 17, 31, 17, 17, 17], "!": [4, 4, 4, 4, 4, 0, 4] },
};

function recordingContext() {
  const rects: [number, number, number, number][] = [];
  const ctx = {
    fillStyle: "",
    fillRect: (x: number, y: number, w: number, h: number) => {
      rects.push([x, y, w, h]);
    },
  };
  return {
    ctx: ctx as unknown as CanvasRenderingContext2D,
    rects,
    style: () => ctx.fillStyle,
  };
}

describe("drawPixelText", () => {
  it("fills a rectangle for each lit pixel of a glyph, at its place and scale", () => {
    const { ctx, rects, style } = recordingContext();

    drawPixelText(ctx, font, "a", 10, 20, 2, "red");

    // 3 + 2 + 2 + 5 + 2 + 2 + 2 lit pixels
    expect(rects).toHaveLength(18);
    expect(rects[0]).toEqual([10 + 1 * 2, 20, 2, 2]); // the top row's first lit column is the second
    expect(rects).toContainEqual([10, 20 + 3 * 2, 2, 2]); // the bar of the A's fourth row starts at the left edge
    expect(style()).toBe("red");
  });

  it("advances a character's width, and leaves a character the font lacks empty", () => {
    const { ctx, rects } = recordingContext();

    drawPixelText(ctx, font, "?A", 0, 0, 1, "#fff");

    // "?" draws nothing; the A starts one advance (6) on
    expect(Math.min(...rects.map((r) => r[0]))).toBe(6);
  });

  it("measures a text in font pixels", () => {
    expect(pixelTextWidth(font, "Round 1")).toBe(42);
  });
});
