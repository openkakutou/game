// Typed mirror of the JSON contract of the game core WASM module
// (`native/cmd/core-wasm`, `native/internal/core`): the request shapes the
// bridge sends and the frame each call returns. Field names match
// the Go side's JSON exactly.

import type { BlendMode, Flip } from "./types.ts";

/** Which way a fighter faces: 1 right, -1 left. */
export type Facing = 1 | -1;

/** Which side a value belongs to: 0 player 1, 1 player 2. */
export type Side = 0 | 1;

/** One tick's raw directional/button input for one fighter. A field left unset reads as not held. */
export interface TickInput {
  up?: boolean;
  down?: boolean;
  left?: boolean;
  right?: boolean;
  /** Currently-held button names (a, b, c, x, y, z), true when held. */
  buttons?: Record<string, boolean>;
}

/** How the round just played ended; "none" while it is still being fought. */
export type RoundOutcome = "none" | "ko" | "doubleKo" | "timeout" | "draw";

/** The frame a fighter's animation shows. A negative `group` or `image` is MUGEN's "no sprite shown" sentinel. */
export interface FighterFrame {
  group: number;
  image: number;
  x: number;
  y: number;
  flip: Flip;
  blend: BlendMode;
  /** Set on a 3D frame only (group and image are -1): the clip of the owner's model and the tick in it. */
  pose?: FramePose;
}

/** The 3D part of a frame: a clip of the character's model and the position in it, in game ticks (1/60 s). */
export interface FramePose {
  clip: string;
  tick: number;
}

/** Floats of one vertex in `MeshPrimitive.vertices`: position (3), normal (3), joint indices (4), weights (4), colour (4), UV (2). */
export const MESH_STRIDE = 20;

/** One triangle list of a character's 3D model, as the core sends it. */
export interface MeshPrimitive {
  /** `MESH_STRIDE` floats per vertex. */
  vertices: Float32Array;
  /** Three per triangle, each below the vertex count. */
  indices: Uint32Array;
  /** RGBA factor of the material of the palette slot the game shows. */
  baseColor: Float32Array;
  /** Non-premultiplied RGBA pixels (`texWidth` x `texHeight`) of the material's base colour texture, or null. */
  texture: Uint8Array | null;
  texWidth: number;
  texHeight: number;
}

/** The 3D model of a character: its primitives and the number of joints of its skin. */
export interface ModelMesh {
  jointCount: number;
  primitives: MeshPrimitive[];
}

/** Floats of a fighter's placement matrix (column-major 4x4, in view pixels) at the start of its pose. */
export const POSE_PLACEMENT_FLOATS = 16;

/** Floats per joint of a pose's skin matrices: the first 3 rows of a 4x4 matrix, row by row. */
export const POSE_JOINT_FLOATS = 12;

/** The most fighters on the field: slot `2k + side` is member k of a side. */
export const MAX_FIGHTERS = 8;

/** One fighter's state to draw: position in stage pixels (y up, 0 is the ground), the slot whose animations and sprites it is drawn from, health and power. */
export interface FighterSnapshot {
  /** The fighter's place on the field: 0 and 1 are the first members of the two sides, 2 and 3 the second ones, and so on. A one-on-one match has slots 0 and 1. */
  slot: number;
  /** The side it fights for (slot modulo 2). */
  side: Side;
  /** Where the fighter stands in the space the camera is in (the core has put a character written in another localcoord there). */
  x: number;
  y: number;
  /** The size the core draws the fighter's sprite at, along x and y: the character's localcoord ratio times its size.xscale and size.yscale, [1, 1] for a 320-wide character with none. */
  scale: [number, number];
  facing: Facing;
  /** The member of the match whose character this fighter is, as `2 * member + side`: its slot, except when a Turns side sends its next member in. `MatchDefs` names the character of each sheet. */
  sheet: number;
  /** A Tag partner waiting out of the fight: it is listed for the HUD and not drawn. */
  standby: boolean;
  /** The fighter's own slot, or its opponent's when it shows the thrower's animation (a thrown fighter, ChangeAnim2). */
  animOwner: number;
  /** The frame its animation shows now, resolved by the core from the owner's animations; null when the owner has no such animation. */
  frame: FighterFrame | null;
  stateNo: number;
  health: number;
  power: number;
  /** The character's life and power caps (its [Data] life and power): a full bar. */
  lifeMax: number;
  powerMax: number;
}

