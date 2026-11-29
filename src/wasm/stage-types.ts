// Typed mirror of what the game core replies to `loadStage`
// (`native/internal/core/drawing.go`): the stage's name, music, stage-level
// settings, BG elements and animation blocks, under the field names of the
// `stage` library's own JSON tags. 3D stage fields (`model`, `scaling`,
// `playerStartZ`) are out of scope — this app only composes 2D
// sprite-based stages (see `.vibe/decisions/004`).

/** A sprite reference within the stage's sprite sheet (`stage.SpriteRef`). A negative `group`/`image` (`{-1,-1}`) is the "nothing to draw" blank sentinel `stage`'s own resolution functions return for malformed/empty input. */
export interface SpriteRef {
  group: number;
  image: number;
}

/** How a BG element is drawn/animated (`stage.BGElementType`). */
export type BGElementType = "normal" | "parallax" | "anim" | string;

/** A single background element/layer (`stage.BGElement`). */
export interface BGElement {
  name: string;
  type: BGElementType;
  sprite: SpriteRef;
  actionNumber: number;
  layerNo: number;
  startX: number;
  startY: number;
  deltaX: number;
  deltaY: number;
  tileX: number;
  tileY: number;
  tileSpacingX: number;
  tileSpacingY: number;
}

/** Stage-level settings applying to the whole stage (`stage.BGdef`). */
export interface BGdef {
  spriteFile: string;
  localCoordWidth: number;
  localCoordHeight: number;
  zOffset: number;
  /** The ground line the game actually uses (`zOffset` plus its link's start y); 0 when the stage declares none. */
  resolvedZOffset: number;
  zoomOut: number;
  zoomIn: number;
  modelFile: string;
  xScale: number;
  yScale: number;
}

/** One frame of a `[Begin Action N]` animation block (`stage.BGAnimFrame`), the same shape as `character`'s own `.air` frame line. */
export interface BGAnimFrame {
  sprite: SpriteRef;
  time: number;
}

/** A stage BG animation action (`stage.BGAnimation`); the core resolves which frame an animated element shows and sends it in each tick's `layers`. */
export interface BGAnimation {
  frames: BGAnimFrame[];
  loopStart: number;
}

/** The subset of a loaded stage's data this app consumes: its name, stage-level settings, BG elements/layers, animation blocks and background music path. 3D-only fields are out of scope (see module doc comment). */
export interface StageSummary {
  name: string;
  bgDef: BGdef;
  elements: BGElement[];
  animations: Record<string, BGAnimation>;
  /** This stage's background music file path (`.def`'s `[Music]` "bgmusic"), relative to the stage's own folder — resolved the same way `bgDef.spriteFile` is (see `main.ts`'s `resolveStageAssetPath`). Empty when the `.def` declares no `[Music]` section (backlog item 013). */
  musicFile: string;
}

/** Result of `loadStage`: exactly one of `stage`/`error` is meaningful, as a discriminated union instead of a thrown exception. */
export type StageResult =
  | { ok: true; stage: StageSummary }
  | { ok: false; error: string };
