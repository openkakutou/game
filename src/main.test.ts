import { LOADING_BAR } from "./rendering/loading-indicator.ts";
import { pixelFont, setPixelFont } from "./rendering/pixel-font.ts";
import "@openkakutou/web-ui-kit";
import { afterEach, describe, expect, it, vi } from "vitest";
import { initAppI18n } from "./i18n/i18n.ts";
import { renderApp } from "./main.ts";
import type { MatchRendererOptions } from "./rendering/match-renderer.ts";
import type { CoreFile } from "./wasm/core-bridge.ts";
import type {
  CoreResult,
  FlowFrame,
  FlowMatch,
  FlowRequest,
  FrameRequest,
  LifebarFrame,
  MenuInput,
  SavedFile,
  StoryboardButton,
} from "./wasm/core-types.ts";
import type { StageResult } from "./wasm/stage-types.ts";

const character = (id: string) => ({
  id,
  portrait: `roster/${id}/portrait.png`,
  files: {
    def: `./roster/${id}/character.def`,
    air: `./roster/${id}/character.air`,
    sff: `./roster/${id}/character.sff`,
    cns: `./roster/${id}/character.cns`,
    cmd: `./roster/${id}/character.cmd`,
  },
});

const manifestSource = JSON.stringify([character("ryu"), character("ken")]);

const stageManifestSource = JSON.stringify([
  {
    id: "training-room",
    portrait: "stages/training-room/portrait.png",
    files: { def: "stages/training-room/stage.def" },
  },
]);

function okLoadStage(name: string, spriteFile = "") {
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
          resolvedZOffset: 0,
          zoomOut: 0,
          zoomIn: 0,
          modelFile: "",
          xScale: 1,
          yScale: 1,
        },
        musicFile: "",
        spriteFiles:
          spriteFile === "" ? [] : [`stages/training-room/${spriteFile}`],
        musicFiles: [],
        modelFiles: [],
      },
    }),
  );
}

function matchOf(overrides: Partial<FlowMatch> = {}): FlowMatch {
  return {
    roundTimerTicks: 5940,
    roundsToWin: [2, 2],
    paused: false,
    demo: false,
    barsHidden: false,
    matchGen: 1,
    loading: 0,
    tick: 0,
    round: 1,
    timer: 5940,
    roundEnded: false,
    outcome: "none",
    over: false,
    winner: -1,
    roundWinner: -1,
    wins: [0, 0],
    fighters: [] as never,
    cues: [],
    soundGains: [],
    scene: { ops: [], bodies: [] },
    ...overrides,
  };
}

function frameOf(overrides: Partial<FlowFrame> = {}): FlowFrame {
  return {
    screen: "title",
    pack: "default",
    appearanceGen: 0,
    audio: { master: 100, music: 100, effects: 100 },
    ops: [],
    glyphs: [],
    match: null,
    defs: null,
    banner: "",
    lifebar: null,
    storyboard: null,
    cues: [],
    saves: [],
    ...overrides,
  };
}

const matchFrame = (screen = "match") =>
  frameOf({
    screen,
    match: matchOf(),
    defs: {
      p1: "roster/ryu/character.def",
      p2: "roster/ken/character.def",
      mates: [],
      stage: "stages/training-room/stage.def",
    },
  });

const lifebarOf = (calls = false): LifebarFrame => ({
  sheet: "lifebars/default/fight.sff",
  calls,
  faces: new Array(16).fill(0),
  layers: [],
  owners: [],
  ops: [[0, 1, 0, 8, 8, 132, 12, 0]],
  texts: [],
});

const noMenu: MenuInput = {
  up: false,
  down: false,
  left: false,
  right: false,
  confirm: false,
  back: false,
  pause: false,
};