/**
 * What the match draws over the shadows, one thing after the other, bottom of
 * the picture first, in the order the game core decided for both builds
 * (`game.Match.DrawOrder`): a fighter, by its slot, or a helper or projectile,
 * drawn like a fighter.
 */
export type DrawnSnapshot = { fighter: number } | ExtraSprite;

/** A helper's or a projectile's sprite: the sheet it is drawn from, where it stands in the space the camera is in, the size it is drawn at, its facing and the frame its animation shows (null when the sheet has no such animation). */
export interface ExtraSprite {
  sheet: number;
  x: number;
  y: number;
  scale: [number, number];
  facing: Facing;
  frame: FighterFrame | null;
}

/**
 * A shadow or a reflection of a fighter's sprite, placed by the game core
 * (`game.Cast`, from the stage's [Shadow] and [Reflection]): the sprite of
 * `sheet` and where its corners land, in the camera's space (x) and down from
 * the fighters' ground line (y), the way the match draws a fighter's.
 */
export interface Cast {
  kind: "shadow" | "reflection";
  sheet: number;
  group: number;
  image: number;
  /** Where the texture's top left, top right, bottom right and bottom left corners land. */
  corners: [Point, Point, Point, Point];
  /** A shadow's darkening towards `colour`, or a reflection's opacity, from 0 to 1. */
  weight: number;
  /** A shadow's tint, or the reflection's colour multiplier, from 0 to 1 each. */
  colour: [number, number, number];
  /** A shadow whose colour is also subtracted where the sprite is. */
  subtracts: boolean;
  /** A reflection drawn additively. */
  additive: boolean;
}

/** A point of the view. */
export interface Point {
  x: number;
  y: number;
}

/** A sound a fighter triggered this tick (`PlaySnd`): the same (group, sample) reference its decoded sounds are keyed by. */
export interface SoundCue {
  /** The slot of the fighter that plays it. */
  slot: number;
  group: number;
  sample: number;
  /** The PlaySnd channel, -1 for none. */
  channel: number;
  /** An F-prefixed PlaySnd: the sample is from common/common.snd, not the fighter's own. */
  common: boolean;
  /** A StopSnd: halt the fighter's sound on `channel` instead of playing one. */
  stop: boolean;
  /** A low-priority PlaySnd, which keeps a busy channel playing. */
  lowPriority: boolean;
  /** An announcer sound of the lifebar, from its own fight.snd. */
  lifebar: boolean;
}

/** The match state to draw. */
export interface MatchSnapshot {
  tick: number;
  round: number;
  /** Ticks left on the round timer. */
  timer: number;
  roundEnded: boolean;
  outcome: RoundOutcome;
  /** The match is decided; no round follows. */
  over: boolean;
  /** The match winner once `over`, else -1. */
  winner: -1 | Side;
  /** Who won the round that just ended: -1 for a draw or while fighting. */
  roundWinner: -1 | Side;
  wins: [number, number];
  /** Where the camera looks, in stage pixels (the middle of the view). */
  camX: number;
  /** How far down the camera looks, in view pixels: negative while it follows a fighter up. */
  camY: number;
  /** The camera's zoom: 1 for a stage that does not zoom, below 1 zoomed out. `camY` is before it scales the picture. */
  zoom: number;
  /** Every fighter on the field, by slot: 2 to 8, the first two being slots 0 and 1 (the sides' first members, which the HUD reads). */
  fighters: FighterSnapshot[];
  /** What is drawn over the shadows, in drawing order: the fighters, the helpers and the projectiles. The explods and hit sparks are not in it: the web does not draw them yet. */
  drawn: DrawnSnapshot[];
  /** The fighters' shadows and reflections, in the order they are drawn: reflections first, each over what is behind it, under the fighters. */
  casts: Cast[];
  cues: SoundCue[];
  /** The stage's layers to draw at this tick, placed by the game core (`game.StageLayers`, from the stage library). */
  layers: StageLayers;
}

