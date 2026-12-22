import { describe, expect, it } from "vitest";
import type { FighterFrame } from "../wasm/core-types.ts";
import type { BGElement } from "../wasm/stage-types.ts";
import type { Sprite } from "../wasm/types.ts";
import {
  type BuildMatchDrawPlanInput,
  type ImageCommand,
  PLACEHOLDER_SIZE,
  buildFighterDrawCommand,
  buildMatchDrawPlan,
  buildStageElementDrawCommand,
  resolveSpriteFlip,
  splitElementsByLayer,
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

function element(overrides: Partial<BGElement> = {}): BGElement {
  return {
    name: "layer",
    type: "normal",
    sprite: { group: 0, image: 0 },
    actionNumber: 0,
    layerNo: 0,
    startX: 0,
    startY: 0,
    deltaX: 1,
    deltaY: 1,
    tileX: 0,
    tileY: 0,
    tileSpacingX: 0,
    tileSpacingY: 0,
    ...overrides,
  };
}

describe("stageXToCanvasX", () => {
  it("centers stage x=0 at half the local coordinate width", () => {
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

describe("splitElementsByLayer", () => {
  it("puts layerNo 0 elements behind and layerNo 1+ elements in front, preserving relative order", () => {
    const behind1 = element({ name: "behind1", layerNo: 0 });
    const front1 = element({ name: "front1", layerNo: 1 });
    const behind2 = element({ name: "behind2", layerNo: 0 });

    const { behind, front } = splitElementsByLayer([behind1, front1, behind2]);

    expect(behind.map((e) => e.name)).toEqual(["behind1", "behind2"]);
    expect(front.map((e) => e.name)).toEqual(["front1"]);
  });

  it("sorts by layerNo ascending before splitting, not by original array order", () => {
    const front = element({ name: "front", layerNo: 1 });
    const behind = element({ name: "behind", layerNo: 0 });

    const result = splitElementsByLayer([front, behind]);

    expect(result.behind.map((e) => e.name)).toEqual(["behind"]);
    expect(result.front.map((e) => e.name)).toEqual(["front"]);
  });

  it("returns two empty arrays for an empty element list", () => {
    expect(splitElementsByLayer([])).toEqual({ behind: [], front: [] });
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
  const stagePixels = new Map([
    [
      spriteKey(0, 0),
      { pixels: new Uint8Array(64 * 32 * 4), width: 64, height: 32 },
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

  it("scales a layer by how much of the camera it follows: a delta of 1 all of it, 0.5 half, 0 none", () => {
    const zoomed = (deltaX: number, deltaY: number) =>
      buildStageElementDrawCommand(
        element({ startX: 0, startY: 10, deltaX, deltaY }),
        null,
        stagePixels,
        320,
        0,
        0,
        { scale: 0.8, groundY: 150 },
      );

    // x scales about the middle (160), y about the ground line (150).
    const followsAll = zoomed(1, 1);
    expect(followsAll?.canvasX).toBeCloseTo(160 + 0.8 * 0, 9);
    expect(followsAll?.canvasY).toBeCloseTo(150 + 0.8 * (10 - 150), 9);
    expect(followsAll?.scale?.x).toBeCloseTo(0.8, 9);
    expect(followsAll?.scale?.y).toBeCloseTo(0.8, 9);

    const followsHalf = zoomed(0.5, 0.5);
    expect(followsHalf?.canvasY).toBeCloseTo(150 + 0.9 * (10 - 150), 9);
    expect(followsHalf?.scale?.x).toBeCloseTo(0.9, 9);

    const followsNone = zoomed(0, 0);
    expect(followsNone?.canvasY).toBeCloseTo(10, 9);
    expect(followsNone?.scale).toEqual({ x: 1, y: 1 });
  });

  it("converts the ground line from view pixels to the stage's units for the layers", () => {
    const plan = buildMatchDrawPlan({
      elements: [element({ startY: 10, deltaX: 1, deltaY: 1 })],
      resolvedAnimSpriteByElementIndex: new Map(),
      fighters: [],
      fighterSpriteMetaByKey: [],
      fighterPixelsByKey: [],
      stagePixelsByKey: stagePixels,
      groundY: 190,
      viewWidth: 320,
      fighterCameraX: 0,
      localCoordWidth: 1280,
      cameraX: 0,
      cameraY: 0,
      zoom: { scale: 0.5, groundY: 190 },
      stageFit: { scale: 0.25, shift: 60 },
    });

    // The ground line, 190 in the view, is (190 - 60) / 0.25 = 520 in the stage's units.
    expect(plan[0]).toMatchObject({
      space: "stage",
      canvasX: 640,
      canvasY: 520 + 0.5 * (10 - 520),
    });
  });
});

describe("buildStageElementDrawCommand", () => {
  const pixelsByKey = new Map([
    [
      spriteKey(0, 0),
      { pixels: new Uint8Array(64 * 32 * 4), width: 64, height: 32 },
    ],
  ]);

  it("draws a normal/parallax element at its configured start position, axis untreated", () => {
    const cmd = buildStageElementDrawCommand(
      element({ startX: 10, startY: 20 }),
      null,
      pixelsByKey,
      400,
      0,
      0,
    );

    expect(cmd).toEqual({
      kind: "sprite",
      space: "stage",
      canvasX: stageXToCanvasX(10, 400),
      canvasY: 20,
      axisX: 0,
      axisY: 0,
      width: 64,
      height: 32,
      pixels: pixelsByKey.get(spriteKey(0, 0))?.pixels,
      flipH: false,
      flipV: false,
    });
  });

  it("draws nothing for an anim element with no resolved sprite (no matching action block)", () => {
    const cmd = buildStageElementDrawCommand(
      element({ type: "anim", actionNumber: 5 }),
      null,
      pixelsByKey,
      400,
      0,
      0,
    );

    expect(cmd).toBeNull();
  });

  it("draws nothing for an anim element resolved to the blank sentinel", () => {
    const cmd = buildStageElementDrawCommand(
      element({ type: "anim", actionNumber: 5 }),
      { group: -1, image: -1 },
      pixelsByKey,
      400,
      0,
      0,
    );

    expect(cmd).toBeNull();
  });

  it("draws an anim element's currently resolved sprite when present", () => {
    const cmd = buildStageElementDrawCommand(
      element({ type: "anim", actionNumber: 5, startX: 0, startY: 0 }),
      { group: 0, image: 0 },
      pixelsByKey,
      400,
      0,
      0,
    );

    expect(cmd?.kind).toBe("sprite");
  });

  it("degrades to a placeholder when the sprite reference fails to resolve", () => {
    const cmd = buildStageElementDrawCommand(
      element({ sprite: { group: 99, image: 99 } }),
      null,
      pixelsByKey,
      400,
      0,
      0,
    );

    expect(cmd?.kind).toBe("placeholder");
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

  it("moves a background element by its own deltaX share of the camera", () => {
    const follows = buildStageElementDrawCommand(
      element({ startX: 10, deltaX: 1 }),
      null,
      pixelsByKey,
      400,
      40,
      0,
    );
    const farAway = buildStageElementDrawCommand(
      element({ startX: 10, deltaX: 0.5 }),
      null,
      pixelsByKey,
      400,
      40,
      0,
    );
    const fixed = buildStageElementDrawCommand(
      element({ startX: 10, deltaX: 0 }),
      null,
      pixelsByKey,
      400,
      40,
      0,
    );

    expect(follows?.canvasX).toBe(170); // 200 + 10 - 40
    expect(farAway?.canvasX).toBe(190); // 200 + 10 - 20
    expect(fixed?.canvasX).toBe(210);
  });

  it("moves a background element by its own deltaY share of the camera's height, down positive", () => {
    const place = (deltaY: number) =>
      buildStageElementDrawCommand(
        element({ startY: 412, deltaY }),
        null,
        pixelsByKey,
        400,
        0,
        -80,
      );

    expect(place(1)?.canvasY).toBe(492); // 412 - (-80)
    expect(place(0.5)?.canvasY).toBe(452); // 412 - (-80 * 0.5)
    expect(place(0)?.canvasY).toBe(412);
  });
});

describe("buildMatchDrawPlan", () => {
  it("orders behind-layer elements, then both fighters (P1 before P2), then front-layer elements", () => {
    const pixelsByKey = new Map([
      [spriteKey(0, 0), { pixels: new Uint8Array(4), width: 1, height: 1 }],
    ]);
    const spriteMetaByKey = new Map([
      [spriteKey(0, 0), sprite({ width: 1, height: 1 })],
    ]);

    const plan = buildMatchDrawPlan({
      elements: [
        element({ name: "sky", layerNo: 0 }),
        element({ name: "foreground-fence", layerNo: 1 }),
      ],
      resolvedAnimSpriteByElementIndex: new Map(),
      fighters: [
        { position: { x: -10, y: 0 }, facing: 1, frame: frame(), sheet: 0 },
        { position: { x: 10, y: 0 }, facing: -1, frame: frame(), sheet: 1 },
      ],
      fighterSpriteMetaByKey: [spriteMetaByKey, spriteMetaByKey],
      fighterPixelsByKey: [pixelsByKey, pixelsByKey],
      stagePixelsByKey: pixelsByKey,
      groundY: 100,
      viewWidth: 400,
      fighterCameraX: 0,
      localCoordWidth: 400,
      cameraX: 0,
      cameraY: 0,
    });

    // sky, P1, P2, fence -- behind/fighters/front ordering.
    expect(plan).toHaveLength(4);
    const images = plan as ImageCommand[];
    expect(images[0].canvasY).toBe(0); // sky's startY
    expect(images[1].canvasX).toBe(stageXToCanvasX(-10, 400)); // P1
    expect(images.map((c) => c.space)).toEqual([
      "stage",
      "fighter",
      "fighter",
      "stage",
    ]);
    expect(images[2].canvasX).toBe(stageXToCanvasX(10, 400)); // P2
    expect(images[3].canvasY).toBe(0); // fence's startY
  });

  it("skips a fighter draw command entirely for a blank current frame", () => {
    const plan = buildMatchDrawPlan({
      elements: [],
      resolvedAnimSpriteByElementIndex: new Map(),
      fighters: [
        {
          position: { x: 0, y: 0 },
          facing: 1,
          frame: frame({ group: -1, image: -1 }),
          sheet: 0,
        },
        {
          position: { x: 0, y: 0 },
          facing: -1,
          frame: frame({ group: -1, image: -1 }),
          sheet: 1,
        },
      ],
      fighterSpriteMetaByKey: [new Map(), new Map()],
      fighterPixelsByKey: [new Map(), new Map()],
      stagePixelsByKey: new Map(),
      groundY: 0,
      viewWidth: 400,
      fighterCameraX: 0,
      localCoordWidth: 400,
      cameraX: 0,
      cameraY: 0,
    });

    expect(plan).toHaveLength(0);
  });
});

describe("buildMatchDrawPlan with blended stage layers", () => {
  const masked = {
    pixels: new Uint8Array([1, 2, 3, 0]),
    width: 1,
    height: 1,
  };
  const opaque = {
    pixels: new Uint8Array([7, 8, 9, 255]),
    width: 1,
    height: 1,
  };
  const plain = { shade: "sprite", blend: "normal", weight: 1 } as const;
  const fog = [
    { shade: "black", blend: "normal", weight: 0.5 },
    { shade: "sprite", blend: "add", weight: 1 },
  ] as const;

  function plan(
    layers: BuildMatchDrawPlanInput["stageLayers"],
  ): ImageCommand[] {
    return buildMatchDrawPlan({
      elements: [
        element({ name: "sky", layerNo: 0 }),
        element({ name: "fog", layerNo: 1 }),
      ],
      resolvedAnimSpriteByElementIndex: new Map(),
      fighters: [],
      fighterSpriteMetaByKey: [],
      fighterPixelsByKey: [],
      stagePixelsByKey: new Map([[spriteKey(0, 0), masked]]),
      stageUnmaskedPixelsByKey: new Map([[spriteKey(0, 0), opaque]]),
      stageLayers: layers,
      groundY: 0,
      viewWidth: 400,
      fighterCameraX: 0,
      localCoordWidth: 400,
      cameraX: 0,
      cameraY: 0,
    }) as ImageCommand[];
  }

  it("carries a layer's passes on its command and draws a plain layer with none", () => {
    const [sky, fogged] = plan([
      { group: 0, image: 0, masked: true, passes: [plain] },
      { group: 0, image: 0, masked: true, passes: [...fog] },
    ]);

    expect(sky?.passes).toBeUndefined();
    expect(fogged?.passes).toEqual(fog);
  });

  it("takes the pixels of a layer drawn with mask -1 from the opaque decoding", () => {
    const [sky, fogged] = plan([
      { group: 0, image: 0, masked: false, passes: [plain] },
      { group: 0, image: 0, masked: true, passes: [plain] },
    ]);

    expect(sky?.pixels).toBe(opaque.pixels);
    expect(fogged?.pixels).toBe(masked.pixels);
  });

  it("draws every layer masked and plain when the core sends none", () => {
    const [sky] = plan(undefined);

    expect(sky?.pixels).toBe(masked.pixels);
    expect(sky?.passes).toBeUndefined();
  });
});

describe("buildMatchDrawPlan with 3D fighters", () => {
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

  function planOf(fighters: BuildMatchDrawPlanInput["fighters"]) {
    return buildMatchDrawPlan({
      elements: [],
      resolvedAnimSpriteByElementIndex: new Map(),
      fighters,
      fighterSpriteMetaByKey: [spriteMeta, spriteMeta],
      fighterPixelsByKey: [pixelsByKey, pixelsByKey],
      stagePixelsByKey: pixelsByKey,
      groundY: 100,
      viewWidth: 400,
      fighterCameraX: 0,
      localCoordWidth: 400,
      cameraX: 0,
      cameraY: 0,
    });
  }

  it("draws a 3D fighter between the sprites of the fighters before and after it", () => {
    const plan = planOf([
      { position: { x: -10, y: 0 }, facing: 1, frame: frame(), sheet: 0 },
      {
        position: { x: 10, y: 0 },
        facing: -1,
        frame: threeD,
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
        sheet: 0,
        model: { slot: 0 },
      },
      { position: { x: 10, y: 0 }, facing: -1, frame: frame(), sheet: 1 },
    ]);

    expect(plan.map((c) => c.kind)).toEqual(["model", "sprite"]);
  });

  it("shows the placeholder for a 3D frame whose body cannot be drawn", () => {
    const plan = planOf([
      { position: { x: 10, y: 0 }, facing: 1, frame: threeD, sheet: 0 },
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