/** The game core and the browser, faked: the app's own wiring runs for real against them. */
function fakes() {
  const mountFiles = vi.fn(
    async (
      _files: readonly CoreFile[],
    ): Promise<CoreResult<Record<string, never>>> => ({
      ok: true,
      data: {},
    }),
  );
  const rafCallbacks: ((timestamp: number) => void)[] = [];
  const requestAnimationFrame = vi.fn((callback: (ts: number) => void) => {
    rafCallbacks.push(callback);
    return rafCallbacks.length;
  });
  const frame = vi.fn(
    async (_request: FrameRequest): Promise<CoreResult<FlowFrame>> => ({
      ok: true,
      data: frameOf(),
    }),
  );
  const menuRead = vi.fn(
    (_inMatch: boolean, _onStoryboard?: boolean) => noMenu,
  );
  const storyboardButtons: StoryboardButton[] = [];
  const menuDispose = vi.fn();
  const matchDispose = vi.fn();
  const p1 = { up: true };
  const p2 = { buttons: { a: true } };
  const extraInputs: [object | null, object | null] = [null, null];
  const extraMenus: [typeof noMenu, typeof noMenu] = [
    { ...noMenu },
    { ...noMenu },
  ];
  const menuAudio = { play: vi.fn(), setVolumes: vi.fn(), stop: vi.fn() };
  const painter = { paint: vi.fn() };
  const lifebarPainter = {
    paint: vi.fn(async () => {}),
    load: vi.fn(async () => {}),
    paintLayer: vi.fn(),
  };
  const storyboardPainter = { paint: vi.fn(async () => {}) };
  const storyboardAudio = { play: vi.fn(), setVolumes: vi.fn(), stop: vi.fn() };
  const matchRenderer = {
    draw: vi.fn(async () => {}),
    prepare: vi.fn(),
    takeSprites: vi.fn(async () => {}),
    isPreparing: vi.fn(() => false),
    loadProgress: vi.fn(() => 1),
    end: vi.fn(),
  };
  const rendererOptions: MatchRendererOptions[] = [];
  const context = {
    clearRect: vi.fn(),
    fillRect: vi.fn(),
    fillText: vi.fn(),
  };
  const savedStore = {
    load: vi.fn((): CoreFile[] => []),
    save: vi.fn((_files: readonly SavedFile[]): string | null => null),
  };
  return {
    options: {
      manifestOptions: { fetchManifestSource: async () => manifestSource },
      stageManifestOptions: {
        fetchManifestSource: async () => stageManifestSource,
      },
      lifebarManifestOptions: { fetchManifestSource: async () => "[]" },
      fetchModeManifestSource: async () => "[]",
      fetchBytes: async (_filePath: string) => new Uint8Array(),
      mountFiles,
      missingFiles: vi.fn(async () => ({
        ok: true as const,
        data: { files: [] as string[] },
      })),
      characterName: vi.fn(async (def: string) => ({
        ok: true as const,
        name: def,
      })),
      loadStage: okLoadStage("Training Room"),
      startFlow: vi.fn(async (_request: FlowRequest) => ({
        ok: true as const,
        data: {} as Record<string, never>,
      })),
      frame,
      getContext: () => context as unknown as CanvasRenderingContext2D,
      createPainter: () => painter,
      createLifebarPainter: () => lifebarPainter,
      createStoryboardPainter: () => storyboardPainter,
      createStoryboardAudio: () => storyboardAudio,
      createMenuAudio: () => menuAudio,
      createMatchRenderer: (options: MatchRendererOptions) => {
        rendererOptions.push(options);
        return matchRenderer;
      },
      createMenuInput: () => ({
        read: menuRead,
        extra: extraMenus,
        storyboardButtons,
        dispose: menuDispose,
      }),
      createTickInputSource: () => ({
        read: () => [p1, p2] as never,
        extra: extraInputs as never,
        dispose: matchDispose,
      }),
      createSavedFileStore: () => savedStore,
      requestAnimationFrame,
      cancelAnimationFrame: vi.fn(),
    },
    mountFiles,
    savedStore,
    frame,
    rafCallbacks,
    menuRead,
    menuDispose,
    matchDispose,
    painter,
    lifebarPainter,
    storyboardPainter,
    storyboardAudio,
    menuAudio,
    matchRenderer,
    rendererOptions,
    context,
    p1,
    p2,
    extraInputs,
    extraMenus,
    storyboardButtons,
  };
}

/** Runs the animation frame the app asked for, and lets its async work finish. */
async function runFrame(
  f: ReturnType<typeof fakes>,
  timestamp: number,
): Promise<void> {
  const callback = f.rafCallbacks.shift();
  if (!callback) throw new Error("no animation frame was requested");
  callback(timestamp);
  await vi.waitFor(() => {
    expect(f.frame).toHaveBeenCalled();
  });
  for (let i = 0; i < 20; i++) await Promise.resolve();
}

describe("renderApp keeps the files the game writes", () => {
  const kept: CoreFile = {
    name: "save/records.json",
    bytes: new TextEncoder().encode("{}"),
  };

  it("mounts the kept files before starting the flow", async () => {
    const f = fakes();
    f.savedStore.load.mockReturnValue([kept]);

    await renderApp(document.createElement("div"), "0.1.0", f.options);

    expect(f.mountFiles).toHaveBeenCalledWith([kept]);
    const mountOrder = f.mountFiles.mock.invocationCallOrder.at(-1) ?? 0;
    const startOrder =
      vi.mocked(f.options.startFlow).mock.invocationCallOrder[0] ?? 0;
    expect(mountOrder).toBeLessThan(startOrder);
  });

  it("starts the game with a notice when a kept file is refused", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.savedStore.load.mockReturnValue([kept]);
    f.mountFiles.mockImplementation(async (files: readonly CoreFile[]) =>
      files.includes(kept)
        ? { ok: false as const, error: "bad name" }
        : { ok: true as const, data: {} as Record<string, never> },
    );

    const handle = await renderApp(root, "0.1.0", f.options);

    expect(handle).not.toBeNull();
    expect(f.options.startFlow).toHaveBeenCalled();
    expect(root.querySelector("main")?.textContent).toContain(
      "Saved best times could not be read: bad name",
    );
  });

  it("keeps the files a frame hands over, and says when the browser refuses one", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const saves = [{ name: "save/records.json", text: "{}" }];
    f.frame.mockResolvedValue({ ok: true, data: frameOf({ saves }) });
    f.savedStore.save.mockReturnValue("save/records.json: quota exceeded");

    await renderApp(root, "0.1.0", f.options);
    await runFrame(f, 0);

    expect(f.savedStore.save).toHaveBeenCalledWith(saves);
    expect(root.querySelector("main")?.textContent).toContain(
      "The best time could not be saved: save/records.json: quota exceeded",
    );
  });
});

