import "@openkakutou/web-ui-kit/tokens.css";
import "@openkakutou/web-ui-kit";
import type { WuikLocaleSwitcherElement } from "@openkakutou/web-ui-kit";
import { getI18n, initAppI18n, onLocaleChange, t } from "./i18n/i18n.ts";
import { renderMatch as renderMatchDefault } from "./rendering/match-renderer.ts";
import { discoverRoster, fetchCharacterFiles } from "./roster/discovery.ts";
import {
  type FetchRosterManifestOptions,
  type RosterManifestEntry,
  fetchRosterManifest,
} from "./roster/manifest.ts";
import { renderRosterScreen } from "./selection/roster-screen.ts";
import { renderStageScreen } from "./selection/stage-screen.ts";
import {
  type MatchSetupConfig,
  renderSetupScreen,
} from "./setup/setup-screen.ts";
import { discoverStages } from "./stage/discovery.ts";
import {
  type FetchStageManifestOptions,
  type StageManifestEntry,
  fetchStageManifest,
} from "./stage/manifest.ts";
import { appVersion } from "./version.ts";
import {
  type CoreFile,
  type CoreWasmBridgeOptions,
  characterName as characterNameDefault,
  coreName,
  loadCharacter as loadCharacterDefault,
  loadStage as loadStageDefault,
  mountFiles as mountFilesDefault,
} from "./wasm/core-bridge.ts";
import type { StageSummary } from "./wasm/stage-types.ts";

const APP_TITLE = "Quick Versus";

