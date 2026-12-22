import type { Facing, FighterFrame } from "../wasm/core-types.ts";
// Pure composition logic for the match scene: coordinate mapping, draw
// order, sprite placement, and placeholder fallback. No DOM, no canvas, no
// WASM calls — each concern independently testable, mirroring
// `stage-viewer-web`'s own `background-composition.ts` split. The stage's
// layers are not composed here: the game core places them
// (`.vibe/decisions/052`) and `stage-layer-draw.ts` paints them. See
// `.vibe/decisions/004-match-rendering-architecture.md` for the fighters'
// formulas; the camera position comes from the game core's snapshot.
import type { Flip, Sprite } from "../wasm/types.ts";

/** A fighter's location in stage coordinates (y up, 0 is the ground). */
export interface Position {
  x: number;
  y: number;
}

/** A resolved sprite's actual decoded pixels, at its own native resolution. */
export interface ResolvedSpritePixels {
  pixels: Uint8Array;
  width: number;
  height: number;
}

/** The sprites of a sheet the match has no character for: none, so its fighters are placeholders. */
const NO_SPRITES = new Map<string, never>();

/** Fixed placeholder box size (canvas pixels) for a reference with no metadata at all to size a placeholder from. */
export const PLACEHOLDER_SIZE = 32;

/**
 * One instruction to draw either a decoded sprite or a placeholder tile.
 * `canvasX`/`canvasY` is the sprite's axis (pivot) point in canvas space;
 * `axisX`/`axisY` is that same point's pixel offset within the sprite
 * image from its own top-left corner (`0, 0` for a stage BG element, whose
 * own axis metadata isn't available — see the ADR). The actual top-left
 * draw position — accounting for `flipH`/`flipV` — is a canvas-drawing
 * concern, not computed here.
 */
export interface ImageCommand {
  kind: "sprite" | "placeholder";
  canvasX: number;
  canvasY: number;
  axisX: number;
  axisY: number;
  width: number;
  height: number;
  /** Only present for `kind: "sprite"`. */
  pixels?: Uint8Array;
  flipH: boolean;
  flipV: boolean;
  /** How much the camera's zoom scales the picture, about the axis point; absent when it does not. */
  scale?: { x: number; y: number };
}

/**
 * The 3D body of a fighter: the core places it (`fighterPose`), so the command
 * names only the fighter's slot and the sheet whose model is drawn.
 */
export interface ModelCommand {
  kind: "model";
  model: { slot: number; sheet: number };
}

export type DrawCommand = ImageCommand | ModelCommand;

/** The camera's zoom: its scale, and the row of the view (in view pixels) of the fighters' ground line it scales about, the camera's height not moving it. */
export interface CameraZoom {
  scale: number;
  groundY: number;
}

/** No zoom: what a stage that does not zoom is drawn with. */
export const NO_ZOOM: CameraZoom = { scale: 1, groundY: 0 };

/** `value` scaled by `zoom` about `pivot`. */
export function zoomAbout(value: number, pivot: number, zoom: number): number {
  if (zoom === 1) return value;
  return pivot + zoom * (value - pivot);
}

/** A stable key for a `(group, image)` sprite reference pair. */
export function spriteKey(group: number, image: number): string {
  return `${group},${image}`;
}

/**
 * Maps a stage-space X coordinate to a canvas pixel X coordinate. A
 * stage's local coordinate space has its origin at horizontal-center, top
 * — same convention `stage-viewer-web` already established (its own
 * `.vibe/decisions/003`) — so stage x=0 lands at half the view's width.
 */
export function stageXToCanvasX(x: number, viewWidth: number): number {
  return viewWidth / 2 + x;
}

/**
 * Resolves the effective horizontal/vertical mirroring for a fighter
 * sprite: horizontal is `facing === left (-1)` XOR the frame's own `H`/`HV`
 * flip (the two cancel out when both apply); vertical is only the frame's
 * own `V`/`HV` flip — facing never affects the vertical axis.
 */