describe("renderApp mounts the lifebars", () => {
  const manifest = JSON.stringify([
    { id: "default", files: ["fight.def", "fight.sff"] },
  ]);

  it("mounts the manifest's lifebar files before starting the flow", async () => {
    const f = fakes();
    f.options.lifebarManifestOptions = {
      fetchManifestSource: async () => manifest,
    };

    await renderApp(document.createElement("div"), "0.1.0", f.options);

    const names = f.mountFiles.mock.calls.flatMap((call) =>
      call[0].map((file) => file.name),
    );
    expect(names).toEqual(
      expect.arrayContaining([
        "lifebars/default/fight.def",
        "lifebars/default/fight.sff",
      ]),
    );
    const lastMount = f.mountFiles.mock.invocationCallOrder.at(-1) ?? 0;
    const start = vi.mocked(f.options.startFlow).mock.invocationCallOrder[0];
    expect(lastMount).toBeLessThan(start);
  });

  it("starts the game with the built-in bars and says so when the manifest is invalid", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.options.lifebarManifestOptions = {
      fetchManifestSource: async () => '[{"id":""}]',
    };

    await renderApp(root, "0.1.0", f.options);

    expect(f.options.startFlow).toHaveBeenCalled();
    expect(root.querySelector("main")?.textContent).toContain(
      "Could not load the lifebars:",
    );
  });

  it("starts the game and names the file when a lifebar file cannot be fetched", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.options.lifebarManifestOptions = {
      fetchManifestSource: async () => manifest,
    };
    f.options.fetchBytes = async (filePath: string) => {
      if (filePath.endsWith("fight.sff")) throw new Error("404 Not Found");
      return new Uint8Array();
    };

    await renderApp(root, "0.1.0", f.options);

    expect(f.options.startFlow).toHaveBeenCalled();
    const text = root.querySelector("main")?.textContent ?? "";
    expect(text).toContain("lifebars/default/fight.sff");
    expect(text).toContain("404 Not Found");
    expect(text).not.toContain("lifebars/default/fight.def");
  });

  it("keeps the saved-times notice beside the lifebar one", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.options.lifebarManifestOptions = {
      fetchManifestSource: async () => "{}",
    };
    f.savedStore.load.mockReturnValue([
      { name: "save/records.json", bytes: new Uint8Array() },
    ]);
    f.mountFiles.mockResolvedValue({ ok: false, error: "bad name" });

    await renderApp(root, "0.1.0", f.options);

    const text = root.querySelector("main")?.textContent ?? "";
    expect(text).toContain("Could not load the lifebars:");
    expect(text).toContain("Saved best times could not be read: bad name");
  });
});

describe("renderApp", () => {
  it("mounts a wuik-app-shell root frame with a toolbar showing the title and version", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", fakes().options);

    const shell = root.querySelector("wuik-app-shell");
    expect(shell).not.toBeNull();
    const toolbar = shell?.querySelector('[slot="toolbar"]');
    expect(toolbar?.tagName.toLowerCase()).toBe("wuik-toolbar");
    expect(toolbar?.textContent).toBe("OpenKakutou — v0.1.0");
  });

  it("mounts a locale switcher in the toolbar (backlog item 009)", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", fakes().options);

    const toolbar = root.querySelector('[slot="toolbar"]');
    expect(toolbar?.querySelector("wuik-locale-switcher")).not.toBeNull();
  });

  it("shows a clear message instead of a blank screen when the roster manifest fails to load", async () => {
    const root = document.createElement("div");
    const f = fakes();

    await renderApp(root, "0.1.0", {
      ...f.options,
      manifestOptions: {
        fetchManifestSource: async () => {
          throw new Error("network down");
        },
      },
    });

    expect(root.querySelector("main")?.textContent).toContain(
      "Could not load the character roster",
    );
    expect(f.options.startFlow).not.toHaveBeenCalled();
    expect(f.options.requestAnimationFrame).not.toHaveBeenCalled();
  });

  it("shows a clear message instead of a blank screen when the stage manifest fails to load", async () => {
    const root = document.createElement("div");
    const f = fakes();

    await renderApp(root, "0.1.0", {
      ...f.options,
      stageManifestOptions: {
        fetchManifestSource: async () => {
          throw new Error("network down");
        },
      },
    });

    expect(root.querySelector("main")?.textContent).toContain(
      "Could not load the stage list",
    );
    expect(f.options.startFlow).not.toHaveBeenCalled();
  });

  it("replaces previous content instead of appending on repeated renders", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", fakes().options);
    await renderApp(root, "0.2.0", fakes().options);

    expect(root.querySelectorAll("wuik-app-shell")).toHaveLength(1);
    expect(root.querySelector('[slot="toolbar"]')?.textContent).toBe(
      "OpenKakutou — v0.2.0",
    );
  });
});