/** One drawing pass of a stage layer: which colours of its sprite, how they mix with what is behind, and the weight they multiply the sprite's alpha by (0 to 1). */
export interface LayerPass {
  shade: "sprite" | "black" | "grey";
  blend: "normal" | "add" | "sub";
  weight: number;
}

/** The stage layers drawn at a tick, each back to front: those behind the fighters and those in front of them. A layer that draws nothing at this tick is not in the lists. */
export interface StageLayers {
  behind: StageLayer[];
  front: StageLayer[];
}

/**
 * A stage layer at a tick, in the 320 x 240 view's pixels, as the stage
 * library places it: the sprite of the stage's sheet, whether palette index 0
 * is transparent (when not, its pixels come from `resolveUnmaskedSprites`),
 * where its first copy is, how it is repeated, the window it is cut to and its
 * drawing passes in order. A copy spans `width` and `height` from `x`, `y`
 * (negative: the sprite is mirrored); its bottom edge spans `bottomWidth` from
 * `bottomX`, which differs from the top edge's for a parallax layer. Copy
 * `(i, j)`, `firstX <= i < firstX + countX` and `firstY <= j < firstY + countY`,
 * is `i * stepX` (its bottom edge, `i * bottomStepX`) to the right and `j *
 * stepY` below the first.
 */
export interface StageLayer {
  group: number;
  image: number;
  masked: boolean;
  x: number;
  y: number;
  width: number;
  height: number;
  bottomX: number;
  bottomWidth: number;
  firstX: number;
  countX: number;
  stepX: number;
  bottomStepX: number;
  firstY: number;
  countY: number;
  stepY: number;
  clip: { x: number; y: number; width: number; height: number };
  passes: LayerPass[];
}

/** A match shown by a frame: the state to draw plus the values the HUD needs once. */
export interface FlowMatch extends MatchSnapshot {
  roundTimerTicks: number;
  /** The round wins each side needs to win the match: the same for both, but against a Turns side, whose opponent needs one per member. */
  roundsToWin: [number, number];
  /** How the match fits the native 320x240 view, by the native renderer's own functions: how many view pixels one stage unit spans, how far down the stage is drawn, and the row of the fighters' ground. `camX` and `camY` are in view pixels. */
  stageScale: number;
  stageShift: number;
  groundY: number;
  /** The flow is paused: the sound holds. */
  paused: boolean;
  /** The match is the title's demo: it plays its sounds but no stage music. */
  demo: boolean;
  /** The match shows no life or power bars (a demo whose screenpack hides the lifebar): the web's own bars hide too. */
  barsHidden: boolean;
  /** Which match this is: it changes when the flow starts another one (a rematch, a restart), even over the same files. */
  matchGen: number;
}

/** The volumes of the settings, from 0 to 100; the master multiplies the music and the effects. */
export interface AudioVolumes {
  master: number;
  music: number;
  effects: number;
}

/** The `.def` files, by name in the core's file system, of the match a frame shows. */
export interface MatchDefs {
  p1: string;
  p2: string;
  stage: string;
  /** The characters of the members after each side's first, by sheet from 2 (`2 * member + side`), "" where a sheet has none. */
  mates: string[];
}

/** Where a screenpack file comes from: the pack's own files, or the built-in default's. */
export type PackSource = 0 | 1;

