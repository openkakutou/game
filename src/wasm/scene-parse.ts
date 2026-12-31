// Reads the match's scene as the core writes it (`native/internal/core/scene.go`,
// appendScene): each op is an array starting with its code, then only the
// fields its kind uses. The whole scene is refused on any invalid field, never
// half-trusted: a painter then draws what it is given with no check of its own.
import type { Scene, SceneBody, SceneOp, SceneTint } from "./core-types.ts";
import { SCENE_OP, SHADE, SHEET_BODY } from "./core-types.ts";

const QUAD_NUMBERS = 8;
const COLOUR_NUMBERS = 4;
const TINT_NUMBERS = 9;
const MATRIX_NUMBERS = 16;
const FLAG_MIRROR_H = 1;
const FLAG_MIRROR_V = 2;
const FLAG_REMAP = 4;
const MAX_FLAGS = 7;

function finite(n: unknown): n is number {
  return typeof n === "number" && Number.isFinite(n);
}

function whole(n: unknown): n is number {
  return typeof n === "number" && Number.isInteger(n);
}

/** Whether `raw[from]` to `raw[from + count - 1]` are all finite numbers. */
function numbersAt(
  raw: readonly unknown[],
  from: number,
  count: number,
): boolean {
  for (let i = from; i < from + count; i++) {
    if (!finite(raw[i])) return false;
  }
  return true;
}

function slice(raw: readonly unknown[], from: number, count: number): number[] {
  return raw.slice(from, from + count) as number[];
}

function colourOf(raw: readonly unknown[], from: number): number[] | null {
  if (!numbersAt(raw, from, COLOUR_NUMBERS)) return null;
  return slice(raw, from, COLOUR_NUMBERS);
}

/** The shade and the blend packed in a mode (the shade plus 4 times the blend), or null when either is out of range. */
function modeOf(mode: unknown): { shade: number; blend: number } | null {
  if (!whole(mode) || mode < 0 || mode > 11) return null;
  return { shade: mode % 4, blend: Math.floor(mode / 4) };
}

/** The nine numbers of a palette effect from `at`, or null when one is not a number. */
function tintAt(raw: readonly unknown[], at: number): SceneTint | null {
  if (!numbersAt(raw, at, TINT_NUMBERS)) return null;
  const t = slice(raw, at, TINT_NUMBERS) as [
    number,
    number,
    number,
    number,
    number,
    number,
    number,
    number,
    number,
  ];
  return {
    mul: [t[0], t[1], t[2]],
    add: [t[3], t[4], t[5]],
    gray: t[6],
    hue: t[7],
    invert: t[8] !== 0,
  };
}

function parseSprite(raw: readonly unknown[]): SceneOp | null {
  const base = 18;
  if (raw.length < base) return null;
  if (!whole(raw[1]) || !whole(raw[2]) || !whole(raw[3])) return null;
  const flags = raw[4];
  if (!whole(flags) || flags < 0 || flags > MAX_FLAGS) return null;
  const mode = modeOf(raw[5]);
  if (mode === null) return null;
  if (!numbersAt(raw, 6, QUAD_NUMBERS)) return null;
  const colour = colourOf(raw, 14);
  if (colour === null) return null;
  const hasRemap = (flags & FLAG_REMAP) !== 0;
  const hasTint = mode.shade === SHADE.PAL_FX;
  const expected = base + (hasRemap ? 2 : 0) + (hasTint ? TINT_NUMBERS : 0);
  if (raw.length !== expected) return null;
  let at = base;
  let remap: { group: number; item: number } | null = null;
  if (hasRemap) {
    if (!whole(raw[at]) || !whole(raw[at + 1])) return null;
    remap = { group: raw[at] as number, item: raw[at + 1] as number };
    at += 2;
  }
  let tint: SceneTint | null = null;
  if (hasTint) {
    tint = tintAt(raw, at);
    if (tint === null) return null;
  }
  return {
    kind: SCENE_OP.SPRITE,
    sheet: raw[1],
    group: raw[2],
    image: raw[3],
    mirrorH: (flags & FLAG_MIRROR_H) !== 0,
    mirrorV: (flags & FLAG_MIRROR_V) !== 0,
    remap,
    shade: mode.shade,
    blend: mode.blend,
    quad: slice(raw, 6, QUAD_NUMBERS),
    colour,
    tint,
  };
}

const TILES_LENGTH = 23;