describe("the page around the game", () => {
  it("shows the controls and the way to open one's own folder beside the canvas", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", fakes().options);

    expect(root.querySelector("main .app-help h2")?.textContent).toBe(
      "Controls",
    );
    expect(
      root.querySelector("main .app-folder wuik-file-drop-zone"),
    ).not.toBeNull();
  });

  it("says above the canvas, for a touch screen (CSS shows it there only), that a keyboard or a gamepad is needed", async () => {
    const root = document.createElement("div");

    await renderApp(root, "0.1.0", fakes().options);

    const note = root.querySelector("main > .app-touch-note") as HTMLElement;
    expect(note.textContent).toMatch(/keyboard or a gamepad/);
    const children = [...(root.querySelector("main")?.children ?? [])];
    expect(children.indexOf(note)).toBeLessThan(
      children.indexOf(root.querySelector("canvas") as HTMLElement),
    );
  });

  it("adds the characters, stages and lifebars of an opened folder to the game's own, and reads its files before the network", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const fetched: string[] = [];
    f.options.fetchBytes = async (filePath: string) => {
      fetched.push(filePath);
      return new Uint8Array();
    };
    const own = new Uint8Array([7]);
    const userContent = {
      characters: [
        {
          id: "kira",
          files: {
            def: "chars/kira/k.def",
            air: "chars/kira/k.air",
            cns: "chars/kira/k.cns",
            cmd: "",
          },
        },
      ],
      stages: [{ id: "dojo", files: { def: "stages/dojo.def" } }],
      lifebars: [],
      problems: [],
      read: async (path: string) => (path === "chars/kira/k.def" ? own : null),
    };

    await renderApp(root, "0.1.0", { ...f.options, userContent });

    const request = vi.mocked(f.options.startFlow).mock.calls[0]?.[0];
    expect(request?.characters.map((entry) => entry.id)).toEqual([
      "ryu",
      "ken",
      "kira",
    ]);
    expect(request?.stages.map((entry) => entry.id)).toEqual([
      "training-room",
      "dojo",
    ]);
    const mounted = f.mountFiles.mock.calls.flatMap((call) => call[0]);
    expect(
      mounted.find((file) => file.name === "chars/kira/k.def")?.bytes,
    ).toBe(own);
    expect(fetched).not.toContain("chars/kira/k.def");
    expect(root.querySelector(".folder-report")?.textContent).toContain(
      "1 character, 1 stage, 0 lifebars loaded",
    );
  });

  it("names what the core could not load of the opened folder, and still starts the game", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.options.characterName = vi.fn(async (def: string) =>
      def === "chars/bad/b.def"
        ? { ok: false as const, error: "no such animation" }
        : { ok: true as const, name: def },
    ) as unknown as typeof f.options.characterName;
    const userContent = {
      characters: [
        {
          id: "bad",
          files: {
            def: "chars/bad/b.def",
            air: "chars/bad/b.air",
            cns: "chars/bad/b.cns",
            cmd: "",
          },
        },
      ],
      stages: [],
      lifebars: [],
      problems: [{ name: "chars/empty", reason: "it holds no .def file" }],
      read: async () => new Uint8Array(),
    };

    await renderApp(root, "0.1.0", { ...f.options, userContent });

    const report = root.querySelector(".folder-report")?.textContent ?? "";
    expect(report).toContain("0 characters");
    expect(report).toContain("chars/bad: no such animation");
    expect(report).toContain("chars/empty: it holds no .def file");
    expect(f.options.startFlow).toHaveBeenCalled();
  });

  it("restarts the game with the folder a visitor opens", async () => {
    const root = document.createElement("div");
    const f = fakes();
    await renderApp(root, "0.1.0", f.options);
    const zone = root.querySelector("wuik-file-drop-zone") as HTMLElement;
    const def = "[Files]\nanim = k.air\ncns = k.cns\nsprite = k.sff\n";
    const names = ["k.def", "k.air", "k.cns", "k.sff"];
    const files = names.map(
      (name) => new File([name === "k.def" ? def : "x"], name),
    );

    zone.dispatchEvent(
      new CustomEvent("wuik-files-selected", {
        detail: { files, paths: names.map((name) => `kira/${name}`) },
        bubbles: true,
      }),
    );

    await vi.waitFor(() => {
      expect(vi.mocked(f.options.startFlow)).toHaveBeenCalledTimes(2);
    });
    const request = vi.mocked(f.options.startFlow).mock.calls[1]?.[0];
    expect(request?.characters.map((entry) => entry.id)).toContain("kira");
  });
});

describe("starting the game", () => {
  it("mounts every character's files and the stage's .def and sprite sheet into the core before the flow starts", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const startFlow = vi.fn(async (_request: FlowRequest) => {
      const mounted = f.mountFiles.mock.calls.flatMap((call) =>
        call[0].map((file) => file.name),
      );
      expect(mounted).toContain("roster/ryu/character.def");
      expect(mounted).toContain("roster/ken/character.sff");
      expect(mounted).toContain("stages/training-room/stage.def");
      expect(mounted).toContain("stages/training-room/arena.sff");
      return { ok: true as const, data: {} as Record<string, never> };
    });

    await renderApp(root, "0.1.0", {
      ...f.options,
      startFlow,
      loadStage: okLoadStage("Training Room", "arena.sff"),
    });

    expect(startFlow).toHaveBeenCalledTimes(1);
  });

  it("starts the flow with the roster and the stages, by core name, and the canvas size", async () => {
    const root = document.createElement("div");
    const f = fakes();

    await renderApp(root, "0.1.0", f.options);

    expect(f.options.startFlow).toHaveBeenCalledWith({
      characters: [
        { id: "ryu", files: { def: "roster/ryu/character.def" } },
        { id: "ken", files: { def: "roster/ken/character.def" } },
      ],
      stages: [
        {
          id: "training-room",
          files: { def: "stages/training-room/stage.def" },
        },
      ],
      viewWidth: 960,
      viewHeight: 720,
    });
    const canvas = root.querySelector("canvas");
    expect(canvas?.width).toBe(960);
    expect(canvas?.height).toBe(720);
  });

  it("leaves out of the flow a character that fails discovery", async () => {
    const root = document.createElement("div");
    const f = fakes();

    await renderApp(root, "0.1.0", {
      ...f.options,
      characterName: vi.fn(async (def: string) => {
        if (def.includes("ken")) return { ok: false as const, error: "broken" };
        return { ok: true as const, name: def };
      }),
    });

    const request = f.options.startFlow.mock.calls[0][0];
    expect(request.characters.map((c) => c.id)).toEqual(["ryu"]);
  });

  it("leaves out of the flow a stage that fails discovery", async () => {
    const root = document.createElement("div");
    const f = fakes();

    await renderApp(root, "0.1.0", {
      ...f.options,
      loadStage: vi.fn(async () => ({
        ok: false as const,
        error: "broken stage",
      })),
    });

    expect(f.options.startFlow.mock.calls[0][0].stages).toEqual([]);
  });

  it("shows the core's reason instead of a canvas when the flow cannot start", async () => {
    const root = document.createElement("div");
    const f = fakes();

    await renderApp(root, "0.1.0", {
      ...f.options,
      startFlow: vi.fn(async () => ({
        ok: false as const,
        error: "core refused",
      })),
    });

    expect(root.querySelector("main")?.textContent).toContain(
      "Could not start the game: core refused",
    );
    expect(root.querySelector("canvas")?.hidden).toBe(true);
    expect(f.options.requestAnimationFrame).not.toHaveBeenCalled();
  });

  it("shows a message instead of a canvas when the browser cannot draw on one", async () => {
    const root = document.createElement("div");
    const f = fakes();

    await renderApp(root, "0.1.0", { ...f.options, getContext: () => null });

    expect(root.querySelector("main")?.textContent).toContain(
      "cannot draw on a canvas",
    );
    expect(f.options.requestAnimationFrame).not.toHaveBeenCalled();
  });

  it("gives the match renderer the canvas size", async () => {
    const root = document.createElement("div");
    const f = fakes();

    await renderApp(root, "0.1.0", f.options);

    expect(f.rendererOptions[0].view).toEqual({ width: 960, height: 720 });
  });
});