/** Colors are red, green, blue, alpha in 0..1; positions and sizes are view pixels. */
export interface RectOp {
  kind: "rect";
  x: number;
  y: number;
  w: number;
  h: number;
  r: number;
  g: number;
  b: number;
  a: number;
  radius: number;
}

/** A region (u0,v0)-(u1,v1) of an image, in 0..1 of its size; beyond 1 the image repeats. */
export interface ImageOp {
  kind: "image";
  x: number;
  y: number;
  w: number;
  h: number;
  r: number;
  g: number;
  b: number;
  a: number;
  u0: number;
  v0: number;
  u1: number;
  v1: number;
  source: PackSource;
  path: string;
}

/** Glyphs `first` to `first + n` of the frame's `glyphs`, drawn from (x, y) in the font file `fontPath` ("" for none) at `px` pixels. */
export interface TextOp {
  kind: "text";
  x: number;
  y: number;
  r: number;
  g: number;
  b: number;
  a: number;
  source: PackSource;
  fontPath: string;
  px: number;
  first: number;
  n: number;
}

/** A region of the portrait of the `character`-th roster entry. */
export interface PortraitOp {
  kind: "portrait";
  x: number;
  y: number;
  w: number;
  h: number;
  r: number;
  g: number;
  b: number;
  a: number;
  u0: number;
  v0: number;
  u1: number;
  v1: number;
  character: number;
  large: boolean;
}

export type DrawOp = RectOp | ImageOp | TextOp | PortraitOp;

/** A menu sound the player should hear, and the screen it happened on. */
export interface MenuCue {
  sound: string;
  screen: string;
}

/**
 * One op of a lifebar's draw list, `[code, ...numbers]`, in 320x240 view pixels
 * (see `native/internal/core/lifebar.go`): `[0,group,image,x,y,w,h,flip]` a
 * sprite of the sheet, `[1,portrait,x,y,w,h,flip]` a portrait (`lifebarFace(portrait)`: a sheet's face, or 8 more for a Turns teammate's face),
 * `[2,font,bank,codepoint,x,y,w,h]` a glyph, `[3,textIndex,x,y]` a text in
 * the built-in font, `[4,x,y,w,h]` a clip, `[5]` the clip lifted. A flip is 0 or 1.
 */
export type LifebarOp = readonly number[];

/** The codes of a lifebar op, the first number of each (the Go side's `lifebarview.Kind`). */
export const LIFEBAR_OP = {
  SPRITE: 0,
  FACE: 1,
  GLYPH: 2,
  TEXT: 3,
  CLIP: 4,
  NO_CLIP: 5,
} as const;

/** The lifebar a frame shows: what the core draws over the match, or over the appearance screen's sample. */
export interface LifebarFrame {
  /** The mounted sprite sheet the ops' sprites are in; "" when the lifebar has none. */
  sheet: string;
  /** The lifebar draws its own round and KO calls. */
  calls: boolean;
  ops: LifebarOp[];
  texts: string[];
}

