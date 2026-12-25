import "./page/page.css";
import "@openkakutou/web-ui-kit/tokens.css";
import "@openkakutou/web-ui-kit";
import type { WuikLocaleSwitcherElement } from "@openkakutou/web-ui-kit";
import {
  type MenuAudio,
  createMenuAudio as createMenuAudioDefault,
} from "./audio/menu-audio.ts";
import {
  type StoryboardAudio,
  createStoryboardAudio as createStoryboardAudioDefault,
} from "./audio/storyboard-audio.ts";
import { mountCommonEffects } from "./effects/mount.ts";
import { type FolderPanel, renderFolderPanel } from "./folder/folder-panel.ts";
import type { LoadReport } from "./folder/folder-panel.ts";
import { type UserContent, gatherUserContent } from "./folder/user-content.ts";
import { getI18n, initAppI18n, onLocaleChange, t } from "./i18n/i18n.ts";
import {
  type MenuInputSource,
  createMenuInput as createMenuInputDefault,
} from "./input/menu-input.ts";
import {
  type TickInputSource,
  createTickInputSource as createTickInputSourceDefault,
} from "./input/tick-input-source.ts";
import { discoverLifebars } from "./lifebar/discovery.ts";
import type { LifebarManifestEntry } from "./lifebar/manifest.ts";
import {
  type FetchLifebarManifestOptions,
  fetchLifebarManifest,
} from "./lifebar/manifest.ts";
import { mountModes } from "./modes/discovery.ts";
import { renderHelpPanel } from "./page/help-panel.ts";
import {
  type DrawListPainter,
  createDrawListPainter as createDrawListPainterDefault,
} from "./rendering/draw-list.ts";
import {
  type LifebarPainter,
  createLifebarPainter as createLifebarPainterDefault,
} from "./rendering/lifebar-painter.ts";
import { paintLoading } from "./rendering/loading-indicator.ts";
import {
  type MatchRenderer,
  type MatchRendererOptions,
  createMatchRenderer as createMatchRendererDefault,
} from "./rendering/match-renderer.ts";
import {
  BANNER_COLOUR,
  drawPixelText,
  pixelFont,
  pixelTextWidth,
  setPixelFont,
} from "./rendering/pixel-font.ts";
import {
  type StoryboardPainter,
  createStoryboardPainter as createStoryboardPainterDefault,
} from "./rendering/storyboard-painter.ts";
import {
  type DiscoveredCharacter,
  discoverRoster,
} from "./roster/discovery.ts";
import {
  type FetchRosterManifestOptions,
  fetchRosterManifest,
} from "./roster/manifest.ts";
import {
  type SavedFileStore,
  createSavedFileStore,
} from "./saves/saved-files.ts";
import { type DiscoveredStage, discoverStages } from "./stage/discovery.ts";
import {
  type FetchStageManifestOptions,
  fetchStageManifest,
} from "./stage/manifest.ts";
import { appVersion } from "./version.ts";
import {
  type CoreWasmBridgeOptions,
  characterName as characterNameDefault,
  coreName,
  frame as frameDefault,
  loadStage as loadStageDefault,
  matchLoad as matchLoadDefault,
  missingFiles as missingFilesDefault,
  mountFiles as mountFilesDefault,
  pixelFont as pixelFontDefault,
  readStageFile,
  startFlow as startFlowDefault,
} from "./wasm/core-bridge.ts";
import type {
  CoreResult,
  FlowEntry,
  FlowFrame,
  FrameRequest,
  MenuInput,
} from "./wasm/core-types.ts";

const APP_TITLE = "OpenKakutou";

/** The size of the canvas the screens are laid out for and the match is drawn across: 4:3, three times a 320x240 stage. */
const VIEW_WIDTH = 960;
const VIEW_HEIGHT = 720;

