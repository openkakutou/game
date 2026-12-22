import { describe, expect, it } from "vitest";
import type { FighterFrame } from "../wasm/core-types.ts";
import type { Sprite } from "../wasm/types.ts";
import {
  type BuildFighterDrawPlanInput,
  type ImageCommand,
  PLACEHOLDER_SIZE,
  buildFighterDrawCommand,
  buildFighterDrawPlan,
  resolveSpriteFlip,
  spriteKey,
  stageXToCanvasX,
} from "./scene-composition.ts";

function frame(overrides: Partial<FighterFrame> = {}): FighterFrame {
  return {
    group: 0,
    image: 0,
    x: 0,
    y: 0,
    flip: "",
    blend: "",
    ...overrides,
  };
}

function sprite(overrides: Partial<Sprite> = {}): Sprite {
  return {
    group: 0,
    image: 0,
    width: 40,
    height: 80,
    axisX: 20,
    axisY: 79,
    palette: 0,
    ...overrides,
  };
}

describe("stageXToCanvasX", () => {
  it("centers stage x=0 at half the view's width", () => {
    expect(stageXToCanvasX(0, 400)).toBe(200);
    expect(stageXToCanvasX(-50, 400)).toBe(150);
    expect(stageXToCanvasX(50, 400)).toBe(250);
  });
});

describe("spriteKey", () => {
  it("produces a stable, distinct key per (group, image) pair", () => {
    expect(spriteKey(0, 1)).toBe(spriteKey(0, 1));
    expect(spriteKey(0, 1)).not.toBe(spriteKey(1, 0));
  });
});

describe("resolveSpriteFlip", () => {
  it("mirrors horizontally when facing left, with no frame flip", () => {
    expect(resolveSpriteFlip(-1, "")).toEqual({ flipH: true, flipV: false });
  });

  it("does not mirror horizontally when facing right, with no frame flip", () => {
    expect(resolveSpriteFlip(1, "")).toEqual({ flipH: false, flipV: false });
  });

  it("combines facing and frame flip as an XOR on the horizontal axis", () => {
    // Facing left AND the frame's own H flip cancel out.
    expect(resolveSpriteFlip(-1, "H")).toEqual({ flipH: false, flipV: false });
  });

  it("applies vertical flip independently of facing", () => {
    expect(resolveSpriteFlip(1, "V")).toEqual({ flipH: false, flipV: true });
    expect(resolveSpriteFlip(-1, "HV")).toEqual({ flipH: false, flipV: true });
  });
});

describe("buildFighterDrawCommand", () => {
  const spriteMetaByKey = new Map([[spriteKey(0, 0), sprite()]]);
  const pixelsByKey = new Map([
    [
      spriteKey(0, 0),
      { pixels: new Uint8Array(40 * 80 * 4), width: 40, height: 80 },
    ],
  ]);

  it("returns null for a blank frame (MUGEN's no-sprite-shown sentinel)", () => {
    const cmd = buildFighterDrawCommand(
      { x: 0, y: 0 },
      1,
      frame({ group: -1, image: -1 }),
      spriteMetaByKey,
      pixelsByKey,
      200,
      400,
      0,
    );

    expect(cmd).toBeNull();
  });

  it("places the sprite's axis point at the fighter's mapped canvas position", () => {
    const cmd = buildFighterDrawCommand(
      { x: 10, y: 0 },
      1,
      frame(),
      spriteMetaByKey,
      pixelsByKey,
      200, // zOffset
      400, // localCoordWidth
      0, // cameraX
    );

    expect(cmd).not.toBeNull();
    expect(cmd?.canvasX).toBe(stageXToCanvasX(10, 400));
    expect(cmd?.canvasY).toBe(200); // zOffset - y(0)
    expect(cmd?.axisX).toBe(20);
    expect(cmd?.axisY).toBe(79);
    expect(cmd?.kind).toBe("sprite");
  });

  it("maps a fighter's vertical position (upward-positive) below the ground line correctly", () => {
    const cmd = buildFighterDrawCommand(
      { x: 0, y: 50 }, // 50 units airborne
      1,
      frame(),
      spriteMetaByKey,
      pixelsByKey,
      200,
      400,
      0,
    );

    expect(cmd?.canvasY).toBe(150); // zOffset(200) - y(50)
  });

  it("degrades to a placeholder when the sprite reference has no metadata at all", () => {
    const cmd = buildFighterDrawCommand(
      { x: 0, y: 0 },
      1,
      frame({ group: 9, image: 9 }),
      spriteMetaByKey,
      pixelsByKey,
      200,
      400,
      0,
    );

    expect(cmd?.kind).toBe("placeholder");
    expect(cmd?.axisX).toBe(PLACEHOLDER_SIZE / 2);
  });

  it("degrades to a metadata-sized placeholder when metadata exists but pixels failed to resolve", () => {
    const cmd = buildFighterDrawCommand(
      { x: 0, y: 0 },
      1,
      frame(),
      spriteMetaByKey,
      new Map(), // no resolved pixels at all
      200,
      400,
      0,
    );

    expect(cmd?.kind).toBe("placeholder");
    expect(cmd?.axisX).toBe(20);
    expect(cmd?.axisY).toBe(79);
  });

  it("draws the fixed-size placeholder at the fighter's position, flipped by facing, when the core has no frame", () => {
    const cmd = buildFighterDrawCommand(
      { x: 10, y: 50 },
      -1,
      null,
      spriteMetaByKey,
      pixelsByKey,
      200,
      400,
      0,
    );

    expect(cmd).toMatchObject({
      kind: "placeholder",
      canvasX: stageXToCanvasX(10, 400),
      canvasY: 150,
      axisX: PLACEHOLDER_SIZE / 2,
      axisY: PLACEHOLDER_SIZE / 2,
      width: PLACEHOLDER_SIZE,
      height: PLACEHOLDER_SIZE,
      flipH: true,
      flipV: false,
    });
  });

  it("passes through facing/frame flip resolution", () => {
    const cmd = buildFighterDrawCommand(
      { x: 0, y: 0 },
      -1, // facing left
      frame(),
      spriteMetaByKey,
      pixelsByKey,
      200,
      400,
      0,
    );

    expect(cmd?.flipH).toBe(true);
    expect(cmd?.flipV).toBe(false);
  });
});

