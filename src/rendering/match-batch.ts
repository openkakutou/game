// Turns the match's scene (the ops the game core composes for both builds) into
// the vertices a GL painter draws, batch by batch. It places nothing: every
// quad is where the core put it; this only reads a texture mirrored when an op says so, and groups the quads that share
// a texture, a shade, a blend and a tint into one draw. The arithmetic follows
// the native renderer's (`native/internal/gfx/batch.go`) in single precision,
// so the two build the same vertices.
import type { Scene, SceneTint } from "../wasm/core-types.ts";
import { BLEND, SCENE_OP, SHADE } from "../wasm/core-types.ts";

/** Floats of one vertex: x, y, u, v, row width (0 but in a trapezoid, see the fragment shader in `match-gl.ts`), red, green, blue, alpha. */
export const FLOATS_PER_VERTEX = 9;

/** The shader modes (`fragmentShader`'s `mode`), as the native renderer's. */
export const MODE = {
  COLOUR: 0,
  TEXTURE: 1,
  ADD_PASS: 3,
  GREY: 4,
  PAL_FX: 5,
} as const;

/** Moves a texture's left edge right and its bottom edge up by a hair, as Ikemen GO does (render.go:388-398): a pixel whose centre falls between two texels takes the one to the right and above it. */
const TEXEL_TIE_BIAS = 0.000002;

const f32 = Math.fround;

/** The palette effect a PalFX batch is drawn with. */
export interface BatchTint {
  mul: readonly [number, number, number];
  add: readonly [number, number, number];
  gray: number;
  hue: number;
  invert: boolean;
}

/** What every vertex of one draw call shares. */
export interface BatchState<T> {
  texture: T | null;
  mode: number;
  blend: number;
  tint: BatchTint | null;
}

export interface Batch<T> extends BatchState<T> {
  kind: "draw";
  /** The first vertex and how many. */
  first: number;
  count: number;
}

export interface ClipCommand {
  kind: "clip";
  /** The scissor rectangle, x, y, width and height, in view pixels; null lifts it. */
  rect: readonly [number, number, number, number] | null;
}

export interface BodyCommand {
  kind: "body";
  body: number;
}

/** Where the lifebar's runs of a layer are painted among the draws. */
export interface LifebarCommand {
  kind: "lifebar";
  layer: number;
}

/** Where the 3D stage's model is drawn among the draws: the groups behind the fighters, or the ones in front of them. */
export interface StageCommand {
  kind: "stage";
  front: boolean;
}

export type Command<T> =
  | Batch<T>
  | ClipCommand
  | BodyCommand
  | LifebarCommand
  | StageCommand;

/** The vertices of a scene and the commands that draw them in order. */
export interface Built<T> {
  vertices: Float32Array;
  vertexCount: number;
  commands: Command<T>[];
}

/** Finds the texture of a sprite op (its sheet, group, image and remap); undefined when the page has none (the op is skipped). */
export type TextureOf<T> = (
  sheet: number,
  group: number,
  image: number,
  remap: { group: number; item: number } | null,
) => T | undefined;

const BODY_TEXTURE_QUAD: readonly number[] = [0, 0, 320, 0, 320, 240, 0, 240];
const WHITE: readonly number[] = [1, 1, 1, 1];

export interface BatchBuilder<T> {
  /** Builds the commands of `scene`, reusing the buffers of the last build. The result is valid until the next call. */
  build(scene: Scene, textureOf: TextureOf<T>): Built<T>;
}

function modeOfShade(shade: number): number {
  switch (shade) {
    case SHADE.ADD_PASS:
      return MODE.ADD_PASS;
    case SHADE.GREY:
      return MODE.GREY;
    case SHADE.PAL_FX:
      return MODE.PAL_FX;
    default:
      return MODE.TEXTURE;
  }
}

function sameTint(a: BatchTint | null, b: BatchTint | null): boolean {
  if (a === b) return true;
  if (a === null || b === null) return false;
  return (
    a.gray === b.gray &&
    a.hue === b.hue &&
    a.invert === b.invert &&
    a.mul[0] === b.mul[0] &&
    a.mul[1] === b.mul[1] &&
    a.mul[2] === b.mul[2] &&
    a.add[0] === b.add[0] &&
    a.add[1] === b.add[1] &&
    a.add[2] === b.add[2]
  );
}

function sameState<T>(a: BatchState<T>, b: BatchState<T>): boolean {
  return (
    a.texture === b.texture &&
    a.mode === b.mode &&
    a.blend === b.blend &&
    sameTint(a.tint, b.tint)
  );
}

function tintOf(tint: SceneTint | null): BatchTint | null {
  return tint;
}