export interface RenderAppOptions {
  /** The folder the visitor opened: its characters, stages and lifebars join the game's own, and its files are read before the network is asked. */
  userContent?: UserContent;
  /** Forwarded to `fetchRosterManifest`; injectable for testing. */
  manifestOptions?: FetchRosterManifestOptions;
  /** Fetches one file's raw bytes: a manifest path, or a game-root path the core's loader probed. Defaults to `fetch()`; injectable for testing. */
  fetchBytes?: (filePath: string) => Promise<Uint8Array>;
  /** Forwarded to `fetchStageManifest`; injectable for testing. */
  stageManifestOptions?: FetchStageManifestOptions;
  /** Forwarded to `fetchLifebarManifest`; injectable for testing. */
  lifebarManifestOptions?: FetchLifebarManifestOptions;
  /** Where the manifest of the site's game modes comes from; injectable for testing. */
  fetchModeManifestSource?: () => Promise<string>;
  /**
   * Overrides how the game core is driven, bypassing the real WASM bridge
   * entirely -- the composition/wiring this module owns is tested against
   * fakes here; the real bridge is exercised for real by
   * `wasm/core-bridge.real.test.ts`. Each defaults to the real bridge's
   * function of the same name, driven by `coreBridgeOptions`.
   */
  mountFiles?: typeof mountFilesDefault;
  characterName?: typeof characterNameDefault;
  missingFiles?: typeof missingFilesDefault;
  loadStage?: typeof loadStageDefault;
  pixelFont?: typeof pixelFontDefault;
  startFlow?: typeof startFlowDefault;
  frame?: typeof frameDefault;
  matchLoad?: typeof matchLoadDefault;
  /** Forwarded to the real bridge's calls when they are not overridden. */
  coreBridgeOptions?: CoreWasmBridgeOptions;
  /** The canvas's 2D context. Defaults to `canvas.getContext("2d")`. */
  getContext?: (canvas: HTMLCanvasElement) => CanvasRenderingContext2D | null;
  /** Overrides the painter of the screens' draw lists -- for testing. */
  createPainter?: () => DrawListPainter;
  /** Overrides the painter of the core's lifebar -- for testing. */
  createLifebarPainter?: () => LifebarPainter;
  /** Overrides the painter of the character's intro and ending -- for testing. */
  createStoryboardPainter?: () => StoryboardPainter;
  /** Overrides the music and sounds of the intro and ending -- for testing. */
  createStoryboardAudio?: () => StoryboardAudio;
  /** Overrides the match scene -- for testing. */
  createMatchRenderer?: (options: MatchRendererOptions) => MatchRenderer;
  /** Overrides the menu sounds -- for testing. */
  createMenuAudio?: () => MenuAudio;
  /** Overrides the keyboard/gamepad menu input -- for testing. */
  createMenuInput?: () => MenuInputSource;
  /** Overrides where the files the game writes (the best run times) are kept -- for testing. */
  createSavedFileStore?: () => SavedFileStore;
  /** Overrides the keyboard/gamepad input held in a match -- for testing. */
  createTickInputSource?: () => TickInputSource;
  requestAnimationFrame?: (callback: (timestamp: number) => void) => number;
  cancelAnimationFrame?: (handle: number) => void;
}

export interface AppHandle {
  /** Stops the frame loop and releases the input listeners. Idempotent. */
  stop(): void;
}

async function defaultFetchBytes(filePath: string): Promise<Uint8Array> {
  const response = await fetch(filePath);
  if (!response.ok) {
    throw new Error(
      `failed to fetch ${filePath}: ${response.status} ${response.statusText}`,
    );
  }
  return new Uint8Array(await response.arrayBuffer());
}

const stoppedHandle: AppHandle = { stop() {} };

/**
 * Stops the previous `renderApp` call's loop and its toolbar locale-change
 * subscription for a given root before a new call replaces its content --
 * same "stop the previous one first" convention this app has always used.
 */
const activeStopByRoot = new WeakMap<HTMLElement, () => void>();

/** Whether any menu input was pressed: players 3 and 4 send theirs only then. */
function anyPressed(menu: MenuInput): boolean {
  return Object.values(menu).includes(true);
}

