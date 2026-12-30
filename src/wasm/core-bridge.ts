import type { PixelFont } from "../rendering/pixel-font.ts";
// Bridge to the game core WASM module (`native/cmd/core-wasm`): loads
// `core-wasm_exec.js`, instantiates `core.wasm` and wraps the global
// `OpenKakutouCore` calls in typed, never-throwing functions. Injectable
// fetch, `Function`-executed glue, unawaited `go.run`.
// Every core call but `resolveSprites`, `packFile`, `packSound`, `portrait`, `dialoguePicture`, `lifebarFace`, `lifebarGlyph`, `storyboardSprite`, `storyboardGlyph`, `storyboardMusic`, `modelMesh`, `matchSprites` and `sceneSkin` returns a
// JSON string, either `{"ok":true,...}` or `{"ok":false,"error":{"reason"}}`;
// this bridge parses it and validates the frame, so what reaches the UI is
// always well formed.
import type {
  CoreResult,
  DrawOp,
  FighterSnapshot,
  FlowFrame,
  FlowMatch,
  FlowRequest,
  FrameRequest,
  LifebarFrame,
  MatchDefs,
  MatchSnapshot,
  MatchSprite,
  MenuCue,
  MeshPrimitive,
  ModelMesh,
  PackSource,
  RoundOutcome,
  SavedFile,
  SharedSoundFile,
  SoundCue,
  SoundGain,
  StoryboardFrame,
  StoryboardMusicCommand,
  StoryboardSoundCue,
} from "./core-types.ts";
import {
  LIFEBAR_OP,
  MAX_FIGHTERS,
  MESH_STRIDE,
  STORYBOARD_BLEND,
  STORYBOARD_OP,
  STORYBOARD_RECT_LENGTH,
  storyboardGlyphParts,
  storyboardSpriteParts,
} from "./core-types.ts";
import {
  type DecodeJob,
  type DecodePool,
  createDecodePool,
} from "./decode-pool.ts";
import { parseScene } from "./scene-parse.ts";
import type { StageModel, StageModelFrame } from "./stage-model-types.ts";
import type { StageResult, StageSummary } from "./stage-types.ts";
import type { CharacterResult, Sound, SpritePixelResult } from "./types.ts";

const DEFAULT_WASM_EXEC_URL = "./wasm/core-wasm_exec.js";
const DEFAULT_WASM_BINARY_URL = "./wasm/core.wasm";
const DEFAULT_DECODE_WASM_URL = "./wasm/decode.wasm";

/** The `Go` runtime instance `wasm_exec.js` (via `new globalThis.Go()`) produces. */
interface GoRuntime {
  importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

interface OpenKakutouCoreGlobal {
  mount(name: string, bytes: Uint8Array): string;
  startFlow(requestJSON: string): string;
  frame(requestJSON: string): string;
  packFile(
    source: number,
    path: string,
  ): { data: Uint8Array | null; error: string | null };
  packSound(
    screen: string,
    sound: string,
  ): { data: Uint8Array | null; error: string | null };
  portrait(character: number, large: boolean): RawSpritePixelResult;
  dialoguePicture(number: number): RawSpritePixelResult;
  lifebarFace(portrait: number): RawSpritePixelResult;
  modelMesh(sheet: number): {
    jointCount: number;
    primitives: RawMeshPrimitive[] | null;
    cartoon?: boolean;
    outline?: number;
    vertexShader?: string;
    fragmentShader?: string;
    error: string | null;
  };
  matchSprites(): RawMatchSprite[];
  takeStageJobs(): { jobs: Int32Array; sheet: Uint8Array } | null;
  pixelFont(): string;
  beginStageModel(name: string): { error?: string };
  stepStageModel(budgetMs: number): {
    error?: string;
    done?: boolean;
    progress?: number;
  };
  stageModel(): Record<string, unknown> | null;
  stageFrame(): Record<string, unknown> | null;
  requeueStageJobs(jobs: number[]): void;
  matchLoad(budgetMs: number): number;
  sceneSkin(): Float32Array;
  lifebarGlyph(
    font: number,
    bank: number,
    codepoint: number,
  ): RawSpritePixelResult;
  storyboardSprite(group: number, image: number): RawSpritePixelResult;
  storyboardGlyph(
    font: number,
    variant: number,
    codepoint: number,
  ): RawSpritePixelResult;
  storyboardSound(group: number, sample: number): string;
  storyboardMusic(path: string): {
    data: Uint8Array | null;
    error: string | null;
  };
  loadCharacter(def: string): string;
  soundData(def: string, group: number, sample: number): RawSoundData;
  sharedSound(
    file: SharedSoundFile,
    group: number,
    sample: number,
  ): RawSoundData;
  characterName(def: string): string;
  missingFiles(def: string): string;
  loadStage(def: string): string;
  readStageFile(name: string, bytes: Uint8Array): string;
  resolveSprites(
    sheet: string,
    refs: [number, number][],
  ): RawSpritePixelResult[] | null;
}

/** One sprite of `matchSprites` as the core returns it. */
interface RawMatchSprite {
  sheet: unknown;
  group: unknown;
  image: unknown;
  remapGroup: unknown;
  remapItem: unknown;
  width: unknown;
  height: unknown;
  pixels: unknown;
}

interface RawMeshPrimitive {
  vertices: unknown;
  indices: unknown;
  baseColor: unknown;
  texture?: unknown;
  texWidth?: unknown;
  texHeight?: unknown;
}

/** One `resolveSprites` result as the core returns it: exactly one of `pixels`/`error` is non-null. */
interface RawSpritePixelResult {
  pixels: Uint8Array | null;
  width: number;
  height: number;
  error: string | null;
}

export interface CoreWasmBridgeOptions {
  /** Fetches `core-wasm_exec.js`'s source text. Defaults to `fetch(DEFAULT_WASM_EXEC_URL)`. */
  fetchWasmExecSource?: () => Promise<string>;
  /** Fetches `core.wasm`'s raw bytes. Defaults to `fetch(DEFAULT_WASM_BINARY_URL)`. */
  fetchWasmBytes?: () => Promise<Uint8Array>;
  /** Makes the worker that decodes the stage's sprites off the main thread; none when it returns null. Defaults to a Web Worker on `decode.wasm`, none where there is no `Worker`. */
  createDecodePool?: () => DecodePool | null;
}

/** One file to mount into the core: a slash-separated name from the game root, and its bytes. */
export interface CoreFile {
  name: string;
  bytes: Uint8Array;
}

/**
 * A manifest file path as a name in the core's file system: slash-separated
 * from the game root, without the `./` or `/` a URL path may start with.
 */
export function coreName(filePath: string): string {
  return filePath.replace(/^(\.\/|\/)+/, "");
}

async function defaultFetchWasmExecSource(): Promise<string> {
  const response = await fetch(DEFAULT_WASM_EXEC_URL);
  if (!response.ok) {
    throw new Error(
      `failed to fetch ${DEFAULT_WASM_EXEC_URL}: ${response.status} ${response.statusText}`,
    );
  }
  return response.text();
}

async function defaultFetchWasmBytes(): Promise<Uint8Array> {
  const response = await fetch(DEFAULT_WASM_BINARY_URL);
  if (!response.ok) {
    throw new Error(
      `failed to fetch ${DEFAULT_WASM_BINARY_URL}: ${response.status} ${response.statusText}`,
    );
  }
  return new Uint8Array(await response.arrayBuffer());
}

function getGoConstructor(): new () => GoRuntime {
  return (globalThis as unknown as { Go: new () => GoRuntime }).Go;
}

function getCore(): OpenKakutouCoreGlobal {
  return (globalThis as unknown as { OpenKakutouCore: OpenKakutouCoreGlobal })
    .OpenKakutouCore;
}

// Memoized so repeated calls neither re-fetch nor re-instantiate the module;
// reset by `resetCoreBridgeForTests`.
let readyPromise: Promise<void> | null = null;

// The worker decoding stage sprites, and the sprites it has finished that the
// page has not taken (`matchSprites`).
let decodePool: DecodePool | null = null;
let decodedBySprites: MatchSprite[] = [];

// Names already mounted in this page's core: a file is mounted once per
// page, whatever the number of matches played.
const mountedNames = new Set<string>();

async function instantiateGoRuntime(
  options: CoreWasmBridgeOptions,
): Promise<void> {
  const fetchWasmExecSource =
    options.fetchWasmExecSource ?? defaultFetchWasmExecSource;
  const fetchWasmBytes = options.fetchWasmBytes ?? defaultFetchWasmBytes;

  const wasmExecSource = await fetchWasmExecSource();
  // wasm_exec.js assigns `globalThis.Go` itself, so running its source as a
  // function body works the same in a browser and under jsdom/Node.
  new Function(wasmExecSource)();

  const go = new (getGoConstructor())();
  const wasmBytes = await fetchWasmBytes();
  const { instance } = await WebAssembly.instantiate(
    wasmBytes as BufferSource,
    go.importObject,
  );

  // Not awaited: Go's main() registers OpenKakutouCore synchronously, then
  // blocks forever in select{}, so awaiting go.run would hang.
  go.run(instance);
  // The sprite decoder starts loading now, to be ready when a match needs it.
  decodePool = (options.createDecodePool ?? defaultDecodePool)();
}

/** The worker of `decode.wasm`, or none where the page has no Worker: matches then decode in the core, on the main thread. */
function defaultDecodePool(): DecodePool | null {
  if (typeof Worker === "undefined") return null;
  const base = globalThis.location?.href ?? "http://localhost/";
  try {
    return createDecodePool({
      createWorker: () =>
        new Worker(new URL("./decode-worker.ts", import.meta.url), {
          type: "module",
        }),
      execUrl: new URL(DEFAULT_WASM_EXEC_URL, base).href,
      wasmUrl: new URL(DEFAULT_DECODE_WASM_URL, base).href,
    });
  } catch {
    return null;
  }
}

function ensureGoRuntimeReady(options: CoreWasmBridgeOptions): Promise<void> {
  if (!readyPromise) {
    readyPromise = instantiateGoRuntime(options).catch((err: unknown) => {
      // Let a later call retry instead of keeping a rejected promise forever.
      readyPromise = null;
      throw err;
    });
  }
  return readyPromise;
}

/** Resets the memoized WASM instantiation and the mounted names. Test-only. */
export function resetCoreBridgeForTests(): void {
  readyPromise = null;
  decodePool?.dispose();
  decodePool = null;
  decodedBySprites = [];
  mountedNames.clear();
}

/** Converts a failed load (missing asset, version-mismatched binary) into a typed error, so this module never rejects. */
async function ensureGoRuntimeReadyOrError(
  options: CoreWasmBridgeOptions,
): Promise<{ ok: true } | { ok: false; error: string }> {
  try {
    await ensureGoRuntimeReady(options);
    return { ok: true };
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      ok: false,
      error: `game core WASM module failed to load: ${message}`,
    };
  }
}

