import { describe, expect, it } from "vitest";
import type { StoryboardMusicCommand } from "../wasm/core-types.ts";
import { musicPlan } from "./storyboard-music-plan.ts";

// The expected segments are worked out by hand from `StreamLooper.Stream` and
// `newStreamLooper` (src/sound.go:236-290 @ 54d4148a) on a track of 10 seconds
// whose points are counted at 1000 samples a second, not by running the plan.
// They are the sequences `native/internal/musicloop/looper_test.go` pins, as
// seconds.

type Play = Extract<StoryboardMusicCommand, { kind: "play" }>;

function command(overrides: Partial<Play> = {}): Play {
  return {
    kind: "play",
    path: "a.ogg",
    loop: true,
    volume: 100,
    loopStart: 0,
    loopEnd: 0,
    startPosition: 0,
    freqMul: 1,
    loopCount: -1,
    sampleRate: 1000,
    ...overrides,
  };
}

const whole = { loopStart: 0, loopEnd: 10 };

describe("musicPlan", () => {
  it("plays a track with no option from its start, looping the whole track for ever", () => {
    expect(musicPlan(command({ sampleRate: 0 }), 10)).toEqual([
      { offset: 0, loop: true, ...whole, duration: undefined, delay: 0 },
    ]);
  });

  it("plays a track that does not loop once, whatever its loop points", () => {
    expect(
      musicPlan(command({ loop: false, loopStart: 2000, loopEnd: 6000 }), 10),
    ).toEqual([
      {
        offset: 0,
        loop: false,
        loopStart: 2,
        loopEnd: 6,
        duration: undefined,
        delay: 0,
      },
    ]);
  });

  it("loops between the points for ever from the start position", () => {
    const plan = musicPlan(
      command({ loopStart: 2000, loopEnd: 6000, startPosition: 4000 }),
      10,
    );
    expect(plan).toEqual([
      {
        offset: 4,
        loop: true,
        loopStart: 2,
        loopEnd: 6,
        duration: undefined,
        delay: 0,
      },
    ]);
  });

  it("loops N times then plays on to the end: the looping source is followed by one that plays on", () => {
    const plan = musicPlan(
      command({ loopCount: 3, loopStart: 2000, loopEnd: 6000 }),
      10,
    );
    // 2 repeats: 0 to 6, then 2 to 6 (10 seconds), then 2 to the end.
    expect(plan).toEqual([
      {
        offset: 0,
        loop: true,
        loopStart: 2,
        loopEnd: 6,
        duration: 10,
        delay: 0,
      },
      {
        offset: 2,
        loop: false,
        loopStart: 2,
        loopEnd: 6,
        duration: undefined,
        delay: 10,
      },
    ]);
  });

  it.each([0, 1])(
    "plays a loop count of %i once through to the end, ignoring the end point",
    (loopCount) => {
      const plan = musicPlan(
        command({ loopCount, loopStart: 2000, loopEnd: 6000 }),
        10,
      );
      expect(plan).toHaveLength(1);
      expect(plan[0]).toMatchObject({ offset: 0, loop: false });
    },
  );

  it("uses up a repeat at once when the start position is past the end point", () => {
    const plan = musicPlan(
      command({
        loopCount: 2,
        loopStart: 2000,
        loopEnd: 6000,
        startPosition: 7000,
      }),
      10,
    );
    // The one repeat goes back to 2, which then plays on to the end.
    expect(plan).toEqual([
      {
        offset: 2,
        loop: false,
        loopStart: 2,
        loopEnd: 6,
        duration: undefined,
        delay: 0,
      },
    ]);
  });

  it.each([
    ["before the start", 4000, 3000],
    ["equal to the start", 4000, 4000],
    ["past the track", 4000, 99000],
    ["missing", 4000, 0],
  ])("takes an end point %s as the end of the track", (_name, start, end) => {
    const [first] = musicPlan(command({ loopStart: start, loopEnd: end }), 10);
    expect(first).toMatchObject({ loopStart: 4, loopEnd: 10 });
  });

  it.each([-3000, 10000, 50000])(
    "takes a start point of %i, outside the track, as its start",
    (loopStart) => {
      const [first] = musicPlan(command({ loopStart }), 10);
      expect(first).toMatchObject({ loopStart: 0 });
    },
  );

  it("holds a start position past the track to its end", () => {
    const [first] = musicPlan(
      command({ loop: false, startPosition: 99000 }),
      10,
    );
    expect(first.offset).toBe(10);
  });

  it("counts samples at the file's rate, whatever the buffer's", () => {
    const [first] = musicPlan(
      command({ sampleRate: 22050, loopStart: 22050, startPosition: 44100 }),
      10,
    );
    expect(first).toMatchObject({ offset: 2, loopStart: 1 });
  });
});