function flowEntry(entry: { id: string; files: { def: string } }): FlowEntry {
  return { id: entry.id, files: { def: coreName(entry.files.def) } };
}

/**
 * Builds the app's root frame -- a `web-ui-kit` `<wuik-app-shell>` with the
 * app title (plus version) and a `<wuik-locale-switcher>` in the toolbar --
 * then discovers the character roster and the stages (fetch, mount into the
 * game core), starts the game's screen flow in the core and plays it on a
 * canvas: each animation frame sends the inputs and the elapsed time to the
 * core and draws what it answers (see `.vibe/decisions/034`). A manifest that
 * fails to load, or a core that fails, degrades to a clear message in place
 * of the canvas instead of a blank/broken screen.
 *
 * The toolbar's brand title/version stay untranslated proper nouns, so
 * they don't need to react to a locale change; the locale switcher's own
 * accessible label does, as does the HUD's text. The transient one-line
 * status text is translated at the moment it is shown, but is not itself
 * wired to retranslate live.
 */
export async function renderApp(
  root: HTMLElement,
  version: string,
  options: RenderAppOptions = {},
): Promise<AppHandle> {
  activeStopByRoot.get(root)?.();
  activeStopByRoot.delete(root);
  root.replaceChildren();

  const shell = document.createElement("wuik-app-shell");

  const toolbar = document.createElement("wuik-toolbar");
  toolbar.slot = "toolbar";
  toolbar.setAttribute("role", "banner");
  const title = document.createElement("span");
  title.className = "app-title";
  title.textContent = `${APP_TITLE} — v${version}`;
  toolbar.appendChild(title);

  const localeSwitcher = document.createElement(
    "wuik-locale-switcher",
  ) as unknown as WuikLocaleSwitcherElement;
  localeSwitcher.className = "locale-switcher";
  localeSwitcher.setAttribute("label", t("app.languageLabel", "Language"));
  localeSwitcher.i18n = getI18n();
  toolbar.appendChild(localeSwitcher);

  shell.appendChild(toolbar);

  const main = document.createElement("main");
  const status = document.createElement("p");
  status.className = "app-status";
  status.setAttribute("role", "status");
  const hudRoot = document.createElement("div");
  hudRoot.className = "app-hud";
  const canvas = document.createElement("canvas");
  canvas.className = "app-canvas";
  canvas.width = VIEW_WIDTH;
  canvas.height = VIEW_HEIGHT;
  canvas.hidden = true;
  canvas.style.maxWidth = "100%";
  canvas.style.height = "auto";
  canvas.style.background = "#000";
  const folderPanel = renderFolderPanel({
    gather: (files) =>
      gatherUserContent(files, undefined, (name, bytes) =>
        readStageFile(name, bytes, options.coreBridgeOptions),
      ),
    onContent: (userContent) => {
      void renderApp(root, version, { ...options, userContent });
    },
  });
  const aside = document.createElement("div");
  aside.className = "app-aside";
  aside.append(renderHelpPanel(), folderPanel);
  const touchNote = document.createElement("p");
  touchNote.className = "app-touch-note";
  touchNote.textContent = t(
    "help.needsKeys",
    "You need a keyboard or a gamepad: there is no touch control yet.",
  );
  main.append(touchNote, status, hudRoot, canvas, aside);
  shell.appendChild(main);

  root.appendChild(shell);

  const unsubscribeLocale = onLocaleChange(() => {
    localeSwitcher.setAttribute("label", t("app.languageLabel", "Language"));
  });
  activeStopByRoot.set(root, unsubscribeLocale);

  const started = await startGame(
    canvas,
    hudRoot,
    status,
    folderPanel,
    options,
  );
  if (started === null) return stoppedHandle;

  const stop = () => {
    started.stop();
    unsubscribeLocale();
  };
  activeStopByRoot.set(root, stop);
  return { stop };
}