describe("the frame loop", () => {
  it("shows the canvas and asks for a first animation frame once the flow runs", async () => {
    const root = document.createElement("div");
    const f = fakes();

    await renderApp(root, "0.1.0", f.options);

    expect(root.querySelector("canvas")?.hidden).toBe(false);
    expect(f.rafCallbacks).toHaveLength(1);
  });

  it("plays one core frame per animation frame, with the time since the previous one", async () => {
    const root = document.createElement("div");
    const f = fakes();
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);
    await runFrame(f, 1016.5);
    await runFrame(f, 1050);

    expect(f.frame.mock.calls.map((call) => call[0].elapsedMs)).toEqual([
      0, 16.5, 33.5,
    ]);
    expect(f.rafCallbacks).toHaveLength(1);
  });

  it("sends the menu presses and the held match inputs of the frame", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.menuRead.mockReturnValue({ ...noMenu, confirm: true });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.frame.mock.calls[0][0]).toEqual({
      menu: { ...noMenu, confirm: true },
      p1: f.p1,
      p2: f.p2,
      elapsedMs: 0,
    });
  });

  it("sends players 3 and 4's menu presses and held inputs only when they have any", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.extraMenus[0].confirm = true;
    f.extraInputs[1] = { left: true };
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    const sent = f.frame.mock.calls[0][0];
    expect(sent.menu3).toEqual({ ...noMenu, confirm: true });
    expect(sent.p4).toEqual({ left: true });
    expect("menu4" in sent).toBe(false);
    expect("p3" in sent).toBe(false);
  });

  it("sends the storyboard buttons pressed since the last frame, and none when there is none", async () => {
    const root = document.createElement("div");
    const f = fakes();
    await renderApp(root, "0.1.0", f.options);
    await runFrame(f, 1000);
    f.storyboardButtons.push("x", "s");
    await runFrame(f, 1016);

    expect("storyboardButtons" in f.frame.mock.calls[0][0]).toBe(false);
    expect(f.frame.mock.calls[1][0].storyboardButtons).toEqual(["x", "s"]);
  });

  it("clears the canvas and paints the draw list of the frame", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const title = frameOf({ screen: "title" });
    f.frame.mockResolvedValue({ ok: true, data: title });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.context.clearRect).toHaveBeenCalledWith(0, 0, 960, 720);
    expect(f.painter.paint).toHaveBeenCalledWith(f.context, title);
    expect(f.matchRenderer.draw).not.toHaveBeenCalled();
    expect(f.matchRenderer.end).toHaveBeenCalled();
  });

  it("plays the menu sounds the frame's cues name, from the pack it was drawn with", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const cues = [{ sound: "move", screen: "title" }];
    f.frame.mockResolvedValue({
      ok: true,
      data: frameOf({ cues, pack: "retro" }),
    });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.menuAudio.play).toHaveBeenCalledWith(cues, "retro");
  });

  it("gives the menu sounds the volumes of the settings the frame carries", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const audio = { master: 50, music: 60, effects: 70 };
    f.frame.mockResolvedValue({ ok: true, data: frameOf({ audio }) });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.menuAudio.setVolumes).toHaveBeenCalledWith(audio);
  });

  it("hands the match renderer the volumes of the frame", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const audio = { master: 50, music: 60, effects: 70 };
    const shown = { ...matchFrame(), audio };
    f.frame.mockResolvedValue({ ok: true, data: shown });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.matchRenderer.draw).toHaveBeenCalledWith(
      f.context,
      expect.objectContaining({ audio }),
    );
  });

  it("plays no menu sound for a frame that failed", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame.mockResolvedValue({ ok: false, error: "the match stopped" });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.menuAudio.play).not.toHaveBeenCalled();
  });

  it("draws the call the game makes itself over the match, in the built-in font once the core has given it", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const font = {
      width: 6,
      height: 7,
      glyphs: { R: [30, 17, 17, 30, 20, 18, 17] },
    };
    f.frame.mockResolvedValue({
      ok: true,
      data: { ...matchFrame(), banner: "R" },
    });
    await renderApp(root, "0.1.0", {
      ...f.options,
      pixelFont: vi.fn(async () => font),
    });
    await vi.waitFor(() => {
      expect(pixelFont()).toEqual(font);
    });

    await runFrame(f, 1000);

    // Each lit pixel of the glyph is a rectangle of one font pixel: 3 view
    // pixels of the 320-wide view, 9 canvas pixels of the 960-wide one.
    const rects = f.context.fillRect.mock.calls;
    expect(rects.length).toBeGreaterThan(0);
    expect(rects.at(-1)?.[2]).toBe(9);
    setPixelFont(null);
  });

  it("holds the match and shows nothing of it while the stage's sprites are decoded in slices", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const loading = frameOf({
      ...matchFrame(),
      match: matchOf({ loading: 3 }),
    });
    const loaded = matchFrame();
    f.frame
      .mockResolvedValueOnce({ ok: true, data: loading })
      .mockResolvedValue({ ok: true, data: loaded });
    const matchLoad = vi
      .fn()
      .mockResolvedValueOnce({ ok: true, data: 2 })
      .mockResolvedValueOnce({ ok: true, data: 0 });
    await renderApp(root, "0.1.0", { ...f.options, matchLoad });

    await runFrame(f, 1000);
    expect(f.matchRenderer.draw).not.toHaveBeenCalled();
    // The match's files load meanwhile.
    expect(f.matchRenderer.prepare).toHaveBeenCalledWith(
      expect.objectContaining({ match: loading.match }),
    );
    expect(matchLoad).not.toHaveBeenCalled();

    // Two animation frames decode the slices; no frame is sent to the core.
    for (const timestamp of [1016, 1032]) {
      f.rafCallbacks.shift()?.(timestamp);
      await vi.waitFor(() => {
        expect(f.rafCallbacks.length).toBe(1);
      });
    }
    expect(matchLoad).toHaveBeenCalledTimes(2);
    expect(f.frame).toHaveBeenCalledTimes(1);
    // Each slice's sprites go to the painter at once, not all after the last.
    expect(f.matchRenderer.takeSprites).toHaveBeenCalledTimes(2);

    // The page shows the loading bar meanwhile: empty when the decoding
    // starts, a third full after the first slice (2 of 3 sprites left); the
    // match itself replaces it after the last.
    const filled = f.context.fillRect.mock.calls
      .filter((call) => call[3] === LOADING_BAR.height)
      .filter((_call, index) => index % 2 === 1)
      .map((call) => call[2]);
    expect(filled).toHaveLength(2);
    expect(filled[0]).toBe(0);
    expect(filled[1]).toBeCloseTo(LOADING_BAR.width / 3);
    expect(f.context.fillText).toHaveBeenCalledWith(
      "Loading the match",
      expect.any(Number),
      expect.any(Number),
    );

    // The frame that was held is shown once loaded: its sounds are not lost.
    expect(f.matchRenderer.draw).toHaveBeenCalledTimes(1);
    expect(f.matchRenderer.draw).toHaveBeenCalledWith(
      expect.anything(),
      expect.objectContaining({ match: loading.match }),
    );

    // The match goes on: the next frame is sent, with no time elapsed for the hold.
    await runFrame(f, 1048);
    expect(f.frame).toHaveBeenCalledTimes(2);
    expect(f.frame.mock.calls[1]?.[0]).toMatchObject({ elapsedMs: 0 });
    expect(f.matchRenderer.draw).toHaveBeenCalledTimes(2);
  });

  it("moves the loading bar with the 3D model's reading once the sprites are decoded", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame
      .mockResolvedValueOnce({
        ok: true,
        data: frameOf({ ...matchFrame(), match: matchOf({ loading: 1 }) }),
      })
      .mockResolvedValue({ ok: true, data: matchFrame() });
    const matchLoad = vi.fn().mockResolvedValue({ ok: true, data: 0 });
    f.matchRenderer.isPreparing
      .mockReturnValueOnce(true)
      .mockReturnValueOnce(true)
      .mockReturnValue(false);
    f.matchRenderer.loadProgress.mockReturnValueOnce(0.25);
    await renderApp(root, "0.1.0", { ...f.options, matchLoad });
    await runFrame(f, 1000);

    f.rafCallbacks.shift()?.(1016);
    await vi.waitFor(() => {
      expect(f.rafCallbacks.length).toBe(1);
    });

    const filled = f.context.fillRect.mock.calls
      .filter((call) => call[3] === LOADING_BAR.height)
      .filter((_call, index) => index % 2 === 1)
      .map((call) => call[2]);
    // Half of the bar is the sprites, done; a quarter of the other half is read.
    expect(filled.at(-1)).toBeCloseTo(LOADING_BAR.width * 0.625);
  });

  it("holds a new match while its files load, with the bar moving, and shows it when they are in", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame.mockResolvedValue({ ok: true, data: matchFrame() });
    const matchLoad = vi.fn().mockResolvedValue({ ok: true, data: 0 });
    f.matchRenderer.isPreparing
      .mockReturnValueOnce(true) // after the first frame is shown
      .mockReturnValueOnce(true) // a slice later, loading still
      .mockReturnValueOnce(true)
      .mockReturnValue(false);
    f.matchRenderer.loadProgress.mockReturnValue(0.5);
    await renderApp(root, "0.1.0", { ...f.options, matchLoad });

    await runFrame(f, 1000);
    expect(f.frame).toHaveBeenCalledTimes(1);

    // The next animation frame loads, it does not play the match.
    f.rafCallbacks.shift()?.(1016);
    await vi.waitFor(() => {
      expect(f.rafCallbacks.length).toBe(1);
    });
    expect(f.frame).toHaveBeenCalledTimes(1);
    const filled = f.context.fillRect.mock.calls
      .filter((call) => call[3] === LOADING_BAR.height)
      .filter((_call, index) => index % 2 === 1)
      .map((call) => call[2]);
    expect(filled.at(-1)).toBeCloseTo(LOADING_BAR.width * 0.75);

    // Once the files are in, the held frame is shown again and the match plays.
    f.rafCallbacks.shift()?.(1032);
    await vi.waitFor(() => {
      expect(f.matchRenderer.draw).toHaveBeenCalledTimes(2);
    });
    await runFrame(f, 1048);
    expect(f.frame).toHaveBeenCalledTimes(2);
  });

  it("does not hold a match already on show when an animated layer names a sprite not decoded yet", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const shown = matchFrame();
    const named = frameOf({
      ...matchFrame(),
      match: matchOf({ loading: 1, tick: 1 }),
    });
    f.frame
      .mockResolvedValueOnce({ ok: true, data: shown })
      .mockResolvedValueOnce({ ok: true, data: named })
      .mockResolvedValue({ ok: true, data: matchFrame() });
    const matchLoad = vi.fn().mockResolvedValue({ ok: true, data: 0 });
    await renderApp(root, "0.1.0", { ...f.options, matchLoad });

    await runFrame(f, 1000);
    expect(f.matchRenderer.draw).toHaveBeenCalledTimes(1);

    // The frame that names the sprite is shown at once, after the sprite is decoded: its sounds are played, no animation frame passes without a tick and the time it took to decode is the match's.
    await runFrame(f, 1016);
    expect(matchLoad).toHaveBeenCalledTimes(1);
    expect(f.matchRenderer.draw).toHaveBeenCalledTimes(2);
    expect(f.matchRenderer.draw).toHaveBeenLastCalledWith(
      expect.anything(),
      expect.objectContaining({ match: named.match }),
    );
    await runFrame(f, 1032);
    expect(f.frame.mock.calls[2]?.[0]).toMatchObject({ elapsedMs: 16 });
  });

  it("draws the match under the draw list when the frame carries one", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const paused = matchFrame("pause");
    f.frame.mockResolvedValue({ ok: true, data: paused });
    const order: string[] = [];
    f.matchRenderer.draw.mockImplementation(async () => {
      order.push("match");
    });
    f.painter.paint.mockImplementation(() => {
      order.push("list");
    });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.matchRenderer.draw).toHaveBeenCalledWith(f.context, {
      match: paused.match,
      defs: paused.defs,
      audio: paused.audio,
      lifebarShown: false,
    });
    expect(order).toEqual(["match", "list"]);
  });

  it("loads the lifebar before the match is drawn, has the match paint its layers, and draws the screens over it", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const lifebar = lifebarOf();
    const paused = { ...matchFrame("pause"), lifebar };
    f.frame.mockResolvedValue({ ok: true, data: paused });
    const order: string[] = [];
    f.matchRenderer.draw.mockImplementation(async () => {
      order.push("match");
    });
    f.lifebarPainter.load.mockImplementation(async () => {
      order.push("load");
    });
    f.painter.paint.mockImplementation(() => {
      order.push("list");
    });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(order).toEqual(["load", "match", "list"]);
    const call = f.matchRenderer.draw.mock.calls[0] as unknown as [
      unknown,
      {
        lifebarShown: boolean;
        paintLifebar: (target: unknown, layer: number) => void;
      },
    ];
    expect(call[1].lifebarShown).toBe(true);
    call[1].paintLifebar(f.context, 1);
    expect(f.lifebarPainter.paintLayer).toHaveBeenCalledWith(
      f.context,
      lifebar,
      1,
    );
    expect(f.lifebarPainter.load).toHaveBeenCalledWith(
      lifebar,
      "1|roster/ryu/character.def|roster/ken/character.def|stages/training-room/stage.def",
    );
    expect(f.lifebarPainter.paint).not.toHaveBeenCalled();
  });

  it("draws the appearance sample's lifebar over the screen, when no match is shown", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame.mockResolvedValue({
      ok: true,
      data: frameOf({ screen: "appearance", lifebar: lifebarOf() }),
    });
    const order: string[] = [];
    f.painter.paint.mockImplementation(() => {
      order.push("list");
    });
    f.lifebarPainter.paint.mockImplementation(async () => {
      order.push("lifebar");
    });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(order).toEqual(["list", "lifebar"]);
  });

  it("paints no lifebar when the frame carries none, and tells the match renderer to keep the web's bars", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame.mockResolvedValue({ ok: true, data: matchFrame("match") });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.lifebarPainter.paint).not.toHaveBeenCalled();
    expect(f.lifebarPainter.load).not.toHaveBeenCalled();
    expect(f.matchRenderer.draw).toHaveBeenCalledWith(
      f.context,
      expect.objectContaining({ lifebarShown: false }),
    );
  });

  it("paints the storyboard of the frame instead of the screens' draw list, and hands its commands to the storyboard audio", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const storyboard = {
      id: 1,
      width: 320,
      height: 240,
      ops: [[0, 0, 0, 320, 240, 1, 2, 3, 1]],
      music: [],
      sounds: [],
    };
    f.frame.mockResolvedValue({
      ok: true,
      data: frameOf({ screen: "storyboard", storyboard }),
    });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.storyboardPainter.paint).toHaveBeenCalledWith(
      f.context,
      storyboard,
    );
    expect(f.painter.paint).not.toHaveBeenCalled();
    expect(f.matchRenderer.end).toHaveBeenCalled();
    expect(f.storyboardAudio.play).toHaveBeenCalledWith(storyboard, false);
  });

  it("carries the last commands of a storyboard that ended to its audio without painting it on the next screen", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const left = {
      id: 1,
      width: 320,
      height: 240,
      ops: [],
      music: [{ kind: "stop" as const }],
      sounds: [],
    };
    f.frame.mockResolvedValue({
      ok: true,
      data: frameOf({ screen: "title", storyboard: left }),
    });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.storyboardAudio.play).toHaveBeenCalledWith(left, false);
    expect(f.storyboardPainter.paint).not.toHaveBeenCalled();
    expect(f.painter.paint).toHaveBeenCalled();
  });

  it("tells the storyboard audio a match is shown, and gives it the settings' volumes", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame.mockResolvedValue({ ok: true, data: matchFrame("match") });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(f.storyboardAudio.play).toHaveBeenCalledWith(null, true);
    expect(f.storyboardAudio.setVolumes).toHaveBeenCalledWith({
      master: 100,
      music: 100,
      effects: 100,
    });
  });

  it("keeps the match renderer alive over the screens the core still draws the match under, and ends it when the match is gone", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame
      .mockResolvedValueOnce({ ok: true, data: matchFrame("match") })
      .mockResolvedValueOnce({ ok: true, data: matchFrame("pause") })
      .mockResolvedValueOnce({ ok: true, data: matchFrame("options") })
      .mockResolvedValueOnce({ ok: true, data: matchFrame("results") })
      .mockResolvedValueOnce({ ok: true, data: frameOf({ screen: "title" }) });
    await renderApp(root, "0.1.0", f.options);

    for (let i = 0; i < 4; i++) await runFrame(f, 1000 + 16 * i);
    expect(f.matchRenderer.draw).toHaveBeenCalledTimes(4);
    expect(f.matchRenderer.end).not.toHaveBeenCalled();

    await runFrame(f, 1100);
    expect(f.matchRenderer.end).toHaveBeenCalledTimes(1);
  });

  it("reads only Escape and Start as menu inputs while the match has no screen over it", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame
      .mockResolvedValueOnce({ ok: true, data: frameOf() })
      .mockResolvedValueOnce({ ok: true, data: matchFrame("match") })
      .mockResolvedValueOnce({ ok: true, data: matchFrame("pause") });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);
    await runFrame(f, 1016);
    await runFrame(f, 1033);
    await runFrame(f, 1050);

    expect(f.menuRead.mock.calls.map((call) => call[0])).toEqual([
      false,
      false,
      true,
      false,
    ]);
  });

  it("tells the menu input whether the last frame was a storyboard", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame
      .mockResolvedValueOnce({ ok: true, data: frameOf({ screen: "title" }) })
      .mockResolvedValueOnce({
        ok: true,
        data: frameOf({ screen: "storyboard" }),
      })
      .mockResolvedValueOnce({ ok: true, data: frameOf({ screen: "versus" }) });
    await renderApp(root, "0.1.0", f.options);

    for (let i = 0; i < 4; i++) await runFrame(f, 1000 + 16 * i);

    expect(f.menuRead.mock.calls.map((call) => call[1])).toEqual([
      false,
      false,
      true,
      false,
    ]);
  });

  it("shows the core's reason and stops when a frame fails", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame.mockResolvedValue({ ok: false, error: "the match stopped" });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(root.querySelector("main")?.textContent).toContain(
      "The game stopped: the match stopped",
    );
    expect(f.rafCallbacks).toHaveLength(0);
    expect(f.menuDispose).toHaveBeenCalled();
    expect(f.matchDispose).toHaveBeenCalled();
    expect(f.matchRenderer.end).toHaveBeenCalled();
  });

  it("shows the reason and stops when drawing a frame throws", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.painter.paint.mockImplementation(() => {
      throw new Error("canvas lost");
    });
    await renderApp(root, "0.1.0", f.options);

    await runFrame(f, 1000);

    expect(root.querySelector("main")?.textContent).toContain(
      "The game stopped: canvas lost",
    );
    expect(f.rafCallbacks).toHaveLength(0);
  });

  it("shows the match renderer's failure and stops", async () => {
    const root = document.createElement("div");
    const f = fakes();
    await renderApp(root, "0.1.0", f.options);

    f.rendererOptions[0].onError("Could not draw the match: no def");

    expect(root.querySelector("main")?.textContent).toContain(
      "The game stopped: Could not draw the match: no def",
    );
    expect(f.options.cancelAnimationFrame).toHaveBeenCalledWith(1);
  });

  it("stops asking for frames and releases the inputs when stopped, once", async () => {
    const root = document.createElement("div");
    const f = fakes();
    const app = await renderApp(root, "0.1.0", f.options);

    app.stop();
    app.stop();

    expect(f.options.cancelAnimationFrame).toHaveBeenCalledTimes(1);
    expect(f.menuDispose).toHaveBeenCalledTimes(1);
    expect(f.matchDispose).toHaveBeenCalledTimes(1);
    expect(f.menuAudio.stop).toHaveBeenCalledTimes(1);
    expect(f.storyboardAudio.stop).toHaveBeenCalledTimes(1);
  });

  it("stops the previous app's loop when it renders again on the same root", async () => {
    const root = document.createElement("div");
    const first = fakes();
    await renderApp(root, "0.1.0", first.options);

    await renderApp(root, "0.2.0", fakes().options);

    expect(first.menuDispose).toHaveBeenCalledTimes(1);
  });
});