export interface RenderAppOptions {
  /** Forwarded to `fetchRosterManifest`; injectable for testing. */
  manifestOptions?: FetchRosterManifestOptions;
  /** Fetches one character or stage file's raw bytes. Defaults to `fetch()`; injectable for testing. */
  fetchBytes?: (filePath: string) => Promise<Uint8Array>;
  /** Forwarded to `fetchStageManifest`; injectable for testing. */
  stageManifestOptions?: FetchStageManifestOptions;
  /**
   * Overrides how files are mounted into the game core (roster and stage
   * discovery, then match start), bypassing the real WASM bridge entirely --
   * the composition/wiring this module owns is tested against fakes here; the
   * real bridge is exercised for real by `wasm/core-bridge.real.test.ts`.
   * Defaults to the real bridge's `mountFiles`, driven by `coreBridgeOptions`.
   */
  mountFiles?: typeof mountFilesDefault;
  /** Overrides the character name read during roster discovery, same rationale as `mountFiles`. Defaults to the real bridge's `characterName`. */
  characterName?: typeof characterNameDefault;
  /** Overrides the character loader used at match start, same rationale as `mountFiles`. Defaults to the real bridge's `loadCharacter`. */
  loadCharacter?: typeof loadCharacterDefault;
  /** Overrides the stage loader used during stage discovery and at match start, same rationale as `mountFiles`. Defaults to the real bridge's `loadStage`. */
  loadStage?: typeof loadStageDefault;
  /** Forwarded to the real bridge's calls when they are not overridden. */
  coreBridgeOptions?: CoreWasmBridgeOptions;
  /**
   * Overrides the match renderer used once match setup completes,
   * bypassing the real canvas/WASM tick loop entirely — the composition/
   * wiring this module owns is tested against a fake here; the real
   * renderer is exercised for real by `rendering/match-renderer.test.ts`.
   * Defaults to the real `renderMatch`.
   */
  renderMatch?: typeof renderMatchDefault;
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

/**
 * Stops the previous `renderApp` call's toolbar locale-change subscription
 * for a given root before a new call replaces its content — same "stop the
 * previous one first" convention the individual screens
 * (`selection/roster-screen.ts` etc.) and `rendering/match-renderer.ts` use.
 */
const activeUnsubscribeByRoot = new WeakMap<HTMLElement, () => void>();

/**
 * Builds the app's root frame — a `web-ui-kit` `<wuik-app-shell>` with the
 * app title (plus version) and a `<wuik-locale-switcher>` (backlog item
 * 009) in the toolbar — then discovers the character roster (backlog item
 * 001) and renders the selection screen in the main content area. A
 * roster manifest that fails to load, or an empty roster, both degrade to
 * a clear message instead of a blank/broken screen.
 *
 * The toolbar's brand title/version stay untranslated proper nouns, so
 * they don't need to react to a locale change; the locale switcher's own
 * accessible label does, since it stays mounted for the whole session
 * across every screen transition (see `.vibe/decisions/006`). The
 * transient one-line status text below is translated at the moment it is
 * shown, but is not itself wired to retranslate live — it is shown for a
 * few hundred milliseconds while a manifest/asset fetch is in flight, not
 * one of this item's three named screens, and holds no state a user could
 * lose.
 */
export async function renderApp(
  root: HTMLElement,
  version: string,
  options: RenderAppOptions = {},
): Promise<void> {
  activeUnsubscribeByRoot.get(root)?.();
  activeUnsubscribeByRoot.delete(root);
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
  shell.appendChild(main);

  root.appendChild(shell);

  activeUnsubscribeByRoot.set(
    root,
    onLocaleChange(() => {
      localeSwitcher.setAttribute("label", t("app.languageLabel", "Language"));
    }),
  );

  await showRosterSelection(main, options);
}

/**
 * Discovers the character roster (backlog item 001) and renders the
 * selection screen in `main`, replacing its previous content. Used both by
 * `renderApp`'s initial load and by the match result screen's "back to
 * select" action (backlog item 007) -- re-fetching the manifest and
 * re-discovering the roster fresh each time, rather than threading the
 * already-discovered list down through every intermediate screen function
 * just to save one re-fetch on this rare, deliberate user action. See
 * `.vibe/decisions/010-round-match-result-and-cpu-opponent-design.md`.
 */
async function showRosterSelection(
  main: HTMLElement,
  options: RenderAppOptions,
): Promise<void> {
  main.replaceChildren();
  const status = document.createElement("p");
  status.className = "app-status";
  status.textContent = t("status.discoveringRoster", "Discovering roster…");
  main.appendChild(status);

  const manifestResult = await fetchRosterManifest(options.manifestOptions);
  if (!manifestResult.ok) {
    status.textContent = t(
      "status.rosterLoadError",
      "Could not load the character roster: {{error}}",
      { error: manifestResult.error },
    );
    return;
  }

  const discovered = await discoverRoster(manifestResult.entries, {
    fetchBytes: options.fetchBytes ?? defaultFetchBytes,
    mountFiles: coreMountFiles(options),
    characterName: coreCharacterName(options),
  });

  main.replaceChildren();
  renderRosterScreen(main, discovered, {
    onContinue: (player1Id, player2Id) => {
      void showStageSelection(
        main,
        player1Id,
        player2Id,
        manifestResult.entries,
        options,
      );
    },
  });
}

/**
 * Discovers the stage list (backlog item 002) and renders the stage
 * selection screen in `main`, replacing the character selection screen. A
 * stage manifest that fails to load degrades to a clear message instead of
 * a blank/broken screen, same as the character roster's own handling.
 */
async function showStageSelection(
  main: HTMLElement,
  player1Id: string,
  player2Id: string,
  rosterEntries: readonly RosterManifestEntry[],
  options: RenderAppOptions,
): Promise<void> {
  main.replaceChildren();
  const status = document.createElement("p");
  status.className = "app-status";
  status.textContent = t("status.discoveringStages", "Discovering stages…");
  main.appendChild(status);

  const stageManifestResult = await fetchStageManifest(
    options.stageManifestOptions,
  );
  if (!stageManifestResult.ok) {
    status.textContent = t(
      "status.stageLoadError",
      "Could not load the stage list: {{error}}",
      { error: stageManifestResult.error },
    );
    return;
  }

  const discoveredStages = await discoverStages(stageManifestResult.entries, {
    fetchBytes: options.fetchBytes ?? defaultFetchBytes,
    mountFiles: coreMountFiles(options),
    loadStage: coreLoadStage(options),
  });

  main.replaceChildren();
  renderStageScreen(main, discoveredStages, {
    onContinue: (stageId) => {
      showMatchSetup(
        main,
        player1Id,
        player2Id,
        stageId,
        rosterEntries,
        stageManifestResult.entries,
        options,
      );
    },
  });
}

/**
 * Renders the match setup screen (backlog item 003) in `main`, replacing
 * the stage selection screen. Continue starts real match rendering
 * (backlog item 005) — visual-only for now: the in-match HUD (item 004,
 * blocked) and player input (item 006) aren't wired in yet.
 */
function showMatchSetup(
  main: HTMLElement,
  player1Id: string,
  player2Id: string,
  stageId: string,
  rosterEntries: readonly RosterManifestEntry[],
  stageEntries: readonly StageManifestEntry[],
  options: RenderAppOptions,
): void {
  main.replaceChildren();
  renderSetupScreen(main, {
    onContinue: (config: MatchSetupConfig) => {
      void startMatch(
        main,
        player1Id,
        player2Id,
        stageId,
        rosterEntries,
        stageEntries,
        config,
        options,
      );
    },
  });
}

/**
 * Assembles a real match from both players' chosen characters and the
 * chosen stage — re-fetching and re-loading their files (discovery,
 * backlog items 001/002, didn't retain raw bytes or full parsed data,
 * only the name needed for the selection screens) — then starts rendering
 * it (backlog item 005). A fetch/load failure at this point (rare: every
 * file already loaded successfully once during discovery) degrades to a
 * clear error message instead of a blank/broken screen, same handling
 * this module already uses at every earlier screen boundary.
 */
async function startMatch(
  main: HTMLElement,
  player1Id: string,
  player2Id: string,
  stageId: string,
  rosterEntries: readonly RosterManifestEntry[],
  stageEntries: readonly StageManifestEntry[],
  config: MatchSetupConfig,
  options: RenderAppOptions,
): Promise<void> {
  main.replaceChildren();
  const status = document.createElement("p");
  status.className = "app-status";
  status.textContent = t("status.loadingMatchAssets", "Loading match assets…");
  main.appendChild(status);

  const fetchBytes = options.fetchBytes ?? defaultFetchBytes;
  const loadCharacter = coreLoadCharacter(options);
  const loadStage = coreLoadStage(options);
  const mountFiles = coreMountFiles(options);
  const renderMatch = options.renderMatch ?? renderMatchDefault;

  const player1Entry = rosterEntries.find((e) => e.id === player1Id);
  const player2Entry = rosterEntries.find((e) => e.id === player2Id);
  const stageEntry = stageEntries.find((e) => e.id === stageId);
  if (!player1Entry || !player2Entry || !stageEntry) {
    status.textContent = t(
      "status.matchStartMissingPick",
      "Could not start the match: one of the selected picks is no longer available.",
    );
    return;
  }

  function showFetchError(err: unknown): void {
    const message = err instanceof Error ? err.message : String(err);
    status.textContent = t(
      "status.matchStartFetchError",
      "Could not start the match: could not fetch match files: {{message}}",
      { message },
    );
  }

  function showStartError(error: string): void {
    status.textContent = t(
      "status.matchStartCharacterError",
      "Could not start the match: {{error}}",
      { error },
    );
  }

  // The core plays the match, and draws it, from its own copy of the files,
  // mounted once per page: both fighters' and the stage's `.def` first, so
  // they can be loaded, then what the stage names.
  const stageDefName = coreName(stageEntry.files.def);
  let fighterFiles: [CoreFile[], CoreFile[]];
  let stageDefBytes: Uint8Array;
  try {
    [fighterFiles, stageDefBytes] = await Promise.all([
      Promise.all([
        fetchCharacterFiles(player1Entry, fetchBytes),
        fetchCharacterFiles(player2Entry, fetchBytes),
      ]),
      fetchBytes(stageEntry.files.def),
    ]);
  } catch (err: unknown) {
    showFetchError(err);
    return;
  }
  const mountedDefs = await mountFiles([
    ...fighterFiles[0],
    ...fighterFiles[1],
    { name: stageDefName, bytes: stageDefBytes },
  ]);
  if (!mountedDefs.ok) {
    showStartError(mountedDefs.error);
    return;
  }

  const defName1 = coreName(player1Entry.files.def);
  const defName2 = coreName(player2Entry.files.def);
  const [player1Loaded, player2Loaded, stageLoaded] = await Promise.all([
    loadCharacter(defName1),
    loadCharacter(defName2),
    loadStage(stageDefName),
  ]);
  if (!player1Loaded.ok) {
    showStartError(player1Loaded.error);
    return;
  }
  if (!player2Loaded.ok) {
    showStartError(player2Loaded.error);
    return;
  }
  if (!stageLoaded.ok) {
    status.textContent = t(
      "status.matchStartStageError",
      "Could not start the match: {{error}}",
      { error: stageLoaded.error },
    );
    return;
  }

  // The stage manifest lists only the .def path (unlike the roster
  // manifest, which lists every character file explicitly) -- a
  // stage's own .sff sprite sheet path is instead embedded inside its
  // .def ([BGDef] "spr"), resolved by basename against the .def's own
  // directory, mirroring the org-wide "resolve a referenced asset by
  // basename in the same folder" convention (see character's own item
  // 050 precedent). The sheet and the music sit beside the `.def` under
  // their basename, where the core looks first.
  const stageSheetName = coreName(
    resolveStageAssetPath(
      stageEntry.files.def,
      stageLoaded.stage.bgDef.spriteFile,
    ),
  );
  let stageSffBytes: Uint8Array;
  try {
    stageSffBytes = await fetchBytes(
      resolveStageAssetPath(
        stageEntry.files.def,
        stageLoaded.stage.bgDef.spriteFile,
      ),
    );
  } catch (err: unknown) {
    showFetchError(err);
    return;
  }
  const musicBytes = await loadStageMusicBytes(stageEntry, stageLoaded.stage);
  const stageFiles: CoreFile[] = [
    { name: stageSheetName, bytes: stageSffBytes },
  ];
  if (musicBytes) {
    stageFiles.push({
      name: coreName(
        resolveStageAssetPath(
          stageEntry.files.def,
          stageLoaded.stage.musicFile,
        ),
      ),
      bytes: musicBytes,
    });
  }
  const mountedStage = await mountFiles(stageFiles);
  if (!mountedStage.ok) {
    showStartError(mountedStage.error);
    return;
  }

  await renderMatch(main, {
    player1: {
      character: player1Loaded.character,
      sheetName: coreName(player1Entry.files.sff),
      defName: defName1,
    },
    player2: {
      character: player2Loaded.character,
      sheetName: coreName(player2Entry.files.sff),
      defName: defName2,
    },
    stage: {
      stage: stageLoaded.stage,
      sheetName: stageSheetName,
      defName: stageDefName,
      musicBytes,
    },
    config,
    player2Control: config.player2Control,
    onBackToSelect: () => {
      void showRosterSelection(main, options);
    },
  });

  /**
   * Fetches this stage's background music file, if its `.def` declared one
   * (backlog item 013), resolved by basename against the `.def`'s own
   * directory -- same convention as its `.sff` sprite sheet, see
   * `resolveStageAssetPath` below. A stage with no `[Music]` section, or a
   * fetch failure for a declared path, degrades to no background music
   * (`null`) rather than blocking match start -- same "degrade, don't
   * block" precedent as a fighter's own optional `.snd` file.
   */
  async function loadStageMusicBytes(
    entry: StageManifestEntry,
    stageSummary: StageSummary,
  ): Promise<Uint8Array | null> {
    if (!stageSummary.musicFile) return null;
    try {
      return await fetchBytes(
        resolveStageAssetPath(entry.files.def, stageSummary.musicFile),
      );
    } catch {
      return null;
    }
  }
}

function coreMountFiles(options: RenderAppOptions): typeof mountFilesDefault {
  return (
    options.mountFiles ??
    ((files) => mountFilesDefault(files, options.coreBridgeOptions))
  );
}

function coreCharacterName(
  options: RenderAppOptions,
): typeof characterNameDefault {
  return (
    options.characterName ??
    ((def) => characterNameDefault(def, options.coreBridgeOptions))
  );
}

function coreLoadCharacter(
  options: RenderAppOptions,
): typeof loadCharacterDefault {
  return (
    options.loadCharacter ??
    ((def) => loadCharacterDefault(def, options.coreBridgeOptions))
  );
}

function coreLoadStage(options: RenderAppOptions): typeof loadStageDefault {
  return (
    options.loadStage ??
    ((def) => loadStageDefault(def, options.coreBridgeOptions))
  );
}

/**
 * Resolves a stage asset (its `.sff` sprite sheet, its background music
 * file) by basename against its `.def` file's own directory — the stage
 * manifest never lists either explicitly (unlike the roster manifest's
 * character files), since a stage's `.def` references both internally
 * (`[BGDef] "spr"`, `[Music] "bgmusic"`).
 */
function resolveStageAssetPath(stageDefPath: string, fileName: string): string {
  const lastSlash = stageDefPath.lastIndexOf("/");
  const dir = lastSlash === -1 ? "" : stageDefPath.slice(0, lastSlash + 1);
  const basename = fileName.replace(/\\/g, "/").split("/").pop() ?? "";
  return `${dir}${basename}`;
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