function parseTiles(raw: readonly unknown[]): SceneOp | null {
  if (!whole(raw[1]) || !whole(raw[2]) || !whole(raw[3])) return null;
  const mode = modeOf(raw[4]);
  if (mode === null) return null;
  const hasTint = mode.shade === SHADE.PAL_FX;
  const expected = TILES_LENGTH + (hasTint ? TINT_NUMBERS : 0);
  if (raw.length !== expected) return null;
  if (!numbersAt(raw, 5, 14)) return null;
  const n = raw as number[];
  for (const count of [n[11], n[12], n[13], n[14]]) {
    if (!whole(count)) return null;
  }
  if ((n[12] as number) < 0 || (n[14] as number) < 0) return null;
  const colour = colourOf(raw, 19);
  if (colour === null) return null;
  let tint: SceneTint | null = null;
  if (hasTint) {
    tint = tintAt(raw, TILES_LENGTH);
    if (tint === null) return null;
  }
  return {
    kind: SCENE_OP.TILES,
    sheet: n[1] as number,
    group: n[2] as number,
    image: n[3] as number,
    shade: mode.shade,
    blend: mode.blend,
    run: {
      x: n[5] as number,
      y: n[6] as number,
      stepX: n[7] as number,
      stepY: n[8] as number,
      bottomX: n[9] as number,
      bottomStepX: n[10] as number,
      firstX: n[11] as number,
      countX: n[12] as number,
      firstY: n[13] as number,
      countY: n[14] as number,
      width: n[15] as number,
      bottomWidth: n[16] as number,
      height: n[17] as number,
      shift: n[18] as number,
    },
    colour,
    tint,
  };
}

function parseOp(raw: unknown): SceneOp | null {
  if (!Array.isArray(raw)) return null;
  switch (raw[0]) {
    case SCENE_OP.RECT: {
      if (raw.length !== 13 || !numbersAt(raw, 1, 8)) return null;
      const colour = colourOf(raw, 9);
      if (colour === null) return null;
      return { kind: SCENE_OP.RECT, quad: slice(raw, 1, QUAD_NUMBERS), colour };
    }
    case SCENE_OP.SPRITE:
      return parseSprite(raw);
    case SCENE_OP.TILES:
      return parseTiles(raw);
    case SCENE_OP.CLIP:
      if (raw.length !== 5 || !numbersAt(raw, 1, 4)) return null;
      return {
        kind: SCENE_OP.CLIP,
        x: raw[1],
        y: raw[2],
        width: raw[3],
        height: raw[4],
      };
    case SCENE_OP.NO_CLIP:
      return raw.length === 1 ? { kind: SCENE_OP.NO_CLIP } : null;
    case SCENE_OP.STAGE_MODEL:
      if (raw.length !== 2 || (raw[1] !== 0 && raw[1] !== 1)) return null;
      return { kind: SCENE_OP.STAGE_MODEL, front: raw[1] === 1 };
    case SCENE_OP.LIFEBAR:
      if (raw.length !== 2 || !whole(raw[1]) || raw[1] < -1 || raw[1] > 2)
        return null;
      return { kind: SCENE_OP.LIFEBAR, layer: raw[1] };
    default:
      return null;
  }
}

function parseBody(raw: unknown): SceneBody | null {
  if (!Array.isArray(raw) || raw.length !== MATRIX_NUMBERS + 5) return null;
  if (!whole(raw[0]) || !numbersAt(raw, 1, MATRIX_NUMBERS + 2)) return null;
  const [width, height, skin, skinLength] = raw.slice(MATRIX_NUMBERS + 1);
  if (!whole(skin) || !whole(skinLength) || skin < 0 || skinLength < 0)
    return null;
  return {
    sheet: raw[0],
    matrix: slice(raw, 1, MATRIX_NUMBERS),
    width,
    height,
    skin,
    skinLength,
  };
}

/** The scene of a frame's match, or the reason it is not valid. */
export function parseScene(value: unknown): Scene | string {
  if (typeof value !== "object" || value === null)
    return "match snapshot has no scene";
  const { ops, bodies } = value as { ops?: unknown; bodies?: unknown };
  if (!Array.isArray(ops) || !Array.isArray(bodies)) {
    return "match snapshot has a scene with no ops or bodies list";
  }
  const parsedBodies: SceneBody[] = [];
  for (const [index, raw] of bodies.entries()) {
    const body = parseBody(raw);
    if (body === null) return `scene body ${index} is not valid`;
    parsedBodies.push(body);
  }
  const parsedOps: SceneOp[] = [];
  for (const [index, raw] of ops.entries()) {
    const op = parseOp(raw);
    if (op === null) return `scene op ${index} is not valid`;
    if (
      op.kind === SCENE_OP.SPRITE &&
      op.sheet === SHEET_BODY &&
      parsedBodies[op.image] === undefined
    ) {
      return `scene op ${index} draws a body the scene does not have`;
    }
    parsedOps.push(op);
  }
  return { ops: parsedOps, bodies: parsedBodies };
}