/** Mounts the lifebar folders the manifest lists; the notice to show when something could not be, else "". */
async function mountLifebars(
  manifestOptions: FetchLifebarManifestOptions | undefined,
  fetchBytes: (filePath: string) => Promise<Uint8Array>,
  mountFiles: typeof mountFilesDefault,
  extra: readonly LifebarManifestEntry[],
): Promise<string> {
  const manifest = await fetchLifebarManifest(manifestOptions);
  if (!manifest.ok) return lifebarNotice(manifest.error);
  const reports = await discoverLifebars([...manifest.entries, ...extra], {
    fetchBytes,
    mountFiles,
  });
  if (reports.length === 0) return "";
  return lifebarNotice(reports.join("; "));
}

/** What the game loaded of the visitor's folder, and what it could not, each by name with its reason. */
function reportOf(
  userContent: UserContent,
  roster: readonly DiscoveredCharacter[],
  stages: readonly DiscoveredStage[],
  ownCharacters: number,
  ownStages: number,
): LoadReport {
  const problems = [...userContent.problems];
  const mine = userContent.characters.map((entry, index) => ({
    entry,
    found: roster[ownCharacters + index],
  }));
  for (const { entry, found } of mine) {
    if (found?.status === "error") {
      problems.push({ name: `chars/${entry.id}`, reason: found.message });
    }
  }
  const myStages = userContent.stages.map((entry, index) => ({
    entry,
    found: stages[ownStages + index],
  }));
  for (const { entry, found } of myStages) {
    if (found?.status === "error") {
      problems.push({ name: entry.files.def, reason: found.message });
    }
  }
  return {
    loaded: {
      characters: mine.filter(({ found }) => found?.status === "ok").length,
      stages: myStages.filter(({ found }) => found?.status === "ok").length,
      lifebars: userContent.lifebars.length,
    },
    problems,
  };
}

function lifebarNotice(error: string): string {
  return t(
    "status.lifebarLoadError",
    "Could not load the lifebars: {{error}}",
    { error },
  );
}

/**
 * Discovers the content, starts the flow and runs the frame loop on the
 * canvas; null, with the reason in `status`, when it cannot start.
 */
