// How a storyboard track plays in Web Audio: the start position, loop points
// and loop count of a music command (Ikemen GO's `Bgm.Open` and
// `StreamLooper`, src/sound.go:236-290 and 410-420 @ 54d4148a) as the sources
// to schedule. The native build plays the same command with
// `native/internal/musicloop`, which these rules mirror.
import type { StoryboardMusicCommand } from "../wasm/core-types.ts";

type PlayCommand = Extract<StoryboardMusicCommand, { kind: "play" }>;

/** One source to start: where it starts in the track, whether it loops between the points, for how long and after how long. */
export interface MusicSegment {
  /** Seconds into the track the source starts at. */
  offset: number;
  loop: boolean;
  loopStart: number;
  loopEnd: number;
  /** Seconds of the track to play, undefined to play on (looping for ever when it loops). */
  duration: number | undefined;
  /** Seconds after the start of the music at which the source starts, at the track's speed. */
  delay: number;
}

/** The loops left after the first play (-1 for ever): a track that does not loop has none. */
function repeatsOf(command: PlayCommand): number {
  if (!command.loop) return 0;
  if (command.loopCount < 0) return -1;
  return Math.max(0, command.loopCount - 1);
}

/**
 * The segments that play `command` on a track of `length` seconds. A start
 * outside the track is the track's start and an end at or before it, or past
 * the track, is the track's end (`newStreamLooper`, sound.go:236-247). A track
 * with no loop left plays on from its start position to its end, whatever its
 * end point (the fast path of `Stream`, sound.go:253-255). With loops left,
 * the track plays to the end point, goes back to the start point once for each
 * and plays on to its end from the last one: the source that loops is
 * followed by one that plays on.
 * shortcut: Ikemen GO decides at its next audio call that the last loop has
 * begun, here it is from the seek; the two differ only for a loop shorter than
 * one audio buffer.
 */
export function musicPlan(
  command: PlayCommand,
  length: number,
): MusicSegment[] {
  const rate = command.sampleRate;
  let loopStart = 0;
  let loopEnd = length;
  let offset = 0;
  if (rate > 0) {
    const start = command.loopStart / rate;
    if (start >= 0 && start < length) loopStart = start;
    const end = command.loopEnd / rate;
    if (end > loopStart && end < length) loopEnd = end;
    offset = Math.min(Math.max(command.startPosition / rate, 0), length);
  }
  let repeats = repeatsOf(command);
  if (repeats !== 0 && offset >= loopEnd) {
    // Nothing left to play before the end point: a repeat is used up at once.
    if (repeats > 0) repeats--;
    offset = loopStart;
  }
  if (repeats === 0) {
    return [
      {
        offset,
        loop: false,
        loopStart,
        loopEnd,
        duration: undefined,
        delay: 0,
      },
    ];
  }
  if (repeats < 0) {
    return [
      { offset, loop: true, loopStart, loopEnd, duration: undefined, delay: 0 },
    ];
  }
  const duration = loopEnd - offset + (repeats - 1) * (loopEnd - loopStart);
  return [
    { offset, loop: true, loopStart, loopEnd, duration, delay: 0 },
    {
      offset: loopStart,
      loop: false,
      loopStart,
      loopEnd,
      duration: undefined,
      delay: duration,
    },
  ];
}