export function resolveSpriteFlip(
  facing: Facing,
  frameFlip: Flip,
): { flipH: boolean; flipV: boolean } {
  const frameFlipsH = frameFlip === "H" || frameFlip === "HV";
  const frameFlipsV = frameFlip === "V" || frameFlip === "HV";
  return {
    flipH: (facing === -1) !== frameFlipsH,
    flipV: frameFlipsV,
  };
}

/**
 * Builds one fighter's draw command for the current tick, or `null` for a
 * blank frame (MUGEN's own "no sprite shown" sentinel — any negative
 * `group`/`image`). `position` is already in stage coordinates;
 * `spriteMetaByKey` is the fighter's own loaded sprite metadata (axis,
 * dimensions — from the core's `loadCharacter`, not `resolveSprites`);
 * `pixelsByKey` is this session's resolved-pixel cache. A reference with no
 * metadata at all degrades to a fixed-size placeholder centered on the
 * fighter's position; a reference whose metadata resolved but whose pixels
 * didn't degrades to a metadata-sized (still correctly axis-positioned)
 * placeholder.
 */
export function buildFighterDrawCommand(
  position: Position,
  facing: Facing,
  frame: FighterFrame | null,
  spriteMetaByKey: ReadonlyMap<string, Sprite>,
  pixelsByKey: ReadonlyMap<string, ResolvedSpritePixels>,
  groundY: number,
  viewWidth: number,
  cameraX: number,
  zoom: CameraZoom = NO_ZOOM,
  scale: readonly [number, number] = [1, 1],
): ImageCommand | null {
  if (frame !== null && (frame.group < 0 || frame.image < 0)) return null; // blank frame

  const canvasX = zoomAbout(
    stageXToCanvasX(position.x - cameraX, viewWidth),
    viewWidth / 2,
    zoom.scale,
  );
  const canvasY = zoomAbout(groundY - position.y, zoom.groundY, zoom.scale);
  const command = fighterCommand(
    facing,
    frame,
    spriteMetaByKey,
    pixelsByKey,
    canvasX,
    canvasY,
  );
  // The sprite's size in the view, about its axis point: the core's (the localcoord ratio and the character's size scale) times the camera's zoom.
  const x = zoom.scale * scale[0];
  const y = zoom.scale * scale[1];
  if (command !== null && (x !== 1 || y !== 1)) {
    command.scale = { x, y };
  }
  return command;
}

/** The fighter's command at the canvas point of its feet, before the camera's zoom scales it. */
function fighterCommand(
  facing: Facing,
  frame: FighterFrame | null,
  spriteMetaByKey: ReadonlyMap<string, Sprite>,
  pixelsByKey: ReadonlyMap<string, ResolvedSpritePixels>,
  canvasX: number,
  canvasY: number,
): ImageCommand | null {
  let flip: Flip = "";
  let meta: Sprite | undefined;
  if (frame !== null) {
    flip = frame.flip;
    meta = spriteMetaByKey.get(spriteKey(frame.group, frame.image));
  }
  const { flipH, flipV } = resolveSpriteFlip(facing, flip);

  // No frame (the character has no such animation) or no metadata for its sprite: the fixed-size placeholder.
  if (frame === null || meta === undefined) {
    return {
      kind: "placeholder",
      canvasX,
      canvasY,
      axisX: PLACEHOLDER_SIZE / 2,
      axisY: PLACEHOLDER_SIZE / 2,
      width: PLACEHOLDER_SIZE,
      height: PLACEHOLDER_SIZE,
      flipH,
      flipV,
    };
  }

  const key = spriteKey(frame.group, frame.image);
  const resolved = pixelsByKey.get(key);
  if (resolved === undefined) {
    return {
      kind: "placeholder",
      canvasX,
      canvasY,
      axisX: meta.axisX,
      axisY: meta.axisY,
      width: meta.width,
      height: meta.height,
      flipH,
      flipV,
    };
  }

  return {
    kind: "sprite",
    canvasX,
    canvasY,
    axisX: meta.axisX,
    axisY: meta.axisY,
    width: resolved.width,
    height: resolved.height,
    pixels: resolved.pixels,
    flipH,
    flipV,
  };
}

