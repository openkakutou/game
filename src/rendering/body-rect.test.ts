import { describe, expect, it } from "vitest";
import type { ModelMesh } from "../wasm/core-types.ts";
import { MESH_STRIDE } from "../wasm/core-types.ts";
import { bodyBoundsOf, bodyRect } from "./body-rect.ts";

/** A vertex at (x, y, z) held by joints, `[joint, weight]` each. */
type Held = [number, number, number, ...[number, number][]];

function mesh(...held: Held[]): ModelMesh {
  const vertices = new Float32Array(held.length * MESH_STRIDE);
  held.forEach(([x, y, z, ...joints], v) => {
    vertices.set([x, y, z], v * MESH_STRIDE);
    joints.forEach(([joint, weight], k) => {
      vertices[v * MESH_STRIDE + 6 + k] = joint;
      vertices[v * MESH_STRIDE + 10 + k] = weight;
    });
  });
  return {
    jointCount: 2,
    primitives: [{ vertices }],
  } as unknown as ModelMesh;
}

const view = { width: 320, height: 240 };
// The model's origin at (100, 200) of the view, one pixel a unit, y up.
const placement = new Float32Array([
  1, 0, 0, 0, 0, -1, 0, 0, 0, 0, 1, 0, 100, 200, 0, 1,
]);
const still = [1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0];
/** Turned a quarter to the left around z (x becomes y), then moved by (10, 0, 0). */
const turned = [0, -1, 0, 10, 1, 0, 0, 0, 0, 0, 1, 0];

describe("bodyRect", () => {
  it("holds every joint's vertices where its matrix puts them, with 2 pixels around", () => {
    const bounds = bodyBoundsOf(
      mesh([0, 0, 0, [0, 1]], [20, 40, 0, [0, 1]], [30, 0, 0, [1, 1]]),
    );

    // Joint 0: x 100 to 120, y 160 to 200. Joint 1: (30,0) goes to (10,30): x 110, y 170.
    const both = bodyRect(
      bounds,
      placement,
      new Float32Array([...still, ...turned]),
      view,
    );
    expect(both).toEqual([98, 240 - 202, 24, 44]);

    // Joint 0 turned too: (20,40) goes to (-30,20), x from 70 to 110, y from 180.
    const all = bodyRect(
      bounds,
      placement,
      new Float32Array([...turned, ...turned]),
      view,
    );
    expect(all).toEqual([68, 240 - 202, 44, 34]);
  });

  it("holds a vertex two joints share, which is between where each puts it", () => {
    const bounds = bodyBoundsOf(mesh([30, 0, 0, [0, 0.5], [1, 0.5]]));

    const rect = bodyRect(
      bounds,
      placement,
      new Float32Array([...still, ...turned]),
      view,
    );

    // (130, 200) and (110, 170): the vertex is drawn at (120, 185).
    expect(rect).toEqual([108, 240 - 202, 24, 34]);
  });

  it("is cut to the view, and null out of it", () => {
    const bounds = bodyBoundsOf(mesh([-150, 0, 0, [0, 1]], [0, 1, 0, [0, 1]]));
    const skin = new Float32Array([...still, ...still]);
    expect(bodyRect(bounds, placement, skin, view)?.slice(0, 1)).toEqual([0]);
    const away = placement.slice();
    away[12] = 900;
    expect(bodyRect(bounds, away, skin, view)).toBeNull();
  });

  it("is the whole canvas for a model whose weights do not add up to 1", () => {
    const bounds = bodyBoundsOf(mesh([5, 5, 0, [0, 0.5]]));
    expect(bounds).toBeNull();
    expect(bodyRect(bounds, placement, new Float32Array(24), view)).toEqual([
      0, 0, 320, 240,
    ]);
  });
});