/** Creates a builder; its buffers grow to the largest scene and are reused. */
export function createBatchBuilder<T>(): BatchBuilder<T> {
  let vertices = new Float32Array(FLOATS_PER_VERTEX * 6 * 256);
  let count = 0;
  let commands: Command<T>[] = [];
  let open: Batch<T> | null = null;

  function reserve(extraVertices: number): void {
    const needed = (count + extraVertices) * FLOATS_PER_VERTEX;
    if (needed <= vertices.length) return;
    const grown = new Float32Array(Math.max(needed, vertices.length * 2));
    grown.set(vertices.subarray(0, count * FLOATS_PER_VERTEX));
    vertices = grown;
  }

  /** Starts a batch of `state` unless the open one has it. */
  function use(state: BatchState<T>): void {
    if (open !== null && sameState(open, state)) return;
    open = { kind: "draw", ...state, first: count, count: 0 };
    commands.push(open);
  }

  function vertex(
    x: number,
    y: number,
    u: number,
    v: number,
    colour: readonly number[],
    rowWidth = 0,
  ): void {
    const at = count * FLOATS_PER_VERTEX;
    vertices[at] = x;
    vertices[at + 1] = y;
    vertices[at + 2] = u;
    vertices[at + 3] = v;
    vertices[at + 4] = rowWidth;
    vertices[at + 5] = colour[0] as number;
    vertices[at + 6] = colour[1] as number;
    vertices[at + 7] = colour[2] as number;
    vertices[at + 8] = colour[3] as number;
    count++;
    if (open !== null) open.count++;
  }

  /** Two triangles over a quad's corners (top left, top right, bottom right, bottom left) and the texture region u0, v0 to u1, v1. */
  function quad(
    c: readonly number[],
    u0: number,
    v0: number,
    u1: number,
    v1: number,
    colour: readonly number[],
  ): void {
    reserve(6);
    vertex(c[0] as number, c[1] as number, u0, v0, colour);
    vertex(c[2] as number, c[3] as number, u1, v0, colour);
    vertex(c[4] as number, c[5] as number, u1, v1, colour);
    vertex(c[0] as number, c[1] as number, u0, v0, colour);
    vertex(c[4] as number, c[5] as number, u1, v1, colour);
    vertex(c[6] as number, c[7] as number, u0, v1, colour);
  }

  /** A layer's tile as Ikemen GO's sprite shader draws it: each row of the quad shows the texture's whole width between the quad's edges. A vertex of a trapezoid carries its distance from the left edge and the width of its row, which the shader divides. */
  function trapezoid(
    shape: readonly number[],
    colour: readonly number[],
  ): void {
    const [x, width, bottomX, bottomWidth, y, height] = shape.map(f32) as [
      number,
      number,
      number,
      number,
      number,
      number,
    ];
    const right = f32(x + width);
    const bottomRight = f32(bottomX + bottomWidth);
    const bottom = f32(y + height);
    const lastRow = f32(1 - TEXEL_TIE_BIAS);
    if (x === bottomX && width === bottomWidth) {
      quad(
        [x, y, right, y, right, bottom, x, bottom],
        TEXEL_TIE_BIAS,
        0,
        1,
        lastRow,
        colour,
      );
      return;
    }
    reserve(6);
    vertex(x, y, 0, 0, colour, width);
    vertex(right, y, width, 0, colour, width);
    vertex(bottomRight, bottom, bottomWidth, lastRow, colour, bottomWidth);
    vertex(x, y, 0, 0, colour, width);
    vertex(bottomRight, bottom, bottomWidth, lastRow, colour, bottomWidth);
    vertex(bottomX, bottom, 0, lastRow, colour, bottomWidth);
  }

  const shape = [0, 0, 0, 0, 0, 0];
  return {
    build(scene, textureOf) {
      count = 0;
      commands = [];
      open = null;
      for (const op of scene.ops) {
        switch (op.kind) {
          case SCENE_OP.RECT:
            use({
              texture: null,
              mode: MODE.COLOUR,
              blend: BLEND.NORMAL,
              tint: null,
            });
            quad(op.quad, 0, 0, 0, 0, op.colour);
            break;
          case SCENE_OP.SPRITE: {
            const texture = textureOf(op.sheet, op.group, op.image, op.remap);
            if (texture === undefined) break;
            use({
              texture,
              mode: modeOfShade(op.shade),
              blend: op.blend,
              tint: op.shade === SHADE.PAL_FX ? tintOf(op.tint) : null,
            });
            quad(
              op.quad,
              op.mirrorH ? 1 : 0,
              op.mirrorV ? 1 : 0,
              op.mirrorH ? 0 : 1,
              op.mirrorV ? 0 : 1,
              op.colour,
            );
            break;
          }
          case SCENE_OP.TILES: {
            const texture = textureOf(op.sheet, op.group, op.image, null);
            if (texture === undefined) break;
            use({
              texture,
              mode: modeOfShade(op.shade),
              blend: op.blend,
              tint: null,
            });
            const run = op.run;
            for (let ty = run.firstY; ty < run.firstY + run.countY; ty++) {
              for (let tx = run.firstX; tx < run.firstX + run.countX; tx++) {
                // The copy as the core's `TileRun.Shape` makes it: double precision, then single.
                shape[0] = run.x + tx * run.stepX;
                shape[1] = run.width;
                shape[2] = run.bottomX + tx * run.bottomStepX;
                shape[3] = run.bottomWidth;
                shape[4] = f32(f32(run.y + ty * run.stepY) + run.shift);
                shape[5] = run.height;
                trapezoid(shape, op.colour);
              }
            }
            break;
          }
          case SCENE_OP.CLIP:
            open = null;
            commands.push({
              kind: "clip",
              rect: [op.x, op.y, op.width, op.height],
            });
            break;
          case SCENE_OP.NO_CLIP:
            open = null;
            commands.push({ kind: "clip", rect: null });
            break;
          case SCENE_OP.BODY:
            open = null;
            commands.push({ kind: "body", body: op.body });
            break;
          case SCENE_OP.LIFEBAR:
            open = null;
            commands.push({ kind: "lifebar", layer: op.layer });
            break;
          case SCENE_OP.STAGE_MODEL:
            open = null;
            commands.push({ kind: "stage", front: op.front });
            break;
          default:
            break;
        }
      }
      return { vertices, vertexCount: count, commands };
    },
  };
}

/** The quad and colour a 3D body's picture is drawn with: over the whole view, as it is. */
export const BODY_QUAD = { quad: BODY_TEXTURE_QUAD, colour: WHITE } as const;
