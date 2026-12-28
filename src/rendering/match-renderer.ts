import { type MatchAudio, createMatchAudio } from "../audio/match-audio.ts";
import { buildSoundLookup, findSound } from "../audio/sound-lookup.ts";
import { type Hud, createHud } from "../hud/hud-renderer.ts";
import { fetchFirstFile } from "../stage/manifest.ts";
import {
  loadStageModel as defaultLoadStageModel,
  stageFrame as defaultStageFrame,
} from "../wasm/core-bridge.ts";
import {
  loadCharacter as defaultLoadCharacter,
  loadStage as defaultLoadStage,
  matchSprites as defaultMatchSprites,
  modelMesh as defaultModelMesh,
  sceneSkin as defaultSceneSkin,
  sharedSound as defaultSharedSound,
} from "../wasm/core-bridge.ts";
import type {
  AudioVolumes,
  FlowMatch,
  MatchDefs,
  SceneBody,
  SoundCue,
} from "../wasm/core-types.ts";
import { SCENE_OP } from "../wasm/core-types.ts";
import type { StageModel } from "../wasm/stage-model-types.ts";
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
  type BodyPicture,
  type ModelPainter,
  createModelPainter as defaultCreateModelPainter,
} from "./model-painter.ts";
import type { StagePainter } from "./stage-painter.ts";
import { createStagePainter as defaultCreateStagePainter } from "./stage-painter.ts";

export interface MatchRendererOptions {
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
  /** Gives the core a 3D stage's `.glb` and reads back its model. */
  loadStageModel?: typeof defaultLoadStageModel;
  /** What the 3D stage's last frame changes. */
  stageFrame?: typeof defaultStageFrame;
  /** Builds the WebGL2 painter of a 3D stage. */
  createStagePainter?: typeof defaultCreateStagePainter;
  /** Decodes an image off the main thread. Defaults to `createImageBitmap`. */
  decodeImage?: (
    bytes: Uint8Array,
    width: number,
    height: number,
  ) => Promise<ImageBitmap | null>;
  /** Told once of each 3D body that cannot be drawn (it is left out); the match goes on. Defaults to a console warning. */
  onProblem?: (message: string) => void;
  createAudio?: () => MatchAudio;
  /** A sound of the common file or of the lifebar's. */
  sharedSound?: typeof defaultSharedSound;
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
  /** Hands the painter the sprites the core has decoded so far, so a loading match uploads its textures a few at a time instead of all at its first picture. */
  takeSprites(): Promise<void>;
  /** Whether a match started by `prepare` is still loading its files (a 3D stage's model among them). */
  isPreparing(): boolean;
  /** How far the loading of the match's files is, from 0 to 1 (the 3D model's reading, then its textures). */
  loadProgress(): number;
  /** The flow left the match: stops its audio, frees its sprites and removes its HUD. Idempotent. */
  end(): void;
}

// WebGL's MAX_TEXTURE_SIZE parameter.
const MAX_TEXTURE_SIZE = 0x0d33;

/** What a match needs once, loaded when it starts. */
interface PreparedMatch {
  /** The sounds of each character of the match by sheet (`2 * member + side`, see `FighterSnapshot.sheet`); undefined where the match has none. */
  sounds: readonly (Map<string, Sound> | undefined)[];
  /** The common and the lifebar's sounds the match has played, by file, group and sample. */
  sharedSounds: Map<string, Sound>;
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
  /** The 3D stage's model with its decoded textures, when the stage has one. */
  stageModel: { model: StageModel; images: (ImageBitmap | null)[] } | null;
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
  const matchGl: MatchGl = (options.createMatchGl ?? defaultCreateMatchGl)({
    view: options.view,
    onProblem: options.onError,
  });
  const modelPainter: ModelPainter = createModelPainter({
    view: options.view,
    onProblem,
    context: () => matchGl.context(),
  });
  const sharedSound = options.sharedSound ?? defaultSharedSound;
  const createAudio = options.createAudio ?? (() => createMatchAudio());
  const makeHud = options.createHud ?? createHud;
  const loadStageModel = options.loadStageModel ?? defaultLoadStageModel;
  const stageFrame = options.stageFrame ?? defaultStageFrame;
  const createStagePainter =
    options.createStagePainter ?? defaultCreateStagePainter;
  const decodeImage = options.decodeImage ?? decodeImageBitmap;

  let currentKey: string | null = null;
  let preparing = false;
  // The painter of the 3D stage, until its textures are all uploaded.
  let stagePainter: StagePainter | null = null;
  let preparation: Preparation = { state: "loading" };
  // How far the 3D model's reading is, from 0 to 1, and the textures to upload at the start of their upload.
  let modelRead = 0;
  let texturesTotal = 0;

