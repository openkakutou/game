// Bridge to the game core WASM module (`native/cmd/core-wasm`): loads
// `core-wasm_exec.js`, instantiates `core.wasm` and wraps the global
// `OpenKakutouCore` calls in typed, never-throwing functions. Injectable
// fetch, `Function`-executed glue, unawaited `go.run`.
// Every core call but `resolveSprites`, `packFile`, `packSound`, `portrait`, `lifebarFace`, `lifebarGlyph`, `storyboardSprite`, `storyboardGlyph`, `storyboardMusic`, `modelMesh` and `fighterPose` returns a
// JSON string, either `{"ok":true,...}` or `{"ok":false,"error":{"reason"}}`;
// this bridge parses it and validates the frame, so what reaches the UI is
// always well formed.
import type {
  Cast,
  CoreResult,
  DrawOp,
  DrawnSnapshot,
  ExtraSprite,
  FighterSnapshot,
  FlowFrame,
  FlowMatch,
  FlowRequest,
  FrameRequest,
  LayerPass,
  LifebarFrame,
  MatchDefs,
  MatchSnapshot,
  MenuCue,
  MeshPrimitive,
  ModelMesh,
  PackSource,
  Point,
  RoundOutcome,
  SavedFile,
  SoundCue,
  StageLayer,
  StoryboardFrame,
  StoryboardMusicCommand,
  StoryboardSoundCue,
} from "./core-types.ts";
import {
  LIFEBAR_OP,
  MAX_FIGHTERS,
  MESH_STRIDE,
  POSE_JOINT_FLOATS,
  POSE_PLACEMENT_FLOATS,
  STORYBOARD_BLEND,
  STORYBOARD_OP,
  STORYBOARD_RECT_LENGTH,
  storyboardGlyphParts,
  storyboardSpriteParts,
} from "./core-types.ts";
import type { StageResult, StageSummary } from "./stage-types.ts";
import type {
  CharacterResult,
  CharacterSummary,
  Sound,
  SpritePixelResult,
} from "./types.ts";

const DEFAULT_WASM_EXEC_URL = "./wasm/core-wasm_exec.js";
const DEFAULT_WASM_BINARY_URL = "./wasm/core.wasm";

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
  lifebarFace(portrait: number): RawSpritePixelResult;
  modelMesh(sheet: number): {
    jointCount: number;
    primitives: RawMeshPrimitive[] | null;
    error: string | null;
  };
  fighterPose(slot: number): {
    data: Float32Array | null;
    error: string | null;
  };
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
  characterName(def: string): string;
  missingFiles(def: string): string;
  loadStage(def: string): string;
  resolveSprites(
    sheet: string,
    refs: [number, number][],
  ): RawSpritePixelResult[] | null;
  resolveFighterSprites(
    slot: number,
    sheet: string,
    refs: [number, number][],
  ): RawSpritePixelResult[] | null;
  resolveUnmaskedSprites(
    sheet: string,
    refs: [number, number][],
  ): RawSpritePixelResult[] | null;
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

function isFighterFrame(value: unknown): boolean {
  if (value === null) return true;
  if (!isRecord(value)) return false;
  return (
    isFiniteNumber(value.group) &&
    isFiniteNumber(value.image) &&
    isFiniteNumber(value.x) &&
    isFiniteNumber(value.y) &&
    typeof value.flip === "string" &&
    typeof value.blend === "string" &&
    (value.pose === undefined || isFramePose(value.pose))
  );
}

function isFramePose(value: unknown): boolean {
  return (
    isRecord(value) &&
    typeof value.clip === "string" &&
    isFiniteNumber(value.tick)
  );
}

/** A sprite's size along x and y: two positive numbers. */
function isScale(value: unknown): boolean {
  return (
    Array.isArray(value) &&
    value.length === 2 &&
    value.every((n) => isFiniteNumber(n) && n > 0)
  );
}

