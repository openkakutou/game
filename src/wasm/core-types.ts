// Typed mirror of the JSON contract of the game core WASM module
// (`native/cmd/core-wasm`, `native/internal/core`): the request shapes the
// bridge sends and the frame each call returns. Field names match
// the Go side's JSON exactly.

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
  /** Drawn in flat tones, with a line `outline` wide (in the model's own units) around it. */
  cartoon: boolean;
  outline: number;
  /** The shaders the native game draws it with, without their version line. */
  vertexShader: string;
  fragmentShader: string;
}

/** Floats per joint of a pose's skin matrices: the first 3 rows of a 4x4 matrix, row by row. */
export const POSE_JOINT_FLOATS = 12;

/** The most fighters on the field: slot `2k + side` is member k of a side. */
export const MAX_FIGHTERS = 8;

/** One fighter's state for the HUD and the sounds: health and power, and which character it is. Where and how it is drawn is the frame's scene. */
export interface FighterSnapshot {
  /** The fighter's place on the field: 0 and 1 are the first members of the two sides, 2 and 3 the second ones, and so on. A one-on-one match has slots 0 and 1. */
  slot: number;
  /** The side it fights for (slot modulo 2). */
  side: Side;
  /** The member of the match whose character this fighter is, as `2 * member + side`: its slot, except when a Turns side sends its next member in. `MatchDefs` names the character of each sheet. */
  sheet: number;
  /** A Tag partner waiting out of the fight: it is listed for the HUD and not drawn. */
  standby: boolean;
  stateNo: number;
  health: number;
  power: number;
  /** The character's life and power caps (its [Data] life and power): a full bar. */
  lifeMax: number;
  powerMax: number;
}

/** A sound a fighter triggered this tick (`PlaySnd`): the same (group, sample) reference its decoded sounds are keyed by. */
export interface SoundCue {
  /** The slot of the fighter that plays it. */
  slot: number;
  /** Names the sound in `soundGains`, and for a stop that ends it alone; 0 for a lifebar call and a StopSnd. */
  id: number;
  /** Who the channels are of: the fighter or one of its helpers. */
  owner: number;
  group: number;
  sample: number;
  /** The PlaySnd channel, -1 for none. */
  channel: number;
  /** An F-prefixed PlaySnd: the sample is from common/common.snd, not the fighter's own. */
  common: boolean;
  /** A GO-prefixed PlaySnd: the sample is from the sound file of the effects of that prefix (common/gofx/gofx.snd). */
  goFx: boolean;
  /** Halt a sound instead of playing one: the one of `id` or, for an `id` of 0 (StopSnd), the owner's on `channel`. */
  stop: boolean;
  /** A low-priority PlaySnd, which keeps a busy channel playing. */
  lowPriority: boolean;
  /** An announcer sound of the lifebar, from its own fight.snd. */
  lifebar: boolean;
  /** A sound of a lower priority does not cut this one. */
  priority: number;
  /** Multiplies its speed. */
  freqMul: number;
  /** How many times it plays, -1 for ever. */
  plays: number;
  /** What the repeats play, in samples of the sound; an end of 0 is the sound's. */
  loopStart: number;
  loopEnd: number;
  /** The sample the first time starts from. */
  startPosition: number;
  /** How loud it starts on each side, 1 as in its file. */
  left: number;
  right: number;
}

/** How a sound that plays goes on now: the cue's id, how loud it is on each side, its speed and its priority. */
export type SoundGain = [
  id: number,
  left: number,
  right: number,
  freqMul: number,
  priority: number,
];

/** A sound file that no character owns. */
export type SharedSoundFile = "common" | "lifebar" | "goFx";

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
  /** The match winner once `over`; -1 before, and for a match that ends in a draw. */
  winner: -1 | Side;
  /** Who won the round that just ended: -1 for a draw or while fighting. */
  roundWinner: -1 | Side;
  wins: [number, number];
  /** Every fighter on the field, by slot: 2 to 8, the first two being slots 0 and 1 (the sides' first members, which the HUD reads). */
  fighters: FighterSnapshot[];
  cues: SoundCue[];
  /** The sounds that may still play. */
  soundGains: SoundGain[];
  /** The match's picture at this tick, composed by the game core for both builds (`native/internal/matchview`). */
  scene: Scene;
}

/** The codes of a scene op, the first number of each (the Go side's `matchview.Kind`). */
export const SCENE_OP = {
  RECT: 0,
  SPRITE: 1,
  TILES: 2,
  CLIP: 3,
  NO_CLIP: 4,
  STAGE_MODEL: 5,
  /** `[6, layer]`: where the lifebar's runs of layer -1 to 2 are painted among the scene's ops. */
  LIFEBAR: 6,
} as const;