describe("the camera's zoom", () => {
  const spriteMetaByKey = new Map([[spriteKey(0, 0), sprite()]]);
  const fighterPixels = new Map([
    [
      spriteKey(0, 0),
      { pixels: new Uint8Array(40 * 80 * 4), width: 40, height: 80 },
    ],
  ]);

  it("moves a fighter toward the middle of the view and the ground line, and scales it", () => {
    // 30 right of a camera at 20, 30 up, the ground at 190 with the camera 15 raised (205).
    const cmd = buildFighterDrawCommand(
      { x: 50, y: 30 },
      1,
      frame(),
      spriteMetaByKey,
      fighterPixels,
      205,
      320,
      20,
      { scale: 0.8, groundY: 190 },
    );

    // 160 + 0.8 * 30, and 190 + 0.8 * (205 - 30 - 190).
    expect(cmd?.canvasX).toBeCloseTo(184, 9);
    expect(cmd?.canvasY).toBeCloseTo(178, 9);
    expect(cmd?.scale).toEqual({ x: 0.8, y: 0.8 });
  });

  it("leaves a fighter as it was when the stage does not zoom", () => {
    const cmd = buildFighterDrawCommand(
      { x: 50, y: 30 },
      1,
      frame(),
      spriteMetaByKey,
      fighterPixels,
      205,
      320,
      20,
    );

    expect(cmd?.canvasX).toBe(190);
    expect(cmd?.canvasY).toBe(175);
    expect(cmd).not.toHaveProperty("scale");
  });
});

describe("a fighter written in another localcoord", () => {
  const spriteMetaByKey = new Map([[spriteKey(0, 0), sprite()]]);
  const fighterPixels = new Map([
    [
      spriteKey(0, 0),
      { pixels: new Uint8Array(40 * 80 * 4), width: 40, height: 80 },
    ],
  ]);

  it("draws its sprite at the ratio the core gives, about the point of its axis", () => {
    const cmd = buildFighterDrawCommand(
      { x: 50, y: 30 },
      1,
      frame(),
      spriteMetaByKey,
      fighterPixels,
      205,
      320,
      20,
      undefined,
      [0.375, 0.45],
    );

    expect(cmd?.canvasX).toBe(190);
    expect(cmd?.canvasY).toBe(175);
    expect(cmd?.scale).toEqual({ x: 0.375, y: 0.45 });
  });

  it("scales by the camera's zoom as well", () => {
    const cmd = buildFighterDrawCommand(
      { x: 50, y: 30 },
      1,
      frame(),
      spriteMetaByKey,
      fighterPixels,
      205,
      320,
      20,
      { scale: 0.8, groundY: 190 },
      [0.5, 0.25],
    );

    expect(cmd?.scale?.x).toBeCloseTo(0.4, 9);
    expect(cmd?.scale?.y).toBeCloseTo(0.2, 9);
  });
});

describe("camera", () => {
  const pixelsByKey = new Map([
    [spriteKey(0, 0), { pixels: new Uint8Array(4), width: 1, height: 1 }],
  ]);

  it("moves a fighter on the canvas opposite to the camera, one pixel per camera pixel", () => {
    const cmd = buildFighterDrawCommand(
      { x: 100, y: 0 },
      1,
      frame(),
      new Map([[spriteKey(0, 0), sprite()]]),
      pixelsByKey,
      200,
      400,
      30,
    );

    expect(cmd?.canvasX).toBe(270); // 200 centre + 100 - 30
  });
});

