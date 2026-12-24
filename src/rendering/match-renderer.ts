import { type MatchAudio, createMatchAudio } from "../audio/match-audio.ts";
import { buildSoundLookup, findSound } from "../audio/sound-lookup.ts";
import { type Hud, createHud } from "../hud/hud-renderer.ts";
import { resolveStageAssetPath } from "../stage/manifest.ts";
import {
  loadCharacter as defaultLoadCharacter,
  loadStage as defaultLoadStage,
  matchSprites as defaultMatchSprites,
  modelMesh as defaultModelMesh,
  sceneSkin as defaultSceneSkin,
} from "../wasm/core-bridge.ts";
import type {
  AudioVolumes,
  FlowMatch,
  MatchDefs,
  SceneBody,
} from "../wasm/core-types.ts";
import { SCENE_OP } from "../wasm/core-types.ts";
import type { StageSummary } from "../wasm/stage-types.ts";
import type { Sound } from "../wasm/types.ts";
// The match scene on the canvas: paints the match's scene, the list of what is
// drawn in order that the core composes for both builds (`native/internal/
// matchview`, `.vibe/decisions/059`), with the WebGL2 painter of
// `match-gl.ts`, and keeps the HUD, the music and the sounds of the match
// going. The match itself (rounds, results, pause, the CPU, the camera) is the
// core's, played by the game's screen flow; nothing about where or how a
// sprite is drawn is decided here. The screens over the match (pause, result)
// are the frame's draw list, painted by `draw-list.ts`.
import {
  type MatchGl,
  createMatchGl as defaultCreateMatchGl,
} from "./match-gl.ts";
import {
  type ModelPainter,
  createModelPainter as defaultCreateModelPainter,
} from "./model-painter.ts";

/** What the match renderer knows of the content, by name in the core's file system. */
export interface MatchContent {
  /** The path a stage's `.def` is fetched from, by the name of the `.def`: its music is fetched beside it. */
  stageDefPaths: ReadonlyMap<string, string>;
}

export interface MatchRendererOptions {
  content: MatchContent;
  /** The size of the canvas, which the match fills across. */
  view: { width: number; height: number };
  /** Where the HUD's element goes while a match is shown. */
  hudRoot: HTMLElement;
  /** Fetches a stage's music file. */
  fetchBytes: (filePath: string) => Promise<Uint8Array>;
  /** Told once when a match cannot be prepared or drawn. */
  onError: (message: string) => void;
  loadCharacter?: typeof defaultLoadCharacter;
  loadStage?: typeof defaultLoadStage;
  /** The sprites the core decoded since the last frame. */
  matchSprites?: typeof defaultMatchSprites;
  /** The joint matrices of the 3D bodies of the last frame's scene. */
  sceneSkin?: typeof defaultSceneSkin;
  /** The WebGL2 painter of the scene. */
  createMatchGl?: typeof defaultCreateMatchGl;
  /** The 3D model of a sheet, fetched once when a match is prepared. */
  modelMesh?: typeof defaultModelMesh;
  createModelPainter?: typeof defaultCreateModelPainter;
  /** Told once of each 3D body that cannot be drawn (it is left out); the match goes on. Defaults to a console warning. */
  onProblem?: (message: string) => void;
  createAudio?: () => MatchAudio;
  createHud?: typeof createHud;
}

/** One frame's match, with its files and the volumes. */
export interface MatchView {
  match: FlowMatch;
  defs: MatchDefs;
  /** The volumes of the settings. */
  audio: AudioVolumes;
  /** The frame carries the core's lifebar, whose bars replace the web's own (its round announcement stays). */
  lifebarShown: boolean;
  /** Paints the lifebar's runs of a layer (-1 to 2) on the context at the place the scene marks it, among the match's own drawing. Without it the scene's lifebar markers do nothing. */
  paintLifebar?: (ctx: CanvasRenderingContext2D, layer: number) => void;
  /** Whether the lifebar has a run on a layer: the match's canvas is only copied for a layer that has one (default: every layer has). */
  hasLifebarLayer?: (layer: number) => boolean;
}

export interface MatchRenderer {
  /** Draws the match under whatever the frame's draw list shows. Skips the frame while a new match's files are being loaded. */
  draw(ctx: CanvasRenderingContext2D, view: MatchView): Promise<void>;
  /** Starts loading a new match's files without drawing it: the page calls it while the stage's sprites are decoded, so the files load meanwhile. Idempotent. */
  prepare(view: MatchView): void;
  /** The flow left the match: stops its audio, frees its sprites and removes its HUD. Idempotent. */
  end(): void;
}