/** How a sprite's texture makes its colour (the Go side's `matchview.Shade`). */
export const SHADE = {
  /** The texture times the colour. */
  TEXTURE: 0,
  /** The colour alone, through the texture's opacity. */
  ADD_PASS: 1,
  /** The mean of the texture's three channels times the colour. */
  GREY: 2,
  /** The texture changed by the tint (hue, inversion, desaturation, then added to and multiplied). */
  PAL_FX: 3,
} as const;

/** How a draw mixes with what is behind it (the Go side's `game.Blend`). */
export const BLEND = {
  NORMAL: 0,
  ADD: 1,
  /** What is behind less the source. */
  SUB: 2,
  /** What is behind kept at (1 - the source's alpha), nothing added. */
  DARKEN: 3,
} as const;

/** Eight numbers: the x and y of a quad's top left, top right, bottom right and bottom left corner, in the 320 x 240 view. */
export type Quad = readonly number[];

/** The palette effect of a sprite of shade `SHADE.PAL_FX`. */
export interface SceneTint {
  mul: readonly [number, number, number];
  add: readonly [number, number, number];
  /** 0 keeps the colours, 1 turns them grey. */
  gray: number;
  /** The hue turned, in turns. */
  hue: number;
  invert: boolean;
}

/**
 * One thing of the match's picture, in drawing order, later on top, every
 * position in pixels of the 320 x 240 view with the camera, the zoom and the
 * shake applied: a painter draws what it is given and places nothing
 * (`.vibe/decisions/059`). Colours are red, green, blue, alpha in 0..1.
 */
export type SceneOp =
  | { kind: typeof SCENE_OP.RECT; quad: Quad; colour: readonly number[] }
  | {
      kind: typeof SCENE_OP.SPRITE;
      /** The sprite: its sheet (a fighter's `FighterSnapshot.sheet`, -1 the stage's, -4 the stage's opaque, -3 the common effects, -5 the effects of the prefix GO, `SHEET_BODY` the pictures of the 3D bodies), group and image. */
      sheet: number;
      group: number;
      image: number;
      /** Read the texture right to left, or bottom to top. */
      mirrorH: boolean;
      mirrorV: boolean;
      /** The palette of the sprite's sheet it is drawn in, or null for its own. */
      remap: { group: number; item: number } | null;
      shade: number;
      blend: number;
      quad: Quad;
      colour: readonly number[];
      tint: SceneTint | null;
    }
  | {
      kind: typeof SCENE_OP.TILES;
      sheet: number;
      group: number;
      image: number;
      shade: number;
      blend: number;
      /** The copies of a layer's sprite the view shows: see `TileRun`. */
      run: TileRun;
      colour: readonly number[];
      tint: SceneTint | null;
    }
  | {
      kind: typeof SCENE_OP.CLIP;
      x: number;
      y: number;
      width: number;
      height: number;
    }
  | { kind: typeof SCENE_OP.NO_CLIP }
  | { kind: typeof SCENE_OP.STAGE_MODEL; front: boolean }
  | { kind: typeof SCENE_OP.LIFEBAR; layer: number };

/**
 * A run of copies of a stage layer's sprite. Copy `(tx, ty)`, `firstX <= tx <
 * firstX + countX` and `firstY <= ty < firstY + countY`, row by row, is the
 * trapezoid whose top edge runs from `x + tx * stepX` for `width` at `y + ty *
 * stepY + shift`, and whose bottom edge runs from `bottomX + tx * bottomStepX`
 * for `bottomWidth`, `height` lower (a negative width or height mirrors the
 * sprite); each row of it shows the texture's whole width between its edges.
 */
export interface TileRun {
  x: number;
  y: number;
  stepX: number;
  stepY: number;
  bottomX: number;
  bottomStepX: number;
  firstX: number;
  countX: number;
  firstY: number;
  countY: number;
  width: number;
  bottomWidth: number;
  height: number;
  shift: number;
}

/** The sheet of the pictures of the 3D bodies (the Go side's `matchview.SheetBody`): the image of a sprite of this sheet is the body's place in `Scene.bodies`. */
export const SHEET_BODY = -6;

/** A 3D model in a pose, to draw on a picture of its own that the ops then use as a sprite: the sheet of its model, the 16 floats (column-major) of the matrix that puts it on the picture in clip coordinates (the first row of the picture is y = -1), the picture's size in pixels of the 320 x 240 view, and where its joint matrices are in `sceneSkin()` (12 floats a joint). */
export interface SceneBody {
  sheet: number;
  matrix: readonly number[];
  width: number;
  height: number;
  skin: number;
  skinLength: number;
}