/** Runs one core call and parses its reply to an object, or an error. Never throws. */
function callCore(
  callName: string,
  call: (core: OpenKakutouCoreGlobal) => string,
): CoreResult<Record<string, unknown>> {
  let reply: string;
  try {
    reply = call(getCore());
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core ${callName} failed: ${message}` };
  }
  let parsed: unknown;
  try {
    parsed = JSON.parse(reply);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      ok: false,
      error: `game core ${callName} returned malformed JSON: ${message}`,
    };
  }
  if (!isRecord(parsed)) {
    return { ok: false, error: `game core ${callName} returned no object` };
  }
  if (parsed.ok === true) return { ok: true, data: parsed };
  const failure = errorReason(parsed);
  if (failure === null) {
    return {
      ok: false,
      error: `game core ${callName} returned neither success nor an error reason`,
    };
  }
  return { ok: false, error: failure };
}

function errorReason(reply: Record<string, unknown>): string | null {
  if (reply.ok !== false) return null;
  if (!isRecord(reply.error)) return null;
  if (typeof reply.error.reason !== "string") return null;
  return reply.error.reason;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function isFiniteNumber(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value);
}

const ROUND_OUTCOMES: readonly string[] = [
  "none",
  "ko",
  "doubleKo",
  "timeout",
  "draw",
];

function isSide(value: unknown): value is 0 | 1 {
  return value === 0 || value === 1;
}

function isSlot(value: unknown): value is number {
  return (
    Number.isInteger(value) &&
    (value as number) >= 0 &&
    (value as number) < MAX_FIGHTERS
  );
}

function parseFighter(value: unknown, index: number): FighterSnapshot | string {
  if (!isRecord(value)) return `fighter ${index} is not an object`;
  const numbers = [
    "stateNo",
    "health",
    "power",
    "lifeMax",
    "powerMax",
  ] as const;
  for (const key of numbers) {
    if (!isFiniteNumber(value[key])) {
      return `fighter ${index} has no numeric ${key}`;
    }
  }
  if (!isSlot(value.slot) || value.side !== (value.slot as number) % 2) {
    return `fighter ${index} has no slot with its side`;
  }
  if (!isSlot(value.sheet)) {
    return `fighter ${index} has no sheet`;
  }
  if (typeof value.standby !== "boolean") {
    return `fighter ${index} has no standby flag`;
  }
  if ((value.health as number) < 0 || (value.power as number) < 0) {
    return `fighter ${index} has a negative health or power`;
  }
  if ((value.lifeMax as number) <= 0 || (value.powerMax as number) <= 0) {
    return `fighter ${index} has no positive lifeMax and powerMax`;
  }
  return value as unknown as FighterSnapshot;
}

const CUE_NUMBERS = [
  "id",
  "owner",
  "group",
  "sample",
  "channel",
  "priority",
  "freqMul",
  "plays",
  "loopStart",
  "loopEnd",
  "startPosition",
  "left",
  "right",
] as const;

function isSoundGain(value: unknown): value is SoundGain {
  return (
    Array.isArray(value) && value.length === 5 && value.every(isFiniteNumber)
  );
}

function parseCue(value: unknown): SoundCue | string {
  if (!isRecord(value)) return "a sound cue is not an object";
  if (!isSlot(value.slot)) return "a sound cue has no fighter slot";
  for (const key of CUE_NUMBERS) {
    if (!isFiniteNumber(value[key])) return `a sound cue has no numeric ${key}`;
  }
  for (const flag of [
    "common",
    "goFx",
    "stop",
    "lowPriority",
    "lifebar",
  ] as const) {
    if (typeof value[flag] !== "boolean") {
      return `a sound cue has no boolean ${flag}`;
    }
  }
  return value as unknown as SoundCue;
}

/** Validates a core reply as a `MatchSnapshot`; the whole snapshot is refused on any invalid field, never half-trusted. */
function parseSnapshot(
  reply: Record<string, unknown>,
): CoreResult<MatchSnapshot> {
  const counters = ["tick", "round", "timer"] as const;
  for (const key of counters) {
    if (!isFiniteNumber(reply[key])) {
      return { ok: false, error: `match snapshot has no numeric ${key}` };
    }
  }
  if (
    typeof reply.roundEnded !== "boolean" ||
    typeof reply.over !== "boolean"
  ) {
    return { ok: false, error: "match snapshot has no roundEnded/over flags" };
  }
  if (
    typeof reply.outcome !== "string" ||
    !ROUND_OUTCOMES.includes(reply.outcome)
  ) {
    return { ok: false, error: "match snapshot has an unknown outcome" };
  }
  for (const key of ["winner", "roundWinner"] as const) {
    if (reply[key] !== -1 && !isSide(reply[key])) {
      return { ok: false, error: `match snapshot has no ${key} of -1, 0 or 1` };
    }
  }
  const wins = reply.wins;
  if (
    !Array.isArray(wins) ||
    wins.length !== 2 ||
    !isFiniteNumber(wins[0]) ||
    !isFiniteNumber(wins[1])
  ) {
    return {
      ok: false,
      error: "match snapshot does not have exactly 2 numeric wins",
    };
  }
  if (
    !Array.isArray(reply.fighters) ||
    reply.fighters.length < 2 ||
    reply.fighters.length > MAX_FIGHTERS
  ) {
    return {
      ok: false,
      error: `match snapshot does not have 2 to ${MAX_FIGHTERS} fighters`,
    };
  }
  const fighters: FighterSnapshot[] = [];
  for (const [index, raw] of reply.fighters.entries()) {
    const fighter = parseFighter(raw, index);
    if (typeof fighter === "string") return { ok: false, error: fighter };
    fighters.push(fighter);
  }
  if (fighters[0]?.slot !== 0 || fighters[1]?.slot !== 1) {
    return {
      ok: false,
      error: "match snapshot does not start with the fighters of slots 0 and 1",
    };
  }
  if (!Array.isArray(reply.cues)) {
    return { ok: false, error: "match snapshot has no cues list" };
  }
  const cues: SoundCue[] = [];
  for (const raw of reply.cues) {
    const cue = parseCue(raw);
    if (typeof cue === "string") return { ok: false, error: cue };
    cues.push(cue);
  }
  const { soundGains } = reply;
  if (!Array.isArray(soundGains) || !soundGains.every(isSoundGain)) {
    return { ok: false, error: "match snapshot has no sound gains" };
  }
  const scene = parseScene(reply.scene);
  if (typeof scene === "string") return { ok: false, error: scene };
  return {
    ok: true,
    data: {
      tick: reply.tick as number,
      round: reply.round as number,
      timer: reply.timer as number,
      roundEnded: reply.roundEnded,
      outcome: reply.outcome as RoundOutcome,
      over: reply.over,
      winner: reply.winner as MatchSnapshot["winner"],
      roundWinner: reply.roundWinner as MatchSnapshot["roundWinner"],
      wins: [wins[0], wins[1]],
      fighters,
      cues,
      soundGains,
      scene,
    },
  };
}

const OP_LENGTHS = { 0: 10, 1: 15, 2: 12, 3: 15, 4: 14 } as const;

function isSource(value: unknown): value is PackSource {
  return value === 0 || value === 1;
}

function numbersAt(op: unknown[], from: number, to: number): boolean {
  for (let i = from; i <= to; i++) {
    if (!isFiniteNumber(op[i])) return false;
  }
  return true;
}

/** Reads one op (see `native/internal/core/flowframe.go` for the codes), or says what is wrong with it. */
function parseOp(raw: unknown, index: number): DrawOp | string {
  if (!Array.isArray(raw)) return `op ${index} is not a list`;
  const code: unknown = raw[0];
  if (code !== 0 && code !== 1 && code !== 2 && code !== 3 && code !== 4) {
    return `op ${index} has an unknown code`;
  }
  if (raw.length !== OP_LENGTHS[code]) {
    return `op ${index} does not have ${OP_LENGTHS[code]} fields`;
  }
  if (code === 0) {
    if (!numbersAt(raw, 1, 9)) return `op ${index} has a non-numeric field`;
    const [, x, y, w, h, r, g, b, a, radius] = raw as number[];
    return { kind: "rect", x, y, w, h, r, g, b, a, radius };
  }
  if (code === 1) {
    if (!numbersAt(raw, 1, 12)) return `op ${index} has a non-numeric field`;
    if (!isSource(raw[13]) || typeof raw[14] !== "string") {
      return `op ${index} has no source of 0 or 1 and file path`;
    }
    const [, x, y, w, h, r, g, b, a, u0, v0, u1, v1] = raw as number[];
    return {
      kind: "image",
      x,
      y,
      w,
      h,
      r,
      g,
      b,
      a,
      u0,
      v0,
      u1,
      v1,
      source: raw[13],
      path: raw[14],
    };
  }
  if (code === 2) {
    if (!numbersAt(raw, 1, 6) || !numbersAt(raw, 9, 11)) {
      return `op ${index} has a non-numeric field`;
    }
    if (!isSource(raw[7]) || typeof raw[8] !== "string") {
      return `op ${index} has no source of 0 or 1 and font path`;
    }
    const [, x, y, r, g, b, a] = raw as number[];
    return {
      kind: "text",
      x,
      y,
      r,
      g,
      b,
      a,
      source: raw[7],
      fontPath: raw[8],
      px: raw[9],
      first: raw[10],
      n: raw[11],
    };
  }
  if (!numbersAt(raw, 1, 13)) return `op ${index} has a non-numeric field`;
  const [, x, y, w, h, r, g, b, a, u0, v0, u1, v1, number] = raw as number[];
  if (code === 4) {
    return {
      kind: "picture",
      x,
      y,
      w,
      h,
      r,
      g,
      b,
      a,
      u0,
      v0,
      u1,
      v1,
      number,
    };
  }
  if (raw[14] !== 0 && raw[14] !== 1) {
    return `op ${index} is not told whether the portrait is large`;
  }
  return {
    kind: "portrait",
    x,
    y,
    w,
    h,
    r,
    g,
    b,
    a,
    u0,
    v0,
    u1,
    v1,
    character: number,
    large: raw[14] === 1,
  };
}

/** The numbers of fields a lifebar op may have, by code: a slanted sprite or glyph has two more, a turned sprite six more after them (see `LifebarOp`). */
const LIFEBAR_OP_LENGTHS: Readonly<Record<number, readonly number[]>> = {
  [LIFEBAR_OP.SPRITE]: [8, 10, 16],
  [LIFEBAR_OP.FACE]: [7],
  [LIFEBAR_OP.GLYPH]: [8, 10],
  [LIFEBAR_OP.TEXT]: [4],
  [LIFEBAR_OP.CLIP]: [5],
  [LIFEBAR_OP.NO_CLIP]: [1],
  [LIFEBAR_OP.TINT]: [10],
  [LIFEBAR_OP.NO_TINT]: [1],
  [LIFEBAR_OP.BLEND]: [4],
  [LIFEBAR_OP.NO_BLEND]: [1],
  [LIFEBAR_OP.SHIFT]: [8, 10, 16],
  [LIFEBAR_OP.FILL]: [9],
};

/** What is wrong with one lifebar op, or null when it is well formed. */
function lifebarOpFault(
  raw: unknown,
  index: number,
  textCount: number,
): string | null {
  if (!Array.isArray(raw)) return `lifebar op ${index} is not a list`;
  const lengths = LIFEBAR_OP_LENGTHS[raw[0]];
  if (lengths === undefined) return `lifebar op ${index} has an unknown code`;
  if (!lengths.includes(raw.length)) {
    return `lifebar op ${index} does not have ${lengths.join(" or ")} fields`;
  }
  if (!numbersAt(raw, 0, raw.length - 1)) {
    return `lifebar op ${index} has a non-numeric field`;
  }
  const isText = raw[0] === LIFEBAR_OP.TEXT;
  if (
    isText &&
    (!Number.isInteger(raw[1]) || raw[1] < 0 || raw[1] >= textCount)
  ) {
    return `lifebar op ${index} names a text the lifebar does not carry`;
  }
  return null;
}

/** A list of `size` finite numbers. */
function isRun(size: number): (run: unknown) => boolean {
  return (run) =>
    Array.isArray(run) && run.length === size && run.every(isFiniteNumber);
}

/** `[section, side, from, to]`: a section name then three numbers. */
function isOwnerRun(run: unknown): boolean {
  return (
    Array.isArray(run) &&
    run.length === 4 &&
    typeof run[0] === "string" &&
    run.slice(1).every(isFiniteNumber)
  );
}

function parseLifebar(raw: unknown): CoreResult<LifebarFrame | null> {
  if (raw === null) return { ok: true, data: null };
  if (!isRecord(raw))
    return { ok: false, error: "frame lifebar is not an object" };
  const { sheet, calls, faces, ops, texts, layers, owners } = raw;
  if (typeof sheet !== "string" || typeof calls !== "boolean") {
    return { ok: false, error: "frame lifebar has no sheet and calls flag" };
  }
  if (!Array.isArray(faces) || !faces.every(isFiniteNumber)) {
    return { ok: false, error: "frame lifebar faces are not numbers" };
  }
  if (!Array.isArray(layers) || !layers.every(isRun(3))) {
    return {
      ok: false,
      error: "frame lifebar layers are not [layer, from, to] runs",
    };
  }
  if (!Array.isArray(owners) || !owners.every(isOwnerRun)) {
    return {
      ok: false,
      error: "frame lifebar owners are not [section, side, from, to] runs",
    };
  }
  if (!Array.isArray(texts) || !texts.every((t) => typeof t === "string")) {
    return { ok: false, error: "frame lifebar texts are not strings" };
  }
  if (!Array.isArray(ops)) {
    return { ok: false, error: "frame lifebar has no ops list" };
  }
  for (const [index, op] of ops.entries()) {
    const fault = lifebarOpFault(op, index, texts.length);
    if (fault !== null) return { ok: false, error: fault };
  }
  return {
    ok: true,
    data: {
      sheet,
      calls,
      faces: faces as number[],
      layers: layers as [number, number, number][],
      owners: owners as [string, number, number, number][],
      ops: ops as number[][],
      texts: texts as string[],
    },
  };
}

/** What is wrong with one storyboard op, or null when it is well formed (see `native/internal/core/storyboard.go`). */
function storyboardOpFault(raw: unknown, index: number): string | null {
  if (!Array.isArray(raw)) return `storyboard op ${index} is not a list`;
  if (raw[0] === STORYBOARD_OP.RECT) return storyboardRectFault(raw, index);
  if (raw[0] === STORYBOARD_OP.SPRITE) return storyboardSpriteFault(raw, index);
  if (raw[0] === STORYBOARD_OP.GLYPH) return storyboardGlyphFault(raw, index);
  return `storyboard op ${index} has an unknown code`;
}

function storyboardRectFault(raw: unknown[], index: number): string | null {
  if (raw.length !== STORYBOARD_RECT_LENGTH) {
    return `storyboard op ${index} does not have ${STORYBOARD_RECT_LENGTH} fields`;
  }
  if (!numbersAt(raw, 0, raw.length - 1)) {
    return `storyboard op ${index} has a non-numeric field`;
  }
  if (Number(raw[9]) > STORYBOARD_BLEND.SUBTRACT) {
    return `storyboard op ${index} has an unknown blend`;
  }
  return null;
}

function storyboardSpriteFault(raw: unknown[], index: number): string | null {
  const parts = storyboardSpriteParts(raw.length);
  if (parts === null) {
    return `storyboard op ${index} does not have a length a sprite op has`;
  }
  if (!numbersAt(raw, 0, raw.length - 1)) {
    return `storyboard op ${index} has a non-numeric field`;
  }
  if (Number(raw[9]) > STORYBOARD_BLEND.SUBTRACT) {
    return `storyboard op ${index} has an unknown blend`;
  }
  return null;
}

function storyboardGlyphFault(raw: unknown[], index: number): string | null {
  if (storyboardGlyphParts(raw.length) === null) {
    return `storyboard op ${index} does not have a length a glyph op has`;
  }
  if (!numbersAt(raw, 0, raw.length - 1)) {
    return `storyboard op ${index} has a non-numeric field`;
  }
  return null;
}

/**
 * Reads one music command, `[0]` or `[1, path, loop, volume, loopStart,
 * loopEnd, startPosition, freqMul, loopCount, sampleRate]`, or null when
 * malformed.
 */
function parseStoryboardMusic(raw: unknown): StoryboardMusicCommand | null {
  if (!Array.isArray(raw)) return null;
  if (raw.length === 1 && raw[0] === 0) return { kind: "stop" };
  if (raw.length !== 10 || raw[0] !== 1) return null;
  if (typeof raw[1] !== "string" || !numbersAt(raw, 3, 9)) return null;
  if (raw[7] <= 0 || raw[9] < 0) return null;
  return {
    kind: "play",
    path: raw[1],
    loop: raw[2] === 1,
    volume: raw[3],
    loopStart: raw[4],
    loopEnd: raw[5],
    startPosition: raw[6],
    freqMul: raw[7],
    loopCount: raw[8],
    sampleRate: raw[9],
  };
}

/** Reads one sound, `[group, sample, volume, pan, startPosition]`, or null when malformed. */
function parseStoryboardSound(raw: unknown): StoryboardSoundCue | null {
  if (!Array.isArray(raw) || raw.length !== 5 || !numbersAt(raw, 0, 4)) {
    return null;
  }
  return {
    group: raw[0],
    sample: raw[1],
    volume: raw[2],
    pan: raw[3],
    startPosition: raw[4],
  };
}

function parseStoryboard(raw: unknown): CoreResult<StoryboardFrame | null> {
  if (raw === null) return { ok: true, data: null };
  if (!isRecord(raw)) {
    return { ok: false, error: "frame storyboard is not an object" };
  }
  const { id, width, height, ops, music, sounds } = raw;
  if (!isFiniteNumber(id)) {
    return { ok: false, error: "frame storyboard has no numeric id" };
  }
  if (
    !isFiniteNumber(width) ||
    !isFiniteNumber(height) ||
    width < 1 ||
    height < 1
  ) {
    return { ok: false, error: "frame storyboard has no view size" };
  }
  if (!Array.isArray(ops) || !Array.isArray(music) || !Array.isArray(sounds)) {
    return {
      ok: false,
      error: "frame storyboard has no ops, music and sounds lists",
    };
  }
  for (const [index, op] of ops.entries()) {
    const fault = storyboardOpFault(op, index);
    if (fault !== null) return { ok: false, error: fault };
  }
  const commands: StoryboardMusicCommand[] = [];
  for (const command of music) {
    const parsed = parseStoryboardMusic(command);
    if (parsed === null) {
      return { ok: false, error: "a storyboard music command is malformed" };
    }
    commands.push(parsed);
  }
  const cues: StoryboardSoundCue[] = [];
  for (const sound of sounds) {
    const parsed = parseStoryboardSound(sound);
    if (parsed === null) {
      return {
        ok: false,
        error:
          "a storyboard sound is not [group, sample, volume, pan, startPosition]",
      };
    }
    cues.push(parsed);
  }
  return {
    ok: true,
    data: {
      id,
      width,
      height,
      ops: ops as number[][],
      music: commands,
      sounds: cues,
    },
  };
}

function parseMenuCue(raw: unknown): MenuCue | null {
  if (!Array.isArray(raw) || raw.length !== 2) return null;
  if (typeof raw[0] !== "string" || typeof raw[1] !== "string") return null;
  return { sound: raw[0], screen: raw[1] };
}

function parseDefs(raw: unknown): CoreResult<MatchDefs | null> {
  if (raw === null) return { ok: true, data: null };
  const error = `frame defs are not three to ${MAX_FIGHTERS + 1} file names`;
  if (!Array.isArray(raw) || raw.length < 3 || raw.length > MAX_FIGHTERS + 1) {
    return { ok: false, error };
  }
  if (!raw.every((name) => typeof name === "string")) {
    return { ok: false, error };
  }
  const [p1, p2, stage, ...mates] = raw as string[];
  return {
    ok: true,
    data: { p1: p1 as string, p2: p2 as string, stage: stage as string, mates },
  };
}

function parseFrameMatch(raw: unknown): CoreResult<FlowMatch | null> {
  if (raw === null) return { ok: true, data: null };
  if (!isRecord(raw))
    return { ok: false, error: "frame match is not an object" };
  const snapshot = parseSnapshot(raw);
  if (!snapshot.ok) return snapshot;
  for (const key of ["roundTimerTicks", "matchGen", "loading"] as const) {
    if (!isFiniteNumber(raw[key])) {
      return { ok: false, error: `frame match has no numeric ${key}` };
    }
  }
  const roundsToWin = raw.roundsToWin;
  if (
    !Array.isArray(roundsToWin) ||
    roundsToWin.length !== 2 ||
    !isFiniteNumber(roundsToWin[0]) ||
    !isFiniteNumber(roundsToWin[1])
  ) {
    return { ok: false, error: "frame match has no roundsToWin pair" };
  }
  if (typeof raw.paused !== "boolean") {
    return { ok: false, error: "frame match has no paused flag" };
  }
  if (typeof raw.demo !== "boolean") {
    return { ok: false, error: "frame match has no demo flag" };
  }
  if (typeof raw.barsHidden !== "boolean") {
    return { ok: false, error: "frame match has no barsHidden flag" };
  }
  return {
    ok: true,
    data: {
      ...snapshot.data,
      roundTimerTicks: raw.roundTimerTicks as number,
      roundsToWin: [roundsToWin[0], roundsToWin[1]],
      paused: raw.paused,
      demo: raw.demo,
      barsHidden: raw.barsHidden,
      matchGen: raw.matchGen as number,
      loading: raw.loading as number,
    },
  };
}

/** Validates a core reply as a `FlowFrame`; the whole frame is refused on any invalid field, never half-trusted. */
function parseFrameReply(
  reply: Record<string, unknown>,
): CoreResult<FlowFrame> {
  if (typeof reply.screen !== "string" || typeof reply.pack !== "string") {
    return { ok: false, error: "frame has no screen and pack names" };
  }
  if (!isFiniteNumber(reply.appearanceGen)) {
    return { ok: false, error: "frame has no numeric appearanceGen" };
  }
  const audio = reply.audio;
  if (
    !isRecord(audio) ||
    !isFiniteNumber(audio.master) ||
    !isFiniteNumber(audio.music) ||
    !isFiniteNumber(audio.effects)
  ) {
    return { ok: false, error: "frame has no numeric audio volumes" };
  }
  const glyphs = reply.glyphs;
  if (
    !Array.isArray(glyphs) ||
    glyphs.length % 2 !== 0 ||
    !glyphs.every(isFiniteNumber)
  ) {
    return { ok: false, error: "frame glyphs are not [code, x] pairs" };
  }
  if (!Array.isArray(reply.ops)) {
    return { ok: false, error: "frame has no ops list" };
  }
  const ops: DrawOp[] = [];
  for (const [index, raw] of reply.ops.entries()) {
    const op = parseOp(raw, index);
    if (typeof op === "string") return { ok: false, error: op };
    if (
      op.kind === "text" &&
      (op.first < 0 || op.n < 0 || op.first + op.n > glyphs.length / 2)
    ) {
      return {
        ok: false,
        error: `op ${index} reads glyphs the frame does not carry`,
      };
    }
    ops.push(op);
  }
  if (!Array.isArray(reply.cues)) {
    return { ok: false, error: "frame has no cues list" };
  }
  const cues: MenuCue[] = [];
  for (const raw of reply.cues) {
    const cue = parseMenuCue(raw);
    if (cue === null) {
      return { ok: false, error: "a menu cue is not a [sound, screen] pair" };
    }
    cues.push(cue);
  }
  const match = parseFrameMatch(reply.match);
  if (!match.ok) return match;
  const defs = parseDefs(reply.defs);
  if (!defs.ok) return defs;
  if (typeof reply.banner !== "string") {
    return { ok: false, error: "frame has no banner text" };
  }
  const lifebar = parseLifebar(reply.lifebar);
  if (!lifebar.ok) return lifebar;
  const storyboard = parseStoryboard(reply.storyboard);
  if (!storyboard.ok) return storyboard;
  const saves = parseSaves(reply.saves);
  if (saves === null) {
    return { ok: false, error: "frame saves are not [name, text] pairs" };
  }
  return {
    ok: true,
    data: {
      screen: reply.screen,
      pack: reply.pack,
      appearanceGen: reply.appearanceGen,
      audio: {
        master: audio.master,
        music: audio.music,
        effects: audio.effects,
      },
      ops,
      glyphs: glyphs as number[],
      match: match.data,
      defs: defs.data,
      banner: reply.banner,
      lifebar: lifebar.data,
      storyboard: storyboard.data,
      cues,
      saves,
    },
  };
}

/** The frame's `saves`, `[[name, text], ...]`, or `null` when malformed. */
function parseSaves(raw: unknown): SavedFile[] | null {
  if (!Array.isArray(raw)) return null;
  const saves: SavedFile[] = [];
  for (const pair of raw) {
    if (
      !Array.isArray(pair) ||
      pair.length !== 2 ||
      typeof pair[0] !== "string" ||
      pair[0] === "" ||
      typeof pair[1] !== "string"
    ) {
      return null;
    }
    saves.push({ name: pair[0], text: pair[1] });
  }
  return saves;
}

/**
 * Mounts files into the core's in-memory file system. A name already
 * mounted in this page is skipped (content is fetched once per page); the
 * first file the core refuses stops the call with its reason.
 */
export async function mountFiles(
  files: readonly CoreFile[],
  options: CoreWasmBridgeOptions = {},
): Promise<CoreResult<Record<string, never>>> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  for (const file of files) {
    if (mountedNames.has(file.name)) continue;
    const mounted = callCore("mount", (core) =>
      core.mount(file.name, file.bytes),
    );
    if (!mounted.ok) return mounted;
    mountedNames.add(file.name);
  }
  return { ok: true, data: {} };
}

/** Starts the game's screen flow on the title, over the files mounted so far. */
export async function startFlow(
  request: FlowRequest,
  options: CoreWasmBridgeOptions = {},
): Promise<CoreResult<Record<string, never>>> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  const started = callCore("startFlow", (core) =>
    core.startFlow(JSON.stringify(request)),
  );
  if (!started.ok) return started;
  return { ok: true, data: {} };
}

/**
 * Plays one frame of the flow: applies the menu inputs, runs the ticks the
 * elapsed time is worth, and returns what to draw (see `FlowFrame`).
 */
export async function frame(
  request: FrameRequest,
  options: CoreWasmBridgeOptions = {},
): Promise<CoreResult<FlowFrame>> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  const called = callCore("frame", (core) =>
    core.frame(JSON.stringify(request)),
  );
  if (!called.ok) return called;
  return parseFrameReply(called.data);
}

/** The bytes of a screenpack file, or the reason it cannot be read. */
export type PackFileResult =
  | { ok: true; data: Uint8Array }
  | { ok: false; error: string };

/** A file (an image or a font an op names) of the screenpack the last frame was drawn with. */
export async function packFile(
  source: PackSource,
  filePath: string,
  options: CoreWasmBridgeOptions = {},
): Promise<PackFileResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  let raw: { data: Uint8Array | null; error: string | null };
  try {
    raw = getCore().packFile(source, filePath);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core packFile failed: ${message}` };
  }
  if (raw.error !== null) return { ok: false, error: raw.error };
  if (raw.data === null) {
    return {
      ok: false,
      error: "game core packFile returned neither data nor an error",
    };
  }
  return { ok: true, data: raw.data };
}