  /**
   * The stage's 3D model, when it has one: its file is fetched now, never with
   * the list of stages, read by the core for its geometry and its images
   * decoded by the browser, then the bytes are let go. A model that cannot be
   * had leaves the stage to its flat layers, reported once.
   */
  async function loadModel(
    stage: StageSummary,
  ): Promise<PreparedMatch["stageModel"]> {
    if (stage.modelFiles.length === 0) return null;
    try {
      let name = "";
      const bytes = await fetchFirstFile(
        stage.modelFiles,
        async (candidate) => {
          const fetched = await options.fetchBytes(candidate);
          name = candidate;
          return fetched;
        },
      );
      modelRead = 0;
      const loaded = await loadStageModel(name, bytes, {
        onProgress: (fraction) => {
          modelRead = fraction;
        },
      });
      if (!loaded.ok) {
        onProblem(loaded.error);
        return null;
      }
      const model = loaded.data;
      const limit = matchGl.context()?.getParameter(MAX_TEXTURE_SIZE) ?? 4096;
      const images = await Promise.all(
        model.textures.map(async (texture) => {
          const encoded = bytes.subarray(
            texture.offset,
            texture.offset + texture.length,
          );
          return decodeImage(encoded, limit, limit);
        }),
      );
      return { model, images };
    } catch (err: unknown) {
      onProblem(
        `The stage's 3D model could not be loaded: ${err instanceof Error ? err.message : String(err)}`,
      );
      return null;
    }
  }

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
      stageModel: await loadModel(loadedStage.stage),
      sounds,
      sharedSounds: new Map(),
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
   * The stage's background music, fetched under the first of the names the
   * core gives it. A stage with no `[Music]` section, or a fetch that fails,
   * plays without music rather than blocking the match.
   */
  async function loadMusic(stage: StageSummary): Promise<Uint8Array | null> {
    if (!stage.musicFile) return null;
    try {
      return await fetchFirstFile(stage.musicFiles, options.fetchBytes);
    } catch {
      return null;
    }
  }

  function start(view: MatchView): void {
    const key = matchKey(view);
    end();
    currentKey = key;
    preparation = { state: "loading" };
    preparing = true;
    void prepare(view.defs, view.match).then((prepared) => {
      if (currentKey === key) preparing = false;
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
      attachStage(prepared);
      // A stage's textures are uploaded a few at a time, by the loading steps.
      if (stagePending() > 0) preparing = true;
      preparation = { state: "ready", match: prepared };
      // A demo has no stage music (Ikemen GO's fight.playbgm = 0).
      if (view.match.demo) return;
      // Not waited for: the match is drawn and played while the music loads.
      void loadMusic(prepared.stage).then((music) => {
        if (currentKey === key) void prepared.audio.playMusic(music);
      });
    });
  }

  /** How many textures of the 3D stage wait to be uploaded. */
  function stagePending(): number {
    if (stagePainter === null) return 0;
    const waiting = stagePainter.pending();
    if (waiting === 0) stagePainter = null;
    return waiting;
  }

  /** How far the match's loading is, from 0 to 1: the model's reading is its first 70 %, its textures the rest. */
  function loadProgress(): number {
    if (stagePainter !== null && texturesTotal > 0) {
      const uploaded = 1 - stagePainter.pending() / texturesTotal;
      return 0.7 + 0.3 * uploaded;
    }
    if (preparing) return 0.7 * modelRead;
    if (currentKey === null) return 0;
    return 1;
  }

  /** Uploads one texture of the 3D stage a call; the match is prepared once all are. */
  function uploadStageTexture(): void {
    if (stagePainter === null) return;
    stagePainter.uploadNext();
    if (stagePainter.pending() === 0) {
      stagePainter = null;
      preparing = false;
    }
  }

  /** Builds the painter of the match's 3D stage on the match's context. */
  function attachStage(prepared: PreparedMatch): void {
    const { stageModel } = prepared;
    prepared.stageModel = null;
    const gl = matchGl.context();
    if (stageModel === null || gl === null) return;
    try {
      const painter = createStagePainter(
        gl,
        stageModel.model,
        stageModel.images,
      );
      matchGl.setStage(painter, stageFrame);
      stagePainter = painter;
      texturesTotal = painter.pending();
    } catch (err: unknown) {
      onProblem(
        `The stage's 3D model could not be drawn: ${err instanceof Error ? err.message : String(err)}`,
      );
    }
  }

