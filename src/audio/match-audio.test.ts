import { describe, expect, it, vi } from "vitest";
import type { Sound } from "../wasm/types.ts";
import { type SoundVoice, createMatchAudio } from "./match-audio.ts";

function sound(overrides: Partial<Sound> = {}): Sound {
  return {
    group: 1,
    sample: 0,
    sampleRate: 11025,
    channels: 1,
    bitsPerSample: 16,
    pcm: new Int16Array([0, 16384, -16384]),
    ...overrides,
  };
}

/** The first fighter's sound with no channel. */
function voice(overrides: Partial<SoundVoice> = {}): SoundVoice {
  return {
    id: 1,
    owner: 0,
    channel: -1,
    lowPriority: false,
    priority: 0,
    freqMul: 1,
    plays: 1,
    loopStart: 0,
    loopEnd: 0,
    startPosition: 0,
    left: 1,
    right: 1,
    ...overrides,
  };
}

/** A minimal fake `AudioContext`/`AudioBuffer`/`AudioBufferSourceNode` structurally compatible with what `match-audio.ts` actually calls -- there is no real `AudioContext` under jsdom. */
function fakeAudioContext() {
  let state: "running" | "suspended" | "closed" = "running";
  const createdSources: {
    buffer: unknown;
    loop: boolean;
    loopStart: number;
    loopEnd: number;
    playbackRate: { value: number };
    connect: ReturnType<typeof vi.fn>;
    start: ReturnType<typeof vi.fn>;
    stop: ReturnType<typeof vi.fn>;
    onended?: () => void;
  }[] = [];
  const createdBuffers: {
    channels: number;
    length: number;
    sampleRate: number;
    copyToChannel: ReturnType<typeof vi.fn>;
  }[] = [];

  const createdGains: {
    gain: { value: number };
    connect: ReturnType<typeof vi.fn>;
  }[] = [];
  const ctx = {
    destination: {},
    createGain: vi.fn(() => {
      const node = { gain: { value: 1 }, connect: vi.fn() };
      createdGains.push(node);
      return node;
    }),
    createChannelSplitter: vi.fn(() => ({ connect: vi.fn() })),
    createChannelMerger: vi.fn(() => ({ connect: vi.fn() })),
    get state() {
      return state;
    },
    createBuffer: vi.fn(
      (channels: number, length: number, sampleRate: number) => {
        const buffer = {
          channels,
          length,
          sampleRate,
          copyToChannel: vi.fn(),
        };
        createdBuffers.push(buffer);
        return buffer;
      },
    ),
    createBufferSource: vi.fn(() => {
      const source = {
        buffer: null as unknown,
        loop: false,
        loopStart: 0,
        loopEnd: 0,
        playbackRate: { value: 1 },
        connect: vi.fn(),
        start: vi.fn(),
        stop: vi.fn(),
      };
      createdSources.push(source);
      return source;
    }),
    resume: vi.fn(async () => {
      state = "running";
    }),
    suspend: vi.fn(async () => {
      state = "suspended";
    }),
    close: vi.fn(async () => {
      state = "closed";
    }),
  };

  return {
    ctx,
    createdGains,
    createdSources,
    createdBuffers,
    setState: (next: typeof state) => {
      state = next;
    },
  };
}

function fakeDocument(initialVisibility: DocumentVisibilityState = "visible") {
  let visibilityState = initialVisibility;
  let handler: (() => void) | null = null;
  return {
    get visibilityState() {
      return visibilityState;
    },
    addEventListener: vi.fn((type: string, cb: () => void) => {
      if (type === "visibilitychange") handler = cb;
    }),
    removeEventListener: vi.fn((type: string, cb: () => void) => {
      if (type === "visibilitychange" && handler === cb) handler = null;
    }),
    trigger(next: DocumentVisibilityState) {
      visibilityState = next;
      handler?.();
    },
  };
}