function parseFighter(value: unknown, index: number): FighterSnapshot | string {
  if (!isRecord(value)) return `fighter ${index} is not an object`;
  const numbers = [
    "x",
    "y",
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
  if (value.facing !== 1 && value.facing !== -1) {
    return `fighter ${index} has no facing of 1 or -1`;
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
  if (!isSlot(value.animOwner)) {
    return `fighter ${index} has no animOwner slot`;
  }
  if (!isFighterFrame(value.frame)) {
    return `fighter ${index} has a malformed frame`;
  }
  if (!isScale(value.scale)) {
    return `fighter ${index} has no positive scale of two numbers`;
  }
  if ((value.health as number) < 0 || (value.power as number) < 0) {
    return `fighter ${index} has a negative health or power`;
  }
  if ((value.lifeMax as number) <= 0 || (value.powerMax as number) <= 0) {
    return `fighter ${index} has no positive lifeMax and powerMax`;
  }
  return value as unknown as FighterSnapshot;
}

/** One thing of the drawing order as the core writes it (`appendDrawn`), or the reason it is not valid. */
function parseDrawn(value: unknown): DrawnSnapshot | string {
  const reason = "a drawn thing of the match snapshot is not valid";
  if (!isRecord(value)) return reason;
  if ("fighter" in value) {
    return isSlot(value.fighter)
      ? { fighter: value.fighter as number }
      : reason;
  }
  if (!isSlot(value.sheet)) return reason;
  if (!isFiniteNumber(value.x) || !isFiniteNumber(value.y)) return reason;
  if (value.facing !== 1 && value.facing !== -1) return reason;
  if (!isScale(value.scale)) return reason;
  if (!isFighterFrame(value.frame)) return reason;
  return value as unknown as ExtraSprite;
}

const LAYER_SHADES = ["sprite", "black", "grey"] as const;
const LAYER_BLENDS = ["normal", "add", "sub"] as const;
const MAX_LAYER_PASSES = 2;

/** The numbers before a layer's passes: see `StageLayer` and the core's `appendLayers`. */
const LAYER_NUMBERS = 20;
type LayerNumbers = [
  ...[number, number, number, number, number, number, number, number, number],
  ...[number, number, number, number, number, number, number],
  ...[number, number, number, number],
];

/**
 * A stage layer as the core writes it: `[group, image, masked, x, y, width,
 * height, bottomX, bottomWidth, firstX, countX, stepX, bottomStepX, firstY,
 * countY, stepY, clipX, clipY, clipW, clipH, ...passes]`, masked 0 or 1 and
 * each pass `[shade, blend, weight]` (shade 0 sprite, 1 black, 2 grey; blend 0
 * normal, 1 add, 2 subtract; weight 0 to 1), at most two. The reason it is not
 * one, otherwise.
 */
function parseLayer(value: unknown): StageLayer | string {
  const reason = "a layer of the match snapshot is not a valid stage layer";
  if (!Array.isArray(value) || value.length < LAYER_NUMBERS) return reason;
  const numbers = value.slice(0, LAYER_NUMBERS) as unknown[];
  const rest = value.slice(LAYER_NUMBERS) as unknown[];
  if (!numbers.every(Number.isFinite)) return reason;
  const [
    group,
    image,
    masked,
    x,
    y,
    width,
    height,
    bottomX,
    bottomWidth,
    firstX,
    countX,
    stepX,
    bottomStepX,
    firstY,
    countY,
    stepY,
    clipX,
    clipY,
    clipWidth,
    clipHeight,
  ] = numbers as LayerNumbers;
  for (const whole of [group, image, firstX, countX, firstY, countY]) {
    if (!Number.isInteger(whole)) return reason;
  }
  if (masked !== 0 && masked !== 1) return reason;
  if (countX < 0 || countY < 0) return reason;
  if (rest.length % 3 !== 0 || rest.length > 3 * MAX_LAYER_PASSES) {
    return reason;
  }
  const passes: LayerPass[] = [];
  for (let i = 0; i < rest.length; i += 3) {
    if (!Number.isInteger(rest[i]) || !Number.isInteger(rest[i + 1])) {
      return reason;
    }
    const shade = LAYER_SHADES[rest[i] as number];
    const blend = LAYER_BLENDS[rest[i + 1] as number];
    const weight = rest[i + 2];
    if (shade === undefined || blend === undefined) return reason;
    if (typeof weight !== "number" || !(weight >= 0 && weight <= 1)) {
      return reason;
    }
    passes.push({ shade, blend, weight });
  }
  return {
    group,
    image,
    masked: masked === 1,
    x,
    y,
    width,
    height,
    bottomX,
    bottomWidth,
    firstX,
    countX,
    stepX,
    bottomStepX,
    firstY,
    countY,
    stepY,
    clip: { x: clipX, y: clipY, width: clipWidth, height: clipHeight },
    passes,
  };
}

/** The layers of one side of the fighters as the core writes them, or the reason they are not valid. */
function parseLayerList(value: unknown): StageLayer[] | string {
  if (!Array.isArray(value)) return "match snapshot has no layers list";
  const layers: StageLayer[] = [];
  for (const raw of value) {
    const layer = parseLayer(raw);
    if (typeof layer === "string") return layer;
    layers.push(layer);
  }
  return layers;
}

const CAST_LENGTH = 17;

/** One shadow or reflection as the core writes it (`native/internal/core/snapshot.go`, appendCasts), or the reason it is not valid. */
function parseCast(value: unknown): Cast | string {
  const reason = "a shadow or reflection of the match snapshot is not valid";
  if (!Array.isArray(value) || value.length !== CAST_LENGTH) return reason;
  if (!value.every(isFiniteNumber)) return reason;
  const n = value as number[];
  const [kind, sheet, group, image] = n as [number, number, number, number];
  if (kind !== 0 && kind !== 1) return reason;
  for (const whole of [sheet, group, image, n[16] as number]) {
    if (!Number.isInteger(whole)) return reason;
  }
  const weight = n[12] as number;
  const colour = [n[13], n[14], n[15]] as [number, number, number];
  if (weight < 0 || weight > 1) return reason;
  if (colour.some((channel) => channel < 0 || channel > 1)) return reason;
  const flags = n[16] as number;
  const corner = (i: number): Point => ({
    x: n[4 + 2 * i] as number,
    y: n[5 + 2 * i] as number,
  });
  return {
    kind: kind === 0 ? "shadow" : "reflection",
    sheet,
    group,
    image,
    corners: [corner(0), corner(1), corner(2), corner(3)],
    weight,
    colour,
    subtracts: (flags & 1) !== 0,
    additive: (flags & 2) !== 0,
  };
}

function parseCue(value: unknown): SoundCue | string {
  if (!isRecord(value)) return "a sound cue is not an object";
  if (!isSlot(value.slot)) return "a sound cue has no fighter slot";
  if (!isFiniteNumber(value.group) || !isFiniteNumber(value.sample)) {
    return "a sound cue has no numeric group and sample";
  }
  if (!isFiniteNumber(value.channel))
    return "a sound cue has no numeric channel";
  for (const flag of ["common", "stop", "lowPriority", "lifebar"] as const) {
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
  const counters = ["tick", "round", "timer", "camX", "camY", "zoom"] as const;
  for (const key of counters) {
    if (!isFiniteNumber(reply[key])) {
      return { ok: false, error: `match snapshot has no numeric ${key}` };
    }
  }
  if ((reply.zoom as number) <= 0) {
    return {
      ok: false,
      error: "match snapshot has a zoom that is not positive",
    };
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
  if (!Array.isArray(reply.drawn)) {
    return { ok: false, error: "match snapshot has no drawn list" };
  }
  const drawn: DrawnSnapshot[] = [];
  for (const raw of reply.drawn) {
    const entry = parseDrawn(raw);
    if (typeof entry === "string") return { ok: false, error: entry };
    drawn.push(entry);
  }
  if (!Array.isArray(reply.casts)) {
    return { ok: false, error: "match snapshot has no casts list" };
  }
  const casts: Cast[] = [];
  for (const raw of reply.casts) {
    const cast = parseCast(raw);
    if (typeof cast === "string") return { ok: false, error: cast };
    casts.push(cast);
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
  if (!isRecord(reply.layers)) {
    return { ok: false, error: "match snapshot has no layers" };
  }
  const behind = parseLayerList(reply.layers.behind);
  if (typeof behind === "string") return { ok: false, error: behind };
  const front = parseLayerList(reply.layers.front);
  if (typeof front === "string") return { ok: false, error: front };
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
      camX: reply.camX as number,
      camY: reply.camY as number,
      zoom: reply.zoom as number,
      fighters,
      drawn,
      casts,
      cues,
      layers: { behind, front },
    },
  };
}

const OP_LENGTHS = { 0: 10, 1: 15, 2: 12, 3: 15 } as const;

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
  if (code !== 0 && code !== 1 && code !== 2 && code !== 3) {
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
  if (raw[14] !== 0 && raw[14] !== 1) {
    return `op ${index} is not told whether the portrait is large`;
  }
  const [, x, y, w, h, r, g, b, a, u0, v0, u1, v1, character] = raw as number[];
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
    character,
    large: raw[14] === 1,
  };
}

/** The number of fields of each lifebar op, by code (see `native/internal/core/lifebar.go`). */
const LIFEBAR_OP_LENGTHS: Readonly<Record<number, number>> = {
  [LIFEBAR_OP.SPRITE]: 8,
  [LIFEBAR_OP.FACE]: 7,
  [LIFEBAR_OP.GLYPH]: 8,
  [LIFEBAR_OP.TEXT]: 4,
  [LIFEBAR_OP.CLIP]: 5,
  [LIFEBAR_OP.NO_CLIP]: 1,
};

/** What is wrong with one lifebar op, or null when it is well formed. */
function lifebarOpFault(
  raw: unknown,
  index: number,
  textCount: number,
): string | null {
  if (!Array.isArray(raw)) return `lifebar op ${index} is not a list`;
  const length = LIFEBAR_OP_LENGTHS[raw[0]];
  if (length === undefined) return `lifebar op ${index} has an unknown code`;
  if (raw.length !== length) {
    return `lifebar op ${index} does not have ${length} fields`;
  }
  if (!numbersAt(raw, 0, length - 1)) {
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

function parseLifebar(raw: unknown): CoreResult<LifebarFrame | null> {
  if (raw === null) return { ok: true, data: null };
  if (!isRecord(raw))
    return { ok: false, error: "frame lifebar is not an object" };
  const { sheet, calls, ops, texts } = raw;
  if (typeof sheet !== "string" || typeof calls !== "boolean") {
    return { ok: false, error: "frame lifebar has no sheet and calls flag" };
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
    data: { sheet, calls, ops: ops as number[][], texts: texts as string[] },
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
  for (const key of [
    "roundTimerTicks",
    "stageScale",
    "stageShift",
    "groundY",
    "matchGen",
  ] as const) {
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
      stageScale: raw.stageScale as number,
      stageShift: raw.stageShift as number,
      groundY: raw.groundY as number,
      paused: raw.paused,
      demo: raw.demo,
      barsHidden: raw.barsHidden,
      matchGen: raw.matchGen as number,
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
  return {
    ok: true,
    jointCount: raw.jointCount,
    primitives: (raw.primitives ?? []).map(withTexture),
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

/** A fighter's 3D body this frame: the placement matrix then the skin matrices, or the reason it has none. */
export type FighterPoseResult =
  | { ok: true; placement: Float32Array; skin: Float32Array }
  | { ok: false; error: string };

/** The placement matrix and the skin matrices of the 3D body of the fighter in `slot`, from the frame the core just played. */
export async function fighterPose(
  slot: number,
  options: CoreWasmBridgeOptions = {},
): Promise<FighterPoseResult> {
  const ready = await ensureGoRuntimeReadyOrError(options);
  if (!ready.ok) return ready;
  let raw: { data: Float32Array | null; error: string | null };
  try {
    raw = getCore().fighterPose(slot);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `game core fighterPose failed: ${message}` };
  }
  if (raw.error !== null) return { ok: false, error: raw.error };
  const data = raw.data;
  if (
    !(data instanceof Float32Array) ||
    data.length < POSE_PLACEMENT_FLOATS + POSE_JOINT_FLOATS ||
    (data.length - POSE_PLACEMENT_FLOATS) % POSE_JOINT_FLOATS !== 0
  ) {
    return {
      ok: false,
      error: "game core fighterPose returned neither a pose nor an error",
    };
  }
  return {
    ok: true,
    placement: data.subarray(0, POSE_PLACEMENT_FLOATS),
    skin: data.subarray(POSE_PLACEMENT_FLOATS),
  };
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
  return { ok: true, character: loaded.data as unknown as CharacterSummary };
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
      elements: stage.elements ?? [],
      animations: stage.animations ?? {},
      musicFile: stage.musicFile ?? "",
    },
  };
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

/**
 * `resolveSprites` for the sheet of the fighter in `slot` of the match shown
 * (the sheet index of the snapshot), in that fighter's palette: two fighters
 * of one character share a sprite file and each wears its own.
 */
export function resolveFighterSprites(
  slot: number,
  sheet: string,
  requests: readonly (readonly [number, number])[],
  options: CoreWasmBridgeOptions = {},
): Promise<SpritePixelResult[]> {
  return resolveSpritesCall(
    "resolveFighterSprites",
    (core, refs) => core.resolveFighterSprites(slot, sheet, refs),
    requests,
    options,
  );
}

/**
 * `resolveSprites` for a stage layer drawn with mask -1: every pixel opaque,
 * palette index 0 in its own colour.
 */
export function resolveUnmaskedSprites(
  sheet: string,
  requests: readonly (readonly [number, number])[],
  options: CoreWasmBridgeOptions = {},
): Promise<SpritePixelResult[]> {
  return resolveSpritesCall(
    "resolveUnmaskedSprites",
    (core, refs) => core.resolveUnmaskedSprites(sheet, refs),
    requests,
    options,
  );
}

async function resolveSpritesCall(
  call: "resolveSprites" | "resolveFighterSprites" | "resolveUnmaskedSprites",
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