/**
 * One op of a storyboard's draw list, `[code, ...numbers]`, in pixels of the
 * storyboard's view (see `native/internal/core/storyboard.go`):
 * `[0,x,y,w,h,r,g,b,alpha,blend,dst]` a rectangle of a color, `[1,group,image,x,y,w,h,flipX,flipY,blend,alpha]`
 * a sprite of the storyboard's sheet (`storyboardSprite(group, image)`).
 * A flip is 0 or 1, a blend 0 (normal), 1 (add) or 2 (subtract), an alpha 0 to 1.
 * A normal rectangle covers what is behind it at its alpha; an adding or
 * subtracting one gives `back*dst + color*alpha` or `back*dst - color*alpha`
 * (`dst`, 0 to 1, weighs what is behind it).
 * A sprite op may end with `x,y,w,h`, the clip it is cut to (a width of 0
 * cuts everything), then with `x0,y0,x1,y1,x2,y2,x3,y3`, the quad its image
 * goes on (the top left, top right, bottom right and bottom left corners of the
 * image as stored, flips included): 11, 15, 19 or 23 numbers.
 * A glyph op, `[2,font,variant,codepoint,x,y,w,h,r,g,b,alpha,smooth]`, draws a glyph
 * of the storyboard's text (`storyboardGlyph(font, variant, codepoint)`) in the
 * box x,y,w,h, its pixels multiplied by the color r,g,b (0 to 255) at the
 * opacity alpha, its texture filtered linearly when smooth is 1 (a TrueType
 * glyph) and nearest when 0 (a bitmap font's); it may end with the clip x,y,w,h
 * it is cut to, then with the eight numbers of its quad as a sprite's does
 * when its text is turned or sheared: 13, 17, 21 or 25 numbers.
 */
export type StoryboardOp = readonly number[];

/** The codes of a storyboard op, the first number of each (the Go side's `storyboardview.Kind`). */
export const STORYBOARD_OP = { RECT: 0, SPRITE: 1, GLYPH: 2 } as const;

/** The numbers of a rectangle op. */
export const STORYBOARD_RECT_LENGTH = 11;

/** The fields a sprite op has before its optional clip and quad, and the numbers of each. */
export const STORYBOARD_SPRITE = {
  BASE: 11,
  CLIP: 4,
  QUAD: 8,
} as const;

/** The fields a glyph op has before its optional clip and quad (those of a sprite op). */
export const STORYBOARD_GLYPH = { BASE: 13 } as const;

/** Which optional parts a sprite or glyph op has. */
export interface StoryboardSpriteParts {
  clip: boolean;
  quad: boolean;
}

/** The parts of an op that has `base` numbers before its optional clip and quad, and `length` in all; null when no combination of parts has that length. */
function storyboardOpParts(
  base: number,
  length: number,
): StoryboardSpriteParts | null {
  const { CLIP, QUAD } = STORYBOARD_SPRITE;
  for (const clip of [false, true]) {
    for (const quad of [false, true]) {
      const size = base + (clip ? CLIP : 0) + (quad ? QUAD : 0);
      if (size === length) return { clip, quad };
    }
  }
  return null;
}

/**
 * The parts of a sprite op of this many numbers, or null when no combination
 * of parts has that length (each combination has its own).
 */
export function storyboardSpriteParts(
  length: number,
): StoryboardSpriteParts | null {
  return storyboardOpParts(STORYBOARD_SPRITE.BASE, length);
}

/** The parts of a glyph op of this many numbers, as `storyboardSpriteParts` is for a sprite's. */
export function storyboardGlyphParts(
  length: number,
): StoryboardSpriteParts | null {
  return storyboardOpParts(STORYBOARD_GLYPH.BASE, length);
}

/** The blends of a storyboard sprite op, the Go side's `game.Blend`. */
export const STORYBOARD_BLEND = { NORMAL: 0, ADD: 1, SUBTRACT: 2 } as const;

/**
 * A music command of a storyboard: stop the music, or play a mounted file
 * (`storyboardMusic(path)`) at a percent of the settings' volume. The play
 * command carries the track's own options as Ikemen GO reads them
 * (sound.go:236-290): `loopStart`, `loopEnd` and `startPosition` in samples of
 * the file's own `sampleRate` (0: none of them is used, the file plays from
 * its start to its end), `freqMul` the speed, `loopCount` the plays when it
 * loops (-1 for ever).
 */
export type StoryboardMusicCommand =
  | { kind: "stop" }
  | {
      kind: "play";
      path: string;
      loop: boolean;
      volume: number;
      loopStart: number;
      loopEnd: number;
      startPosition: number;
      freqMul: number;
      loopCount: number;
      sampleRate: number;
    };

