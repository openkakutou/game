import { type MatchAudio, createMatchAudio } from "../audio/match-audio.ts";
import { buildSoundLookup, findSound } from "../audio/sound-lookup.ts";
import { type Hud, createHud } from "../hud/hud-renderer.ts";
import { resolveStageAssetPath } from "../stage/manifest.ts";
import {
  coreName,
  fighterPose as defaultFighterPose,
  loadCharacter as defaultLoadCharacter,
  loadStage as defaultLoadStage,
  modelMesh as defaultModelMesh,
  resolveSprites as defaultResolveSprites,
  resolveUnmaskedSprites as defaultResolveUnmaskedSprites,
  resolveFighterSprites,
} from "../wasm/core-bridge.ts";
import type {
  AudioVolumes,
  Cast,
  FighterFrame,
  FighterSnapshot,
  FlowMatch,
  MatchDefs,
  StageLayer,
  StageLayers,
} from "../wasm/core-types.ts";
import type { StageSummary } from "../wasm/stage-types.ts";
import type { CharacterSummary, Sound, Sprite } from "../wasm/types.ts";
import { type CastSprite, drawCasts } from "./cast-draw.ts";
// The match scene on the canvas: draws the match the core's frame carries --
// the stage layers the core places and both fighters -- and keeps the HUD, the music and the
// sounds of the match going. The match itself (rounds, results, pause, the
// CPU, the camera) is the core's, played by the game's screen flow; this is
// the drawing on top of the frame's snapshot, with the sprites resolved
// through the core (cached, see `sprite-pixel-cache.ts`). The screens over the
// match (pause, result) are the frame's draw list, painted by `draw-list.ts`.
// See `.vibe/decisions/004-match-rendering-architecture.md` for the drawing
// decisions and `.vibe/decisions/034-web-screens-follow-the-core-flow.md`.
import {
  type ModelPainter,
  createModelPainter as defaultCreateModelPainter,
} from "./model-painter.ts";
import {
  type DrawCommand,
  type FighterRenderInput,
  type ModelCommand,
  buildFighterDrawPlan,
  spriteKey,
  zoomAbout,
} from "./scene-composition.ts";
import { spriteCanvas } from "./sprite-canvas.ts";
import {
  type ResolveSpritesFn,
  createSpritePixelCache,
} from "./sprite-pixel-cache.ts";
import { drawStageLayer } from "./stage-layer-draw.ts";

/** The virtual view the match is laid out in, as the native renderer's (`game.ViewW`, `game.ViewH`): the core sends the camera, the ground row and the stage's fit in it, and the canvas shows it scaled. */
const NATIVE_VIEW_WIDTH = 320;
const NATIVE_VIEW_HEIGHT = 240;

/** The native renderer's flat backdrop of a stage with no art. */
const SKY_COLOR = "rgb(50, 70, 110)";
const FLOOR_COLOR = "rgb(70, 60, 50)";

/** What the match renderer knows of the content, by name in the core's file system. */
export interface MatchContent {
  /** The name of each character's `.sff` sprite sheet, by the name of its `.def` (empty for a 3D character without sprites). */
  characterSheets: ReadonlyMap<string, string>;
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
  /** Decodes sprites of a mounted sheet, for fighters and stage alike; a fighter's are asked with its slot, to be drawn in its palette. */
  resolveSprites?: ResolveMatchSpritesFn;
  /** Decodes the sprites of a stage's layers drawn with mask -1: opaque, palette index 0 in its own colour. */
  resolveUnmaskedSprites?: ResolveSpritesFn;
  /** Draws the fighters' plan; `drawModel` paints a `model` command where its turn comes. */
  drawScene?: (
    ctx: CanvasRenderingContext2D,
    commands: DrawCommand[],
    drawModel: (command: ModelCommand) => void,
  ) => void;
  /** Draws one stage layer where the core placed it. */
  drawLayer?: typeof drawStageLayer;
  /** The 3D model of a sheet, fetched once when a match is prepared. */
  modelMesh?: typeof defaultModelMesh;
  /** The pose of a fighter's 3D body, asked in each frame it shows one. */
  fighterPose?: typeof defaultFighterPose;
  createModelPainter?: typeof defaultCreateModelPainter;
  /** Told once of each 3D body that cannot be drawn (its fighter shows the placeholder); the match goes on. Defaults to a console warning. */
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
}

export interface MatchRenderer {
  /** Draws the match under whatever the frame's draw list shows. Skips the frame while a new match's files are being loaded. */
  draw(ctx: CanvasRenderingContext2D, view: MatchView): Promise<void>;
  /** The flow left the match: stops its audio and removes its HUD. Idempotent. */
  end(): void;
}

