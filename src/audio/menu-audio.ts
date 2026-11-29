// The menu sounds of the screen flow (move, confirm, cancel...): the core
// names each as a cue [sound, screen] and hands over the file the screenpack
// gives it (`wasm/core-bridge.ts`'s `packSound`), as the native program plays
// them. A file is fetched and decoded the first time it is heard, then played
// again from its decoded buffer. Unlike `match-audio.ts` it lives as long as
// the page, over every screen. Never throws: an unsupported environment, a
// missing or undecodable file degrade to silence for that sound.
import { packSound as defaultPackSound } from "../wasm/core-bridge.ts";
import type { AudioVolumes, MenuCue } from "../wasm/core-types.ts";
import {
  defaultCreateAudioContext,
  defaultDecodeAudioData,
  gainOf,
} from "./match-audio.ts";

export interface MenuAudioOptions {
  packSound?: typeof defaultPackSound;
  /** Constructs the `AudioContext`, at the first cue. Defaults to the real global one. */
  createAudioContext?: () => AudioContext;
  decodeAudioData?: (
    ctx: AudioContext,
    data: ArrayBuffer,
  ) => Promise<AudioBuffer>;
  /** Told once about each sound that could not be loaded. Defaults to a console warning. */
  onError?: (message: string) => void;
}

export interface MenuAudio {
  /** Plays the cues of a frame, whatever screen is shown. `pack` names the screenpack the files come from. */
  play(cues: readonly MenuCue[], pack: string): void;
  /** Applies the settings' volumes: the menu sounds are sound effects, at master times effects. Kept until the audio context exists. */
  setVolumes(volumes: AudioVolumes): void;
  /** Releases the audio context. Idempotent. */
  stop(): void;
}

function toArrayBuffer(bytes: Uint8Array): ArrayBuffer {
  return bytes.buffer.slice(
    bytes.byteOffset,
    bytes.byteOffset + bytes.byteLength,
  ) as ArrayBuffer;
}

export function createMenuAudio(options: MenuAudioOptions = {}): MenuAudio {
  const packSound = options.packSound ?? defaultPackSound;
  const createAudioContext =
    options.createAudioContext ?? defaultCreateAudioContext;
  const decodeAudioData = options.decodeAudioData ?? defaultDecodeAudioData;
  const onError = options.onError ?? ((message) => console.warn(message));

  let ctx: AudioContext | null = null;
  let effectsGain: GainNode | null = null;
  let effectsLevel = 1;
  let unavailable = false;
  let stopped = false;
  // The decoded buffer of each sound, null while none is known: a sound the
  // pack has no file for, or that failed, stays null and is never asked again.
  const buffers = new Map<string, Promise<AudioBuffer | null>>();

  function context(): AudioContext | null {
    if (ctx !== null || unavailable) return ctx;
    try {
      ctx = createAudioContext();
      effectsGain = ctx.createGain();
      effectsGain.gain.value = effectsLevel;
      effectsGain.connect(ctx.destination);
    } catch {
      unavailable = true;
    }
    return ctx;
  }

  async function load(
    audio: AudioContext,
    cue: MenuCue,
  ): Promise<AudioBuffer | null> {
    const what = `menu sound ${cue.sound} of ${cue.screen}`;
    const file = await packSound(cue.screen, cue.sound);
    if (!file.ok) {
      onError(`${what}: ${file.error}`);
      return null;
    }
    if (file.data === null) return null;
    try {
      return await decodeAudioData(audio, toArrayBuffer(file.data));
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : String(err);
      onError(`${what}: ${message}`);
      return null;
    }
  }

  async function playOne(
    audio: AudioContext,
    cue: MenuCue,
    pack: string,
  ): Promise<void> {
    const key = `${pack}|${cue.screen}|${cue.sound}`;
    let pending = buffers.get(key);
    if (pending === undefined) {
      pending = load(audio, cue);
      buffers.set(key, pending);
    }
    const buffer = await pending;
    if (buffer === null || stopped) return;
    try {
      const source = audio.createBufferSource();
      source.buffer = buffer;
      source.connect(effectsGain ?? audio.destination);
      source.start(0);
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : String(err);
      onError(`menu sound ${cue.sound} of ${cue.screen}: ${message}`);
    }
  }

  return {
    play(cues, pack) {
      if (stopped || cues.length === 0) return;
      const audio = context();
      if (audio === null) return;
      if (audio.state === "suspended") audio.resume().catch(() => {});
      for (const cue of cues) void playOne(audio, cue, pack);
    },
    setVolumes(volumes) {
      effectsLevel = gainOf(volumes.master, volumes.effects);
      if (effectsGain !== null) effectsGain.gain.value = effectsLevel;
    },
    stop() {
      if (stopped) return;
      stopped = true;
      if (ctx !== null) ctx.close().catch(() => {});
    },
  };
}