/**
 * A sound a storyboard starts: the sample of its own sound file
 * (`storyboardSound(group, sample)`) at a percent volume, balanced by `pan`
 * (-1 all left to 1 all right) and `startPosition` samples in.
 */
export interface StoryboardSoundCue {
  group: number;
  sample: number;
  volume: number;
  pan: number;
  startPosition: number;
}

/**
 * The storyboard of a frame: what to draw while its screen is shown and the
 * music and sounds it asks for. The frame in which a storyboard ended still
 * carries the music commands it left (no ops, no sounds) on the next screen.
 */
export interface StoryboardFrame {
  /** Counts the storyboards played: a new one has new sprites. */
  id: number;
  /** The storyboard's view, in pixels. */
  width: number;
  height: number;
  ops: StoryboardOp[];
  music: StoryboardMusicCommand[];
  sounds: StoryboardSoundCue[];
}

/** What one frame of the screen flow shows. */
export interface FlowFrame {
  /** The screenpack screen shown ("match" for a match with none over it, "storyboard" while a character's intro or ending plays). */
  screen: string;
  /** The screenpack the files of the ops come from. */
  pack: string;
  /** Counts the changes of the appearance: the rosters' order, so the portraits' indexes, change with it. */
  appearanceGen: number;
  audio: AudioVolumes;
  ops: DrawOp[];
  /** Pairs of a character code and its pen offset: `[code, x, code, x, ...]`. */
  glyphs: number[];
  /** The match, while one is shown. */
  match: FlowMatch | null;
  /** The files of the match, while one is shown. */
  defs: MatchDefs | null;
  /** The lifebar drawn over the match or the appearance sample; null when the web's own bars show. */
  lifebar: LifebarFrame | null;
  /** The character's intro or ending playing ("storyboard" screen), and the music and sounds it asks for. */
  storyboard: StoryboardFrame | null;
  cues: MenuCue[];
  /** The files the game wrote since the last frame, for the page to keep. */
  saves: SavedFile[];
}

/** A file the game wrote: its name relative to the game folder and its text; an empty text is a file the game removed. */
export interface SavedFile {
  name: string;
  text: string;
}

/** The menu inputs pressed since the last frame. */
export interface MenuInput {
  up: boolean;
  down: boolean;
  left: boolean;
  right: boolean;
  confirm: boolean;
  back: boolean;
  pause: boolean;
}

/** A button of a storyboard's `key.skip` and `key.cancel`: an attack button, or `s`, the start button. */
export type StoryboardButton = "a" | "b" | "c" | "x" | "y" | "z" | "s";

export interface FrameRequest {
  menu: MenuInput;
  /**
   * The storyboard buttons pressed on any player's device since the last
   * frame, each press once; present only when there is one. The core checks
   * each by its name against the storyboard's `key.skip` and `key.cancel`.
   */
  storyboardButtons?: readonly StoryboardButton[];
  /** The held match inputs. */
  p1: TickInput;
  p2: TickInput;
  /**
   * Players 3 and 4, who play a gamepad only: their menu presses, and their
   * held inputs, present only while their gamepad is connected (the core
   * counts a player with no `p3`/`p4` as having no device).
   */
  menu3?: MenuInput;
  menu4?: MenuInput;
  p3?: TickInput;
  p4?: TickInput;
  /** Time since the previous frame. */
  elapsedMs: number;
}

/** One roster or stage entry as the web manifests give it; the core reads the id and the `.def` name. */
export interface FlowEntry {
  id: string;
  files: { def: string };
}

export interface FlowRequest {
  characters: FlowEntry[];
  stages: FlowEntry[];
  /** The size of the canvas the screens are laid out for. */
  viewWidth: number;
  viewHeight: number;
}

/** Result of a bridge call: exactly one of `data`/`error` is meaningful. */
export type CoreResult<T> =
  | { ok: true; data: T }
  | { ok: false; error: string };
