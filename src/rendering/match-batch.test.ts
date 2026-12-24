import { describe, expect, it } from "vitest";
import { BLEND, SCENE_OP, SHADE } from "../wasm/core-types.ts";
import type { Scene, SceneOp } from "../wasm/core-types.ts";
import { MODE, createBatchBuilder } from "./match-batch.ts";

const QUAD = [10, 20, 30, 20, 30, 40, 10, 40];
const WHITE = [1, 1, 1, 1];

function scene(...ops: SceneOp[]): Scene {
  return { ops, bodies: [] };
}

function sprite(over: Partial<Extract<SceneOp, { kind: 1 }>> = {}): SceneOp {
  return {
    kind: SCENE_OP.SPRITE,
    sheet: 0,
    group: 0,
    image: 0,
    mirrorH: false,
    mirrorV: false,
    remap: null,
    shade: SHADE.TEXTURE,
    blend: BLEND.NORMAL,
    quad: QUAD,
    colour: WHITE,
    tint: null,
    ...over,
  };
}

const textures = new Map<string, string>([
  ["0,0,0", "fighter"],
  ["1,0,0", "other"],
  ["-4,0,0", "stage"],
]);
const textureOf = (sheet: number, group: number, image: number) =>
  textures.get(`${sheet},${group},${image}`);