/**
 * The file of a menu sound (a frame's cue) on a screen, from the screenpack
 * the last frame was drawn with; `data` is null when the pack has no file for
 * that sound.
 */
export async function packSound(
  screen: string,
  sound: string,
  options: CoreWasmBridgeOptions = {},
): Promise<
  { ok: true; data: Uint8Array | null } | { ok: false; error: string }
> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  let raw: { data: Uint8Array | null; error: string | null };
  try {
    raw = getCore().packSound(screen, sound);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core packSound failed: ${message}` };
  }
  if (raw.error !== null) return { ok: false, error: raw.error };
  return { ok: true, data: raw.data };
}

/** The RGBA pixels of the large or small portrait of the `character`-th roster entry. */
export async function portrait(
  character: number,
  large: boolean,
  options: CoreWasmBridgeOptions = {},
): Promise<SpritePixelResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  try {
    return spritePixelResult(getCore().portrait(character, large), "portrait");
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core portrait failed: ${message}` };
  }
}

/** The 3D model of the character of `sheet` in the match shown, or the reason it cannot be drawn (the fighter then shows its placeholder). */
export type ModelMeshResult =
  | ({ ok: true } & ModelMesh)
  | { ok: false; error: string };

/** The model of a sheet, once per model: the web keeps it. Validated whole, so the renderer can upload it as it is. */
export async function modelMesh(
  sheet: number,
  options: CoreWasmBridgeOptions = {},
): Promise<ModelMeshResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  let raw: ReturnType<OpenKakutouCoreGlobal["modelMesh"]>;
  try {
    raw = getCore().modelMesh(sheet);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core modelMesh failed: ${message}` };
  }
  if (raw.error !== null) return { ok: false, error: raw.error };
  const invalid = meshProblem(raw.jointCount, raw.primitives);
  if (invalid !== null) {
    return { ok: false, error: `game core modelMesh returned ${invalid}` };
  }
  const { cartoon, outline, vertexShader, fragmentShader } = raw;
  if (
    typeof cartoon !== "boolean" ||
    typeof outline !== "number" ||
    typeof vertexShader !== "string" ||
    typeof fragmentShader !== "string"
  ) {
    return { ok: false, error: "game core modelMesh returned no look" };
  }
  return {
    ok: true,
    jointCount: raw.jointCount,
    primitives: (raw.primitives ?? []).map(withTexture),
    cartoon,
    outline,
    vertexShader,
    fragmentShader,
  };
}

/** A validated raw primitive with its texture fields filled: no texture is `null` and 0 x 0. */
function withTexture(raw: RawMeshPrimitive): MeshPrimitive {
  const { vertices, indices, baseColor } = raw;
  const primitive = { vertices, indices, baseColor } as MeshPrimitive;
  if (raw.texture instanceof Uint8Array) {
    return {
      ...primitive,
      texture: raw.texture,
      texWidth: raw.texWidth as number,
      texHeight: raw.texHeight as number,
    };
  }
  return { ...primitive, texture: null, texWidth: 0, texHeight: 0 };
}

/** What is wrong with a mesh reply, or null when every array can be uploaded as it is. */
function meshProblem(
  jointCount: number,
  primitives: RawMeshPrimitive[] | null,
): string | null {
  if (!Number.isInteger(jointCount) || jointCount < 1) {
    return "no joint";
  }
  if (!Array.isArray(primitives) || primitives.length === 0) {
    return "no primitive";
  }
  for (const [index, p] of primitives.entries()) {
    if (!isRecord(p)) return `primitive ${index} that is not an object`;
    const { vertices, indices, baseColor } = p;
    if (
      !(vertices instanceof Float32Array) ||
      vertices.length % MESH_STRIDE !== 0
    ) {
      return `primitive ${index} with malformed vertices`;
    }
    if (!(baseColor instanceof Float32Array) || baseColor.length !== 4) {
      return `primitive ${index} with a base colour that is not 4 floats`;
    }
    if (!(indices instanceof Uint32Array) || indices.length % 3 !== 0) {
      return `primitive ${index} with malformed indices`;
    }
    const vertexCount = vertices.length / MESH_STRIDE;
    if (indices.some((i) => i >= vertexCount)) {
      return `primitive ${index} with an index past its vertices`;
    }
    if (!textureFits(p)) return `primitive ${index} with a malformed texture`;
  }
  return null;
}

/** Whether the texture of a raw primitive is absent, or RGBA pixels filling a positive width and height. */
function textureFits(p: RawMeshPrimitive): boolean {
  if (p.texture === null || p.texture === undefined) return true;
  const { texture, texWidth, texHeight } = p;
  return (
    texture instanceof Uint8Array &&
    typeof texWidth === "number" &&
    typeof texHeight === "number" &&
    Number.isInteger(texWidth) &&
    Number.isInteger(texHeight) &&
    texWidth > 0 &&
    texHeight > 0 &&
    texture.length === texWidth * texHeight * 4
  );
}

/** The sprites of the match the frames drew since the last call, each once, or the reason they could not be had. */
export type MatchSpritesResult =
  | { ok: true; sprites: MatchSprite[] }
  | { ok: false; error: string };

function matchSpriteOf(raw: RawMatchSprite): MatchSprite | null {
  const { sheet, group, image, remapGroup, remapItem, width, height, pixels } =
    raw;
  const integers = [sheet, group, image, remapGroup, remapItem, width, height];
  if (!integers.every((n) => Number.isInteger(n))) return null;
  if (!(pixels instanceof Uint8Array)) return null;
  if ((width as number) <= 0 || (height as number) <= 0) return null;
  if (pixels.length !== (width as number) * (height as number) * 4) return null;
  return {
    sheet: sheet as number,
    group: group as number,
    image: image as number,
    remapGroup: remapGroup as number,
    remapItem: remapItem as number,
    width: width as number,
    height: height as number,
    pixels,
  };
}

/** The sprites the last frames' scenes named which the page has not been given: decode once, keep until the match ends (a sprite is named by its sheet, group, image and remap). */
export async function matchSprites(
  options: CoreWasmBridgeOptions = {},
): Promise<MatchSpritesResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  let raw: RawMatchSprite[];
  try {
    raw = getCore().matchSprites();
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core matchSprites failed: ${message}` };
  }
  if (!Array.isArray(raw)) {
    return { ok: false, error: "game core matchSprites returned no list" };
  }
  const sprites: MatchSprite[] = [];
  for (const one of raw) {
    const sprite = matchSpriteOf(one);
    if (sprite === null) {
      return {
        ok: false,
        error: "game core matchSprites returned a sprite that is not valid",
      };
    }
    sprites.push(sprite);
  }
  return { ok: true, sprites: sprites.concat(decodedBySprites.splice(0)) };
}