  function release(prepared: PreparedMatch): void {
    stagePainter = null;
    for (const image of prepared.stageModel?.images ?? []) image?.close();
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
      if (cue.stop) {
        prepared.audio.stopSound(cue.slot, cue.channel);
        continue;
      }
      const sound = soundOf(prepared, match, cue);
      if (sound === undefined) continue;
      prepared.audio.playSound(sound, {
        fighter: cue.slot,
        channel: cue.channel,
        lowPriority: cue.lowPriority,
      });
    }
  }

  /** The sound a cue plays, from the file it names (as the native `FindCueSound`): the lifebar's, the common one, else its fighter's; undefined when the fighter has none. */
  function soundOf(
    prepared: PreparedMatch,
    match: FlowMatch,
    cue: SoundCue,
  ): Sound | undefined {
    if (cue.lifebar) return shared(prepared, "lifebar", cue);
    if (cue.common) return shared(prepared, "common", cue);
    const fighter = match.fighters.find((f) => f.slot === cue.slot);
    if (fighter === undefined) return undefined;
    const lookup = prepared.sounds[fighter.sheet];
    if (lookup === undefined) return undefined;
    return findSound(lookup, cue);
  }

  /** A sound no fighter owns, the same object at each cue: the audio keeps a buffer for each. */
  function shared(
    prepared: PreparedMatch,
    file: "common" | "lifebar",
    { group, sample }: SoundCue,
  ): Sound {
    const key = `${file} ${group},${sample}`;
    const known = prepared.sharedSounds.get(key);
    if (known !== undefined) return known;
    const sound = sharedSound(file, group, sample);
    prepared.sharedSounds.set(key, sound);
    return sound;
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

  /** The picture of the 3D body `body` of the scene, the `slot`-th of the frame, which the model painter draws; null (reported once) when its model cannot be drawn. */
  function bodyPicture(
    prepared: PreparedMatch,
    body: SceneBody,
    slot: number,
    skin: Float32Array,
  ): BodyPicture | null {
    if (prepared.meshesPending) return null;
    if (!modelPainter.hasModel(body.sheet)) {
      const reason =
        prepared.meshErrors.get(body.sheet) ?? "the model cannot be drawn";
      reportOnce(prepared, body.sheet, reason);
      return null;
    }
    return modelPainter.draw(
      slot,
      body.sheet,
      Float32Array.from(body.placement),
      skin.subarray(body.skin, body.skin + body.skinLength),
      body.light,
    );
  }

  /** Gives the painter each sprite decoded since the last call. */
  async function takeSprites(): Promise<void> {
    uploadStageTexture();
    const taken = await matchSprites();
    if (!taken.ok) {
      onProblem(taken.error);
      return;
    }
    for (const sprite of taken.sprites) matchGl.addSprite(sprite);
  }

  async function drawPrepared(
    ctx: CanvasRenderingContext2D,
    prepared: PreparedMatch,
    view: MatchView,
  ): Promise<void> {
    const { match } = view;
    await takeSprites();
    const hasBodies = match.scene.ops.some((op) => op.kind === SCENE_OP.BODY);
    const skin = hasBodies ? await sceneSkin() : new Float32Array(0);
    const { paintLifebar } = view;
    const picture = matchGl.paint(
      match.scene,
      (index, slot) => {
        const body = match.scene.bodies[index];
        if (body === undefined) return null;
        return bodyPicture(prepared, body, slot, skin);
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
    takeSprites,
    isPreparing: () => preparing,
    loadProgress,
    end,
  };
}

/** Decodes an encoded image with the browser, off the main thread, premultiplied as the native game's textures are, and no larger than `width` by `height` (halved until it fits, as the native painter does). Null when it cannot be decoded. */
async function decodeImageBitmap(
  bytes: Uint8Array,
  width: number,
  height: number,
): Promise<ImageBitmap | null> {
  const blob = new Blob([bytes as BlobPart]);
  const options: ImageBitmapOptions = {
    premultiplyAlpha: "premultiply",
    colorSpaceConversion: "none",
  };
  try {
    const whole = await createImageBitmap(blob, options);
    let w = whole.width;
    let h = whole.height;
    if (w <= width && h <= height) return whole;
    whole.close();
    while (w > width || h > height) {
      w = Math.max(1, Math.floor(w / 2));
      h = Math.max(1, Math.floor(h / 2));
    }
    return await createImageBitmap(blob, {
      ...options,
      resizeWidth: w,
      resizeHeight: h,
      resizeQuality: "high",
    });
  } catch {
    return null;
  }
}
