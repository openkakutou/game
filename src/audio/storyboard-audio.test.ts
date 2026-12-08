import { describe, expect, it, vi } from "vitest";
import type { StoryboardFrame } from "../wasm/core-types.ts";
import { createStoryboardAudio } from "./storyboard-audio.ts";

interface FakeSource {
  buffer: unknown;
  loop: boolean;
  connect: ReturnType<typeof vi.fn>;
  start: ReturnType<typeof vi.fn>;
  stop: ReturnType<typeof vi.fn>;
}

interface FakeGain {
  gain: { value: number };
  connect: ReturnType<typeof vi.fn>;
}

function fakeContext() {
  const sources: FakeSource[] = [];
  const gains: FakeGain[] = [];
  const ctx = {
    state: "running",
    destination: { id: "destination" },
    createGain: vi.fn(() => {
      const node: FakeGain = { gain: { value: 1 }, connect: vi.fn() };
      gains.push(node);
      return node;
    }),
    createBuffer: vi.fn((channels: number, length: number, rate: number) => ({
      channels,
      length,
      rate,
      copyToChannel: vi.fn(),
    })),
    createBufferSource: vi.fn(() => {
      const source: FakeSource = {
        buffer: null,
        loop: false,
        connect: vi.fn(),
        start: vi.fn(),
        stop: vi.fn(),
      };
      sources.push(source);
      return source;
    }),
    resume: vi.fn(async () => {}),
    close: vi.fn(async () => {}),
  };
  return { ctx, sources, gains };
}

async function settle(): Promise<void> {
  for (let i = 0; i < 30; i++) await Promise.resolve();
}

function setup(overrides: Record<string, unknown> = {}) {
  const { ctx, sources, gains } = fakeContext();
  const storyboardMusic = vi.fn(async (path: string) => ({
    ok: true as const,
    data: new TextEncoder().encode(path),
  }));
  const storyboardSound = vi.fn(async (group: number, sample: number) => ({
    ok: true as const,
    sound: {
      group,
      sample,
      sampleRate: 11025,
      channels: 1,
      bitsPerSample: 16,
      pcm: [0, 1000, -1000],
    },
  }));
  const decodeAudioData = vi.fn(async (_ctx: unknown, data: ArrayBuffer) => ({
    decoded: new TextDecoder().decode(data),
  }));
  const onError = vi.fn();
  const audio = createStoryboardAudio({
    storyboardMusic,
    storyboardSound,
    decodeAudioData,
    onError,
    createAudioContext: () => ctx as unknown as AudioContext,
    ...overrides,
  } as never);
  return {
    audio,
    ctx,
    sources,
    gains,
    storyboardMusic,
    storyboardSound,
    decodeAudioData,
    onError,
  };
}

function frame(overrides: Partial<StoryboardFrame> = {}): StoryboardFrame {
  return {
    id: 1,
    width: 320,
    height: 240,
    ops: [],
    music: [],
    sounds: [],
    ...overrides,
  };
}

const playIntro = {
  kind: "play" as const,
  path: "chars/a/intro.mp3",
  loop: true,
  volume: 50,
};

