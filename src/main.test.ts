import "@openkakutou/web-ui-kit";
import { afterEach, describe, expect, it, vi } from "vitest";
import { initAppI18n } from "./i18n/i18n.ts";
import { renderApp } from "./main.ts";
import type { MatchRendererHandle } from "./rendering/match-renderer.ts";
import type { CoreFile } from "./wasm/core-bridge.ts";
import type { StageResult } from "./wasm/stage-types.ts";
import type { CharacterResult } from "./wasm/types.ts";

const manifestSource = JSON.stringify([
  {
    id: "ryu",
    portrait: "roster/ryu/portrait.png",
    files: {
      def: "roster/ryu/character.def",
      air: "roster/ryu/character.air",
      sff: "roster/ryu/character.sff",
      cns: "roster/ryu/character.cns",
      cmd: "roster/ryu/character.cmd",
    },
  },
]);

const stageManifestSource = JSON.stringify([
  {
    id: "training-room",
    portrait: "stages/training-room/portrait.png",
    files: { def: "stages/training-room/stage.def" },
  },
]);

function okLoadCharacter(name: string) {
  return vi.fn(
    async (_def: string): Promise<CharacterResult> => ({
      ok: true,
      character: { name, animations: [], sprites: [], sounds: [] },
    }),
  );
}

function okMountFiles() {
  return vi.fn(async (_files: readonly CoreFile[]) => ({
    ok: true as const,
    data: {} as Record<string, never>,
  }));
}

/** The game core's calls, faked: every mount succeeds, every character is named `name` and loads empty. */
function coreFakes(name: string) {
  return {
    mountFiles: okMountFiles(),
    characterName: vi.fn(async (_def: string) => ({
      ok: true as const,
      name,
    })),
    loadCharacter: okLoadCharacter(name),
  };
}

/** The names of every file mounted over all of a `mountFiles` spy's calls. */
function mountedNames(mountFiles: ReturnType<typeof vi.fn>): string[] {
  return mountFiles.mock.calls.flatMap((call) =>
    (call[0] as CoreFile[]).map((file) => file.name),
  );
}

function mountedFile(
  mountFiles: ReturnType<typeof vi.fn>,
  name: string,
): CoreFile | undefined {
  return mountFiles.mock.calls
    .flatMap((call) => call[0] as CoreFile[])
    .find((file) => file.name === name);
}

function okLoadStage(name: string, musicFile = "", spriteFile = "") {
  return vi.fn(
    async (_def: string): Promise<StageResult> => ({
      ok: true,
      stage: {
        name,
        bgDef: {
          spriteFile,
          localCoordWidth: 0,
          localCoordHeight: 0,
          zOffset: 0,
          zoomOut: 0,
          zoomIn: 0,
          modelFile: "",
          xScale: 1,
          yScale: 1,
        },
        elements: [],
        animations: {},
        musicFile,
      },
    }),
  );
}

/** Drives the app from a fresh render through both players' character picks. */
async function renderAndPickCharacters(
  root: HTMLElement,
  overrides: Parameters<typeof renderApp>[2] = {},
): Promise<HTMLElement> {
  await renderApp(root, "0.1.0", {
    manifestOptions: { fetchManifestSource: async () => manifestSource },
    fetchBytes: async () => new Uint8Array(),
    ...coreFakes("Ryu"),
    stageManifestOptions: {
      fetchManifestSource: async () => stageManifestSource,
    },
    loadStage: okLoadStage("Training Room"),
    ...overrides,
  });

  const main = root.querySelector("main") as HTMLElement;
  main.querySelector<HTMLElement>(".roster-screen__pick--p1")?.click();
  main.querySelector<HTMLElement>(".roster-screen__pick--p2")?.click();
  const continueEl = Array.from(main.querySelectorAll("wuik-button")).find(
    (el) => el.textContent === "Continue",
  ) as HTMLElement;
  continueEl.click();
  // Discovering stages is async (manifest fetch + WASM validation), so the
  // stage screen doesn't exist synchronously right after the click.
  await vi.waitFor(() => {
    if (!main.querySelector(".stage-screen__grid, .stage-screen__empty")) {
      throw new Error("stage screen not mounted yet");
    }
  });
  return main;
}