/** Decodes some of the stage's sprites that the last frame's scene names, for about `budgetMs`, and says how many still wait: the page calls it instead of a frame while `match.loading` is above 0, so the match holds still. */
export async function matchLoad(
  budgetMs: number,
  options: CoreWasmBridgeOptions = {},
): Promise<CoreResult<number>> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  let remaining: unknown;
  try {
    remaining = await loadStageSprites(budgetMs);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core matchLoad failed: ${message}` };
  }
  if (!isFiniteNumber(remaining)) {
    return { ok: false, error: "game core matchLoad returned no number" };
  }
  return { ok: true, data: remaining };
}

const jobsOf = (numbers: Int32Array): DecodeJob[] => {
  const jobs: DecodeJob[] = [];
  // The sheets are negative: read the numbers as signed whatever array the core made.
  const signed = new Int32Array(
    numbers.buffer,
    numbers.byteOffset,
    numbers.length,
  );
  for (let i = 0; i + 2 < signed.length; i += 3) {
    jobs.push({
      sheet: signed[i],
      group: signed[i + 1],
      image: signed[i + 2],
    });
  }
  return jobs;
};

/**
 * One step of loading the stage's sprites: the worker takes the queue when it
 * is ready; what it could not decode goes back to the core, which decodes it
 * itself for about `budgetMs`; with nothing left for the core, it waits for the
 * worker's next result. Returns how many sprites still wait.
 */
async function loadStageSprites(budgetMs: number): Promise<number> {
  const core = getCore();
  const pool = decodePool;
  if (pool?.ready()) {
    const taken = core.takeStageJobs();
    if (taken !== null) pool.submit(taken.sheet, jobsOf(taken.jobs));
  }
  if (pool !== null) {
    const lost = pool.takeFailed();
    if (lost.length > 0) {
      core.requeueStageJobs(lost.flatMap((j) => [j.sheet, j.group, j.image]));
    }
  }
  const inCore = core.matchLoad(budgetMs);
  if (pool === null) return inCore;
  if (inCore === 0 && pool.outstanding() > 0) await pool.progress(budgetMs);
  for (const done of pool.take()) {
    decodedBySprites.push({ ...done, remapGroup: -1, remapItem: -1 });
  }
  return inCore + pool.outstanding();
}

/** The joint matrices of the 3D bodies of the last frame's scene (`SceneBody.skin` and `skinLength` index it). */
export async function sceneSkin(
  options: CoreWasmBridgeOptions = {},
): Promise<Float32Array> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return new Float32Array(0);
  const skin: unknown = getCore().sceneSkin();
  return skin instanceof Float32Array ? skin : new Float32Array(0);
}

/** The RGBA pixels of a portrait of a character dialogue, by the number a frame's op gives it. */
export async function dialoguePicture(
  number: number,
  options: CoreWasmBridgeOptions = {},
): Promise<SpritePixelResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  try {
    return spritePixelResult(
      getCore().dialoguePicture(number),
      "dialoguePicture",
    );
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core dialoguePicture failed: ${message}` };
  }
}