describe("storyboard audio", () => {
  it("fetches and decodes a music file, then plays it looped through the music volume", async () => {
    const t = setup();

    t.audio.play(frame({ music: [playIntro] }), false);
    expect(t.sources).toHaveLength(0);
    await settle();

    expect(t.storyboardMusic).toHaveBeenCalledWith("chars/a/intro.mp3");
    expect(t.sources).toHaveLength(1);
    expect(t.sources[0].buffer).toEqual({ decoded: "chars/a/intro.mp3" });
    expect(t.sources[0].loop).toBe(true);
    expect(t.sources[0].connect).toHaveBeenCalledWith(t.gains[0]);
    expect(t.sources[0].start).toHaveBeenCalledWith(0);
  });

  it("plays a track that does not loop once", async () => {
    const t = setup();

    t.audio.play(frame({ music: [{ ...playIntro, loop: false }] }), false);
    await settle();

    expect(t.sources[0].loop).toBe(false);
  });

  it("plays the music at the track's percent of master times music", async () => {
    const t = setup();
    t.audio.setVolumes({ master: 50, music: 80, effects: 100 });

    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    // 0.5 x 0.8 x the track's 50%.
    expect(t.gains[0].gain.value).toBeCloseTo(0.2);
    t.audio.setVolumes({ master: 100, music: 100, effects: 100 });
    expect(t.gains[0].gain.value).toBeCloseTo(0.5);
  });

  it("stops the music on a stop command", async () => {
    const t = setup();
    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    t.audio.play(frame({ music: [{ kind: "stop" }] }), false);

    expect(t.sources[0].stop).toHaveBeenCalledTimes(1);
  });

  it("stops the music when the frame that carries the stop is on another screen", async () => {
    const t = setup();
    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    // The frame after the storyboard ended: no ops, the stop it left.
    t.audio.play(frame({ ops: [], music: [{ kind: "stop" }] }), false);

    expect(t.sources[0].stop).toHaveBeenCalledTimes(1);
  });

  it("keeps the music going while frames bring no command, after the storyboard ended too", async () => {
    const t = setup();
    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    t.audio.play(frame(), false);
    t.audio.play(null, false);

    expect(t.sources[0].stop).not.toHaveBeenCalled();
  });

  it("replaces the music playing with the next track", async () => {
    const t = setup();
    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    t.audio.play(
      frame({ music: [{ ...playIntro, path: "chars/a/next.mp3" }] }),
      false,
    );
    await settle();

    expect(t.sources[0].stop).toHaveBeenCalledTimes(1);
    expect(t.sources).toHaveLength(2);
    expect(t.sources[1].buffer).toEqual({ decoded: "chars/a/next.mp3" });
  });

  it("does not start a track whose stop came while it was loading", async () => {
    const t = setup();

    t.audio.play(frame({ music: [playIntro, { kind: "stop" }] }), false);
    await settle();

    expect(t.sources).toHaveLength(0);
  });

  it("stops the music when a match is shown", async () => {
    const t = setup();
    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    t.audio.play(null, true);

    expect(t.sources[0].stop).toHaveBeenCalledTimes(1);
  });

  it("decodes a music file once, however many times it plays", async () => {
    const t = setup();
    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    expect(t.storyboardMusic).toHaveBeenCalledTimes(1);
    expect(t.sources).toHaveLength(2);
  });

  it("plays a sound of the storyboard's file through the effects volume at its own volume", async () => {
    const t = setup();
    t.audio.setVolumes({ master: 100, music: 100, effects: 40 });

    t.audio.play(
      frame({ sounds: [{ group: 3, sample: 1, volume: 25 }] }),
      false,
    );
    await settle();

    expect(t.storyboardSound).toHaveBeenCalledWith(3, 1);
    expect(t.ctx.createBuffer).toHaveBeenCalledWith(1, 3, 11025);
    expect(t.sources).toHaveLength(1);
    expect(t.sources[0].start).toHaveBeenCalledWith(0);
    // effects gain 0.4 leads to the destination; the sound's own gain 0.25 to it.
    const own = t.gains[2];
    expect(own.gain.value).toBeCloseTo(0.25);
    expect(t.sources[0].connect).toHaveBeenCalledWith(own);
    expect(own.connect).toHaveBeenCalledWith(t.gains[1]);
    expect(t.gains[1].gain.value).toBeCloseTo(0.4);
  });

  it("builds a sound once and plays it at every cue", async () => {
    const t = setup();
    const cue = { group: 3, sample: 1, volume: 100 };

    t.audio.play(frame({ sounds: [cue] }), false);
    await settle();
    t.audio.play(frame({ sounds: [cue, cue] }), false);
    await settle();

    expect(t.storyboardSound).toHaveBeenCalledTimes(1);
    expect(t.sources).toHaveLength(3);
  });

  it("asks again for the sounds of the next storyboard", async () => {
    const t = setup();
    const cue = { group: 3, sample: 1, volume: 100 };

    t.audio.play(frame({ id: 1, sounds: [cue] }), false);
    await settle();
    t.audio.play(frame({ id: 2, sounds: [cue] }), false);
    await settle();

    expect(t.storyboardSound).toHaveBeenCalledTimes(2);
  });

  it("reports a sound the core cannot give once, plays nothing and never asks again", async () => {
    const storyboardSound = vi.fn(async () => ({
      ok: false as const,
      error: "no sound 3,1",
    }));
    const t = setup({ storyboardSound });
    const cue = { group: 3, sample: 1, volume: 100 };

    t.audio.play(frame({ sounds: [cue] }), false);
    await settle();
    t.audio.play(frame({ sounds: [cue] }), false);
    await settle();

    expect(t.onError).toHaveBeenCalledTimes(1);
    expect(t.onError.mock.calls[0][0]).toContain("no sound 3,1");
    expect(storyboardSound).toHaveBeenCalledTimes(1);
    expect(t.sources).toHaveLength(0);
  });

  it("reports a music file that is not mounted once and stays silent", async () => {
    const storyboardMusic = vi.fn(async () => ({
      ok: false as const,
      error: "not mounted",
    }));
    const t = setup({ storyboardMusic });

    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();
    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    expect(t.onError).toHaveBeenCalledTimes(1);
    expect(t.sources).toHaveLength(0);
  });

  it("reports an undecodable music file once and stays silent", async () => {
    const decodeAudioData = vi.fn(async () => {
      throw new Error("bad data");
    });
    const t = setup({ decodeAudioData });

    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    expect(t.onError).toHaveBeenCalledTimes(1);
    expect(t.onError.mock.calls[0][0]).toContain("bad data");
    expect(t.sources).toHaveLength(0);
  });

  it("makes no audio context for a frame with no command", () => {
    const createAudioContext = vi.fn();
    const t = setup({ createAudioContext });

    t.audio.play(frame(), false);
    t.audio.play(null, false);

    expect(createAudioContext).not.toHaveBeenCalled();
    expect(t.sources).toHaveLength(0);
  });

  it("stays silent, without throwing, when there is no AudioContext", async () => {
    const t = setup({
      createAudioContext: () => {
        throw new Error("unsupported");
      },
    });

    expect(() =>
      t.audio.play(frame({ music: [playIntro] }), false),
    ).not.toThrow();
    await settle();

    expect(t.storyboardMusic).not.toHaveBeenCalled();
  });

  it("stops the music and closes the context once, and plays nothing after", async () => {
    const t = setup();
    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    t.audio.stop();
    t.audio.stop();
    t.audio.play(frame({ music: [playIntro] }), false);
    await settle();

    expect(t.sources[0].stop).toHaveBeenCalledTimes(1);
    expect(t.ctx.close).toHaveBeenCalledTimes(1);
    expect(t.sources).toHaveLength(1);
  });
});
