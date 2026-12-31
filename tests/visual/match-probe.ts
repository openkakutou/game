import { execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, readdirSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { type Page, expect } from "@playwright/test";
import { followingClock } from "../framecheck/animation-clock";
import { type Answer, missingFilesProblem } from "../framecheck/missing-files";

/**
 * Plays one of the two matches of `native/internal/framecheck` in the page, as
 * the page plays a replay (the main menu's Replays), and counts what the page
 * sends to WebGL while it does (backlog item 207). The page runs on its own
 * animation frames, not on the clock: the probe gives it one at a time, one
 * tick of the core later than the last, and waits until the page has drawn it
 * and asked for the next. The same frames come in the same order on every
 * machine, and it fails when a frame did not tick the core exactly once.
 *
 * The "live" mode is the one exception: once the match has started the page is
 * left to the browser's own animation frames, and the probe only notes when
 * each one came (decision 212).
 *
 * It fails when the page asked for a file the server did not have: a match
 * played without its 3D stage is not the match meant to be measured.
 */

/** The matches, the names of `framecheck.Specs`: writeMatchFiles fails when the Go program names others. */
export const MATCHES = ["brakk-brakk", "kakou-kage-hall3d"] as const;
export type MatchName = (typeof MATCHES)[number];

/** The faults a test puts in the page's drawing or in the core's memory. */
export type Fault = "draw" | "upload" | "texture" | "memory";

export interface Probed {
  /** Frames counted: those after the first round. */
  frames: number;
  draws: number;
  drawsPeak: number;
  /** Bytes sent to buffers. */
  buffer: number;
  bufferPeak: number;
  /** Whole textures sent, then the parts of textures, with their bytes. */
  uploads: number;
  uploadBytes: number;
  partials: number;
  partialBytes: number;
  /** At the end of each round: the textures and the buffers alive, the Go heap in use and the linear memory of core.wasm, in bytes. */
  rounds: { textures: number; buffers: number; heap: number; memory: number }[];
  /** The time of each frame counted, in milliseconds, with the wait for the graphics card included, in the "timed" mode. */
  times: number[];
  /** Of each time above, what the wait for the graphics card took. */
  waits: number[];
  /** In the "live" mode, for each frame counted, the time since the page's previous animation frame, in milliseconds. */
  gaps: number[];
  /** The WebGL renderer the page drew with. */
  renderer: string;
}

/**
 * What the run measures: "counts" (what is sent to WebGL, draw calls not made), "timed" (each frame is timed, and
 * ends with the graphics card done) or "live" (the page runs on the browser's own animation frames).
 */
export type Mode = "counts" | "timed" | "live";

interface Options {
  replayName: string;
  replayText: string;
  seed: number;
  fault: Fault | null;
  rounds: number;
  mode: Mode;
  /** The source of `followingClock`, which the page cannot import. */
  clockSource: string;
}

interface ProbeApi {
  play(): Promise<Probed>;
  pump(frames: number): Promise<void>;
  /** Hands the page's animation frames to the browser's own clock, for the "live" mode. */
  release(): void;
  /** The WebGL renderer the page draws with, "" before it has a context. */
  renderer(): string;
}

declare global {
  interface Window {
    probe: ProbeApi;
  }
}

/** Runs in the page before anything else: it must hold everything it uses, so each part is built inside it. */
function installProbe(options: Options) {
  type Core = Window["OpenKakutouCore"] & {
    mount(name: string, bytes: Uint8Array): string;
    liveHeap(): number;
    frame(request: string): string;
  };
  type Played = {
    screen: string;
    match: { roundEnded: boolean; tick: number; round: number } | null;
  };

  /** What the page sends to WebGL, and the wrapped methods that count it. */
  function countWebGL() {
    const sent = {
      draws: 0,
      buffer: 0,
      uploads: 0,
      uploadBytes: 0,
      partials: 0,
      partialBytes: 0,
      made: 0,
      deleted: 0,
      buffersMade: 0,
      buffersDeleted: 0,
    };
    const contexts = new Set<WebGL2RenderingContext>();
    const proto = WebGL2RenderingContext.prototype;
    let drawAgain = false;

    const bytesOf = (data: unknown): number => {
      if (typeof data === "number") return data;
      if (ArrayBuffer.isView(data)) return data.byteLength;
      return 0;
    };
    const pixelBytes = (
      type: number,
      width: number,
      height: number,
    ): number => {
      const perPixel = type === WebGL2RenderingContext.FLOAT ? 16 : 4;
      return width * height * perPixel;
    };
    // The counts do not need the pixels: in the "counts" mode a draw call is counted and not made,
    // which a software WebGL (SwiftShader) would take most of a frame to do.
    const wrap = <K extends keyof WebGL2RenderingContext>(
      name: K,
      count: (self: WebGL2RenderingContext, args: unknown[]) => void,
      forward = true,
    ) => {
      const original = proto[name] as (...args: unknown[]) => unknown;
      Object.defineProperty(proto, name, {
        value(this: WebGL2RenderingContext, ...args: unknown[]) {
          contexts.add(this);
          count(this, args);
          if (!forward) return undefined;
          return original.apply(this, args);
        },
      });
    };
    const draw = (self: WebGL2RenderingContext) => {
      sent.draws++;
      if (options.fault === "draw" && drawAgain) {
        drawAgain = false;
        self.drawArrays(self.TRIANGLES, 0, 3);
      }
    };
    const drawn = options.mode !== "counts";
    wrap("drawArrays", draw, drawn);
    wrap("drawElements", draw, drawn);
    wrap("drawArraysInstanced", draw, drawn);
    wrap("drawElementsInstanced", draw, drawn);
    wrap("bufferData", (_self, args) => {
      sent.buffer += bytesOf(args[1]);
    });
    wrap("bufferSubData", (_self, args) => {
      sent.buffer += bytesOf(args[2]);
    });
    wrap("texImage2D", (_self, args) => {
      sent.uploads++;
      if (args.length >= 9) {
        sent.uploadBytes += pixelBytes(
          args[7] as number,
          args[3] as number,
          args[4] as number,
        );
        return;
      }
      const image = args[5] as { width: number; height: number };
      sent.uploadBytes += pixelBytes(0, image.width, image.height);
    });
    wrap("texSubImage2D", (_self, args) => {
      sent.partials++;
      sent.partialBytes += pixelBytes(
        args[7] as number,
        args[4] as number,
        args[5] as number,
      );
    });
    wrap("createTexture", () => {
      sent.made++;
    });
    wrap("deleteTexture", () => {
      sent.deleted++;
    });
    wrap("createBuffer", () => {
      sent.buffersMade++;
    });
    wrap("deleteBuffer", () => {
      sent.buffersDeleted++;
    });

    return {
      sent,
      firstContext: () => [...contexts][0],
      /** The next draw call is followed by one more. */
      drawOneMore: () => {
        drawAgain = true;
      },
      /**
       * Waits until the graphics card has done what was drawn. `gl.finish()` does not: in Chromium it is a
       * flush, that returns at once. Reading one pixel does wait for the result.
       */
      waitForCard: () => {
        const pixel = new Uint8Array(4);
        for (const gl of contexts) {
          gl.readPixels(0, 0, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, pixel);
        }
      },
      renderer: () => {
        const gl = [...contexts][0];
        if (gl === undefined) return "";
        const info = gl.getExtension("WEBGL_debug_renderer_info");
        if (info === null) return "";
        return String(gl.getParameter(info.UNMASKED_RENDERER_WEBGL));
      },
    };
  }

  /** The linear memory of core.wasm, once the core is instantiated. */
  function watchMemory() {
    let memory: WebAssembly.Memory | null = null;
    const instantiate = WebAssembly.instantiate.bind(WebAssembly) as (
      ...args: unknown[]
    ) => Promise<unknown>;
    WebAssembly.instantiate = (async (...args: unknown[]) => {
      const made = (await instantiate(...args)) as {
        instance?: WebAssembly.Instance;
      };
      const exported = made.instance?.exports.mem;
      if (exported instanceof WebAssembly.Memory && memory === null) {
        memory = exported;
      }
      return made;
    }) as typeof WebAssembly.instantiate;
    return {
      bytes: () => {
        if (memory === null) return 0;
        return memory.buffer.byteLength;
      },
    };
  }

  /**
   * Each frame the page runs must tick the core once: the core ticks as many
   * times as the time it is given holds its step. The first frames of a match,
   * before one has ticked once, are left out: the page gives the core no time
   * on the frame that follows the loading.
   */
  function countTicks() {
    let last: { tick: number; round: number } | null = null;
    let ticking = false;
    let frames = 0;
    const wrong: string[] = [];
    return {
      see(match: Played["match"]) {
        frames++;
        if (match === null) {
          last = null;
          return;
        }
        if (last !== null && last.round === match.round) {
          const ticked = match.tick - last.tick;
          if (ticked === 1) ticking = true;
          if (ticked !== 1 && ticking) {
            wrong.push(`${ticked} ticks in frame ${frames}`);
          }
        }
        last = { tick: match.tick, round: match.round };
      },
      problems: () => wrong,
    };
  }

  /** Where the match is: whether its frames are counted, the rounds played, and whether one ended on the last frame. */
  function watchMatch() {
    const ticks = countTicks();
    let counting = false;
    let rounds = 0;
    let roundOver = false;
    let snapshotDue = false;
    return {
      counting: () => counting,
      rounds: () => rounds,
      tickProblems: ticks.problems,
      /** Whether a round ended since the last call, which asks for a snapshot of the memory. */
      takeSnapshotDue: () => {
        const due = snapshotDue;
        snapshotDue = false;
        return due;
      },
      onFrame(reply: string) {
        const played = JSON.parse(reply) as Played;
        // An answer that is not a frame (the core's error) goes to the page as it is, which shows its message.
        if (typeof played.screen !== "string") return;
        ticks.see(played.match);
        const inMatch = played.screen === "match" && played.match !== null;
        let ended = false;
        if (inMatch && played.match !== null) ended = played.match.roundEnded;
        counting = inMatch && rounds >= 1;
        if (ended && !roundOver) {
          rounds++;
          snapshotDue = true;
        }
        roundOver = ended;
      },
    };
  }

  /** The faults a test puts in the page's drawing or in the core's memory, before each frame. */
  function makeFaults() {
    let leaked = 0;
    return (core: Core) => {
      const gl = webgl.firstContext();
      if (gl === undefined) return;
      if (options.fault === "draw") webgl.drawOneMore();
      if (options.fault === "upload") {
        const texture = gl.createTexture();
        gl.bindTexture(gl.TEXTURE_2D, texture);
        gl.texImage2D(
          gl.TEXTURE_2D,
          0,
          gl.RGBA,
          1,
          1,
          0,
          gl.RGBA,
          gl.UNSIGNED_BYTE,
          new Uint8Array(4),
        );
        gl.bindTexture(gl.TEXTURE_2D, null);
        gl.deleteTexture(texture);
      }
      if (options.fault === "texture") gl.createTexture();
      if (options.fault === "memory") {
        leaked++;
        core.mount(`leak/${leaked}`, new Uint8Array(1));
      }
    };
  }

  /** What each frame sent, added up over the frames counted, and the memory at the end of each round. */
  function makeRecorder() {
    const sent = webgl.sent;
    let mark = { ...sent };
    const total = {
      frames: 0,
      draws: 0,
      drawsPeak: 0,
      buffer: 0,
      bufferPeak: 0,
      uploads: 0,
      uploadBytes: 0,
      partials: 0,
      partialBytes: 0,
    };
    const atEnds: Probed["rounds"] = [];
    const times: number[] = [];
    const waits: number[] = [];
    const gaps: number[] = [];
    return {
      times,
      waits,
      gaps,
      total,
      atEnds,
      /** Closes the frame the page has drawn: what it sent. */
      closeFrame() {
        if (match.counting()) {
          const draws = sent.draws - mark.draws;
          const buffer = sent.buffer - mark.buffer;
          total.frames++;
          total.draws += draws;
          total.drawsPeak = Math.max(total.drawsPeak, draws);
          total.buffer += buffer;
          total.bufferPeak = Math.max(total.bufferPeak, buffer);
          total.uploads += sent.uploads - mark.uploads;
          total.uploadBytes += sent.uploadBytes - mark.uploadBytes;
          total.partials += sent.partials - mark.partials;
          total.partialBytes += sent.partialBytes - mark.partialBytes;
        }
        mark = { ...sent };
      },
      /**
       * At the end of a round, the memory. Asked between two frames, never inside one: it makes the Go
       * collector run twice, which no player's frame has.
       */
      snapshotIfDue(core: Core | null) {
        if (core === null || !match.takeSnapshotDue()) return;
        atEnds.push({
          textures: sent.made - sent.deleted,
          buffers: sent.buffersMade - sent.buffersDeleted,
          heap: core.liveHeap(),
          memory: memory.bytes(),
        });
      },
    };
  }

  /** The core the page loads, wrapped: the seed is the probe's, and each frame is closed, faulted and read. */
  function hookCore() {
    let core: Core | null = null;
    const putFault = makeFaults();
    Object.defineProperty(window, "OpenKakutouCore", {
      get: () => core,
      set: (value: Core) => {
        core = {
          ...value,
          startFlow: (request: string) =>
            value.startFlow(
              JSON.stringify({
                ...JSON.parse(request),
                randSeed: options.seed,
              }),
            ),
          frame: (request: string) => {
            recorder.closeFrame();
            if (core !== null) putFault(core);
            const reply = value.frame(request);
            match.onFrame(reply);
            return reply;
          },
        } as Core;
      },
    });
    return { current: () => core };
  }

  /**
   * The animation frames, which come from the probe, one at a time. A frame is
   * given 1000/60 ms after the last, rounded up to a multiple of 2^-20 so that
   * the sums are exact and the time never falls short of the core's step: the
   * core ticks once a frame, and the excess (under a microsecond a frame) would
   * make it tick twice after some seventeen million frames.
   */
  function makeFrames() {
    const queue: FrameRequestCallback[] = [];
    const browsersOwn = window.requestAnimationFrame.bind(window);
    let released = false;
    let lastStamp: number | null = null;
    let clock: ((stamp: number) => number) | null = null;
    let lastCall = performance.now();
    window.requestAnimationFrame = (callback) => {
      if (released) return browsersOwn(stamped(callback));
      return queue.push(callback);
    };
    window.cancelAnimationFrame = () => {};
    const step = Math.ceil((1000 / 60) * 2 ** 20) / 2 ** 20;
    let given = 0;

    /** The callback, noting when the browser called it: the gap to the previous animation frame, for the frames counted. */
    const stamped = (callback: FrameRequestCallback): FrameRequestCallback => {
      return (stamp) => {
        if (lastStamp !== null && match.counting()) {
          recorder.gaps.push(stamp - lastStamp);
        }
        lastStamp = stamp;
        lastCall = performance.now();
        let shown = stamp;
        if (clock !== null) shown = clock(stamp);
        callback(shown);
      };
    };
    const release = () => {
      released = true;
      // The page's clock goes on from the made-up one the pump gave it: the browser's stamps may be lower.
      const followingClockOf = new Function(`return ${options.clockSource}`)();
      clock = followingClockOf(1000 + given * step, step);
      lastCall = performance.now();
      for (const callback of queue.splice(0)) browsersOwn(stamped(callback));
    };

    /** Fails with the page's own message when it has stopped its loop: nothing more will be asked of the probe. */
    const failIfStopped = () => {
      const text = document.querySelector(".app-status")?.textContent ?? "";
      if (text.startsWith("The game stopped")) throw new Error(text);
    };

    const yieldToPage = () =>
      new Promise<void>((resolve) => {
        const channel = new MessageChannel();
        channel.port1.onmessage = () => resolve();
        channel.port2.postMessage(0);
      });
    const waitForFrameRequest = async () => {
      const deadline = performance.now() + 60_000;
      while (queue.length === 0) {
        failIfStopped();
        if (performance.now() > deadline) {
          throw new Error("the page asked for no animation frame within 60 s");
        }
        await yieldToPage();
      }
    };

    const pump = async (frames: number) => {
      for (let i = 0; i < frames; i++) {
        await waitForFrameRequest();
        given++;
        const timed = options.mode === "timed" && match.counting();
        const begin = performance.now();
        for (const callback of queue.splice(0)) callback(1000 + given * step);
        await waitForFrameRequest();
        if (timed) {
          const worked = performance.now();
          webgl.waitForCard();
          const done = performance.now();
          recorder.waits.push(done - worked);
          recorder.times.push(done - begin);
        }
        recorder.snapshotIfDue(core.current());
      }
    };
    /** Fails with the page's own message when it has stopped, else when no animation frame reached it for 30 s. */
    const checkAnimating = () => {
      failIfStopped();
      if (performance.now() - lastCall > 30_000) {
        throw new Error("no animation frame reached the page for 30 s");
      }
    };
    return { pump, release, checkAnimating };
  }

  const sleep = (ms: number) =>
    new Promise<void>((resolve) => setTimeout(resolve, ms));

  localStorage.setItem(
    `game-save:save/replays/${options.replayName}.replay`,
    options.replayText,
  );
  const webgl = countWebGL();
  const memory = watchMemory();
  const match = watchMatch();
  const recorder = makeRecorder();
  const core = hookCore();
  const frames = makeFrames();

  window.probe = {
    pump: frames.pump,
    release: frames.release,
    renderer: webgl.renderer,
    async play() {
      if (options.mode === "live") {
        frames.release();
        while (match.rounds() < options.rounds) {
          await sleep(100);
          frames.checkAnimating();
        }
      } else {
        while (match.rounds() < options.rounds) await frames.pump(1);
        const wrong = match.tickProblems();
        if (wrong.length > 0) {
          throw new Error(
            `${wrong.length} frames did not tick the core once: ${wrong.join(", ")}`,
          );
        }
      }
      recorder.closeFrame();
      return {
        ...recorder.total,
        rounds: recorder.atEnds,
        times: recorder.times,
        waits: recorder.waits,
        gaps: recorder.gaps,
        renderer: webgl.renderer(),
      };
    },
  };
}

/** The files `framecheck-files` wrote, and the replays in them. */
export interface MatchFiles {
  dir: string;
  replays: Record<MatchName, string>;
}

const nativeDir = path.join(import.meta.dirname, "..", "..", "native");

/** Writes the content and the replays of the matches (the Go program), `rounds` rounds each. */
export function writeMatchFiles(rounds: number): MatchFiles {
  const dir = mkdtempSync(path.join(tmpdir(), "framecheck-"));
  execFileSync(
    "go",
    ["run", "./cmd/framecheck-files", "-out", dir, "-rounds", String(rounds)],
    { cwd: nativeDir, stdio: "pipe", timeout: 300_000 },
  );
  const written = readFileSync(path.join(dir, "matches.txt"), "utf-8")
    .split("\n")
    .filter((name) => name !== "");
  if (written.join(" ") !== MATCHES.join(" ")) {
    throw new Error(
      `framecheck-files wrote the matches [${written.join(", ")}], MATCHES holds [${MATCHES.join(", ")}]: change MATCHES to the names of framecheck.Specs`,
    );
  }
  const replays = {} as Record<MatchName, string>;
  for (const name of MATCHES) {
    replays[name] = readFileSync(path.join(dir, `${name}.replay`), "utf-8");
  }
  return { dir, replays };
}

/** Throws when renderer is no graphics card: the answer is the one of `framecheck-report -renderer`, which holds the list of software renderers. */
export function checkRenderer(renderer: string): void {
  try {
    execFileSync(
      "go",
      ["run", "./cmd/framecheck-report", "-renderer", renderer],
      { cwd: nativeDir, stdio: "pipe", timeout: 300_000 },
    );
  } catch (error) {
    throw new Error(String((error as { stderr: Buffer }).stderr).trim());
  }
}

function listFiles(root: string, folder = ""): string[] {
  const names: string[] = [];
  for (const entry of readdirSync(path.join(root, folder), {
    withFileTypes: true,
  })) {
    const name = path.posix.join(folder, entry.name);
    if (entry.isDirectory()) names.push(...listFiles(root, name));
    else names.push(name);
  }
  return names;
}

/** The menus' keys to the replays: the title, then Replays, which is the second entry from the end of the main menu (the page has no Quit). */
const TO_REPLAYS = ["Enter", "ArrowUp", "ArrowUp", "Enter"];

/** What the probe needs to start a match, and the rounds to play. */
export interface Setup {
  files: MatchFiles;
  name: MatchName;
  rounds: number;
  fault?: Fault;
  /** What the run measures; "counts" when not given. */
  mode?: Mode;
}

const SEED = 1;

/** What the server answered to each request of each page opened by `openMatch`. */
const answered = new WeakMap<Page, Answer[]>();

/** Opens the page on the replay of the match, and mounts the files its characters and stage need. */
export async function openMatch(page: Page, setup: Setup): Promise<void> {
  const { files, name } = setup;
  const options: Options = {
    replayName: name,
    replayText: files.replays[name],
    seed: SEED,
    fault: setup.fault ?? null,
    rounds: setup.rounds,
    mode: setup.mode ?? "counts",
    clockSource: followingClock.toString(),
  };
  await page.addInitScript(installProbe, options);
  const names = listFiles(path.join(files.dir, "content"));
  const answers: Answer[] = [];
  answered.set(page, answers);
  page.on("response", (response) => {
    answers.push({ url: response.url(), status: response.status() });
  });
  // The page fetches the files of the match from the site, at the path the match's own files give them (the
  // 3D stage's model, the common files), not from the folder the others come from: the fixture site has none.
  const served = new Set(names);
  await page.route(
    (url) => served.has(url.pathname.replace(/^\//, "")),
    (route) => {
      const file = new URL(route.request().url()).pathname.replace(/^\//, "");
      return route.fulfill({ path: path.join(files.dir, "content", file) });
    },
  );
  await page.route("**/framecheck/**", (route) => {
    const url = new URL(route.request().url());
    const file = decodeURIComponent(url.pathname.split("/framecheck/")[1]);
    if (file === "list.json") return route.fulfill({ json: names });
    return route.fulfill({ path: path.join(files.dir, "content", file) });
  });
  await page.goto("/");
  await expect(page.locator("canvas.app-canvas")).toBeVisible({
    timeout: 60_000,
  });
  await page.evaluate(async () => {
    const wanted = (await (
      await fetch("/framecheck/list.json")
    ).json()) as string[];
    for (const file of wanted) {
      const bytes = new Uint8Array(
        await (await fetch(`/framecheck/${file}`)).arrayBuffer(),
      );
      const done = JSON.parse(window.OpenKakutouCore.mount(file, bytes));
      if (done.ok !== true) throw new Error(`mount ${file}: ${done.error}`);
    }
  });
  await page.evaluate(() => window.probe.pump(150));
  for (const key of TO_REPLAYS) {
    await page.keyboard.press(key);
    await page.evaluate(() => window.probe.pump(10));
  }
  await page.keyboard.press("Enter");
  await page.evaluate(() => window.probe.pump(10));
}

/** The WebGL renderer the page draws with. */
export async function rendererOf(page: Page): Promise<string> {
  return page.evaluate(() => window.probe.renderer());
}

/** Plays the match to the end of its last round and returns what it counted; fails when a file the page asked for was not found. */
export async function playMatch(page: Page): Promise<Probed> {
  const probed = await page.evaluate(() => window.probe.play());
  expect(missingFilesProblem(answered.get(page) ?? [])).toBe("");
  return probed;
}
