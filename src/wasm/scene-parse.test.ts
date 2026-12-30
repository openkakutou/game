import { describe, expect, it } from "vitest";
import { BLEND, SCENE_OP, SHADE, SHEET_BODY } from "./core-types.ts";
import { parseScene } from "./scene-parse.ts";

const quad = [1, 2, 3, 2, 3, 4, 1, 4];

describe("a scene", () => {
  it("reads a flat colour, a sprite with its flags, a layer tile, a clip and a body", () => {
    const scene = parseScene({
      ops: [
        [0, ...quad, 0, 0, 0, 0.5],
        // flags 3: mirrored both ways; mode 9 = shade 1 (add pass) + 4 * blend 2 (subtract)
        [1, 1, 5, 7, 3, 9, ...quad, 1, 1, 1, 1],
        [
          2, -4, 0, 2, 2, 10, 30, 20, 0, 11, 0, 0, 2, 0, 1, 20, 22, 40, 3, 1, 1,
          1, 0.5,
        ],
        [3, 0, 8, 320, 100],
        [4],
        [5, 1],
        [1, -6, 0, 0, 0, 0, ...quad, 1, 1, 1, 1],
      ],
      bodies: [
        [1, ...Array.from({ length: 16 }, (_, i) => i), 80, 120.5, 24, 12],
      ],
    });
    expect(scene).toEqual({
      ops: [
        { kind: SCENE_OP.RECT, quad, colour: [0, 0, 0, 0.5] },
        {
          kind: SCENE_OP.SPRITE,
          sheet: 1,
          group: 5,
          image: 7,
          mirrorH: true,
          mirrorV: true,
          remap: null,
          shade: SHADE.ADD_PASS,
          blend: BLEND.SUB,
          quad,
          colour: [1, 1, 1, 1],
          tint: null,
        },
        {
          kind: SCENE_OP.TILES,
          sheet: -4,
          group: 0,
          image: 2,
          shade: SHADE.GREY,
          blend: BLEND.NORMAL,
          run: {
            x: 10,
            y: 30,
            stepX: 20,
            stepY: 0,
            bottomX: 11,
            bottomStepX: 0,
            firstX: 0,
            countX: 2,
            firstY: 0,
            countY: 1,
            width: 20,
            bottomWidth: 22,
            height: 40,
            shift: 3,
          },
          colour: [1, 1, 1, 0.5],
          tint: null,
        },
        { kind: SCENE_OP.CLIP, x: 0, y: 8, width: 320, height: 100 },
        { kind: SCENE_OP.NO_CLIP },
        { kind: SCENE_OP.STAGE_MODEL, front: true },
        {
          kind: SCENE_OP.SPRITE,
          sheet: SHEET_BODY,
          group: 0,
          image: 0,
          mirrorH: false,
          mirrorV: false,
          remap: null,
          shade: SHADE.TEXTURE,
          blend: BLEND.NORMAL,
          quad,
          colour: [1, 1, 1, 1],
          tint: null,
        },
      ],
      bodies: [
        {
          sheet: 1,
          matrix: Array.from({ length: 16 }, (_, i) => i),
          width: 80,
          height: 120.5,
          skin: 24,
          skinLength: 12,
        },
      ],
    });
  });

  it("reads the marker of a lifebar layer and refuses one of a layer that does not exist", () => {
    expect(
      parseScene({
        ops: [
          [6, -1],
          [6, 2],
        ],
        bodies: [],
      }),
    ).toEqual({
      ops: [
        { kind: SCENE_OP.LIFEBAR, layer: -1 },
        { kind: SCENE_OP.LIFEBAR, layer: 2 },
      ],
      bodies: [],
    });
    expect(typeof parseScene({ ops: [[6, 3]], bodies: [] })).toBe("string");
    expect(typeof parseScene({ ops: [[6]], bodies: [] })).toBe("string");
  });

  it("reads the tint a layer's copies carry after their colour, and refuses the op without it", () => {
    // mode 3 = PalFX, normal blend; the run, then the colour
    const tiles = [2, -4, 0, 2, 3, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 20, 20, 40, 0];
    const colour = [1, 1, 1, 1];
    const tint = [1, 0, 0, 0, 0, 0, 0.75, 0, 0];
    const scene = parseScene({
      ops: [[...tiles, ...colour, ...tint]],
      bodies: [],
    });
    if (typeof scene === "string") throw new Error(scene);
    expect(scene.ops[0]).toMatchObject({
      kind: SCENE_OP.TILES,
      tint: {
        mul: [1, 0, 0],
        add: [0, 0, 0],
        gray: 0.75,
        hue: 0,
        invert: false,
      },
    });
    expect(
      typeof parseScene({ ops: [[...tiles, ...colour]], bodies: [] }),
    ).toBe("string");
  });

  it("reads the remap and the tint a sprite carries after its colour", () => {
    // flags 4 = remapped; mode 3 = PalFX, normal blend
    const scene = parseScene({
      ops: [
        [
          1,
          0,
          9,
          1,
          4,
          3,
          ...quad,
          1,
          1,
          1,
          0.25,
          2,
          6,
          1,
          0.5,
          0.25,
          0,
          0.125,
          0,
          0.5,
          0.75,
          1,
        ],
      ],
      bodies: [],
    });
    expect(scene).toMatchObject({
      ops: [
        {
          remap: { group: 2, item: 6 },
          shade: SHADE.PAL_FX,
          colour: [1, 1, 1, 0.25],
          tint: {
            mul: [1, 0.5, 0.25],
            add: [0, 0.125, 0],
            gray: 0.5,
            hue: 0.75,
            invert: true,
          },
        },
      ],
    });
  });

  it("refuses a scene that is not an object with ops and bodies", () => {
    for (const value of [
      null,
      3,
      [],
      { ops: [] },
      { bodies: [] },
      { ops: {}, bodies: [] },
    ]) {
      expect(typeof parseScene(value)).toBe("string");
    }
  });

  it("refuses a PalFX sprite whose tint is missing, and one that has a tint it cannot have", () => {
    const palFx = [1, 0, 9, 1, 0, 3, ...quad, 1, 1, 1, 1];
    expect(typeof parseScene({ ops: [palFx], bodies: [] })).toBe("string");
    const plainWithTint = [
      1,
      0,
      9,
      1,
      0,
      0,
      ...quad,
      1,
      1,
      1,
      1,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
    ];
    expect(typeof parseScene({ ops: [plainWithTint], bodies: [] })).toBe(
      "string",
    );
  });

  it("refuses a number that is not finite", () => {
    expect(
      typeof parseScene({
        ops: [[0, ...quad.slice(0, 7), null, 0, 0, 0, 1]],
        bodies: [],
      }),
    ).toBe("string");
  });
});
