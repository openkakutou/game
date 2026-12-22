import type {
  Facing,
  FighterFrame,
  LayerPass,
  StageLayer,
} from "../wasm/core-types.ts";
// Pure composition logic for the match scene: coordinate mapping, draw
// order, sprite placement, and placeholder fallback. No DOM, no canvas, no
// WASM calls — each concern independently testable, mirroring
// `stage-viewer-web`'s own `background-composition.ts` split. See
// `.vibe/decisions/004-match-rendering-architecture.md` for the formulas
// and scope cuts (no blend modes, stage element axis untreated) this module
// implements; the camera position comes from the game core's snapshot.
import type { BGElement, SpriteRef } from "../wasm/stage-types.ts";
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
  /** The space the command's numbers are in: the stage's own units (scaled and shifted into the view by the stage's fit) or the view's pixels (the fighters'). */
  space: "stage" | "fighter";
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
  /** How a stage layer's sprite is drawn when the core gives it more than one plain pass: its passes in order. Absent for a plain sprite. */
  passes?: readonly LayerPass[];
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
  /** In the unit of the commands it scales: view pixels for the fighters', stage units for the stage's. */
  groundY: number;
}

/** No zoom: what a stage that does not zoom is drawn with. */
export const NO_ZOOM: CameraZoom = { scale: 1, groundY: 0 };

/** `value` scaled by `zoom` about `pivot`. */
export function zoomAbout(value: number, pivot: number, zoom: number): number {
  if (zoom === 1) return value;
  return pivot + zoom * (value - pivot);
}

/**
 * How much the camera's zoom scales a stage element, by its delta: an element
 * that does not move with the camera (delta 0) keeps its size, one that moves
 * with it (delta 1) follows the zoom (Ikemen GO stage.go:578-590).
 */
export function elementZoom(
  element: BGElement,
  zoom: number,
): { x: number; y: number } {
  return {
    x: Math.max(0, zoom + (1 - zoom) * (1 - Math.max(0, element.deltaX))),
    y: Math.max(0, zoom + (1 - zoom) * (1 - Math.max(0, element.deltaY))),
  };
}

/** A stable key for a `(group, image)` sprite reference pair. */
export function spriteKey(group: number, image: number): string {
  return `${group},${image}`;
}

/**
 * Maps a stage-space X coordinate to a canvas pixel X coordinate. A
 * stage's local coordinate space has its origin at horizontal-center, top
 * — same convention `stage-viewer-web` already established (its own
 * `.vibe/decisions/003`) — so stage x=0 lands at half the local coordinate
 * width.
 */