describe("the common hit sparks and sounds", () => {
  it("are mounted into the core before the flow starts", async () => {
    const f = fakes();
    const startFlow = vi.fn(async (_request: FlowRequest) => {
      const mounted = f.mountFiles.mock.calls.flatMap((call) =>
        call[0].map((file) => file.name),
      );
      expect(mounted).toContain("common/fightfx.air");
      expect(mounted).toContain("common/fightfx.sff");
      expect(mounted).toContain("common/common.snd");
      return { ok: true as const, data: {} as Record<string, never> };
    });

    await renderApp(document.createElement("div"), "0.1.0", {
      ...f.options,
      startFlow,
    });

    expect(startFlow).toHaveBeenCalledTimes(1);
  });
});

describe("the modes a site adds", () => {
  it("are mounted into the core before the flow starts", async () => {
    const f = fakes();
    f.options.fetchModeManifestSource = async () =>
      JSON.stringify(["quickmatch.jsonc"]);
    const startFlow = vi.fn(async (_request: FlowRequest) => {
      const mounted = f.mountFiles.mock.calls.flatMap((call) =>
        call[0].map((file) => file.name),
      );
      expect(mounted).toContain("modes/quickmatch.jsonc");
      return { ok: true as const, data: {} as Record<string, never> };
    });

    await renderApp(document.createElement("div"), "0.1.0", {
      ...f.options,
      startFlow,
    });

    expect(startFlow).toHaveBeenCalledTimes(1);
  });
});

describe("the screen the core shows", () => {
  it("is named on the canvas after each frame, for whoever drives the page", async () => {
    const root = document.createElement("div");
    const f = fakes();
    f.frame.mockResolvedValue({
      ok: true,
      data: frameOf({ screen: "characterSelect" }),
    });

    await renderApp(root, "0.1.0", f.options);
    await runFrame(f, 16);

    expect(root.querySelector("canvas")?.dataset.screen).toBe(
      "characterSelect",
    );
  });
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

    await renderApp(root, "0.1.0", fakes().options);

    const switcher = root.querySelector("wuik-locale-switcher");
    await instance.changeLanguage("fr");
    await vi.waitFor(() => {
      expect(switcher?.getAttribute("label")).toBe("Langue");
    });

    // The toolbar's brand title/version stay untranslated proper nouns.
    expect(root.querySelector('[slot="toolbar"]')?.textContent).toBe(
      "OpenKakutou — v0.1.0",
    );
  });
});