describe("buildFighterDrawPlan", () => {
  it("orders the fighters, P1 before P2, each at its own place", () => {
    const pixelsByKey = new Map([
      [spriteKey(0, 0), { pixels: new Uint8Array(4), width: 1, height: 1 }],
    ]);
    const spriteMetaByKey = new Map([
      [spriteKey(0, 0), sprite({ width: 1, height: 1 })],
    ]);

    const plan = buildFighterDrawPlan({
      fighters: [
        {
          position: { x: -10, y: 0 },
          facing: 1,
          frame: frame(),
          scale: [1, 1],
          sheet: 0,
        },
        {
          position: { x: 10, y: 0 },
          facing: -1,
          frame: frame(),
          scale: [1, 1],
          sheet: 1,
        },
      ],
      fighterSpriteMetaByKey: [spriteMetaByKey, spriteMetaByKey],
      fighterPixelsByKey: [pixelsByKey, pixelsByKey],
      groundY: 100,
      viewWidth: 400,
      cameraX: 0,
    });

    expect((plan as ImageCommand[]).map((c) => c.canvasX)).toEqual([
      stageXToCanvasX(-10, 400),
      stageXToCanvasX(10, 400),
    ]);
  });

  it("skips a fighter draw command entirely for a blank current frame", () => {
    const plan = buildFighterDrawPlan({
      fighters: [
        {
          position: { x: 0, y: 0 },
          facing: 1,
          frame: frame({ group: -1, image: -1 }),
          scale: [1, 1],
          sheet: 0,
        },
        {
          position: { x: 0, y: 0 },
          facing: -1,
          frame: frame({ group: -1, image: -1 }),
          scale: [1, 1],
          sheet: 1,
        },
      ],
      fighterSpriteMetaByKey: [new Map(), new Map()],
      fighterPixelsByKey: [new Map(), new Map()],
      groundY: 0,
      viewWidth: 400,
      cameraX: 0,
    });

    expect(plan).toHaveLength(0);
  });
});

describe("buildFighterDrawPlan with 3D fighters", () => {
  const threeD = frame({
    group: -1,
    image: -1,
    pose: { clip: "Fight_Idle_Loop", tick: 3 },
  });
  const pixelsByKey = new Map([
    [spriteKey(0, 0), { pixels: new Uint8Array(4), width: 1, height: 1 }],
  ]);
  const spriteMeta = new Map([
    [spriteKey(0, 0), sprite({ width: 1, height: 1 })],
  ]);

  function planOf(fighters: BuildFighterDrawPlanInput["fighters"]) {
    return buildFighterDrawPlan({
      fighters,
      fighterSpriteMetaByKey: [spriteMeta, spriteMeta],
      fighterPixelsByKey: [pixelsByKey, pixelsByKey],
      groundY: 100,
      viewWidth: 400,
      cameraX: 0,
    });
  }

  it("draws a 3D fighter between the sprites of the fighters before and after it", () => {
    const plan = planOf([
      {
        position: { x: -10, y: 0 },
        facing: 1,
        frame: frame(),
        scale: [1, 1],
        sheet: 0,
      },
      {
        position: { x: 10, y: 0 },
        facing: -1,
        frame: threeD,
        scale: [1, 1],
        sheet: 1,
        model: { slot: 1 },
      },
    ]);

    expect(plan.map((c) => c.kind)).toEqual(["sprite", "model"]);
    expect(plan[1]).toEqual({
      kind: "model",
      model: { slot: 1, sheet: 1 },
    });
  });

  it("puts a 3D fighter first when it is the first fighter", () => {
    const plan = planOf([
      {
        position: { x: -10, y: 0 },
        facing: 1,
        frame: threeD,
        scale: [1, 1],
        sheet: 0,
        model: { slot: 0 },
      },
      {
        position: { x: 10, y: 0 },
        facing: -1,
        frame: frame(),
        scale: [1, 1],
        sheet: 1,
      },
    ]);

    expect(plan.map((c) => c.kind)).toEqual(["model", "sprite"]);
  });

  it("shows the placeholder for a 3D frame whose body cannot be drawn", () => {
    const plan = planOf([
      {
        position: { x: 10, y: 0 },
        facing: 1,
        frame: threeD,
        scale: [1, 1],
        sheet: 0,
      },
    ]);

    expect(plan).toHaveLength(1);
    expect(plan[0]).toMatchObject({
      kind: "placeholder",
      canvasX: stageXToCanvasX(10, 400),
      canvasY: 100,
      width: PLACEHOLDER_SIZE,
    });
  });
});