describe("renderApp", () => {
  it("mounts a wuik-app-shell root frame with a toolbar showing the title and version", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", {
      manifestOptions: { fetchManifestSource: async () => "[]" },
      fetchBytes: async () => new Uint8Array(),
      ...coreFakes("unused"),
    });

    const shell = root.querySelector("wuik-app-shell");
    expect(shell).not.toBeNull();
    const toolbar = shell?.querySelector('[slot="toolbar"]');
    expect(toolbar?.tagName.toLowerCase()).toBe("wuik-toolbar");
    expect(toolbar?.textContent).toBe("Quick Versus — v0.1.0");
  });

  it("mounts a locale switcher in the toolbar (backlog item 009)", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", {
      manifestOptions: { fetchManifestSource: async () => "[]" },
      fetchBytes: async () => new Uint8Array(),
      ...coreFakes("unused"),
    });

    const toolbar = root.querySelector('[slot="toolbar"]');
    const switcher = toolbar?.querySelector("wuik-locale-switcher");
    expect(switcher).not.toBeNull();
  });

  it("discovers the roster from the manifest and renders it in the main content area", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", {
      manifestOptions: { fetchManifestSource: async () => manifestSource },
      fetchBytes: async () => new Uint8Array(),
      ...coreFakes("Ryu"),
    });

    const main = root.querySelector("main");
    expect(main?.textContent).toContain("Ryu");
  });

  it("shows a clear message instead of a blank screen when the manifest fails to load", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", {
      manifestOptions: {
        fetchManifestSource: async () => {
          throw new Error("network down");
        },
      },
      fetchBytes: async () => new Uint8Array(),
      ...coreFakes("unused"),
    });

    expect(root.querySelector("main")?.textContent).toContain(
      "Could not load the character roster",
    );
  });

  it("renders the stage selection screen once character selection's Continue is activated", async () => {
    const root = document.createElement("div");

    const main = await renderAndPickCharacters(root);

    expect(main.textContent).toContain("Training Room");
  });

  it("shows a clear message instead of a blank screen when the stage manifest fails to load", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", {
      manifestOptions: { fetchManifestSource: async () => manifestSource },
      fetchBytes: async () => new Uint8Array(),
      ...coreFakes("Ryu"),
      stageManifestOptions: {
        fetchManifestSource: async () => {
          throw new Error("network down");
        },
      },
      loadStage: okLoadStage("unused"),
    });

    const main = root.querySelector("main") as HTMLElement;
    main.querySelector<HTMLElement>(".roster-screen__pick--p1")?.click();
    main.querySelector<HTMLElement>(".roster-screen__pick--p2")?.click();
    const continueEl = Array.from(main.querySelectorAll("wuik-button")).find(
      (el) => el.textContent === "Continue",
    ) as HTMLElement;
    continueEl.click();

    await vi.waitFor(() => {
      if (!main.textContent?.includes("Could not load the stage list")) {
        throw new Error("error message not shown yet");
      }
    });
  });

  it("renders the match setup screen once the stage screen's Continue is activated", async () => {
    const root = document.createElement("div");

    const main = await renderAndPickCharacters(root);
    main.querySelector<HTMLElement>(".stage-screen__select")?.click();
    const stageContinueEl = Array.from(
      main.querySelectorAll("wuik-button"),
    ).find((el) => el.textContent === "Continue") as HTMLElement;
    stageContinueEl.click();

    expect(main.textContent).toContain("Match Setup");
  });

  /** Drives the flow from a fresh render all the way through match setup's Continue, with `renderMatch` overridden to a spy. Returns the spy and `main`. */
  async function renderAndStartMatch(
    root: HTMLElement,
    overrides: Parameters<typeof renderApp>[2] = {},
    options: { selectPlayer2Cpu?: boolean } = {},
  ): Promise<{
    main: HTMLElement;
    renderMatch: ReturnType<typeof vi.fn>;
    mountFiles: ReturnType<typeof vi.fn>;
  }> {
    const noopHandle: MatchRendererHandle = { stop() {} };
    const renderMatchSpy = vi.fn(async () => noopHandle);
    const mountFilesSpy = vi.fn(async () => ({
      ok: true as const,
      data: {} as Record<string, never>,
    }));

    const main = await renderAndPickCharacters(root, {
      renderMatch: renderMatchSpy,
      mountFiles: mountFilesSpy,
      ...overrides,
    });
    main.querySelector<HTMLElement>(".stage-screen__select")?.click();
    const stageContinueEl = Array.from(
      main.querySelectorAll("wuik-button"),
    ).find((el) => el.textContent === "Continue") as HTMLElement;
    stageContinueEl.click();

    await vi.waitFor(() => {
      if (!main.textContent?.includes("Match Setup")) {
        throw new Error("setup screen not mounted yet");
      }
    });
    main.querySelector<HTMLElement>('[data-value="3"]')?.click();
    main.querySelector<HTMLElement>('[data-label="Unlimited"]')?.click();
    if (options.selectPlayer2Cpu) {
      main
        .querySelector<HTMLElement>(
          '.setup-screen__player2-control-select[data-value="cpu"]',
        )
        ?.click();
    }
    const setupContinueEl = Array.from(
      main.querySelectorAll("wuik-button"),
    ).find((el) => el.textContent === "Continue") as HTMLElement;
    setupContinueEl.click();

    await vi.waitFor(() => {
      expect(renderMatchSpy).toHaveBeenCalled();
    });
    return { main, renderMatch: renderMatchSpy, mountFiles: mountFilesSpy };
  }

  it("starts match rendering with both players' loaded characters, the chosen stage, and the configured rounds/time limit once match setup's Continue is activated", async () => {
    const root = document.createElement("div");

    const { main, renderMatch } = await renderAndStartMatch(root, {
      loadStage: okLoadStage("Training Room", "", "stage.sff"),
    });

    expect(renderMatch).toHaveBeenCalledTimes(1);
    const [renderRoot, input] = renderMatch.mock.calls[0];
    expect(renderRoot).toBe(main);
    expect(input.player1.character.name).toBe("Ryu");
    expect(input.player2.character.name).toBe("Ryu");
    expect(input.stage.stage.name).toBe("Training Room");
    expect(input.config).toEqual({
      rounds: 3,
      timeLimit: "unlimited",
      player2Control: "human",
    });
    // Names of the mounted `.def` files, which the core starts the match from.
    expect(input.player1.defName).toBe("roster/ryu/character.def");
    expect(input.player2.defName).toBe("roster/ryu/character.def");
    expect(input.stage.defName).toBe("stages/training-room/stage.def");
    // Names of the mounted sprite sheets, which the core decodes sprites from.
    expect(input.player1.sheetName).toBe("roster/ryu/character.sff");
    expect(input.player2.sheetName).toBe("roster/ryu/character.sff");
    expect(input.stage.sheetName).toBe("stages/training-room/stage.sff");
  });

  it("threads the CPU opponent choice from the setup screen into match rendering (backlog item 007)", async () => {
    const root = document.createElement("div");

    const { renderMatch } = await renderAndStartMatch(
      root,
      {},
      { selectPlayer2Cpu: true },
    );

    const [, input] = renderMatch.mock.calls[0];
    expect(input.config.player2Control).toBe("cpu");
  });

  it("passes a working onBackToSelect that re-shows the character selection screen (backlog item 007)", async () => {
    const root = document.createElement("div");

    const { main, renderMatch } = await renderAndStartMatch(root);
    const [, input] = renderMatch.mock.calls[0];
    expect(typeof input.onBackToSelect).toBe("function");

    input.onBackToSelect();

    await vi.waitFor(() => {
      if (!main.querySelector(".roster-screen__pick--p1")) {
        throw new Error("roster screen not re-mounted yet");
      }
    });
    expect(main.textContent).toContain("Choose your character");
  });

  it("mounts every file of both fighters and of the stage into the game core before starting the match", async () => {
    const root = document.createElement("div");
    const fileBytes = (filePath: string) =>
      new TextEncoder().encode(`bytes of ${filePath}`);
    const fetchBytes = vi.fn(async (filePath: string) => fileBytes(filePath));

    const { renderMatch, mountFiles } = await renderAndStartMatch(root, {
      fetchBytes,
      loadStage: okLoadStage("Training Room", "bgm.ogg", "stage.sff"),
    });

    const mounted = mountedNames(mountFiles);
    for (const fighterFile of ["def", "air", "sff", "cns", "cmd"]) {
      expect(mounted).toContain(`roster/ryu/character.${fighterFile}`);
    }
    expect(mounted).toContain("stages/training-room/stage.def");
    expect(mounted).toContain("stages/training-room/stage.sff");
    expect(mounted).toContain("stages/training-room/bgm.ogg");
    expect(mountedFile(mountFiles, "roster/ryu/character.cmd")?.bytes).toEqual(
      fileBytes("roster/ryu/character.cmd"),
    );
    expect(renderMatch).toHaveBeenCalledTimes(1);
    // Everything is in the core before the renderer asks it for sprites.
    expect(Math.max(...mountFiles.mock.invocationCallOrder)).toBeLessThan(
      renderMatch.mock.invocationCallOrder[0],
    );
  });

  it("loads the fighters and the stage from the core only once their .def files are mounted there", async () => {
    const root = document.createElement("div");
    const mounted = new Set<string>();
    const mountFiles = vi.fn(async (files: readonly CoreFile[]) => {
      for (const file of files) mounted.add(file.name);
      return { ok: true as const, data: {} as Record<string, never> };
    });
    const loadCharacter = vi.fn(
      async (def: string): Promise<CharacterResult> => {
        if (!mounted.has(def))
          return { ok: false, error: `${def} not mounted` };
        return {
          ok: true,
          character: { name: "Ryu", animations: [], sprites: [], sounds: [] },
        };
      },
    );
    const loadStage = okLoadStage("Training Room");
    const stageLoads: boolean[] = [];
    const loadStageChecked = vi.fn(async (def: string) => {
      stageLoads.push(mounted.has(def));
      return loadStage(def);
    });

    const { renderMatch } = await renderAndStartMatch(root, {
      mountFiles,
      loadCharacter,
      loadStage: loadStageChecked,
    });

    expect(renderMatch).toHaveBeenCalledTimes(1);
    expect(loadCharacter).toHaveBeenCalledWith("roster/ryu/character.def");
    expect(stageLoads).toEqual([true, true]);
  });

  it("names a mounted file without the ./ or / a manifest path may start with", async () => {
    const root = document.createElement("div");
    const dottedManifest = manifestSource.replaceAll('"roster/', '"./roster/');

    const { renderMatch, mountFiles } = await renderAndStartMatch(root, {
      manifestOptions: { fetchManifestSource: async () => dottedManifest },
    });

    const mounted = mountedNames(mountFiles);
    expect(mounted).toContain("roster/ryu/character.def");
    expect(mounted.some((name) => name.startsWith("."))).toBe(false);
    const [, input] = renderMatch.mock.calls[0];
    expect(input.player1.defName).toBe("roster/ryu/character.def");
  });

  it("still starts the match, without that file mounted, when a fighter's .cmd file fails to fetch", async () => {
    const root = document.createElement("div");
    const fetchBytes = vi.fn(async (filePath: string) => {
      if (filePath === "roster/ryu/character.cmd") {
        throw new Error("404 not found");
      }
      return new Uint8Array();
    });

    const { main, renderMatch, mountFiles } = await renderAndStartMatch(root, {
      fetchBytes,
    });

    expect(renderMatch).toHaveBeenCalledTimes(1);
    expect(main.textContent).not.toContain("404 not found");
    const mounted = mountedNames(mountFiles);
    expect(mounted).not.toContain("roster/ryu/character.cmd");
    expect(mounted).toContain("roster/ryu/character.def");
  });

  it("shows the core's refusal instead of starting the match when mounting the files fails", async () => {
    const root = document.createElement("div");
    // The first two mounts are the roster's and the stage list's discovery.
    const mountFiles = vi
      .fn()
      .mockResolvedValueOnce({ ok: true, data: {} })
      .mockResolvedValueOnce({ ok: true, data: {} })
      .mockResolvedValue({
        ok: false,
        error: "game core WASM module failed to load: 404",
      });
    const renderMatchSpy = vi.fn(async () => ({ stop() {} }));

    const main = await renderAndPickCharacters(root, {
      renderMatch: renderMatchSpy,
      mountFiles,
    });
    main.querySelector<HTMLElement>(".stage-screen__select")?.click();
    (
      Array.from(main.querySelectorAll("wuik-button")).find(
        (el) => el.textContent === "Continue",
      ) as HTMLElement
    ).click();
    await vi.waitFor(() => {
      if (!main.textContent?.includes("Match Setup")) throw new Error("wait");
    });
    main.querySelector<HTMLElement>('[data-value="3"]')?.click();
    main.querySelector<HTMLElement>('[data-label="Unlimited"]')?.click();
    (
      Array.from(main.querySelectorAll("wuik-button")).find(
        (el) => el.textContent === "Continue",
      ) as HTMLElement
    ).click();

    await vi.waitFor(() => {
      expect(main.textContent).toContain(
        "game core WASM module failed to load",
      );
    });
    expect(renderMatchSpy).not.toHaveBeenCalled();
  });

  it("mounts a fighter's own .snd file when the manifest declares one (backlog item 013)", async () => {
    const root = document.createElement("div");
    const soundManifestSource = JSON.stringify([
      {
        id: "ryu",
        portrait: "roster/ryu/portrait.png",
        files: {
          def: "roster/ryu/character.def",
          air: "roster/ryu/character.air",
          sff: "roster/ryu/character.sff",
          cns: "roster/ryu/character.cns",
          cmd: "roster/ryu/character.cmd",
          snd: "roster/ryu/character.snd",
        },
      },
    ]);
    const sndFileBytes = new TextEncoder().encode("snd-bytes");
    const fetchBytes = vi.fn(async (filePath: string) =>
      filePath === "roster/ryu/character.snd" ? sndFileBytes : new Uint8Array(),
    );

    const { renderMatch, mountFiles } = await renderAndStartMatch(root, {
      manifestOptions: { fetchManifestSource: async () => soundManifestSource },
      fetchBytes,
    });

    expect(renderMatch).toHaveBeenCalledTimes(1);
    expect(mountedFile(mountFiles, "roster/ryu/character.snd")?.bytes).toEqual(
      sndFileBytes,
    );
  });

  it("starts the match with no sound file mounted for a fighter whose manifest entry declares no .snd path", async () => {
    const root = document.createElement("div");

    const { renderMatch, mountFiles } = await renderAndStartMatch(root);

    expect(renderMatch).toHaveBeenCalledTimes(1);
    expect(mountedNames(mountFiles).some((name) => name.endsWith(".snd"))).toBe(
      false,
    );
  });

  it("still starts the match, degrading to no sound for that fighter, when a declared .snd file fails to fetch", async () => {
    const root = document.createElement("div");
    const soundManifestSource = JSON.stringify([
      {
        id: "ryu",
        portrait: "roster/ryu/portrait.png",
        files: {
          def: "roster/ryu/character.def",
          air: "roster/ryu/character.air",
          sff: "roster/ryu/character.sff",
          cns: "roster/ryu/character.cns",
          cmd: "roster/ryu/character.cmd",
          snd: "roster/ryu/character.snd",
        },
      },
    ]);
    const fetchBytes = vi.fn(async (filePath: string) => {
      if (filePath === "roster/ryu/character.snd") {
        throw new Error("404 not found");
      }
      return new Uint8Array();
    });

    const { main, renderMatch, mountFiles } = await renderAndStartMatch(root, {
      manifestOptions: { fetchManifestSource: async () => soundManifestSource },
      fetchBytes,
    });

    expect(renderMatch).toHaveBeenCalledTimes(1);
    expect(main.textContent).not.toContain("404 not found");
    expect(mountedNames(mountFiles)).not.toContain("roster/ryu/character.snd");
  });

  it("fetches and forwards the stage's background music file to match rendering when its .def declares one (backlog item 013)", async () => {
    const root = document.createElement("div");
    const musicBytes = new TextEncoder().encode("music-bytes");
    const fetchBytes = vi.fn(async (filePath: string) =>
      filePath === "stages/training-room/bgm.ogg"
        ? musicBytes
        : new Uint8Array(),
    );

    const { renderMatch } = await renderAndStartMatch(root, {
      fetchBytes,
      loadStage: okLoadStage("Training Room", "bgm.ogg"),
    });

    const [, input] = renderMatch.mock.calls[0];
    expect(input.stage.musicBytes).toEqual(musicBytes);
    expect(fetchBytes).toHaveBeenCalledWith("stages/training-room/bgm.ogg");
  });

  it("starts the match with no background music when the stage's .def declares no [Music] section", async () => {
    const root = document.createElement("div");

    const { renderMatch } = await renderAndStartMatch(root);

    const [, input] = renderMatch.mock.calls[0];
    expect(input.stage.musicBytes).toBeNull();
  });

  it("still starts the match with no background music when the stage's declared music file fails to fetch", async () => {
    const root = document.createElement("div");
    const fetchBytes = vi.fn(async (filePath: string) => {
      if (filePath === "stages/training-room/bgm.ogg") {
        throw new Error("404 not found");
      }
      return new Uint8Array();
    });

    const { main, renderMatch } = await renderAndStartMatch(root, {
      fetchBytes,
      loadStage: okLoadStage("Training Room", "bgm.ogg"),
    });

    expect(renderMatch).toHaveBeenCalledTimes(1);
    expect(main.textContent).not.toContain("404 not found");
    const [, input] = renderMatch.mock.calls[0];
    expect(input.stage.musicBytes).toBeNull();
  });

  async function startMatchFromSetup(
    root: HTMLElement,
    overrides: Parameters<typeof renderApp>[2],
  ): Promise<HTMLElement> {
    const main = await renderAndPickCharacters(root, overrides);
    main.querySelector<HTMLElement>(".stage-screen__select")?.click();
    const stageContinueEl = Array.from(
      main.querySelectorAll("wuik-button"),
    ).find((el) => el.textContent === "Continue") as HTMLElement;
    stageContinueEl.click();

    await vi.waitFor(() => {
      if (!main.textContent?.includes("Match Setup")) {
        throw new Error("setup screen not mounted yet");
      }
    });
    main.querySelector<HTMLElement>('[data-value="3"]')?.click();
    main.querySelector<HTMLElement>('[data-label="Unlimited"]')?.click();
    const setupContinueEl = Array.from(
      main.querySelectorAll("wuik-button"),
    ).find((el) => el.textContent === "Continue") as HTMLElement;
    setupContinueEl.click();
    return main;
  }

  it("shows the core's reason instead of a blank screen when a character fails to load for the match", async () => {
    const root = document.createElement("div");
    const renderMatch = vi.fn(async () => ({ stop() {} }));

    const main = await startMatchFromSetup(root, {
      // Roster discovery only reads the name; the full load happens at match start.
      loadCharacter: vi.fn(async () => ({
        ok: false as const,
        error: "corrupt .cns file",
      })),
      renderMatch,
    });

    await vi.waitFor(() => {
      if (!main.textContent?.includes("corrupt .cns file")) {
        throw new Error("error message not shown yet");
      }
    });
    expect(renderMatch).not.toHaveBeenCalled();
  });

  it("shows the core's reason instead of a blank screen when the stage fails to load for the match", async () => {
    const root = document.createElement("div");
    const renderMatch = vi.fn(async () => ({ stop() {} }));
    // Discovery's load (the first call) names the stage; the match's load fails.
    const loadStage = vi
      .fn()
      .mockImplementationOnce(okLoadStage("Training Room"))
      .mockResolvedValue({ ok: false, error: "stage def gone bad" });

    const main = await startMatchFromSetup(root, { loadStage, renderMatch });

    await vi.waitFor(() => {
      if (!main.textContent?.includes("stage def gone bad")) {
        throw new Error("error message not shown yet");
      }
    });
    expect(renderMatch).not.toHaveBeenCalled();
  });

  it("shows a clear error message instead of starting the match when the stage's sprite sheet fails to fetch", async () => {
    const root = document.createElement("div");
    const renderMatch = vi.fn(async () => ({ stop() {} }));
    const fetchBytes = vi.fn(async (filePath: string) => {
      if (filePath === "stages/training-room/stage.sff") {
        throw new Error("404 not found");
      }
      return new Uint8Array();
    });

    const main = await startMatchFromSetup(root, {
      fetchBytes,
      loadStage: okLoadStage("Training Room", "", "stage.sff"),
      renderMatch,
    });

    await vi.waitFor(() => {
      if (!main.textContent?.includes("404 not found")) {
        throw new Error("error message not shown yet");
      }
    });
    expect(main.textContent).toContain("could not fetch match files");
    expect(renderMatch).not.toHaveBeenCalled();
  });

  it("replaces previous content instead of appending on repeated renders", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", {
      manifestOptions: { fetchManifestSource: async () => "[]" },
      fetchBytes: async () => new Uint8Array(),
      ...coreFakes("unused"),
    });
    await renderApp(root, "0.2.0", {
      manifestOptions: { fetchManifestSource: async () => "[]" },
      fetchBytes: async () => new Uint8Array(),
      ...coreFakes("unused"),
    });

    expect(root.querySelectorAll("wuik-app-shell")).toHaveLength(1);
    expect(root.querySelector('[slot="toolbar"]')?.textContent).toBe(
      "Quick Versus — v0.2.0",
    );
  });

  describe("live locale switching (backlog item 009)", () => {
    afterEach(async () => {
      const instance = await initAppI18n();
      await instance.changeLanguage("en");
      window.localStorage.clear();
    });

    it("re-translates the locale switcher's own accessible label in place", async () => {
      const instance = await initAppI18n();
      await instance.changeLanguage("en");
      const root = document.createElement("div");

      await renderApp(root, "0.1.0", {
        manifestOptions: { fetchManifestSource: async () => "[]" },
        fetchBytes: async () => new Uint8Array(),
        ...coreFakes("unused"),
      });

      const switcher = root.querySelector("wuik-locale-switcher");

      await instance.changeLanguage("fr");
      await vi.waitFor(() => {
        expect(switcher?.getAttribute("label")).toBe("Langue");
      });

      // The toolbar's brand title/version stay untranslated proper nouns.
      expect(root.querySelector('[slot="toolbar"]')?.textContent).toBe(
        "Quick Versus — v0.1.0",
      );
    });
  });
});
