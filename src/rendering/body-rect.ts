// Where a posed 3D body is on the view, found without posing its vertices: each
// joint moves the box of the vertices it holds, and a vertex held by several
// joints is between the places they give it, so the union of the moved boxes
// holds the body. The painter then clears, draws and copies that part only.
import type { ModelMesh } from "../wasm/core-types.ts";
import { MESH_STRIDE } from "../wasm/core-types.ts";

// The floats of a vertex, see MESH_STRIDE: position, normal, joints, weights.
const JOINTS = 6;
const WEIGHTS = 10;

/** Pixels kept around a body's box, for the rounding and the smoothed edges. */
const MARGIN = 2;

/** The view the placements are in, whose pixels are mapped to the canvas. */
const VIEW_WIDTH = 320;
const VIEW_HEIGHT = 240;

/** The boxes of a model's joints that hold a vertex, 7 numbers each: the joint, the centre of its box and its half sizes. */
export type BodyBounds = Float32Array;

/** The boxes of the joints of `mesh`; null when a vertex's weights do not add up to 1 (the boxes would not hold it). */
export function bodyBoundsOf(mesh: ModelMesh): BodyBounds | null {
  const low: number[][] = [];
  const high: number[][] = [];
  for (const { vertices } of mesh.primitives) {
    for (let at = 0; at < vertices.length; at += MESH_STRIDE) {
      let total = 0;
      for (let k = 0; k < 4; k++) {
        const weight = vertices[at + WEIGHTS + k] as number;
        if (weight === 0) continue;
        if (weight < 0) return null;
        total += weight;
        const joint = vertices[at + JOINTS + k] as number;
        low[joint] ??= [
          Number.POSITIVE_INFINITY,
          Number.POSITIVE_INFINITY,
          Number.POSITIVE_INFINITY,
        ];
        high[joint] ??= [
          Number.NEGATIVE_INFINITY,
          Number.NEGATIVE_INFINITY,
          Number.NEGATIVE_INFINITY,
        ];
        for (let axis = 0; axis < 3; axis++) {
          const value = vertices[at + axis] as number;
          low[joint][axis] = Math.min(low[joint][axis] as number, value);
          high[joint][axis] = Math.max(high[joint][axis] as number, value);
        }
      }
      if (Math.abs(total - 1) > 1e-3) return null;
    }
  }
  const boxes: number[] = [];
  low.forEach((from, joint) => {
    const to = high[joint] as number[];
    boxes.push(joint);
    for (let axis = 0; axis < 3; axis++) {
      boxes.push(((from[axis] as number) + (to[axis] as number)) / 2);
    }
    for (let axis = 0; axis < 3; axis++) {
      boxes.push(((to[axis] as number) - (from[axis] as number)) / 2);
    }
  });
  return Float32Array.from(boxes);
}

/**
 * The part of the canvas (`view`, its size) the body is in, posed by `skin`
 * (3 rows of 4 floats a joint) and placed by `placement` (column-major), as x,
 * y, width and height in pixels from the bottom left; null when it is out of
 * the view. The whole canvas without `bounds`.
 */
export function bodyRect(
  bounds: BodyBounds | null,
  placement: Float32Array,
  skin: Float32Array,
  view: { width: number; height: number },
): [number, number, number, number] | null {
  if (bounds === null) return [0, 0, view.width, view.height];
  // Along x then y of the view: the least and the greatest place of a box.
  const least = [Number.POSITIVE_INFINITY, Number.POSITIVE_INFINITY];
  const greatest = [Number.NEGATIVE_INFINITY, Number.NEGATIVE_INFINITY];
  for (let box = 0; box < bounds.length; box += 7) {
    const rows = 12 * (bounds[box] as number);
    for (let axis = 0; axis < 2; axis++) {
      let centre = placement[12 + axis] as number;
      let half = 0;
      for (let column = 0; column < 4; column++) {
        // The element (axis, column) of the placement times the joint's matrix.
        let element = 0;
        for (let k = 0; k < 3; k++) {
          element +=
            (placement[4 * k + axis] as number) *
            (skin[rows + 4 * k + column] as number);
        }
        if (column === 3) {
          centre += element;
          continue;
        }
        centre += element * (bounds[box + 1 + column] as number);
        half += Math.abs(element) * (bounds[box + 4 + column] as number);
      }
      least[axis] = Math.min(least[axis] as number, centre - half);
      greatest[axis] = Math.max(greatest[axis] as number, centre + half);
    }
  }
  const scaleX = view.width / VIEW_WIDTH;
  const scaleY = view.height / VIEW_HEIGHT;
  const left = Math.max(0, Math.floor((least[0] as number) * scaleX) - MARGIN);
  const right = Math.min(
    view.width,
    Math.ceil((greatest[0] as number) * scaleX) + MARGIN,
  );
  const top = Math.max(0, Math.floor((least[1] as number) * scaleY) - MARGIN);
  const bottom = Math.min(
    view.height,
    Math.ceil((greatest[1] as number) * scaleY) + MARGIN,
  );
  if (!(right > left && bottom > top)) return null;
  return [left, view.height - bottom, right - left, bottom - top];
}
