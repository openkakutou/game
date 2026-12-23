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
  /** This stage's background music file path (`.def`'s `[Music]` "bgmusic"), relative to the stage's own folder — resolved the same way `bgDef.spriteFile` is (see `main.ts`'s `resolveStageAssetPath`). Empty when the `.def` declares no `[Music]` section (backlog item 013). */
  musicFile: string;
}

/** Result of `loadStage`: exactly one of `stage`/`error` is meaningful, as a discriminated union instead of a thrown exception. */
export type StageResult =
  | { ok: true; stage: StageSummary }
  | { ok: false; error: string };