describe("the batches of a scene", () => {
  it("lays a sprite's two triangles over its corners, the texture from its top left", () => {
    const built = createBatchBuilder<string>().build(
      scene(sprite()),
      textureOf,
    );
    expect(built.vertexCount).toBe(6);
    const at = (vertex: number) =>
      Array.from(built.vertices.subarray(vertex * 8, vertex * 8 + 8));
    // top left, top right, bottom right, then top left, bottom right, bottom left
    expect(at(0)).toEqual([10, 20, 0, 0, 1, 1, 1, 1]);
    expect(at(1)).toEqual([30, 20, 1, 0, 1, 1, 1, 1]);
    expect(at(2)).toEqual([30, 40, 1, 1, 1, 1, 1, 1]);
    expect(at(3)).toEqual([10, 20, 0, 0, 1, 1, 1, 1]);
    expect(at(4)).toEqual([30, 40, 1, 1, 1, 1, 1, 1]);
    expect(at(5)).toEqual([10, 40, 0, 1, 1, 1, 1, 1]);
  });

  it("reads the texture back to front when the op says mirrored, the corners untouched", () => {
    const built = createBatchBuilder<string>().build(
      scene(sprite({ mirrorH: true, mirrorV: true })),
      textureOf,
    );
    // u runs 1 to 0 and v runs 1 to 0: the top left corner reads the texture's bottom right.
    expect(Array.from(built.vertices.subarray(0, 4))).toEqual([10, 20, 1, 1]);
    expect(Array.from(built.vertices.subarray(8, 12))).toEqual([30, 20, 0, 1]);
    expect(Array.from(built.vertices.subarray(16, 20))).toEqual([30, 40, 0, 0]);
  });

  it("puts the quads that share a texture, a shade and a blend in one draw, and starts another when one changes", () => {
    const built = createBatchBuilder<string>().build(
      scene(
        sprite(),
        sprite(),
        sprite({ blend: BLEND.ADD }),
        sprite({ sheet: 1 }),
        sprite({ shade: SHADE.ADD_PASS, colour: [0, 0, 0, 0.5] }),
      ),
      textureOf,
    );
    const draws = built.commands.filter((c) => c.kind === "draw");
    expect(draws.map((d) => [d.count, d.texture, d.mode, d.blend])).toEqual([
      [12, "fighter", MODE.TEXTURE, BLEND.NORMAL],
      [6, "fighter", MODE.TEXTURE, BLEND.ADD],
      [6, "other", MODE.TEXTURE, BLEND.NORMAL],
      [6, "fighter", MODE.ADD_PASS, BLEND.NORMAL],
    ]);
  });

  it("keeps a PalFX sprite's tint with its batch, and joins two with the same tint", () => {
    const tint = {
      mul: [1, 0.5, 1] as const,
      add: [0, 0, 0] as const,
      gray: 0,
      hue: 0.25,
      invert: false,
    };
    const built = createBatchBuilder<string>().build(
      scene(
        sprite({ shade: SHADE.PAL_FX, tint }),
        sprite({ shade: SHADE.PAL_FX, tint: { ...tint } }),
        sprite({ shade: SHADE.PAL_FX, tint: { ...tint, hue: 0.5 } }),
      ),
      textureOf,
    );
    const draws = built.commands.filter((c) => c.kind === "draw");
    expect(draws.map((d) => [d.count, d.mode, d.tint?.hue])).toEqual([
      [12, MODE.PAL_FX, 0.25],
      [6, MODE.PAL_FX, 0.5],
    ]);
  });

  it("draws a flat rectangle with no texture and skips a sprite the page has no texture for", () => {
    const built = createBatchBuilder<string>().build(
      scene(
        { kind: SCENE_OP.RECT, quad: QUAD, colour: [0, 0, 0, 0.5] },
        sprite({ sheet: 9 }),
      ),
      textureOf,
    );
    expect(built.vertexCount).toBe(6);
    const draw = built.commands[0];
    expect(draw).toMatchObject({
      kind: "draw",
      texture: null,
      mode: MODE.COLOUR,
    });
  });

  it("cuts a trapezoid into rows two pixels high, each an affine quad of its own", () => {
    // A top edge 100 wide at x 0 and a bottom edge 50 wide at x 25, 10 pixels high: 5 rows.
    const built = createBatchBuilder<string>().build(
      scene({
        kind: SCENE_OP.TILES,
        sheet: -4,
        group: 0,
        image: 0,
        shade: SHADE.TEXTURE,
        blend: BLEND.NORMAL,
        run: {
          x: 0,
          y: 200,
          stepX: 0,
          stepY: 0,
          bottomX: 25,
          bottomStepX: 0,
          firstX: 0,
          countX: 1,
          firstY: 0,
          countY: 1,
          width: 100,
          bottomWidth: 50,
          height: 10,
          shift: 0,
        },
        colour: WHITE,
      }),
      textureOf,
    );
    expect(built.vertexCount).toBe(5 * 6);
    const vertex = (row: number, k: number) =>
      Array.from(
        built.vertices.subarray((row * 6 + k) * 8, (row * 6 + k) * 8 + 4),
      );
    // Row 0 runs from the top edge (y 200) to a fifth of the way down (y 202): its corners are the quad's edges there.
    expect(vertex(0, 0)).toEqual([0, 200, expect.closeTo(0.000002, 9), 0]);
    expect(vertex(0, 1)[0]).toBeCloseTo(100, 5);
    // The bottom of a row stops a hair short of the texture's next row, as the native renderer's does.
    expect(vertex(0, 2)).toEqual([
      expect.closeTo(95, 4),
      202,
      1,
      expect.closeTo(0.199998, 6),
    ]);
    expect(vertex(0, 5)).toEqual([
      expect.closeTo(5, 4),
      202,
      expect.closeTo(0.000002, 9),
      expect.closeTo(0.199998, 6),
    ]);
    // The last row ends on the bottom edge.
    expect(vertex(4, 2)[0]).toBeCloseTo(75, 4);
    expect(vertex(4, 2)[1]).toBe(210);
  });

  it("draws a plain rectangle's tile as one quad", () => {
    const built = createBatchBuilder<string>().build(
      scene({
        kind: SCENE_OP.TILES,
        sheet: -4,
        group: 0,
        image: 0,
        shade: SHADE.GREY,
        blend: BLEND.NORMAL,
        run: {
          x: 10,
          y: 20,
          stepX: 0,
          stepY: 0,
          bottomX: 10,
          bottomStepX: 0,
          firstX: 0,
          countX: 1,
          firstY: 0,
          countY: 1,
          width: 64,
          bottomWidth: 64,
          height: 24,
          shift: 0,
        },
        colour: [1, 1, 1, 0.5],
      }),
      textureOf,
    );
    expect(built.vertexCount).toBe(6);
    expect(built.commands[0]).toMatchObject({ mode: MODE.GREY });
  });

  it("draws the copies of a run row by row, each a step further, the shake added to the rows", () => {
    // 3 copies across and 2 down of a 10 x 4 sprite: 16 apart across, 8 down, the shake 2 pixels.
    const built = createBatchBuilder<string>().build(
      scene({
        kind: SCENE_OP.TILES,
        sheet: -4,
        group: 0,
        image: 0,
        shade: SHADE.TEXTURE,
        blend: BLEND.NORMAL,
        run: {
          x: 10,
          y: 20,
          stepX: 16,
          stepY: 8,
          bottomX: 10,
          bottomStepX: 16,
          firstX: -1,
          countX: 3,
          firstY: 0,
          countY: 2,
          width: 10,
          bottomWidth: 10,
          height: 4,
          shift: 2,
        },
        colour: WHITE,
      }),
      textureOf,
    );
    expect(built.vertexCount).toBe(6 * 6);
    expect(built.commands.filter((c) => c.kind === "draw")).toHaveLength(1);
    const topLeft = (copy: number) => [
      built.vertices[copy * 48],
      built.vertices[copy * 48 + 1],
    ];
    // Row 0: x -1, 0, 1 copies; row 1 a step down.
    expect([0, 1, 2, 3].map(topLeft)).toEqual([
      [-6, 22],
      [10, 22],
      [26, 22],
      [-6, 30],
    ]);
  });

  it("breaks the batch at a clip and at a 3D body, keeps the order and marks the place of the 3D stage", () => {
    const built = createBatchBuilder<string>().build(
      {
        ops: [
          sprite(),
          { kind: SCENE_OP.CLIP, x: 0, y: 8, width: 320, height: 100 },
          sprite(),
          { kind: SCENE_OP.NO_CLIP },
          { kind: SCENE_OP.STAGE_MODEL, front: false },
          { kind: SCENE_OP.BODY, body: 0 },
          sprite(),
        ],
        bodies: [],
      },
      textureOf,
    );
    expect(built.commands.map((c) => c.kind)).toEqual([
      "draw",
      "clip",
      "draw",
      "clip",
      "stage",
      "body",
      "draw",
    ]);
    expect(built.commands[1]).toEqual({ kind: "clip", rect: [0, 8, 320, 100] });
    expect(built.commands[3]).toEqual({ kind: "clip", rect: null });
    expect(built.commands[4]).toEqual({ kind: "stage", front: false });
  });

  it("breaks the batch at the marker of a lifebar layer and keeps its place in the order", () => {
    const built = createBatchBuilder<string>().build(
      {
        ops: [
          sprite(),
          { kind: SCENE_OP.LIFEBAR, layer: 0 },
          sprite(),
          { kind: SCENE_OP.LIFEBAR, layer: 2 },
        ],
        bodies: [],
      },
      textureOf,
    );
    expect(built.commands).toEqual([
      expect.objectContaining({ kind: "draw" }),
      { kind: "lifebar", layer: 0 },
      expect.objectContaining({ kind: "draw" }),
      { kind: "lifebar", layer: 2 },
    ]);
  });

  it("grows its buffer to a large scene and reuses it for the next", () => {
    const builder = createBatchBuilder<string>();
    const many = scene(...Array.from({ length: 1000 }, () => sprite()));
    const first = builder.build(many, textureOf);
    expect(first.vertexCount).toBe(6000);
    const second = builder.build(scene(sprite()), textureOf);
    expect(second.vertexCount).toBe(6);
    expect(second.vertices).toBe(first.vertices);
  });
});