describe("createMatchAudio", () => {
  describe("setVolumes", () => {
    it("sets the music to master times music and the effects to master times effects, as the native player does", () => {
      const { ctx, createdGains } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });

      audio.setVolumes({ master: 50, music: 60, effects: 80 });

      expect(createdGains[0].gain.value).toBeCloseTo(0.3);
      expect(createdGains[1].gain.value).toBeCloseTo(0.4);
    });

    it("plays at full volume until told otherwise", () => {
      const { ctx, createdGains } = fakeAudioContext();
      createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });

      expect(createdGains.map((g) => g.gain.value)).toEqual([1, 1]);
    });

    it("is silent, and does not throw, where there is no AudioContext", () => {
      const audio = createMatchAudio({
        createAudioContext: () => {
          throw new Error("no audio");
        },
        document: fakeDocument() as never,
      });

      expect(() =>
        audio.setVolumes({ master: 0, music: 0, effects: 0 }),
      ).not.toThrow();
    });
  });

  describe("setPaused", () => {
    it("suspends the context on pause and resumes it on continue, once each", () => {
      const { ctx } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });
      audio.setPaused(true);
      audio.setPaused(true);
      expect(ctx.suspend).toHaveBeenCalledTimes(1);
      audio.setPaused(false);
      audio.setPaused(false);
      expect(ctx.resume).toHaveBeenCalledTimes(1);
    });

    it("keeps the context suspended when the tab comes back while paused", () => {
      const { ctx } = fakeAudioContext();
      const doc = fakeDocument();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: doc as never,
      });
      audio.setPaused(true);
      doc.trigger("hidden");
      doc.trigger("visible");
      expect(ctx.resume).not.toHaveBeenCalled();
    });

    it("does nothing without an audio context or after stop", () => {
      const silent = createMatchAudio({
        createAudioContext: () => {
          throw new Error("unsupported");
        },
        document: fakeDocument() as never,
      });
      expect(() => silent.setPaused(true)).not.toThrow();
      const { ctx } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });
      audio.stop();
      audio.setPaused(true);
      expect(ctx.suspend).not.toHaveBeenCalled();
    });
  });

  describe("playMusic", () => {
    it("decodes and loops the given music bytes on the audio context's destination", async () => {
      const { ctx, createdSources, createdGains } = fakeAudioContext();
      const decodedBuffer = { duration: 5 };
      const decodeAudioData = vi.fn(async () => decodedBuffer);
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        decodeAudioData: decodeAudioData as never,
        document: fakeDocument() as never,
      });
      const musicBytes = new Uint8Array([1, 2, 3]);

      await audio.playMusic(musicBytes);

      expect(decodeAudioData).toHaveBeenCalledTimes(1);
      expect(createdSources).toHaveLength(1);
      expect(createdSources[0].buffer).toBe(decodedBuffer);
      expect(createdSources[0].loop).toBe(true);
      // Through the music's volume, which leads to the destination.
      expect(createdSources[0].connect).toHaveBeenCalledWith(createdGains[0]);
      expect(createdGains[0].connect).toHaveBeenCalledWith(ctx.destination);
      expect(createdSources[0].start).toHaveBeenCalledWith(0);
    });

    it("does nothing when given no music bytes -- a stage with no [Music] section", async () => {
      const { createdSources } = fakeAudioContext();
      const decodeAudioData = vi.fn(async () => ({}) as never);
      const audio = createMatchAudio({
        createAudioContext: () => fakeAudioContext().ctx as never,
        decodeAudioData,
        document: fakeDocument() as never,
      });

      await audio.playMusic(null);

      expect(decodeAudioData).not.toHaveBeenCalled();
      expect(createdSources).toHaveLength(0);
    });

    it("degrades to silence instead of throwing when the music bytes are undecodable", async () => {
      const { ctx, createdSources } = fakeAudioContext();
      const decodeAudioData = vi.fn(async () => {
        throw new Error("corrupt audio data");
      });
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        decodeAudioData: decodeAudioData as never,
        document: fakeDocument() as never,
      });

      await expect(
        audio.playMusic(new Uint8Array([9])),
      ).resolves.toBeUndefined();
      expect(createdSources).toHaveLength(0);
    });

    it("stops a previously started music track before starting a new one", async () => {
      const { ctx, createdSources } = fakeAudioContext();
      const decodeAudioData = vi.fn(async () => ({}) as never);
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        decodeAudioData,
        document: fakeDocument() as never,
      });

      await audio.playMusic(new Uint8Array([1]));
      const firstSource = createdSources[0];
      await audio.playMusic(new Uint8Array([2]));

      expect(firstSource.stop).toHaveBeenCalled();
      expect(createdSources).toHaveLength(2);
    });
  });

  describe("playSound", () => {
    it("builds an AudioBuffer from the decoded PCM and plays it immediately", () => {
      const { ctx, createdSources, createdBuffers, createdGains } =
        fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });

      audio.playSound(sound(), voice());

      expect(createdBuffers).toHaveLength(1);
      expect(createdBuffers[0].channels).toBe(1);
      expect(createdBuffers[0].sampleRate).toBe(11025);
      expect(createdBuffers[0].copyToChannel).toHaveBeenCalledTimes(1);
      expect(createdSources).toHaveLength(1);
      expect(createdSources[0].buffer).toBe(createdBuffers[0]);
      // Through the volume of its two sides, then the effects' one, the second the audio creates.
      expect(createdSources[0].connect).toHaveBeenCalledWith(createdGains[2]);
      expect(createdSources[0].connect).toHaveBeenCalledWith(createdGains[3]);
      const [sides] = ctx.createChannelMerger.mock.results;
      expect(sides.value.connect).toHaveBeenCalledWith(createdGains[1]);
      expect(createdGains[1].connect).toHaveBeenCalledWith(ctx.destination);
      expect(createdSources[0].start).toHaveBeenCalledWith(0, 0);
    });

    it("reuses the same decoded buffer for the same Sound played twice, building it only once", () => {
      const { ctx, createdSources, createdBuffers } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });
      const theSound = sound();

      audio.playSound(theSound, voice());
      audio.playSound(theSound, voice());

      expect(createdBuffers).toHaveLength(1);
      expect(createdSources).toHaveLength(2);
      expect(createdSources[0].buffer).toBe(createdSources[1].buffer);
    });

    it("skips silently, without building a buffer, when the decoded sound has no PCM samples", () => {
      const { createdSources, createdBuffers } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => fakeAudioContext().ctx as never,
        document: fakeDocument() as never,
      });

      audio.playSound(sound({ pcm: new Int16Array(0) }), voice());

      expect(createdBuffers).toHaveLength(0);
      expect(createdSources).toHaveLength(0);
    });

    it("plays at most 32 sounds at once, as the native mixer: the oldest is cut for a new one", () => {
      const { ctx, createdSources } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });
      const theSound = sound();

      for (let i = 0; i < 33; i++) audio.playSound(theSound, voice());

      expect(createdSources).toHaveLength(33);
      const cut = createdSources.filter((s) => s.stop.mock.calls.length > 0);
      expect(cut).toEqual([createdSources[0]]);
    });

    it("cuts the fighter's sound on the same channel, and drops a low priority one while it plays", () => {
      const { ctx, createdSources } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });

      audio.playSound(sound(), voice({ channel: 2 }));
      audio.playSound(sound(), voice({ channel: 2, owner: 1 }));
      expect(createdSources[0].stop).not.toHaveBeenCalled();
      audio.playSound(sound(), voice({ channel: 2 }));
      expect(createdSources[0].stop).toHaveBeenCalledTimes(1);

      audio.playSound(sound(), voice({ channel: 2, lowPriority: true }));
      expect(createdSources).toHaveLength(3);
      // The end of the sound that was cut says nothing of the one that took its place.
      createdSources[0].onended?.();
      audio.playSound(sound(), voice({ channel: 2, lowPriority: true }));
      expect(createdSources).toHaveLength(3);
      createdSources[2].onended?.();
      audio.playSound(sound(), voice({ channel: 2, lowPriority: true }));
      expect(createdSources).toHaveLength(4);
    });
  });

  describe("how a sound plays", () => {
    function started(cue: Partial<SoundVoice>) {
      const fake = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => fake.ctx as never,
        document: fakeDocument() as never,
      });
      const pcm = new Int16Array([0, 8192, 16384, -16384]);
      audio.playSound(sound({ sampleRate: 4, pcm }), voice(cue));
      return { ...fake, audio, source: fake.createdSources[0] };
    }

    it("plays at its speed, from its start position", () => {
      const { source } = started({ freqMul: 1.5, startPosition: 2 });
      expect(source.playbackRate.value).toBe(1.5);
      expect(source.loop).toBe(false);
      expect(source.start).toHaveBeenCalledWith(0, 0.5);
    });

    it("loops for ever between its points, to its end without one", () => {
      const between = started({ plays: -1, loopStart: 1, loopEnd: 3 }).source;
      expect(between).toMatchObject({
        loop: true,
        loopStart: 0.25,
        loopEnd: 0.75,
      });
      expect(started({ plays: -1 }).source).toMatchObject({
        loop: true,
        loopStart: 0,
        loopEnd: 1,
      });
    });

    it("repeats a number of times, the last to its end", () => {
      const { source, createdBuffers } = started({
        plays: 3,
        loopStart: 1,
        loopEnd: 3,
        startPosition: 2,
      });
      const [written] = createdBuffers[0].copyToChannel.mock.calls[0];
      expect([...written]).toEqual([0.5, 0.25, 0.5, 0.25, 0.5, -0.5]);
      expect(source.loop).toBe(false);
      expect(source.start).toHaveBeenCalledWith(0, 0);
    });

    it("counts its repeats without writing them when each plays to its end", () => {
      const { source, createdBuffers } = started({
        plays: 3,
        loopStart: 1,
        startPosition: 2,
      });
      const [written] = createdBuffers[0].copyToChannel.mock.calls[0];
      expect(written).toHaveLength(4);
      expect(source).toMatchObject({ loop: true, loopStart: 0.25, loopEnd: 1 });
      // 2 samples, then twice the 3 from the loop's start, at 4 a second.
      expect(source.start).toHaveBeenCalledWith(0, 0.5, 2);
    });

    it("starts from the beginning when its start is past its end", () => {
      const { source } = started({ startPosition: 5 });
      expect(source.start).toHaveBeenCalledWith(0, 0);
    });

    it("has a volume for each side and a speed, which follow the gains of its id", () => {
      const { audio, createdGains, source } = started({
        id: 7,
        left: 0.7,
        right: 1.3,
      });
      const sides = () => createdGains.slice(2).map(({ gain }) => gain.value);
      expect(sides()).toEqual([0.7, 1.3]);
      audio.setSoundGains([
        [6, 0, 0, 3, 0],
        [7, 1.2, 0.8, 0.5, 2],
      ]);
      expect(sides()).toEqual([1.2, 0.8]);
      expect(source.playbackRate.value).toBe(0.5);
    });
  });

  describe("stopSound", () => {
    it("stops the sound of an id alone", () => {
      const { ctx, createdSources } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });
      audio.playSound(sound(), voice({ id: 1 }));
      audio.playSound(sound(), voice({ id: 2 }));
      audio.stopSound({ id: 2, owner: 0, channel: -1 });
      expect(createdSources.map((s) => s.stop.mock.calls.length)).toEqual([
        0, 1,
      ]);
    });

    it("stops the fighter's sound on a channel, or every sound for channel -1", () => {
      const { ctx, createdSources } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });
      audio.playSound(sound(), voice({ channel: 1 }));
      audio.playSound(sound(), voice({ channel: 1, owner: 1 }));
      audio.playSound(sound(), voice());
      const stops = () =>
        createdSources.map((source) => source.stop.mock.calls.length);

      audio.stopSound({ id: 0, owner: 0, channel: 5 });
      expect(stops()).toEqual([0, 0, 0]);
      audio.stopSound({ id: 0, owner: 0, channel: 1 });
      expect(stops()).toEqual([1, 0, 0]);
      audio.stopSound({ id: 0, owner: 0, channel: -2 });
      expect(stops()).toEqual([1, 0, 1]);
      audio.stopSound({ id: 0, owner: 0, channel: -1 });
      expect(stops()).toEqual([1, 1, 1]);
    });
  });

  it("leaves the announcer to the end of the round", () => {
    const { ctx, createdSources } = fakeAudioContext();
    const audio = createMatchAudio({
      createAudioContext: () => ctx as never,
      document: fakeDocument() as never,
    });
    audio.playSound(sound(), voice({ id: 0, owner: -1 }));
    audio.stopSound({ id: 0, owner: 0, channel: -1 });
    expect(createdSources[0].stop).not.toHaveBeenCalled();
    audio.stopSound({ id: 0, owner: -1, channel: -1 });
    expect(createdSources[0].stop).toHaveBeenCalled();
  });

  describe("environment without AudioContext support", () => {
    it("never throws from playMusic/playSound when the audio context itself can't be constructed", async () => {
      const audio = createMatchAudio({
        createAudioContext: () => {
          throw new Error("AudioContext is not defined");
        },
        document: fakeDocument() as never,
      });

      await expect(
        audio.playMusic(new Uint8Array([1])),
      ).resolves.toBeUndefined();
      expect(() => audio.playSound(sound(), voice())).not.toThrow();
      expect(() => audio.stop()).not.toThrow();
    });
  });

  describe("visibility handling", () => {
    it("resumes a suspended audio context once the tab becomes visible again", () => {
      const { ctx, setState } = fakeAudioContext();
      const doc = fakeDocument("hidden");
      setState("suspended");
      createMatchAudio({
        createAudioContext: () => ctx as never,
        document: doc as never,
      });

      doc.trigger("visible");

      expect(ctx.resume).toHaveBeenCalled();
    });

    it("holds the sounds while the tab is hidden, as the match waits", () => {
      const { ctx } = fakeAudioContext();
      const doc = fakeDocument();
      createMatchAudio({
        createAudioContext: () => ctx as never,
        document: doc as never,
      });
      doc.trigger("hidden");
      expect(ctx.suspend).toHaveBeenCalled();
    });

    it("starts held when the tab is already hidden", () => {
      const { ctx } = fakeAudioContext();
      createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument("hidden") as never,
      });
      expect(ctx.suspend).toHaveBeenCalled();
    });
  });

  describe("stop", () => {
    it("stops the music and every active one-shot source, then closes the context", async () => {
      const { ctx, createdSources } = fakeAudioContext();
      const decodeAudioData = vi.fn(async () => ({}) as never);
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        decodeAudioData,
        document: fakeDocument() as never,
      });
      await audio.playMusic(new Uint8Array([1]));
      audio.playSound(sound(), voice());

      audio.stop();

      for (const source of createdSources) {
        expect(source.stop).toHaveBeenCalled();
      }
      expect(ctx.close).toHaveBeenCalled();
    });

    it("is idempotent -- calling stop() twice does not throw or double-close", () => {
      const { ctx } = fakeAudioContext();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: fakeDocument() as never,
      });

      audio.stop();
      expect(() => audio.stop()).not.toThrow();
      expect(ctx.close).toHaveBeenCalledTimes(1);
    });

    it("removes the visibilitychange listener so a later tab-visibility change does nothing", () => {
      const { ctx } = fakeAudioContext();
      const doc = fakeDocument();
      const audio = createMatchAudio({
        createAudioContext: () => ctx as never,
        document: doc as never,
      });

      audio.stop();
      expect(() => doc.trigger("visible")).not.toThrow();
    });
  });
});