async function startGame(
  canvas: HTMLCanvasElement,
  hudRoot: HTMLElement,
  status: HTMLElement,
  folderPanel: FolderPanel,
  options: RenderAppOptions,
): Promise<AppHandle | null> {
  const bridgeOptions = options.coreBridgeOptions;
  const userContent = options.userContent;
  const fetchOver = options.fetchBytes ?? defaultFetchBytes;
  const fetchBytes = async (filePath: string): Promise<Uint8Array> => {
    const own = userContent ? await userContent.read(filePath) : null;
    return own ?? fetchOver(filePath);
  };
  const mountFiles =
    options.mountFiles ?? ((files) => mountFilesDefault(files, bridgeOptions));
  const characterName =
    options.characterName ??
    ((def) => characterNameDefault(def, bridgeOptions));
  const missingFiles =
    options.missingFiles ?? ((def) => missingFilesDefault(def, bridgeOptions));
  const loadStage =
    options.loadStage ?? ((def) => loadStageDefault(def, bridgeOptions));
  const startFlow =
    options.startFlow ??
    ((request) => startFlowDefault(request, bridgeOptions));
  const frame =
    options.frame ?? ((request) => frameDefault(request, bridgeOptions));
  // The font of the game's own texts comes while the rosters load.
  const loadPixelFont =
    options.pixelFont ?? (() => pixelFontDefault(bridgeOptions));
  void loadPixelFont().then(setPixelFont);
  const matchLoad =
    options.matchLoad ??
    ((budgetMs) => matchLoadDefault(budgetMs, bridgeOptions));

  status.textContent = t("status.discoveringRoster", "Discovering roster…");
  const rosterManifest = await fetchRosterManifest(options.manifestOptions);
  if (!rosterManifest.ok) {
    status.textContent = t(
      "status.rosterLoadError",
      "Could not load the character roster: {{error}}",
      { error: rosterManifest.error },
    );
    return null;
  }
  const rosterEntries = [
    ...rosterManifest.entries,
    ...(userContent?.characters ?? []),
  ];
  const roster = await discoverRoster(rosterEntries, {
    fetchBytes,
    mountFiles,
    characterName,
    missingFiles,
  });

  status.textContent = t("status.discoveringStages", "Discovering stages…");
  const stageManifest = await fetchStageManifest(options.stageManifestOptions);
  if (!stageManifest.ok) {
    status.textContent = t(
      "status.stageLoadError",
      "Could not load the stage list: {{error}}",
      { error: stageManifest.error },
    );
    return null;
  }
  const stageEntries = [
    ...stageManifest.entries,
    ...(userContent?.stages ?? []),
  ];
  const stages = await discoverStages(stageEntries, {
    fetchBytes,
    mountFiles,
    loadStage,
  });

  // A lifebar that cannot be mounted costs the lifebar, not the game: the
  // built-in bars show, and the notice appears once the game runs.
  const lifebarNotice = await mountLifebars(
    options.lifebarManifestOptions,
    fetchBytes,
    mountFiles,
    userContent?.lifebars ?? [],
  );

  // The modes the site adds (a quick match) cost the menu a line, not the game.
  const modesNotice = await mountModes({
    fetchManifestSource: options.fetchModeManifestSource,
    fetchBytes,
    mountFiles,
  });

  // The hit sparks and sounds: without them the blows show or play none, the game plays.
  const effects = await mountCommonEffects({ fetchBytes, mountFiles });
  let effectsNotice = "";
  if (effects.sparks !== "") {
    effectsNotice = t(
      "status.effectsLoadError",
      "Could not load the hit sparks: {{error}}",
      { error: effects.sparks },
    );
  }
  let soundsNotice = "";
  if (effects.sounds !== "") {
    soundsNotice = t(
      "status.soundsLoadError",
      "Could not load the hit sounds: {{error}}",
      { error: effects.sounds },
    );
  }

  // A character or stage that failed discovery is not in the game: the core
  // lists only what it has files for.
  const characters = rosterEntries.filter(
    (_entry, index) => roster[index].status === "ok",
  );
  const playableStages = stageEntries.filter(
    (_entry, index) => stages[index].status === "ok",
  );
  if (userContent) {
    folderPanel.showReport(
      reportOf(
        userContent,
        roster,
        stages,
        rosterManifest.entries.length,
        stageManifest.entries.length,
      ),
    );
  }
  status.textContent = t("status.startingGame", "Starting the game…");
  // The files the game wrote on an earlier visit go back where it reads them.
  const savedFiles = (options.createSavedFileStore ?? createSavedFileStore)();
  // A refused file costs its best times, not the game: the notice shows
  // once the game runs.
  let savesNotice = "";
  const kept = savedFiles.load();
  if (kept.length > 0) {
    const mounted = await mountFiles(kept);
    if (!mounted.ok) {
      savesNotice = t(
        "status.savesNotRead",
        "Saved best times could not be read: {{error}}",
        { error: mounted.error },
      );
    }
  }
  const flow = await startFlow({
    characters: characters.map(flowEntry),
    stages: playableStages.map(flowEntry),
    viewWidth: VIEW_WIDTH,
    viewHeight: VIEW_HEIGHT,
  });
  if (!flow.ok) {
    status.textContent = t(
      "status.gameStartError",
      "Could not start the game: {{error}}",
      { error: flow.error },
    );
    return null;
  }

  const getContext = options.getContext ?? ((c) => c.getContext("2d"));
  const ctx = getContext(canvas);
  if (ctx === null) {
    status.textContent = t(
      "status.noCanvas",
      "Could not start the game: this browser cannot draw on a canvas.",
    );
    return null;
  }
  const context: CanvasRenderingContext2D = ctx;
  status.textContent = [
    lifebarNotice,
    modesNotice,
    effectsNotice,
    soundsNotice,
    savesNotice,
  ]
    .filter((notice) => notice !== "")
    .join(" ");
  canvas.hidden = false;

  let stopped = false;
  let rafHandle: number | null = null;
  const requestFrame =
    options.requestAnimationFrame ??
    globalThis.requestAnimationFrame.bind(globalThis);
  const cancelFrame =
    options.cancelAnimationFrame ??
    globalThis.cancelAnimationFrame.bind(globalThis);
  const createMenuInput = options.createMenuInput ?? createMenuInputDefault;
  const createTickInputSource =
    options.createTickInputSource ?? createTickInputSourceDefault;
  const createPainter = options.createPainter ?? createDrawListPainterDefault;
  const createMatchRenderer =
    options.createMatchRenderer ?? createMatchRendererDefault;

  const createMenuAudio = options.createMenuAudio ?? createMenuAudioDefault;
  const menuAudio = createMenuAudio();
  const storyboardAudio = (
    options.createStoryboardAudio ?? createStoryboardAudioDefault
  )();
  const menuInput = createMenuInput();
  const matchInput = createTickInputSource();
  const painter = createPainter();
  const lifebarPainter = (
    options.createLifebarPainter ??
    (() =>
      createLifebarPainterDefault({ width: VIEW_WIDTH, height: VIEW_HEIGHT }))
  )();
  const storyboardPainter = (
    options.createStoryboardPainter ??
    (() =>
      createStoryboardPainterDefault({
        width: VIEW_WIDTH,
        height: VIEW_HEIGHT,
      }))
  )();

  function stop(): void {
    if (stopped) return;
    stopped = true;
    if (rafHandle !== null) cancelFrame(rafHandle);
    menuInput.dispose();
    matchInput.dispose();
    menuAudio.stop();
    storyboardAudio.stop();
    matchRenderer.end();
  }

  /** Shows a failure in place of the game and stops the loop. */
  function fail(message: string): void {
    status.textContent = t(
      "status.gameStopped",
      "The game stopped: {{error}}",
      { error: message },
    );
    stop();
  }

  const matchRenderer = createMatchRenderer({
    view: { width: VIEW_WIDTH, height: VIEW_HEIGHT },
    hudRoot,
    fetchBytes,
    onError: fail,
  });

  /** The storyboard of a character's intro or ending fills the canvas on its screen. */
  async function showStoryboard(shown: FlowFrame): Promise<boolean> {
    if (shown.screen !== "storyboard" || shown.storyboard === null) {
      return false;
    }
    matchRenderer.end();
    await storyboardPainter.paint(context, shown.storyboard);
    return true;
  }

  /** The call the game draws itself (the lifebar has none): gold, three font pixels a cell, centred at y 90 of the 320x240 view, as the native build. */
  function paintBanner(text: string): void {
    if (text === "") return;
    const font = pixelFont();
    const scale = VIEW_WIDTH / 320;
    if (font === null) {
      context.fillStyle = BANNER_COLOUR;
      context.fillText(text, VIEW_WIDTH / 2, 90 * scale);
      return;
    }
    const cell = 3 * scale;
    const width = pixelTextWidth(font, text) * cell;
    drawPixelText(
      context,
      font,
      text,
      (VIEW_WIDTH - width) / 2,
      90 * scale,
      cell,
      BANNER_COLOUR,
    );
  }

  /** In a match the lifebar is drawn over it and under the screens over it (pause); the appearance sample is drawn over its screen. */
  async function show(shown: FlowFrame): Promise<void> {
    context.clearRect(0, 0, VIEW_WIDTH, VIEW_HEIGHT);
    if (await showStoryboard(shown)) return;
    const { lifebar } = shown;
    if (shown.match !== null && shown.defs !== null) {
      if (lifebar !== null) {
        const { matchGen } = shown.match;
        const { p1, p2, stage } = shown.defs;
        await lifebarPainter.load(lifebar, `${matchGen}|${p1}|${p2}|${stage}`);
      }
      await matchRenderer.draw(context, {
        match: shown.match,
        defs: shown.defs,
        audio: shown.audio,
        lifebarShown: lifebar !== null,
        // The lifebar's layers are painted where the match's scene marks them.
        paintLifebar:
          lifebar === null
            ? undefined
            : (target, layer) =>
                lifebarPainter.paintLayer(target, lifebar, layer),
        hasLifebarLayer:
          lifebar === null
            ? undefined
            : (layer) => lifebar.layers.some((run) => run[0] === layer),
      });
      paintBanner(shown.banner);
      painter.paint(context, shown);
      return;
    }
    matchRenderer.end();
    painter.paint(context, shown);
    if (lifebar !== null)
      await lifebarPainter.paint(context, lifebar, "sample");
  }

  /** The match's files load while its stage's sprites are decoded and the page shows nothing of it. */
  function prepareMatch(shown: FlowFrame): void {
    if (shown.match === null || shown.defs === null) return;
    matchRenderer.prepare({
      match: shown.match,
      defs: shown.defs,
      audio: shown.audio,
      lifebarShown: shown.lifebar !== null,
    });
  }

  let lastTimestamp: number | null = null;
  // Only Escape and Start are menu inputs while the match has no screen over it.
  let inMatch = false;
  // A storyboard reads the buttons pressed by name, not the menu's confirm and pause.
  let onStoryboard = false;
  // The character select reads the attack key a player confirms with: it chooses the palette.
  let onCharacterSelect = false;

  // The stage's sprites of a match about to start wait to be decoded: the match
  // holds, no frame is sent, until they are, then the frame that was held is
  // shown (it carries the sounds of its tick).
  let loadingMatch = false;
  let heldFrame: FlowFrame | null = null;
  // How many sprites the held match had to decode when its loading began.
  let toDecode = 1;

  /** Draws the loading bar over the screen the match was started from. */
  function paintLoadingBar(fraction: number): void {
    paintLoading(
      context,
      VIEW_WIDTH,
      VIEW_HEIGHT,
      fraction,
      t("match.loading", "Loading the match"),
    );
  }

  // A stage with a 3D model: the sprites are the first half of the bar, the
  // model's reading and its textures the second.
  function spritesFraction(remaining: number): number {
    const decoded = 1 - remaining / toDecode;
    if (matchRenderer.isPreparing()) return decoded / 2;
    return decoded;
  }
  // The match on show: a frame of it that names a sprite not decoded yet is
  // not held, its sprites are decoded before it is shown.
  let matchOnShow: number | null = null;
  // The slice of decoding one animation frame pays for, in milliseconds.
  const LOAD_SLICE_MS = 80;

  /** Shows a frame, and notes which match is on show. */
  async function showFrame(shown: FlowFrame): Promise<void> {
    await show(shown);
    matchOnShow = shown.match?.matchGen ?? null;
  }

  /** Decodes every stage sprite a frame of the match on show named, in slices. */
  async function decodeStage(): Promise<CoreResult<number>> {
    let remaining = 1;
    while (remaining > 0) {
      const loaded = await matchLoad(LOAD_SLICE_MS);
      if (!loaded.ok) return loaded;
      remaining = loaded.data;
    }
    return { ok: true, data: 0 };
  }

  async function step(timestamp: number): Promise<void> {
    if (stopped) return;
    if (loadingMatch) {
      const loaded = await matchLoad(LOAD_SLICE_MS);
      if (stopped) return;
      if (!loaded.ok) {
        fail(loaded.error);
        return;
      }
      await matchRenderer.takeSprites();
      if (loaded.data > 0) paintLoadingBar(spritesFraction(loaded.data));
      // The match's files (a 3D stage's model) are still coming: the bar goes on with their loading.
      if (loaded.data === 0 && matchRenderer.isPreparing()) {
        paintLoadingBar(0.5 + matchRenderer.loadProgress() / 2);
      }
      if (loaded.data === 0 && !matchRenderer.isPreparing()) {
        loadingMatch = false;
        // The time the decoding took is not the match's.
        lastTimestamp = null;
        const held = heldFrame;
        heldFrame = null;
        if (held !== null) {
          try {
            await showFrame(held);
          } catch (err: unknown) {
            fail(err instanceof Error ? err.message : String(err));
            return;
          }
        }
      }
      rafHandle = requestFrame((ts) => void step(ts));
      return;
    }
    let elapsedMs = 0;
    if (lastTimestamp !== null) elapsedMs = timestamp - lastTimestamp;
    lastTimestamp = timestamp;
    try {
      const [p1, p2] = matchInput.read();
      const request: FrameRequest = {
        menu: menuInput.read(inMatch, onStoryboard, onCharacterSelect),
        p1,
        p2,
        elapsedMs,
      };
      if (menuInput.storyboardButtons.length > 0) {
        request.storyboardButtons = menuInput.storyboardButtons;
      }
      const [menu3, menu4] = menuInput.extra;
      const [p3, p4] = matchInput.extra;
      if (anyPressed(menu3)) request.menu3 = menu3;
      if (anyPressed(menu4)) request.menu4 = menu4;
      if (p3 !== null) request.p3 = p3;
      if (p4 !== null) request.p4 = p4;
      const played = await frame(request);
      if (stopped) return;
      if (!played.ok) {
        fail(played.error);
        return;
      }
      menuAudio.setVolumes(played.data.audio);
      menuAudio.play(played.data.cues, played.data.pack);
      storyboardAudio.setVolumes(played.data.audio);
      storyboardAudio.play(played.data.storyboard, played.data.match !== null);
      const notKept = savedFiles.save(played.data.saves);
      if (notKept !== null) {
        status.textContent = t(
          "status.saveError",
          "The best time could not be saved: {{error}}",
          { error: notKept },
        );
      }
      const pending = played.data.match?.loading ?? 0;
      const matchGen = played.data.match?.matchGen ?? null;
      if (pending > 0 && matchGen !== matchOnShow) {
        loadingMatch = true;
        heldFrame = played.data;
        toDecode = pending;
        paintLoadingBar(spritesFraction(pending));
        prepareMatch(played.data);
      } else if (pending > 0) {
        const decoded = await decodeStage();
        if (stopped) return;
        if (!decoded.ok) {
          fail(decoded.error);
          return;
        }
        // The time the decoding took is not the match's.
        lastTimestamp = timestamp;
        await showFrame(played.data);
      } else {
        const newMatch = matchGen !== null && matchGen !== matchOnShow;
        await showFrame(played.data);
        // The files of a new match (the 3D stage's model among them) load
        // while the page shows the bar: the match does not play behind it.
        if (newMatch && matchRenderer.isPreparing()) {
          loadingMatch = true;
          heldFrame = played.data;
          toDecode = 1;
          paintLoadingBar(0);
        }
      }
      // Which screen the core shows, for whoever drives the page (a test, a tool).
      canvas.dataset.screen = played.data.screen;
      inMatch = played.data.screen === "match";
      onStoryboard = played.data.screen === "storyboard";
      onCharacterSelect = played.data.screen === "characterSelect";
    } catch (err: unknown) {
      fail(err instanceof Error ? err.message : String(err));
      return;
    }
    if (!stopped) rafHandle = requestFrame((ts) => void step(ts));
  }

  rafHandle = requestFrame((ts) => void step(ts));
  return { stop };
}

/**
 * `initAppI18n` is awaited here, before the very first `renderApp` call --
 * never inside `renderApp` itself, which stays synchronous-callable so
 * tests can keep calling it directly with deterministic English defaults
 * (see `.vibe/decisions/006-i18n-integration-approach.md`). This is also
 * why the real app never flashes English before a persisted locale
 * resolves: the first paint already has the right language.
 */
async function mount(): Promise<void> {
  await initAppI18n();
  const app = document.querySelector<HTMLDivElement>("#app");
  if (app) {
    void renderApp(app, appVersion);
  }
}

void mount();