/** One fighter's render-relevant state for the current tick. */
export interface FighterRenderInput {
  position: Position;
  facing: Facing;
  frame: FighterFrame | null;
  /** The size the core draws its sprite at along x and y. `position` is already in the space the camera is in. */
  scale: readonly [number, number];
  /** The sheet (member of the match) whose sprites `frame` comes from: the fighter's own, or its thrower's (ChangeAnim2). */
  sheet: number;
  /** Set when the frame is a 3D one and its body can be drawn: the fighter's slot, for its pose. A 3D frame without it shows the placeholder. */
  model?: { slot: number };
}

export interface BuildFighterDrawPlanInput {
  /** Every fighter on the field, drawn in this order (slot order: a later one is over an earlier one). */
  fighters: readonly FighterRenderInput[];
  /**
   * Each sheet's own sprite metadata/pixel lookups, indexed by sheet —
   * never one shared map for all. A `(group, image)` reference is only
   * unique *within* one character's own `.sff` sheet; two different
   * characters routinely reuse the same numbering for a completely
   * different sprite, so merging both fighters' data into a single map
   * would risk one shadowing the other's metadata.
   */
  fighterSpriteMetaByKey: readonly (ReadonlyMap<string, Sprite> | undefined)[];
  fighterPixelsByKey: readonly (
    | ReadonlyMap<string, ResolvedSpritePixels>
    | undefined
  )[];
  /** The row of the fighters' ground in the view, as the camera's height leaves it. */
  groundY: number;
  /** The view's width, in the pixels the fighters and `cameraX` are in. */
  viewWidth: number;
  /** Where the camera looks, in view pixels (the snapshot's `camX`). */
  cameraX: number;
  /** The camera's zoom and the row of the ground line it scales about, in view pixels; absent when the stage does not zoom. */
  zoom?: CameraZoom;
}

/**
 * Builds the ordered list of draw instructions of the fighters for one
 * rendered frame (P1 before P2 — see the ADR for why no other z-ordering is
 * applied); the stage's layers are the core's, drawn behind and in front of
 * them. A command that would draw nothing (a blank fighter frame) is simply
 * absent from the result.
 */
export function buildFighterDrawPlan(
  input: BuildFighterDrawPlanInput,
): DrawCommand[] {
  const commands = input.fighters.map((fighter) =>
    buildFighterBodyCommand(fighter, input),
  );
  return commands.filter((command): command is DrawCommand => command !== null);
}

/** One fighter's draw command: its sprite, or its 3D body, or the placeholder of a 3D frame that has no body to draw. */
function buildFighterBodyCommand(
  fighter: FighterRenderInput,
  input: BuildFighterDrawPlanInput,
): DrawCommand | null {
  const isModelFrame = fighter.frame?.pose !== undefined;
  if (isModelFrame && fighter.model) {
    return {
      kind: "model",
      model: { slot: fighter.model.slot, sheet: fighter.sheet },
    };
  }
  let frame = fighter.frame;
  if (isModelFrame) frame = null;
  let spriteMeta = input.fighterSpriteMetaByKey[fighter.sheet];
  if (spriteMeta === undefined) spriteMeta = NO_SPRITES;
  let pixels = input.fighterPixelsByKey[fighter.sheet];
  if (pixels === undefined) pixels = NO_SPRITES;
  return buildFighterDrawCommand(
    fighter.position,
    fighter.facing,
    frame,
    spriteMeta,
    pixels,
    input.groundY,
    input.viewWidth,
    input.cameraX,
    input.zoom ?? NO_ZOOM,
    fighter.scale,
  );
}