/** The match's picture at a tick. */
export interface Scene {
  ops: SceneOp[];
  bodies: SceneBody[];
}

/** A sprite of the match decoded for the page, straight-alpha RGBA row-major (`width * height * 4` bytes): the sprite of `sheet`, `group` and `image`, in the palette of the sheet it is remapped to when `remapGroup` is not -1. */
export interface MatchSprite {
  sheet: number;
  group: number;
  image: number;
  remapGroup: number;
  remapItem: number;
  width: number;
  height: number;
  pixels: Uint8Array;
}

/** A match shown by a frame: the state to draw plus the values the HUD needs once. */
export interface FlowMatch extends MatchSnapshot {
  roundTimerTicks: number;
  /** The round wins each side needs to win the match: the same for both, but against a Turns side, whose opponent needs one per member. */
  roundsToWin: [number, number];
  /** The flow is paused: the sound holds. */
  paused: boolean;
  /** The match is the title's demo: it plays its sounds but no stage music. */
  demo: boolean;
  /** The match shows no life or power bars (a demo whose screenpack hides the lifebar): the web's own bars hide too. */
  barsHidden: boolean;
  /** Which match this is: it changes when the flow starts another one (a rematch, a restart), even over the same files. */
  matchGen: number;
  /** How many of the stage's sprites still wait to be decoded (`matchLoad`): while it is above 0 the page shows nothing of the match and sends no frame. */
  loading: number;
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

/** A region of a portrait of a character dialogue, which `dialoguePicture(number)` gives. */
export interface PictureOp {
  kind: "picture";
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
  number: number;
}

export type DrawOp = RectOp | ImageOp | TextOp | PortraitOp | PictureOp;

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
 * the built-in font, `[4,x,y,w,h]` a clip, `[5]` the clip lifted. A flip is 0 or 1. A sprite or a glyph ends with `top,bottom` when it is slanted, the shifts along x of its top and bottom corners.
 * A sprite that is turned has six more numbers after them, `a,b,c,d,e,f`, a canvas's `transform`: each point x,y of its
 * slanted box goes to a*x+c*y+e, b*x+d*y+f. The codes 6 to 10 are the library's effects (`view.List.AppendJSON` documents them).
 */
export type LifebarOp = readonly number[];

/** The codes of a lifebar op, the first number of each (the library's `view.Kind`). */
export const LIFEBAR_OP = {
  SPRITE: 0,
  FACE: 1,
  GLYPH: 2,
  TEXT: 3,
  CLIP: 4,
  NO_CLIP: 5,
  /** `[6,hue,invert,gray,addR,addG,addB,mulR,mulG,mulB]`: a palette effect for the sprites and glyphs that follow. */
  TINT: 6,
  NO_TINT: 7,
  /** `[8,type,src,dst]`: a blend (1 add, 2 subtract, 3 subtract the grey then add; alphas 0 to 255) for the sprites and glyphs that follow. */
  BLEND: 8,
  NO_BLEND: 9,
  /** `[10,group,image,x,y,w,h,flip(,top,bottom(,a,b,c,d,e,f))]`: a bar's shift sprite, drawn only under a blend. */
  SHIFT: 10,
  /** `[11,x,y,w,h,r,g,b,alpha]`: a colour over a box (the round's fade in and fade out), alpha 0 to 255. */
  FILL: 11,
} as const;

/** The lifebar a frame shows: what the core draws over the match, or over the appearance screen's sample. */
export interface LifebarFrame {
  /** The mounted sprite sheet the ops' sprites are in; "" when the lifebar has none. */
  sheet: string;
  /** The lifebar draws its own round and KO calls. */
  calls: boolean;
  /** For each of the 16 portraits, 0 or the palette (1 + group * 65536 + item) its fighter's last remap draws it with: a portrait is drawn again when its number changes. */
  faces: number[];
  ops: LifebarOp[];
  /** Runs of `ops` on one layer of Ikemen GO's passes over the fight screen, `[layer, from, to]` (from included, to excluded), in order and without a gap; layer -1 to 2. */
  layers: [number, number, number][];
  /** Runs of `ops` of one element of the lifebar, `[section, side, from, to]`; nothing paints from it. */
  owners: [string, number, number, number][];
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
  /** The call the game draws itself over a match whose lifebar draws none ("Round 2", "Fight!", the outcome), "" for none. */
  banner: string;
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