export function stageXToCanvasX(x: number, localCoordWidth: number): number {
  return localCoordWidth / 2 + x;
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
 * Orders BG elements back-to-front (stable sort on `layerNo` ascending,
 * ties broken by original array order — matching `.def` file order), then
 * splits the result into the elements that draw behind both fighters
 * (`layerNo < 1`) and in front of them (`layerNo >= 1`), per `stage`'s own
 * documented `layerNo` convention. Never mutates the input.
 */
export function splitElementsByLayer(elements: readonly BGElement[]): {
  behind: BGElement[];
  front: BGElement[];
} {
  const sorted = elements
    .map((element, index) => ({ element, index }))
    .sort((a, b) => a.element.layerNo - b.element.layerNo || a.index - b.index)
    .map(({ element }) => element);

  return {
    behind: sorted.filter((e) => e.layerNo < 1),
    front: sorted.filter((e) => e.layerNo >= 1),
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
  if (command !== null && zoom.scale !== 1) {
    command.scale = { x: zoom.scale, y: zoom.scale };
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
      space: "fighter",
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
      space: "fighter",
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
    space: "fighter",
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

/**
 * Builds one stage BG element's draw command for the current tick, or
 * `null` when nothing should be drawn: a `"normal"`/`"parallax"` element
 * always draws its own static `sprite` reference; an `"anim"` element
 * draws `resolvedSprite` (the core's choice for this tick: the snapshot's
 * `layers` entry) unless it is `null` (no matching
 * `[Begin Action N]` block) or the blank sentinel `{-1, -1}` — neither is
 * an error, both mean "nothing to draw this frame", as the core reports it. A reference that fails to resolve
 * against the loaded sheet degrades to a fixed-size placeholder centered
 * on the element's configured position — axis untreated (`0, 0`), see the
 * ADR for why. `cameraX` and `cameraY` shift the element by its own `deltaX`
 * and `deltaY` share of the camera's movement (1 follows the fighters, 0 stays
 * put), as the native game's `LayerOrigin` does for a view as wide as the
 * stage's local coordinates; `cameraY` is down positive. The native game also
 * grows a layer's y scale with `scaledelta` and the camera's height; this does
 * not draw scale at all, so it applies no `scaledelta`. `passes` are the
 * core's drawing passes of the layer: a sprite command carries them unless
 * they are the plain one.
 */
export function buildStageElementDrawCommand(
  element: BGElement,
  resolvedSprite: SpriteRef | null,
  pixelsByKey: ReadonlyMap<string, ResolvedSpritePixels>,
  localCoordWidth: number,
  cameraX: number,
  cameraY: number,
  zoom: CameraZoom = NO_ZOOM,
  passes?: readonly LayerPass[],
): ImageCommand | null {
  let spriteRef: SpriteRef;
  if (element.type === "normal" || element.type === "parallax") {
    spriteRef = element.sprite;
  } else if (element.type === "anim") {
    if (resolvedSprite === null) return null;
    if (resolvedSprite.group < 0 || resolvedSprite.image < 0) return null;
    spriteRef = resolvedSprite;
  } else {
    return null;
  }

  const layerZoom = elementZoom(element, zoom.scale);
  const canvasX = zoomAbout(
    stageXToCanvasX(element.startX - cameraX * element.deltaX, localCoordWidth),
    localCoordWidth / 2,
    layerZoom.x,
  );
  const canvasY = zoomAbout(
    element.startY - cameraY * element.deltaY,
    zoom.groundY,
    layerZoom.y,
  );
  const scale = zoom.scale === 1 ? undefined : layerZoom;

  const key = spriteKey(spriteRef.group, spriteRef.image);
  const resolved = pixelsByKey.get(key);

  let command: ImageCommand;
  if (resolved === undefined) {
    command = {
      kind: "placeholder",
      space: "stage",
      canvasX: canvasX + PLACEHOLDER_SIZE / 2,
      canvasY: canvasY + PLACEHOLDER_SIZE / 2,
      axisX: PLACEHOLDER_SIZE / 2,
      axisY: PLACEHOLDER_SIZE / 2,
      width: PLACEHOLDER_SIZE,
      height: PLACEHOLDER_SIZE,
      flipH: false,
      flipV: false,
    };
  } else {
    command = {
      kind: "sprite",
      space: "stage",
      canvasX,
      canvasY,
      axisX: 0,
      axisY: 0,
      width: resolved.width,
      height: resolved.height,
      pixels: resolved.pixels,
      flipH: false,
      flipV: false,
    };
  }
  if (scale !== undefined) command.scale = scale;
  if (command.kind === "sprite" && passes !== undefined && !isPlain(passes)) {
    command.passes = passes;
  }
  return command;
}

/** One pass of the sprite over what is behind it: how every layer with no transparency is drawn. */
function isPlain(passes: readonly LayerPass[]): boolean {
  const [only] = passes;
  return (
    passes.length === 1 &&
    only?.shade === "sprite" &&
    only.blend === "normal" &&
    only.weight === 1
  );
}

/** One fighter's render-relevant state for the current tick. */
export interface FighterRenderInput {
  position: Position;
  facing: Facing;
  frame: FighterFrame | null;
  /** The sheet (member of the match) whose sprites `frame` comes from: the fighter's own, or its thrower's (ChangeAnim2). */
  sheet: number;
  /** Set when the frame is a 3D one and its body can be drawn: the fighter's slot, for its pose. A 3D frame without it shows the placeholder. */
  model?: { slot: number };
}

export interface BuildMatchDrawPlanInput {
  /** Every BG element from the loaded stage, in `.def` file order (this function sorts/splits them itself). */
  elements: readonly BGElement[];
  /** This tick's resolved current sprite for each `"anim"` element, keyed by its index in `elements`. */
  resolvedAnimSpriteByElementIndex: ReadonlyMap<number, SpriteRef | null>;
  /** Every fighter on the field, drawn in this order (slot order: a later one is over an earlier one). */
  fighters: readonly FighterRenderInput[];
  /**
   * Each sheet's own sprite metadata/pixel lookups, indexed by sheet —
   * never one shared map for all. A `(group, image)` reference is only
   * unique *within* one character's own `.sff` sheet; two different
   * characters routinely reuse the same numbering for a completely
   * different sprite, so merging both fighters' data into a single map
   * would risk one shadowing the other's metadata. The stage's own sheet
   * is a third, separately-keyed source for the same reason.
   */
  fighterSpriteMetaByKey: readonly (ReadonlyMap<string, Sprite> | undefined)[];
  fighterPixelsByKey: readonly (
    | ReadonlyMap<string, ResolvedSpritePixels>
    | undefined
  )[];
  stagePixelsByKey: ReadonlyMap<string, ResolvedSpritePixels>;
  /** What the core says of each element at this tick (the snapshot's `layers`), by index in `elements`: a layer drawn with mask -1 takes its pixels from `stageUnmaskedPixelsByKey`, and its passes go on the command. Absent: every element is masked and plain. */
  stageLayers?: readonly StageLayer[];
  /** The stage's sprites decoded opaque, for the layers with mask -1. */
  stageUnmaskedPixelsByKey?: ReadonlyMap<string, ResolvedSpritePixels>;
  /** The row of the fighters' ground in the view, as the camera's height leaves it. */
  groundY: number;
  /** The view's width, in the pixels the fighters and `fighterCameraX` are in. */
  viewWidth: number;
  /** Where the camera looks, in view pixels (the snapshot's `camX`). */
  fighterCameraX: number;
  /** The stage's own width in its units, which its layers and `cameraX` are in. */
  localCoordWidth: number;
  /** Where the camera looks, in the stage's units. */
  cameraX: number;
  /** How far down the camera looks, in the stage's units. */
  cameraY: number;
  /** The camera's zoom and the row of the ground line it scales about, in view pixels; absent when the stage does not zoom. */
  zoom?: CameraZoom;
  /** The stage's fit in the view: the same ground row in the stage's own units is `(zoom.groundY - stageShift) / stageScale`. */
  stageFit?: { scale: number; shift: number };
}

/**
 * Builds the full ordered list of draw instructions for one rendered
 * frame: behind-layer BG elements, then both fighters (P1 before P2 —
 * see the ADR for why no other z-ordering is applied), then front-layer BG
 * elements. A command that would draw nothing (a blank fighter frame, an
 * out-of-scope/blank stage element) is simply absent from the result.
 */
export function buildMatchDrawPlan(
  input: BuildMatchDrawPlanInput,
): DrawCommand[] {
  const { behind, front } = splitElementsByLayer(input.elements);
  // splitElementsByLayer re-sorts, so element indices into
  // resolvedAnimSpriteByElementIndex must be recovered per-element rather
  // than assumed to match position in the sorted arrays.
  const indexByElement = new Map(
    input.elements.map((element, index) => [element, index] as const),
  );

  const viewZoom = input.zoom ?? NO_ZOOM;
  const fit = input.stageFit ?? { scale: 1, shift: 0 };
  const stageZoom: CameraZoom = {
    scale: viewZoom.scale,
    groundY: (viewZoom.groundY - fit.shift) / fit.scale,
  };

  const buildElementCommand = (element: BGElement): ImageCommand | null => {
    const elementIndex = indexByElement.get(element);
    const resolvedSprite =
      elementIndex === undefined
        ? null
        : (input.resolvedAnimSpriteByElementIndex.get(elementIndex) ?? null);
    const layer =
      elementIndex === undefined
        ? undefined
        : input.stageLayers?.[elementIndex];
    let pixelsByKey = input.stagePixelsByKey;
    if (layer?.masked === false && input.stageUnmaskedPixelsByKey) {
      pixelsByKey = input.stageUnmaskedPixelsByKey;
    }
    return buildStageElementDrawCommand(
      element,
      resolvedSprite,
      pixelsByKey,
      input.localCoordWidth,
      input.cameraX,
      input.cameraY,
      stageZoom,
      layer?.passes,
    );
  };

  const behindCommands = behind.map(buildElementCommand);
  const frontCommands = front.map(buildElementCommand);
  const fighterCommands = input.fighters.map((fighter) =>
    buildFighterBodyCommand(fighter, input),
  );

  return [...behindCommands, ...fighterCommands, ...frontCommands].filter(
    (command): command is DrawCommand => command !== null,
  );
}

/** One fighter's draw command: its sprite, or its 3D body, or the placeholder of a 3D frame that has no body to draw. */
function buildFighterBodyCommand(
  fighter: FighterRenderInput,
  input: BuildMatchDrawPlanInput,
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
    input.fighterCameraX,
    input.zoom ?? NO_ZOOM,
  );
}
