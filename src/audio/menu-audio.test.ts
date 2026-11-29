import { describe, expect, it, vi } from "vitest";
import { createMenuAudio } from "./menu-audio.ts";

function fakeContext(state = "running") {
  const sources: {
    buffer: unknown;
    connect: ReturnType<typeof vi.fn>;
    start: ReturnType<typeof vi.fn>;
  }[] = [];
  const ctx = {
    state,
    destination: { id: "destination" },
    gains: [] as {
      gain: { value: number };
      connect: ReturnType<typeof vi.fn>;
    }[],
    createGain: vi.fn(() => {
      const node = { gain: { value: 1 }, connect: vi.fn() };
      ctx.gains.push(node);
      return node;
    }),
    resume: vi.fn(async () => {}),
    close: vi.fn(async () => {}),
    createBufferSource: vi.fn(() => {
      const source = { buffer: null, connect: vi.fn(), start: vi.fn() };
      sources.push(source);
      return source;
    }),
  };
  return { ctx, sources };
}

async function settle(): Promise<void> {
  for (let i = 0; i < 20; i++) await Promise.resolve();
}

function setup(overrides: Record<string, unknown> = {}, state = "running") {
  const { ctx, sources } = fakeContext(state);
  const packSound = vi.fn(async (screen: string, sound: string) => ({
    ok: true as const,
    data: new TextEncoder().encode(`${screen}/${sound}`),
  }));
  const decodeAudioData = vi.fn(async (_ctx: unknown, data: ArrayBuffer) => ({
    decoded: new TextDecoder().decode(data),
  }));
  const onError = vi.fn();
  const createAudioContext = vi.fn(() => ctx);
  const audio = createMenuAudio({
    packSound,
    decodeAudioData,
    onError,
    createAudioContext,
    ...overrides,
  } as never);
  return {
    audio,
    ctx,
    sources,
    packSound,
    decodeAudioData,
    onError,
    createAudioContext,
  };
}

const confirm = { sound: "confirm", screen: "title" };

describe("menu audio", () => {
  it("fetches, decodes and plays the file of a cue, once it is ready", async () => {
    const t = setup();

    t.audio.play([confirm], "default");
    expect(t.sources).toHaveLength(0);
    await settle();

    expect(t.packSound).toHaveBeenCalledWith("title", "confirm");
    expect(t.sources).toHaveLength(1);
    expect(t.sources[0].buffer).toEqual({ decoded: "title/confirm" });
    // Through the effects' volume, which leads to the destination.
    expect(t.sources[0].connect).toHaveBeenCalledWith(t.ctx.gains[0]);
    expect(t.ctx.gains[0].connect).toHaveBeenCalledWith(t.ctx.destination);
    expect(t.sources[0].start).toHaveBeenCalledWith(0);
  });

  it("decodes a sound once and plays it again at every cue", async () => {
    const t = setup();
    t.audio.play([confirm], "default");
    await settle();

    t.audio.play([confirm, confirm], "default");
    await settle();

    expect(t.packSound).toHaveBeenCalledTimes(1);
    expect(t.decodeAudioData).toHaveBeenCalledTimes(1);
    expect(t.sources).toHaveLength(3);
  });

  it("keeps the same sound of another screen or another pack apart", async () => {
    const t = setup();

    t.audio.play([confirm, { sound: "confirm", screen: "stageSelect" }], "a");
    t.audio.play([confirm], "b");
    await settle();

    expect(t.packSound).toHaveBeenCalledTimes(3);
    expect(t.sources).toHaveLength(3);
  });

  it("plays nothing, and asks no more, for a sound the pack has no file for", async () => {
    const t = setup({
      packSound: vi.fn(async () => ({ ok: true as const, data: null })),
    });

    t.audio.play([confirm], "default");
    await settle();
    t.audio.play([confirm], "default");
    await settle();

    expect(t.sources).toHaveLength(0);
    expect(t.onError).not.toHaveBeenCalled();
  });

  it("reports a sound the core cannot read once, plays nothing and never retries", async () => {
    const t = setup({
      packSound: vi.fn(async () => ({
        ok: false as const,
        error: "unreadable",
      })),
    });

    t.audio.play([confirm], "default");
    await settle();
    t.audio.play([confirm], "default");
    await settle();

    expect(t.onError).toHaveBeenCalledTimes(1);
    expect(t.onError.mock.calls[0][0]).toContain("unreadable");
    expect(t.sources).toHaveLength(0);
  });

  it("reports a sound that cannot be decoded once and plays nothing", async () => {
    const t = setup({
      decodeAudioData: vi.fn(async () => {
        throw new Error("bad audio");
      }),
    });

    t.audio.play([confirm], "default");
    await settle();

    expect(t.onError).toHaveBeenCalledTimes(1);
    expect(t.onError.mock.calls[0][0]).toContain("bad audio");
    expect(t.sources).toHaveLength(0);
  });

  it("resumes an audio context the browser suspended until a first key press", async () => {
    const t = setup({}, "suspended");

    t.audio.play([confirm], "default");
    await settle();

    expect(t.ctx.resume).toHaveBeenCalled();
  });

  it("stays silent, and fetches nothing, where there is no AudioContext", async () => {
    const t = setup({
      createAudioContext: () => {
        throw new Error("no audio here");
      },
    });

    t.audio.play([confirm], "default");
    await settle();

    expect(t.packSound).not.toHaveBeenCalled();
  });

  it("plays nothing once stopped, and releases the audio context", async () => {
    const t = setup();
    t.audio.play([confirm], "default");
    await settle();

    t.audio.stop();
    t.audio.stop();
    t.audio.play([confirm], "default");
    await settle();

    expect(t.ctx.close).toHaveBeenCalledTimes(1);
    expect(t.sources).toHaveLength(1);
  });

  it("plays at the effects volume of the settings, master times effects", async () => {
    const t = setup();
    t.audio.setVolumes({ master: 50, music: 10, effects: 80 });

    t.audio.play([confirm], "default");
    await settle();

    expect(t.ctx.gains[0].gain.value).toBeCloseTo(0.4);
  });

  it("keeps the volumes it was given before the first cue created its audio context", async () => {
    const t = setup();
    t.audio.setVolumes({ master: 100, music: 0, effects: 25 });
    expect(t.createAudioContext).not.toHaveBeenCalled();

    t.audio.play([confirm], "default");
    await settle();

    expect(t.ctx.gains[0].gain.value).toBeCloseTo(0.25);
  });

  it("follows a volume changed while playing", async () => {
    const t = setup();
    t.audio.play([confirm], "default");
    await settle();

    t.audio.setVolumes({ master: 0, music: 100, effects: 100 });

    expect(t.ctx.gains[0].gain.value).toBe(0);
  });

  it("creates the audio context at the first cue, not before", () => {
    const t = setup();

    t.audio.play([], "default");

    expect(t.createAudioContext).not.toHaveBeenCalled();
  });
});
