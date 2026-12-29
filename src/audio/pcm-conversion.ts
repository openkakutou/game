// Pure PCM conversion logic for a decoded character sound (backlog item
// 013): `character`'s WASM contract (`wasm/types.ts`'s `Sound.pcm`) is a
// plain, interleaved, signed-16-bit JSON number array — never a
// `Uint8Array`, unlike every other binary payload this app's bridges
// expose. The Web Audio API instead wants one planar `Float32Array` per
// channel, each sample normalized to `[-1, 1]`. No DOM/`AudioContext`
// dependency here — `match-audio.ts` is the only caller, and owns turning
// the result into a real `AudioBuffer`.

/**
 * Deinterleaves and normalizes a signed-16-bit interleaved PCM array into
 * one `Float32Array` per channel, each sample scaled to `[-1, 1]`. A
 * non-positive `channels` count (malformed decoded data) degrades to mono
 * rather than dividing by zero or throwing; a sample outside the valid
 * signed-16-bit range clamps to `[-1, 1]` instead of overflowing past it.
 * An empty `pcm` array returns `channels` worth of empty `Float32Array`s —
 * the caller treats that as "nothing to play", not an error.
 */
export function buildPlanarChannels(
  pcm: ArrayLike<number>,
  channels: number,
): Float32Array<ArrayBuffer>[] {
  const safeChannels = channels > 0 ? Math.floor(channels) : 1;
  const frameCount = Math.floor(pcm.length / safeChannels);

  const result: Float32Array<ArrayBuffer>[] = [];
  for (let channel = 0; channel < safeChannels; channel++) {
    const channelData: Float32Array<ArrayBuffer> = new Float32Array(frameCount);
    for (let frame = 0; frame < frameCount; frame++) {
      channelData[frame] = int16ToNormalizedFloat(
        pcm[frame * safeChannels + channel] ?? 0,
      );
    }
    result.push(channelData);
  }
  return result;
}

/** Normalizes one signed-16-bit sample to `[-1, 1]`, clamping an out-of-range value instead of overflowing past it. */
function int16ToNormalizedFloat(sample: number): number {
  return Math.max(-1, Math.min(1, sample / 32768));
}

/** How a sound repeats, in samples: the repeats play from `loopStart` to `loopEnd`, the last one to the sound's end, the first from `startPosition`. */
export interface Repeats {
  plays: number;
  loopStart: number;
  loopEnd: number;
  startPosition: number;
}

/** What the repeats of a sound of `length` samples play: a start outside it is 0, an end not after the start or past it is its end (Ikemen GO v1.0.0's newStreamLooper). */
export function loopOf(
  { loopStart, loopEnd }: Pick<Repeats, "loopStart" | "loopEnd">,
  length: number,
): { start: number; end: number } {
  const start = loopStart > 0 && loopStart < length ? loopStart : 0;
  const end = loopEnd > start && loopEnd < length ? loopEnd : length;
  return { start, end };
}

/** Repeats past this many samples are left out: two minutes of a sound at 48000 Hz. */
const MAX_REPEATED_SAMPLES = 120 * 48000;

/** The sample a sound of `length` samples starts at: 0 for one outside it, which Ikemen GO v1.0.0 cannot seek to. */
export function startOf(
  { startPosition }: Pick<Repeats, "startPosition">,
  length: number,
): number {
  if (startPosition < 0 || startPosition > length) return 0;
  return startPosition;
}

/** A sound's channels with its repeats written out. */
export function repeatedChannels(
  channels: Float32Array<ArrayBuffer>[],
  repeats: Repeats,
): Float32Array<ArrayBuffer>[] {
  const length = channels[0]?.length ?? 0;
  const { start, end } = loopOf(repeats, length);
  const from = startOf(repeats, length);
  const most = Math.ceil(MAX_REPEATED_SAMPLES / Math.max(end - start, 1));
  const middle = Math.min(repeats.plays - 2, most);
  // Played from past the loop's end, it goes back at once.
  const first = Math.max(end - from, 0);
  return channels.map((samples) => {
    const loop = samples.subarray(start, end);
    const written = new Float32Array(
      first + middle * loop.length + length - start,
    );
    written.set(samples.subarray(from, from + first));
    for (let i = 0; i < middle; i++) {
      written.set(loop, first + i * loop.length);
    }
    written.set(samples.subarray(start), first + middle * loop.length);
    return written;
  });
}
