import { describe, expect, it, vi } from "vitest";
import { LOADING_BAR, paintLoading } from "./loading-indicator.ts";

function fakeContext() {
  const fills: { style: string; x: number; y: number; w: number; h: number }[] =
    [];
  const texts: string[] = [];
  const ctx = {
    fillStyle: "",
    font: "",
    textAlign: "",
    textBaseline: "",
    fillRect: vi.fn((x: number, y: number, w: number, h: number) => {
      fills.push({ style: String(ctx.fillStyle), x, y, w, h });
    }),
    fillText: vi.fn((text: string) => {
      texts.push(text);
    }),
  };
  return { ctx: ctx as unknown as CanvasRenderingContext2D, fills, texts };
}

describe("paintLoading", () => {
  it("fills the bar's track in proportion to how much is loaded, and writes the label", () => {
    const { ctx, fills, texts } = fakeContext();

    paintLoading(ctx, 960, 720, 0.25, "Loading the match");

    const bar = fills.filter((f) => f.h === LOADING_BAR.height);
    const [track, filled] = bar;
    expect(track.w).toBe(LOADING_BAR.width);
    expect(filled.w).toBe(LOADING_BAR.width / 4);
    expect(filled.x).toBe(track.x);
    expect(texts).toEqual(["Loading the match"]);
  });

  it("centres the bar in the view", () => {
    const { ctx, fills } = fakeContext();

    paintLoading(ctx, 1000, 600, 0.5, "x");

    const track = fills.find((f) => f.h === LOADING_BAR.height);
    expect(track?.x).toBe((1000 - LOADING_BAR.width) / 2);
  });

  it("keeps a fraction outside 0 to 1 inside the track", () => {
    const { ctx, fills } = fakeContext();

    paintLoading(ctx, 960, 720, 1.7, "x");
    paintLoading(ctx, 960, 720, -1, "x");

    const filled = fills.filter((f) => f.h === LOADING_BAR.height);
    // a track then its filled part, for each call
    expect(filled.map((f) => f.w)).toEqual([
      LOADING_BAR.width,
      LOADING_BAR.width,
      LOADING_BAR.width,
      0,
    ]);
  });
});