/** The RGBA pixels of lifebar portrait number `portrait` (a face op's first number: a sheet, plus 8 for a Turns teammate's face) in the lifebar shown by the last frame (a new match has new faces). */
export async function lifebarFace(
  portrait: number,
  options: CoreWasmBridgeOptions = {},
): Promise<SpritePixelResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  try {
    return spritePixelResult(getCore().lifebarFace(portrait), "lifebarFace");
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core lifebarFace failed: ${message}` };
  }
}

/** The RGBA pixels of a glyph of a font of the lifebar shown by the last frame. */
export async function lifebarGlyph(
  font: number,
  bank: number,
  codepoint: number,
  options: CoreWasmBridgeOptions = {},
): Promise<SpritePixelResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  try {
    return spritePixelResult(
      getCore().lifebarGlyph(font, bank, codepoint),
      "lifebarGlyph",
    );
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core lifebarGlyph failed: ${message}` };
  }
}

/** The RGBA pixels of sprite `(group, image)` of the sprite file of the storyboard the last frame showed, in the sheet's palette. */
export async function storyboardSprite(
  group: number,
  image: number,
  options: CoreWasmBridgeOptions = {},
): Promise<SpritePixelResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  try {
    return spritePixelResult(
      getCore().storyboardSprite(group, image),
      "storyboardSprite",
    );
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      ok: false,
      error: `game core storyboardSprite failed: ${message}`,
    };
  }
}