/** What a match needs once, loaded when it starts. */
interface PreparedCharacter {
  /** The name of its `.sff` sprite sheet in the core's file system (empty for a 3D character without sprites). */
  sheet: string;
  spriteMeta: Map<string, Sprite>;
  sounds: Map<string, Sound>;
  cache: ReturnType<typeof createSpritePixelCache>;
}

interface PreparedMatch {
  /** The characters of the match by sheet (`2 * member + side`, see `FighterSnapshot.sheet`); undefined where the match has none. */
  characters: readonly (PreparedCharacter | undefined)[];
  stage: StageSummary;
  stageSheet: string;
  stageCache: ReturnType<typeof createSpritePixelCache>;
  /** The stage's sprites of the layers with mask -1. */
  stageUnmaskedCache: ReturnType<typeof createSpritePixelCache>;
  audio: MatchAudio;
  hud: Hud;
  /** Why the model of a sheet could not be had, by sheet: what a sheet without model also has. */
  meshErrors: Map<number, string>;
  /** The models are being fetched: a 3D frame shows the placeholder meanwhile, unreported. */
  meshesPending: boolean;
  released: boolean;
  /** The 3D bodies already reported, by fighter slot. */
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

/** Decodes the sprites of a mounted sheet, in the palette of the fighter in `slot` (a sheet index of the match) when it is given. */
export type ResolveMatchSpritesFn = (
  sheet: string,
  requests: readonly (readonly [number, number])[],
  slot?: number,
) => ReturnType<ResolveSpritesFn>;

/** The default sprite decoder: the fighter's palette when the slot is given, the sheet's own otherwise. */
const resolveSheetOrFighter: ResolveMatchSpritesFn = (
  sheet,
  requests,
  slot,
) => {
  if (slot === undefined) return defaultResolveSprites(sheet, requests);
  return resolveFighterSprites(slot, sheet, requests);
};

export function createMatchRenderer(
  options: MatchRendererOptions,
): MatchRenderer {
  const loadCharacter = options.loadCharacter ?? defaultLoadCharacter;
  const loadStage = options.loadStage ?? defaultLoadStage;
  const resolveSprites = options.resolveSprites ?? resolveSheetOrFighter;
  const resolveUnmaskedSprites =
    options.resolveUnmaskedSprites ?? defaultResolveUnmaskedSprites;
  const drawScene = options.drawScene ?? createCanvasSceneDrawer();
  const drawLayer = options.drawLayer ?? drawStageLayer;
  const modelMesh = options.modelMesh ?? defaultModelMesh;
  const fighterPose = options.fighterPose ?? defaultFighterPose;
  const onProblem =
    options.onProblem ?? ((message: string) => console.warn(message));
  const createModelPainter =
    options.createModelPainter ?? defaultCreateModelPainter;
  const modelPainter: ModelPainter = createModelPainter({
    view: options.view,
    onProblem,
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
    const characters: (PreparedCharacter | undefined)[] = [];
    for (const [sheet, result] of loaded.entries()) {
      if (result === null) continue;
      if (!result.ok) return result.error;
      const defName = characterDefs[sheet];
      let sff: string | undefined;
      if (defName !== undefined) {
        sff = options.content.characterSheets.get(defName);
      }
      if (sff === undefined) {
        return "the match has a character the roster does not list";
      }
      characters[sheet] = {
        sheet: sff,
        spriteMeta: buildSpriteMetaByKey(result.character),
        sounds: buildSoundLookup(result.character),
        cache: createSpritePixelCache(),
      };
    }
    const stage = loadedStage.stage;
    const prepared: PreparedMatch = {
      meshErrors: new Map(),
      meshesPending: true,
      released: false,
      reported: new Set(),
      characters,
      stage,
      stageSheet: coreName(
        resolveStageAssetPath(defs.stage, stage.bgDef.spriteFile),
      ),
      stageCache: createSpritePixelCache(),
      stageUnmaskedCache: createSpritePixelCache(),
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
    for (const [sheet, character] of prepared.characters.entries()) {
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

  // A thrown fighter may show its thrower's animation (ChangeAnim2): its
  // sprite sheet, cache and sprite metadata are the owner's. -1 when the
  // owner is not on the field.
  function spriteSheetOf(match: FlowMatch, fighter: FighterSnapshot): number {
    const owner = match.fighters.find((f) => f.slot === fighter.animOwner);
    return owner === undefined ? -1 : owner.sheet;
  }

  // A fighter on standby (a Tag partner waiting) is not drawn.
  function fieldFighters(match: FlowMatch): FighterSnapshot[] {
    return match.fighters.filter((fighter) => !fighter.standby);
  }

  /** What is drawn over the shadows as the plan takes it, in the order the core decided: a fighter, or a helper or projectile drawn like one. */
  function drawnFighters(
    match: FlowMatch,
    poses: ReadonlyMap<number, unknown>,
  ): FighterRenderInput[] {
    return match.drawn.flatMap((entry): FighterRenderInput[] => {
      if ("sheet" in entry) {
        return [
          {
            position: { x: entry.x, y: entry.y },
            facing: entry.facing,
            frame: entry.frame,
            scale: entry.scale,
            sheet: entry.sheet,
          },
        ];
      }
      const fighter = match.fighters.find((f) => f.slot === entry.fighter);
      if (fighter === undefined) return [];
      return [
        {
          position: { x: fighter.x, y: fighter.y },
          facing: fighter.facing,
          frame: fighter.frame,
          scale: fighter.scale,
          sheet: spriteSheetOf(match, fighter),
          model: poses.has(fighter.slot) ? { slot: fighter.slot } : undefined,
        },
      ];
    });
  }

  /** What the core says to draw over the shadows, each with the sheet its sprite is from and the frame it shows, in drawing order. */
  function drawnSprites(
    match: FlowMatch,
  ): { sheet: number; frame: FighterFrame | null }[] {
    return match.drawn.flatMap((entry) => {
      if ("sheet" in entry) {
        return [{ sheet: entry.sheet, frame: entry.frame }];
      }
      const fighter = match.fighters.find((f) => f.slot === entry.fighter);
      if (fighter === undefined) return [];
      return [{ sheet: spriteSheetOf(match, fighter), frame: fighter.frame }];
    });
  }

  async function resolveFighterSprites(
    prepared: PreparedMatch,
    match: FlowMatch,
  ): Promise<void> {
    await Promise.all([
      ...match.casts.map((cast) => {
        const character = prepared.characters[cast.sheet];
        if (character === undefined) return Promise.resolve();
        return character.cache.resolveMissing(
          character.sheet,
          [[cast.group, cast.image]],
          (sheet, requests) => resolveSprites(sheet, requests, cast.sheet),
        );
      }),
      ...drawnSprites(match).map(({ sheet, frame }) => {
        const character = prepared.characters[sheet];
        if (
          character === undefined ||
          frame === null ||
          frame.group < 0 ||
          frame.image < 0
        ) {
          return Promise.resolve();
        }
        return character.cache.resolveMissing(
          character.sheet,
          [[frame.group, frame.image]],
          (file, requests) => resolveSprites(file, requests, sheet),
        );
      }),
    ]);
  }

  // One resolve call per frame and decoding, for the sprites of the stage's
  // sheet not decoded yet: those of the layers the core draws in this snapshot.
  // A layer drawn with mask -1 is decoded opaque, in a cache of its own.
  async function resolveStageSprites(
    prepared: PreparedMatch,
    layers: StageLayers,
  ): Promise<void> {
    const masked: [number, number][] = [];
    const unmasked: [number, number][] = [];
    for (const layer of [...layers.behind, ...layers.front]) {
      const requests = layer.masked ? masked : unmasked;
      requests.push([layer.group, layer.image]);
    }
    await Promise.all([
      prepared.stageCache.resolveMissing(
        prepared.stageSheet,
        masked,
        resolveSprites,
      ),
      prepared.stageUnmaskedCache.resolveMissing(
        prepared.stageSheet,
        unmasked,
        resolveUnmaskedSprites,
      ),
    ]);
  }

  /** The decoded sprite of a cast, once its sheet's cache has it. */
  function castSprite(
    prepared: PreparedMatch,
  ): (cast: Cast) => CastSprite | undefined {
    return (cast) =>
      prepared.characters[cast.sheet]?.cache.resolved.get(
        spriteKey(cast.group, cast.image),
      );
  }

  /** Draws the layers in order, each with its sprite when it could be decoded. */
  function drawLayers(
    ctx: CanvasRenderingContext2D,
    prepared: PreparedMatch,
    layers: readonly StageLayer[],
  ): void {
    for (const layer of layers) {
      let cache = prepared.stageUnmaskedCache;
      if (layer.masked) cache = prepared.stageCache;
      const sprite = cache.resolved.get(spriteKey(layer.group, layer.image));
      if (sprite === undefined) continue;
      drawLayer(ctx, layer, sprite, {
        width: NATIVE_VIEW_WIDTH,
        height: NATIVE_VIEW_HEIGHT,
      });
    }
  }

  function playCues(prepared: PreparedMatch, match: FlowMatch): void {
    for (const cue of match.cues) {
      // shortcut: stops, common sounds and the announcer's are not played yet (backlog item 077); playing their group and sample from the fighter's own sounds would be the wrong sound.
      if (cue.stop || cue.common || cue.lifebar) continue;
      const fighter = match.fighters.find((f) => f.slot === cue.slot);
      if (fighter === undefined) continue;
      const lookup = prepared.characters[fighter.sheet]?.sounds;
      if (lookup === undefined) continue;
      const sound = findSound(lookup, cue);
      if (sound) prepared.audio.playSound(sound);
    }
  }

  /** The pose of each fighter showing a 3D frame whose body can be drawn, by slot; the others show the placeholder, each reported once. */
  async function poseFighters(
    prepared: PreparedMatch,
    match: FlowMatch,
  ): Promise<Map<number, { placement: Float32Array; skin: Float32Array }>> {
    const poses = new Map<
      number,
      { placement: Float32Array; skin: Float32Array }
    >();
    for (const fighter of fieldFighters(match)) {
      if (fighter.frame?.pose === undefined) continue;
      const sheet = spriteSheetOf(match, fighter);
      if (prepared.meshesPending) continue;
      if (!modelPainter.hasModel(sheet)) {
        let reason = prepared.meshErrors.get(sheet);
        if (reason === undefined) reason = "the model cannot be drawn";
        reportOnce(prepared, fighter.slot, reason);
        continue;
      }
      const pose = await fighterPose(fighter.slot);
      if (pose.ok) poses.set(fighter.slot, pose);
      else reportOnce(prepared, fighter.slot, pose.error);
    }
    return poses;
  }

  function reportOnce(
    prepared: PreparedMatch,
    slot: number,
    reason: string,
  ): void {
    if (prepared.reported.has(slot)) return;
    prepared.reported.add(slot);
    onProblem(
      `The 3D body of the fighter in slot ${slot} is not drawn: ${reason}`,
    );
  }

  async function drawPrepared(
    ctx: CanvasRenderingContext2D,
    prepared: PreparedMatch,
    view: MatchView,
  ): Promise<void> {
    const { match } = view;
    await resolveFighterSprites(prepared, match);
    await resolveStageSprites(prepared, match.layers);
    const poses = await poseFighters(prepared, match);
    // A raised camera (negative) lowers the fighters' ground line, as the native game's CameraGround.
    const groundY = match.groundY - match.camY;
    const fighters = drawnFighters(match, poses);
    const plan = buildFighterDrawPlan({
      fighters,
      fighterSpriteMetaByKey: prepared.characters.map((c) => c?.spriteMeta),
      fighterPixelsByKey: prepared.characters.map((c) => c?.cache.resolved),
      groundY,
      viewWidth: NATIVE_VIEW_WIDTH,
      cameraX: match.camX,
      // The camera's zoom scales about the ground line the camera's height does not move.
      zoom: { scale: match.zoom, groundY: match.groundY },
    });
    ctx.save();
    ctx.scale(
      options.view.width / NATIVE_VIEW_WIDTH,
      options.view.height / NATIVE_VIEW_HEIGHT,
    );
    ctx.imageSmoothingEnabled = false;
    if (subtracts(match.layers)) paintOpaqueBase(ctx);
    if (prepared.stage.elements.length === 0) {
      // The floor is where the fighters' feet stand, zoomed with them.
      paintBackdrop(ctx, zoomAbout(groundY, match.groundY, match.zoom));
    }
    drawLayers(ctx, prepared, match.layers.behind);
    drawCasts(ctx, match.casts, castSprite(prepared), {
      width: NATIVE_VIEW_WIDTH,
      groundY,
      cameraX: match.camX,
      zoom: match.zoom,
      zoomGroundY: match.groundY,
    });
    drawScene(ctx, plan, (command) => paintModel(ctx, command, poses));
    drawLayers(ctx, prepared, match.layers.front);
    ctx.restore();
    prepared.hud.setBarsHidden(view.lifebarShown || match.barsHidden);
    prepared.hud.update(match);
    prepared.audio.setVolumes(view.audio);
    playCues(prepared, match);
    prepared.audio.setPaused(match.paused);
  }

  /** Draws the 3D body of a `model` command on the off-screen canvas, and that canvas over the match canvas (which is the view's size, so unscaled). */
  function paintModel(
    ctx: CanvasRenderingContext2D,
    command: ModelCommand,
    poses: ReadonlyMap<number, { placement: Float32Array; skin: Float32Array }>,
  ): void {
    const pose = poses.get(command.model.slot);
    if (pose === undefined) return;
    const body = modelPainter.draw(
      command.model.sheet,
      pose.placement,
      pose.skin,
    );
    if (body === null) return;
    ctx.save();
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.drawImage(body, 0, 0);
    ctx.restore();
  }

  /** A subtraction reads what is behind the layer: the match is drawn over an opaque base. */
  function paintOpaqueBase(ctx: CanvasRenderingContext2D): void {
    ctx.fillStyle = "#000";
    ctx.fillRect(0, 0, NATIVE_VIEW_WIDTH, NATIVE_VIEW_HEIGHT);
  }

  /** A stage with no art keeps a flat sky above the ground line and a floor below it, like the native game. */
  function paintBackdrop(ctx: CanvasRenderingContext2D, groundY: number): void {
    ctx.fillStyle = SKY_COLOR;
    ctx.fillRect(0, 0, NATIVE_VIEW_WIDTH, groundY);
    ctx.fillStyle = FLOOR_COLOR;
    ctx.fillRect(0, groundY, NATIVE_VIEW_WIDTH, NATIVE_VIEW_HEIGHT - groundY);
  }

  return {
    async draw(ctx, view) {
      if (currentKey !== matchKey(view)) start(view);
      if (preparation.state !== "ready") return;
      await drawPrepared(ctx, preparation.match, view);
    },
    end,
  };
}

/** Whether a layer takes something off what is behind it. */
function subtracts(layers: StageLayers): boolean {
  return [...layers.behind, ...layers.front].some((layer) =>
    layer.passes.some((pass) => pass.blend === "sub"),
  );
}

/** One character's own sprite metadata, keyed by `(group, image)` — never merged with another character's, since sprite numbering is only unique within one `.sff` sheet. */
function buildSpriteMetaByKey(
  character: CharacterSummary,
): Map<string, Sprite> {
  const map = new Map<string, Sprite>();
  for (const group of character.sprites) {
    for (const sprite of group.sprites) {
      map.set(`${sprite.group},${sprite.image}`, sprite);
    }
  }
  return map;
}

/**
 * The real canvas-drawing default: bakes each uniquely-resolved sprite's
 * pixels into its own offscreen canvas once (memoized by the `pixels`
 * array's own identity — the sprite cache always returns the same array
 * reference for an already-resolved sprite, never a fresh copy), then
 * `drawImage`s it with a translate/scale transform for facing/frame-flip
 * mirroring — never `putImageData` on the main canvas directly, and never
 * re-baked on a cache hit (see the ADR's realtime-rendering requirement).
 * Real pixel output is verified via a real-browser pass, not jsdom (which
 * has no `getContext("2d")` without the separate `canvas` npm package this
 * project doesn't depend on) — same convention every OpenKakutou canvas
 * feature already follows.
 */
export function createCanvasSceneDrawer(): (
  ctx: CanvasRenderingContext2D,
  commands: DrawCommand[],
  drawModel?: (command: ModelCommand) => void,
) => void {
  return (ctx, commands, drawModel) => {
    for (const cmd of commands) {
      if (cmd.kind === "model") {
        drawModel?.(cmd);
        continue;
      }
      ctx.save();
      ctx.translate(cmd.canvasX, cmd.canvasY);
      // The camera's zoom, about the axis point.
      if (cmd.scale) ctx.scale(cmd.scale.x, cmd.scale.y);
      ctx.scale(cmd.flipH ? -1 : 1, cmd.flipV ? -1 : 1);
      // Under the mirroring scale the axis pixel is still drawn from -axis,
      // so it stays on the point and the sprite turns around it.
      const drawX = 0 - cmd.axisX;
      const drawY = 0 - cmd.axisY;

      if (cmd.kind === "sprite") {
        const sprite = cmd.pixels
          ? spriteCanvas(cmd.pixels, cmd.width, cmd.height)
          : null;
        if (sprite) ctx.drawImage(sprite, drawX, drawY);
      } else {
        ctx.fillStyle = "rgba(255, 0, 200, 0.65)";
        ctx.fillRect(drawX, drawY, cmd.width, cmd.height);
        ctx.strokeStyle = "rgba(255, 255, 255, 0.9)";
        ctx.lineWidth = 2;
        ctx.strokeRect(drawX, drawY, cmd.width, cmd.height);
      }
      ctx.restore();
    }
  };
}
