import { readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import type { MatchName, Probed } from "./match-probe";

/** What a match asks of WebGL and of core.wasm, over the frames after its first round: counted, so the same on every machine. */
export interface Counts {
  /** Mean draw calls and mean bytes sent to buffers a frame, in thousandths. */
  draws_milli: number;
  draws_peak: number;
  buffer_bytes_milli: number;
  buffer_bytes_peak: number;
  uploads: number;
  upload_bytes: number;
  partials: number;
  partial_bytes: number;
  /** The textures and the buffers alive at the end of each round. */
  textures_alive: number[];
  buffers_alive: number[];
}

type Figure = Exclude<keyof Counts, "textures_alive" | "buffers_alive">;

export const COUNTS_FILE = path.join(import.meta.dirname, "match-counts.json");
export const UPDATE_ENV = "UPDATE_MATCH_COUNTS";
export const UPDATE_COMMAND = `${UPDATE_ENV}=1 npx playwright test tests/visual/match-counts.spec.ts`;

/**
 * The Go heap may grow this much from the end of round 2 to the last: the value of heapMargin in
 * internal/framecheck/figures.go, repeated because this check does not read Go; change both together.
 */
const HEAP_MARGIN = 16 * 1024;
/**
 * The linear memory of core.wasm grows in steps of 256 KiB when the Go runtime asks for more, at a moment that
 * varies from run to run (5 of 19 runs grew by one step between round 2 and round 3, none by two): two steps are
 * allowed. A leak is caught by the heap, to the byte.
 */
const MEMORY_MARGIN = 512 * 1024;

export function countsOf(probed: Probed): Counts {
  const frames = probed.frames;
  return {
    draws_milli: Math.floor((probed.draws * 1000) / frames),
    draws_peak: probed.drawsPeak,
    buffer_bytes_milli: Math.floor((probed.buffer * 1000) / frames),
    buffer_bytes_peak: probed.bufferPeak,
    uploads: probed.uploads,
    upload_bytes: probed.uploadBytes,
    partials: probed.partials,
    partial_bytes: probed.partialBytes,
    textures_alive: probed.rounds.map((r) => r.textures),
    buffers_alive: probed.rounds.map((r) => r.buffers),
  };
}

export function readCounts(): Record<string, Counts> {
  return JSON.parse(readFileSync(COUNTS_FILE, "utf-8")).matches;
}

export function writeCounts(counts: Record<string, Counts>): void {
  writeFileSync(
    COUNTS_FILE,
    `${JSON.stringify({ matches: counts }, null, 2)}\n`,
  );
}

const LABELS: Record<Figure, string> = {
  draws_milli: "draw calls a frame, mean in thousandths",
  draws_peak: "draw calls in the largest frame",
  buffer_bytes_milli: "bytes sent to buffers a frame, mean in thousandths",
  buffer_bytes_peak: "bytes sent to buffers in the largest frame",
  uploads: "whole textures uploaded after the first round",
  upload_bytes: "bytes of whole textures uploaded after the first round",
  partials: "parts of textures uploaded after the first round",
  partial_bytes: "bytes of parts of textures uploaded after the first round",
};

/** One message for each figure above the recorded one (every figure is counted, none has a margin). */
export function countProblems(
  name: MatchName,
  recorded: Counts | undefined,
  measured: Counts,
): string[] {
  if (recorded === undefined) {
    return [`${name}: no recorded figures: run ${UPDATE_COMMAND}`];
  }
  const found: string[] = [];
  for (const key of Object.keys(LABELS) as Figure[]) {
    if (measured[key] > recorded[key]) {
      found.push(
        `${name}: ${LABELS[key]}: ${measured[key]}, the recorded figure is ${recorded[key]}: run ${UPDATE_COMMAND} if it is meant`,
      );
    }
  }
  for (const [what, got, want] of [
    ["textures", measured.textures_alive, recorded.textures_alive],
    ["buffers", measured.buffers_alive, recorded.buffers_alive],
  ] as const) {
    for (let round = 0; round < got.length; round++) {
      if (got[round] > (want[round] ?? 0)) {
        found.push(
          `${name}: ${got[round]} ${what} alive at the end of round ${round + 1}, the recorded figure is ${want[round]}: something made is never deleted: run ${UPDATE_COMMAND} if it is meant`,
        );
      }
    }
  }
  return found;
}

/** What must not grow from the end of round 2 to the end of the last round: the Go heap and the linear memory of core.wasm. */
export function holdProblems(name: MatchName, probed: Probed): string[] {
  const ends = probed.rounds;
  if (ends.length < 3) {
    return [`${name}: ${ends.length} rounds played, the memory needs 3`];
  }
  const second = ends[1];
  const last = ends[ends.length - 1];
  const rounds = ends.length;
  const found: string[] = [];
  if (last.heap - second.heap > HEAP_MARGIN) {
    found.push(
      `${name}: the Go heap of core.wasm grew by ${last.heap - second.heap} bytes from the end of round 2 to the end of round ${rounds}, more than ${HEAP_MARGIN}: something is kept each tick`,
    );
  }
  if (last.memory - second.memory > MEMORY_MARGIN) {
    found.push(
      `${name}: the memory of core.wasm grew from ${second.memory} to ${last.memory} bytes from the end of round 2 to the end of round ${rounds}, more than ${MEMORY_MARGIN}`,
    );
  }
  return found;
}
