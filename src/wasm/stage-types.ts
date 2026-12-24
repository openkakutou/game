// Typed mirror of what the game core replies to `loadStage`
// (`native/internal/core/drawing.go`): the stage's name, music and stage-level
// settings, under the field names of the `stage` library's own JSON tags.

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

/** The subset of a loaded stage's data this app consumes: its name, stage-level settings (the sprite file to mount) and background music path. How the stage is drawn is the core's: the frame's scene. */
export interface StageSummary {
  name: string;
  bgDef: BGdef;
  /** This stage's background music file path (`.def`'s `[Music]` "bgmusic"), as the `.def` writes it. Empty when the `.def` declares no `[Music]` section (backlog item 013). */
  musicFile: string;
  /** The names to fetch the sprite sheet under, in the order to try them: beside the `.def`, then from the content root, as the game looks for it. Empty when the `.def` names none or the reference is rejected. */
  spriteFiles: string[];
  /** The names to fetch the music under, in the order to try them, as `spriteFiles`. */
  musicFiles: string[];
  /** The names to fetch the stage's 3D model (`.glb`) under, in the order to try them, when the match is prepared. Empty for a stage with none. */
  modelFiles: string[];
}

/** Result of `loadStage`: exactly one of `stage`/`error` is meaningful, as a discriminated union instead of a thrown exception. */
export type StageResult =
  | { ok: true; stage: StageSummary }
  | { ok: false; error: string };
