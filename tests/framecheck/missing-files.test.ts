import { describe, expect, it } from "vitest";
import { missingFilesProblem } from "./missing-files.ts";

describe("missingFilesProblem", () => {
  it("is empty when every file was served", () => {
    const answers = [
      { url: "http://localhost:4174/stages/hall3d.glb", status: 200 },
      { url: "http://localhost:4174/index.html", status: 304 },
    ];
    expect(missingFilesProblem(answers)).toBe("");
  });

  it("names each file answered 404, once, with its path", () => {
    const answers = [
      { url: "http://localhost:4174/stages/hall3d.glb", status: 404 },
      { url: "http://localhost:4174/stages/hall3d.glb", status: 404 },
      { url: "http://localhost:4174/sound/hit.wav?x=1", status: 404 },
      { url: "http://localhost:4174/index.html", status: 200 },
    ];
    expect(missingFilesProblem(answers)).toBe(
      "files answered 404 during the check: /sound/hit.wav, /stages/hall3d.glb",
    );
  });

  it("lets through the files the fixture site has not, by design", () => {
    const answers = [
      { url: "http://localhost:4174/lifebar-manifest.json", status: 404 },
      { url: "http://localhost:4174/common/fightfx.air", status: 404 },
      { url: "http://localhost:4174/character/functions.zss", status: 404 },
    ];
    expect(missingFilesProblem(answers)).toBe("");
  });

  it("does not let a missing stage model through", () => {
    const answers = [
      { url: "http://localhost:4174/character/hall3d.glb", status: 404 },
    ];
    expect(missingFilesProblem(answers)).toBe(
      "files answered 404 during the check: /character/hall3d.glb",
    );
  });

  it("does not take another failure for a missing file", () => {
    const answers = [{ url: "http://localhost:4174/a.bin", status: 500 }];
    expect(missingFilesProblem(answers)).toBe("");
  });
});