/** The RGBA pixels of a glyph of a font of the storyboard the last frame showed (the fields of a glyph op), a TrueType glyph white. */
export async function storyboardGlyph(
  font: number,
  variant: number,
  codepoint: number,
  options: CoreWasmBridgeOptions = {},
): Promise<SpritePixelResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  try {
    return spritePixelResult(
      getCore().storyboardGlyph(font, variant, codepoint),
      "storyboardGlyph",
    );
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      ok: false,
      error: `game core storyboardGlyph failed: ${message}`,
    };
  }
}

/** The decoded sample `(group, sample)` of the sound file of the storyboard the last frame showed. */
export async function storyboardSound(
  group: number,
  sample: number,
  options: CoreWasmBridgeOptions = {},
): Promise<{ ok: true; sound: Sound } | { ok: false; error: string }> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  const called = callCore("storyboardSound", (core) =>
    core.storyboardSound(group, sample),
  );
  const found = replyObject(called, "storyboardSound", "sound");
  if (!found.ok) return found;
  return { ok: true, sound: found.data as unknown as Sound };
}

/** The bytes of a music file a storyboard music command of a frame names. */
export async function storyboardMusic(
  path: string,
  options: CoreWasmBridgeOptions = {},
): Promise<{ ok: true; data: Uint8Array } | { ok: false; error: string }> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  let raw: { data: Uint8Array | null; error: string | null };
  try {
    raw = getCore().storyboardMusic(path);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core storyboardMusic failed: ${message}` };
  }
  if (raw.error !== null) return { ok: false, error: raw.error };
  if (raw.data === null) {
    return {
      ok: false,
      error: "game core storyboardMusic returned neither data nor an error",
    };
  }
  return { ok: true, data: raw.data };
}

/** Reads the object a success reply carries under `key`, or says it is missing. */
function replyObject(
  called: CoreResult<Record<string, unknown>>,
  callName: string,
  key: string,
): CoreResult<Record<string, unknown>> {
  if (!called.ok) return called;
  const value = called.data[key];
  if (!isRecord(value)) {
    return { ok: false, error: `game core ${callName} returned no ${key}` };
  }
  return { ok: true, data: value };
}

/**
 * Loads a character from its `.def` mounted earlier, for the sprite
 * metadata and sounds the match is drawn and heard with.
 */
export async function loadCharacter(
  def: string,
  options: CoreWasmBridgeOptions = {},
): Promise<CharacterResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  const called = callCore("loadCharacter", (core) => core.loadCharacter(def));
  const loaded = replyObject(called, "loadCharacter", "character");
  if (!loaded.ok) return loaded;
  const character = loaded.data as unknown as RawCharacter;
  return {
    ok: true,
    character: {
      name: character.name,
      sounds: character.sounds.map((group) => ({
        index: group.index,
        sounds: group.sounds.map((sound) =>
          lazySound(sound, () =>
            getCore().soundData(def, sound.group, sound.sample),
          ),
        ),
      })),
    },
  };
}

type RawSoundData =
  | { error: string }
  | {
      sampleRate: number;
      channels: number;
      bitsPerSample: number;
      pcm: Uint8Array;
    };

interface RawCharacter {
  name: string;
  sounds: { index: number; sounds: { group: number; sample: number }[] }[];
}

const SILENT_SOUND = {
  sampleRate: 0,
  channels: 1,
  bitsPerSample: 16,
  pcm: new Int16Array(0),
};

/**
 * A sound of a file no character owns: the common sounds (`common/common.snd`,
 * where a hit's sound is), the lifebar's (its round, fight and KO calls) or that
 * of the effects of the prefix GO (a dizziness, a broken guard).
 * Decoded when it is first played; silent when the file lacks it.
 */
export function sharedSound(
  file: SharedSoundFile,
  group: number,
  sample: number,
): Sound {
  return lazySound({ group, sample }, () =>
    getCore().sharedSound(file, group, sample),
  );
}

/**
 * A sound known by its numbers only: `read` asks the core for its format and
 * samples the first time either is read (the first time it is played), once. A
 * sound the core cannot decode is silent.
 */
function lazySound(
  listed: { group: number; sample: number },
  read: () => RawSoundData,
): Sound {
  let data: Omit<Sound, "group" | "sample"> | null = null;
  const decoded = (): Omit<Sound, "group" | "sample"> => {
    if (data !== null) return data;
    const reply = read();
    if ("error" in reply) {
      data = SILENT_SOUND;
      return data;
    }
    const bytes = reply.pcm;
    data = {
      sampleRate: reply.sampleRate,
      channels: reply.channels,
      bitsPerSample: reply.bitsPerSample,
      pcm: new Int16Array(
        bytes.buffer,
        bytes.byteOffset,
        Math.floor(bytes.byteLength / 2),
      ),
    };
    return data;
  };
  return {
    group: listed.group,
    sample: listed.sample,
    get sampleRate() {
      return decoded().sampleRate;
    },
    get channels() {
      return decoded().channels;
    },
    get bitsPerSample() {
      return decoded().bitsPerSample;
    },
    get pcm() {
      return decoded().pcm;
    },
  };
}

/** Reads only a mounted character's name, for the roster; a broken character fails here as in `loadCharacter`. */
export async function characterName(
  def: string,
  options: CoreWasmBridgeOptions = {},
): Promise<{ ok: true; name: string } | { ok: false; error: string }> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  const called = callCore("characterName", (core) => core.characterName(def));
  if (!called.ok) return called;
  if (typeof called.data.name !== "string") {
    return { ok: false, error: "game core characterName returned no name" };
  }
  return { ok: true, name: called.data.name };
}

/**
 * Lists the files the core's loader looked for while loading a mounted
 * character and did not find, so the caller can fetch and mount them.
 */
export async function missingFiles(
  def: string,
  options: CoreWasmBridgeOptions = {},
): Promise<CoreResult<{ files: string[] }>> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  const called = callCore("missingFiles", (core) => core.missingFiles(def));
  if (!called.ok) return called;
  const files = called.data.files;
  if (!Array.isArray(files) || !files.every((f) => typeof f === "string")) {
    return {
      ok: false,
      error: "game core missingFiles returned no list of file names",
    };
  }
  return { ok: true, data: { files } };
}

/**
 * Loads a stage from its `.def` mounted earlier. A stage with no elements,
 * no animations or no music still has a list, a table and a file name (empty).
 */
export async function loadStage(
  def: string,
  options: CoreWasmBridgeOptions = {},
): Promise<StageResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  const called = callCore("loadStage", (core) => core.loadStage(def));
  const loaded = replyObject(called, "loadStage", "stage");
  if (!loaded.ok) return loaded;
  const stage = loaded.data as unknown as StageSummary;
  return {
    ok: true,
    stage: {
      ...stage,
      musicFile: stage.musicFile ?? "",
    },
  };
}

/** What a stage's definition says before the stage is loaded. */
export interface StageFile {
  /** Whether it is a stage's definition at all. */
  isStage: boolean;
  /** The sprite sheet, as the definition writes it; empty when it names none. */
  spriteFile: string;
  /** The names to look for it under, in order, as `StageSummary.spriteFiles`. */
  spriteFiles: string[];
}

/** Reads a stage's `.def` without mounting it; `name` is its path from the game root. */
export async function readStageFile(
  name: string,
  bytes: Uint8Array,
  options: CoreWasmBridgeOptions = {},
): Promise<CoreResult<StageFile>> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  const called = callCore("readStageFile", (core) =>
    core.readStageFile(name, bytes),
  );
  const read = replyObject(called, "readStageFile", "file");
  if (!read.ok) return read;
  const { isStage, spriteFile, spriteFiles } = read.data;
  if (
    typeof isStage !== "boolean" ||
    typeof spriteFile !== "string" ||
    !Array.isArray(spriteFiles) ||
    !spriteFiles.every((file) => typeof file === "string")
  ) {
    return {
      ok: false,
      error: "game core readStageFile returned a malformed stage file",
    };
  }
  return { ok: true, data: { isStage, spriteFile, spriteFiles } };
}

function everyRequestFails(count: number, error: string): SpritePixelResult[] {
  return Array.from({ length: count }, () => ({ ok: false, error }));
}

function spritePixelResult(
  raw: RawSpritePixelResult,
  callName: string,
): SpritePixelResult {
  if (raw.error !== null) return { ok: false, error: raw.error };
  if (raw.pixels === null) {
    return {
      ok: false,
      error: `game core ${callName} returned neither pixels nor an error`,
    };
  }
  return {
    ok: true,
    pixels: raw.pixels,
    width: raw.width,
    height: raw.height,
  };
}

/**
 * Decodes `(group, image)` sprites of a mounted `.sff` sheet into RGBA
 * pixels, one result per request, in order. A sprite the sheet lacks is an
 * error for that request only; a failed call, or a reply that does not
 * answer every request, is the same error for all of them.
 */
export function resolveSprites(
  sheet: string,
  requests: readonly (readonly [number, number])[],
  options: CoreWasmBridgeOptions = {},
): Promise<SpritePixelResult[]> {
  return resolveSpritesCall(
    "resolveSprites",
    (core, refs) => core.resolveSprites(sheet, refs),
    requests,
    options,
  );
}

async function resolveSpritesCall(
  call: "resolveSprites",
  resolve: (
    core: OpenKakutouCoreGlobal,
    refs: [number, number][],
  ) => RawSpritePixelResult[] | null,
  requests: readonly (readonly [number, number])[],
  options: CoreWasmBridgeOptions,
): Promise<SpritePixelResult[]> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return everyRequestFails(requests.length, ready.error);
  let raw: RawSpritePixelResult[] | null;
  try {
    raw = resolve(
      getCore(),
      requests.map(([group, image]) => [group, image]),
    );
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return everyRequestFails(
      requests.length,
      `game core ${call} failed: ${message}`,
    );
  }
  if (raw === null || raw.length !== requests.length) {
    return everyRequestFails(
      requests.length,
      `game core ${call} did not answer every request`,
    );
  }
  return raw.map((one) => spritePixelResult(one, call));
}

/** How long one step of the model's reading runs, in milliseconds. */
const STAGE_MODEL_STEP_MS = 16;

/** The reading of a 3D stage's model, and what the page does between its steps. */
export interface StageModelLoadOptions extends CoreWasmBridgeOptions {
  /** Told how far the reading is, from 0 to 1, after each step. */
  onProgress?: (fraction: number) => void;
  /** Gives the page its turn (frames, the loading bar) between two steps. Defaults to a macrotask. */
  yieldToPage?: () => Promise<void>;
}

// A message to oneself is a task of its own that the browser does not delay,
// where a nested setTimeout(0) is held back to 4 ms after a few turns.
let turns: MessageChannel | null = null;
const waiting: (() => void)[] = [];
const nextMacrotask = (): Promise<void> =>
  new Promise((resolve) => {
    if (turns === null) {
      turns = new MessageChannel();
      turns.port1.onmessage = () => {
        waiting.shift()?.();
      };
    }
    waiting.push(resolve);
    turns.port2.postMessage(null);
  });

/**
 * Gives the core the `.glb` of the match's 3D stage, which reads its geometry
 * in steps of a few milliseconds, the page getting its turn between them, and
 * forgets the bytes (the page keeps them for the images), and returns the
 * model the painter uploads. The file is mounted under its own name each
 * time: a stage's file is read again for each match that has it.
 */
export async function loadStageModel(
  name: string,
  bytes: Uint8Array,
  options: StageModelLoadOptions = {},
): Promise<CoreResult<StageModel>> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  const mounted = callCore("mount", (core) => core.mount(name, bytes));
  if (!mounted.ok) return mounted;
  const yieldToPage = options.yieldToPage ?? nextMacrotask;
  let raw: Record<string, unknown> | null;
  let call = "beginStageModel";
  try {
    const begun = getCore().beginStageModel(name);
    if (typeof begun.error === "string") {
      return { ok: false, error: `game core ${call}: ${begun.error}` };
    }
    call = "stepStageModel";
    let done = false;
    while (!done) {
      const step = getCore().stepStageModel(STAGE_MODEL_STEP_MS);
      if (typeof step.error === "string") {
        return { ok: false, error: `game core ${call}: ${step.error}` };
      }
      done = step.done === true;
      if (typeof step.progress === "number")
        options.onProgress?.(step.progress);
      if (!done) await yieldToPage();
    }
    raw = getCore().stageModel();
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core ${call} failed: ${message}` };
  }
  const model = stageModelOf(raw);
  if (model === null) {
    return { ok: false, error: "game core stageModel returned no valid model" };
  }
  return { ok: true, data: model };
}