/** What a match needs once, loaded when it starts. */
interface PreparedMatch {
  /** The sounds of each character of the match by sheet (`2 * member + side`, see `FighterSnapshot.sheet`); undefined where the match has none. */
  sounds: readonly (Map<string, Sound> | undefined)[];
  stage: StageSummary;
  audio: MatchAudio;
  hud: Hud;
  /** Why the model of a sheet could not be had, by sheet. */
  meshErrors: Map<number, string>;
  /** The models are being fetched: a 3D body is left out meanwhile, unreported. */
  meshesPending: boolean;
  released: boolean;
  /** The 3D bodies already reported, by sheet. */
  reported: Set<number>;
}

type Preparation =
  | { state: "loading" }
  | { state: "ready"; match: PreparedMatch }
  | { state: "failed" };

/** The identity of a match: the core's own, which changes on a rematch or a restart over the same files. */
function matchKey(view: MatchView): string {
  return `${view.match.matchGen}|${view.defs.p1}|${view.defs.p2}|${view.defs.stage}|${view.defs.mates.join("|")}`;
}

export function createMatchRenderer(
  options: MatchRendererOptions,
): MatchRenderer {
  const loadCharacter = options.loadCharacter ?? defaultLoadCharacter;
  const loadStage = options.loadStage ?? defaultLoadStage;
  const matchSprites = options.matchSprites ?? defaultMatchSprites;
  const sceneSkin = options.sceneSkin ?? defaultSceneSkin;
  const modelMesh = options.modelMesh ?? defaultModelMesh;
  const onProblem =
    options.onProblem ?? ((message: string) => console.warn(message));
  const createModelPainter =
    options.createModelPainter ?? defaultCreateModelPainter;
  const modelPainter: ModelPainter = createModelPainter({
    view: options.view,
    onProblem,
  });
  const matchGl: MatchGl = (options.createMatchGl ?? defaultCreateMatchGl)({
    view: options.view,
    onProblem: options.onError,
  });
  const createAudio = options.createAudio ?? (() => createMatchAudio());
  const makeHud = options.createHud ?? createHud;

  let currentKey: string | null = null;
  let preparation: Preparation = { state: "loading" };

  /** Loads what the match of `defs` needs; the reason when it cannot. */
  async function prepare(
    defs: MatchDefs,
    match: FlowMatch,
  ): Promise<PreparedMatch | string> {
    const characterDefs = [defs.p1, defs.p2, ...defs.mates];
    const [loadedStage, ...loaded] = await Promise.all([
      loadStage(defs.stage),
      ...characterDefs.map((def) =>
        def === "" ? Promise.resolve(null) : loadCharacter(def),
      ),
    ]);
    if (!loadedStage.ok) return loadedStage.error;
    const sounds: (Map<string, Sound> | undefined)[] = [];
    for (const [sheet, result] of loaded.entries()) {
      if (result === null) continue;
      if (!result.ok) return result.error;
      sounds[sheet] = buildSoundLookup(result.character);
    }
    const prepared: PreparedMatch = {
      meshErrors: new Map(),
      meshesPending: true,
      released: false,
      reported: new Set(),
      sounds,
      stage: loadedStage.stage,
      audio: createAudio(),
      hud: makeHud({
        bestOf: 2 * Math.max(match.roundsToWin[0], match.roundsToWin[1]) - 1,
      }),
    };
    // Not waited for: a match of sprites is drawn at once.
    void uploadModels(prepared);
    return prepared;
  }

  /** Uploads the model of each sheet that has one, and notes the reason of each that has none or whose model failed. */
  async function uploadModels(prepared: PreparedMatch): Promise<void> {
    for (const [sheet, character] of prepared.sounds.entries()) {
      if (character === undefined) continue;
      const mesh = await modelMesh(sheet);
      if (prepared.released) return;
      if (mesh.ok) modelPainter.addModel(sheet, mesh);
      else prepared.meshErrors.set(sheet, mesh.error);
    }
    prepared.meshesPending = false;
  }

  /**
   * The stage's background music, fetched beside its `.def`. A stage with no
   * `[Music]` section, or a fetch that fails, plays without music rather than
   * blocking the match.
   */
  async function loadMusic(
    stageDef: string,
    stage: StageSummary,
  ): Promise<Uint8Array | null> {
    const defPath = options.content.stageDefPaths.get(stageDef);
    if (!stage.musicFile || defPath === undefined) return null;
    try {
      return await options.fetchBytes(
        resolveStageAssetPath(defPath, stage.musicFile),
      );
    } catch {
      return null;
    }
  }

  function start(view: MatchView): void {
    const key = matchKey(view);
    end();
    currentKey = key;
    preparation = { state: "loading" };
    void prepare(view.defs, view.match).then((prepared) => {
      if (currentKey !== key) {
        if (typeof prepared !== "string") release(prepared);
        return;
      }
      if (typeof prepared === "string") {
        preparation = { state: "failed" };
        options.onError(`Could not draw the match: ${prepared}`);
        return;
      }
      options.hudRoot.append(prepared.hud.element);
      preparation = { state: "ready", match: prepared };
      // A demo has no stage music (Ikemen GO's fight.playbgm = 0).
      if (view.match.demo) return;
      // Not waited for: the match is drawn and played while the music loads.
      void loadMusic(view.defs.stage, prepared.stage).then((music) => {
        if (currentKey === key) void prepared.audio.playMusic(music);
      });
    });
  }

  function release(prepared: PreparedMatch): void {
    prepared.released = true;
    matchGl.clearSprites();
    modelPainter.clear();
    prepared.audio.stop();
    prepared.hud.element.remove();
    prepared.hud.dispose();
  }

  function end(): void {
    if (preparation.state === "ready") release(preparation.match);
    preparation = { state: "loading" };
    currentKey = null;
  }

  function playCues(prepared: PreparedMatch, match: FlowMatch): void {
    for (const cue of match.cues) {
      // shortcut: stops, common sounds and the announcer's are not played yet (backlog item 077); playing their group and sample from the fighter's own sounds would be the wrong sound.
      if (cue.stop || cue.common || cue.lifebar) continue;
      const fighter = match.fighters.find((f) => f.slot === cue.slot);
      if (fighter === undefined) continue;
      const lookup = prepared.sounds[fighter.sheet];
      if (lookup === undefined) continue;
      const sound = findSound(lookup, cue);
      if (sound) prepared.audio.playSound(sound);
    }
  }

  function reportOnce(
    prepared: PreparedMatch,
    sheet: number,
    reason: string,
  ): void {
    if (prepared.reported.has(sheet)) return;
    prepared.reported.add(sheet);
    onProblem(`The 3D body of sheet ${sheet} is not drawn: ${reason}`);
  }

  /** The picture of the 3D body `body` of the scene, which the model painter draws on its own canvas; null (reported once) when its model cannot be drawn. */
  function bodyPicture(
    prepared: PreparedMatch,
    body: SceneBody,
    skin: Float32Array,
  ): CanvasImageSource | null {
    if (prepared.meshesPending) return null;
    if (!modelPainter.hasModel(body.sheet)) {
      const reason =
        prepared.meshErrors.get(body.sheet) ?? "the model cannot be drawn";
      reportOnce(prepared, body.sheet, reason);
      return null;
    }
    return modelPainter.draw(
      body.sheet,
      Float32Array.from(body.placement),
      skin.subarray(body.skin, body.skin + body.skinLength),
    );
  }

  async function drawPrepared(
    ctx: CanvasRenderingContext2D,
    prepared: PreparedMatch,
    view: MatchView,
  ): Promise<void> {
    const { match } = view;
    const taken = await matchSprites();
    if (taken.ok) {
      for (const sprite of taken.sprites) matchGl.addSprite(sprite);
    } else {
      onProblem(taken.error);
    }
    const hasBodies = match.scene.ops.some((op) => op.kind === SCENE_OP.BODY);
    const skin = hasBodies ? await sceneSkin() : new Float32Array(0);
    const { paintLifebar } = view;
    const picture = matchGl.paint(
      match.scene,
      (index) => {
        const body = match.scene.bodies[index];
        if (body === undefined) return null;
        return bodyPicture(prepared, body, skin);
      },
      paintLifebar === undefined
        ? undefined
        : (layer, drawnSoFar) => {
            if (view.hasLifebarLayer?.(layer) === false) return false;
            ctx.drawImage(drawnSoFar, 0, 0);
            paintLifebar(ctx, layer);
            return true;
          },
    );
    if (picture !== null) ctx.drawImage(picture, 0, 0);
    prepared.hud.setBarsHidden(view.lifebarShown || match.barsHidden);
    prepared.hud.update(match);
    prepared.audio.setVolumes(view.audio);
    playCues(prepared, match);
    prepared.audio.setPaused(match.paused);
  }

  return {
    prepare(view) {
      if (currentKey !== matchKey(view)) start(view);
    },
    async draw(ctx, view) {
      if (currentKey !== matchKey(view)) start(view);
      if (preparation.state !== "ready") return;
      await drawPrepared(ctx, preparation.match, view);
    },
    end,
  };
}