function stageModelOf(raw: Record<string, unknown> | null): StageModel | null {
  if (raw === null) return null;
  const { vertices, indices, groups, backCount, textures, matrixRows } = raw;
  if (
    !(vertices instanceof Float32Array) ||
    !(indices instanceof Uint32Array) ||
    !(groups instanceof Float32Array) ||
    !isFiniteNumber(backCount) ||
    !Array.isArray(textures) ||
    !isFiniteNumber(matrixRows) ||
    typeof raw.vertexShader !== "string" ||
    typeof raw.fragmentShader !== "string"
  ) {
    return null;
  }
  return {
    vertices,
    indices,
    groups,
    backCount,
    textures: textures as StageModel["textures"],
    matrixRows,
    vertexShader: raw.vertexShader,
    fragmentShader: raw.fragmentShader,
  };
}

/** What the last frame's 3D stage changes (the camera, the matrices when they moved, the morphed vertices), once a paint; null without a model or when the core's reply is not valid. */
export function stageFrame(): StageModelFrame | null {
  let raw: Record<string, unknown> | null;
  try {
    raw = getCore().stageFrame();
  } catch {
    return null;
  }
  if (raw === null) return null;
  const { viewProj, worlds, rows, morphs, mul, add } = raw;
  if (
    !(viewProj instanceof Float32Array) ||
    !(worlds === null || worlds instanceof Float32Array) ||
    !Array.isArray(rows) ||
    !Array.isArray(morphs) ||
    !(mul instanceof Float32Array) ||
    !(add instanceof Float32Array)
  ) {
    return null;
  }
  return raw as unknown as StageModelFrame;
}

/** The built-in bitmap font of the game's own texts, as the core has it; null when the core cannot give it. */
export async function pixelFont(
  options: CoreWasmBridgeOptions = {},
): Promise<PixelFont | null> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return null;
  const called = callCore("pixelFont", (core) => core.pixelFont());
  const font = replyObject(called, "pixelFont", "font");
  if (!font.ok) return null;
  const { width, height, glyphs } = font.data;
  if (!isFiniteNumber(width) || !isFiniteNumber(height) || !isRecord(glyphs)) {
    return null;
  }
  return { width, height, glyphs: glyphs as PixelFont["glyphs"] };
}
