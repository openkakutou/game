// The music and sounds of the storyboard the core plays (the frame's
// `storyboard` commands, see `native/internal/core/storyboard.go`), as the
// native player plays them: a music file looped or played once at the track's
// percent of the settings' music volume until another command or a match
// replaces it, and the sounds of the storyboard's own sound file at their
// percent of the effects volume. The core names a file or a sample; its bytes
// come from the core (`storyboardMusic`, `storyboardSound`), decoded once and
// cached (a sound for the storyboard it belongs to); one that fails is
// reported once and stays silent. Never throws: an unsupported environment, a
// missing or undecodable file degrade to silence for that sound.
import {
  storyboardMusic as defaultStoryboardMusic,
  storyboardSound as defaultStoryboardSound,
} from "../wasm/core-bridge.ts";
import type { AudioVolumes, StoryboardFrame } from "../wasm/core-types.ts";
import {
  buildAudioBuffer,
  defaultCreateAudioContext,
  defaultDecodeAudioData,
  gainOf,
} from "./match-audio.ts";

export interface StoryboardAudioOptions {
  storyboardMusic?: typeof defaultStoryboardMusic;
  storyboardSound?: typeof defaultStoryboardSound;
  /** Constructs the `AudioContext`, at the first command. Defaults to the real global one. */
  createAudioContext?: () => AudioContext;
  decodeAudioData?: (
    ctx: AudioContext,
    data: ArrayBuffer,
  ) => Promise<AudioBuffer>;
  /** Told once about each music or sound that could not be loaded. Defaults to a console warning. */
  onError?: (message: string) => void;
}

export interface StoryboardAudio {
  /**
   * Carries out the commands of a frame, in order. `matchShown` says a match
   * is on screen, whose own music replaces the storyboard's.
   */
  play(storyboard: StoryboardFrame | null, matchShown: boolean): void;
  /** Applies the settings' volumes: music at master times music, sounds at master times effects. Kept until the audio context exists. */
  setVolumes(volumes: AudioVolumes): void;
  /** Stops everything and releases the audio context. Idempotent. */
  stop(): void;
}

function toArrayBuffer(bytes: Uint8Array): ArrayBuffer {
  return bytes.buffer.slice(
    bytes.byteOffset,
    bytes.byteOffset + bytes.byteLength,
  ) as ArrayBuffer;
}

export function createStoryboardAudio(
  options: StoryboardAudioOptions = {},
): StoryboardAudio {
  const storyboardMusic = options.storyboardMusic ?? defaultStoryboardMusic;
  const storyboardSound = options.storyboardSound ?? defaultStoryboardSound;
  const createAudioContext =
    options.createAudioContext ?? defaultCreateAudioContext;
  const decodeAudioData = options.decodeAudioData ?? defaultDecodeAudioData;
  const onError = options.onError ?? ((message) => console.warn(message));

  let ctx: AudioContext | null = null;
  let musicGain: GainNode | null = null;
  let effectsGain: GainNode | null = null;
  let musicLevel = 1;
  let effectsLevel = 1;
  // The percent of the settings' music volume the track playing asks for.
  let trackVolume = 100;
  let unavailable = false;
  let stopped = false;
  let musicSource: AudioBufferSourceNode | null = null;
  // Counts the music commands: a track that finished loading after another
  // command is not started.
  let musicSeq = 0;
  let storyboardId: number | null = null;
  // The decoded buffer of each music file, and of each sound of the
  // storyboard playing, null once it failed (reported, not retried).
  const tracks = new Map<string, Promise<AudioBuffer | null>>();
  const sounds = new Map<string, Promise<AudioBuffer | null>>();

  function context(): AudioContext | null {
    if (ctx !== null || unavailable) return ctx;
    try {
      ctx = createAudioContext();
      musicGain = ctx.createGain();
      effectsGain = ctx.createGain();
      musicGain.connect(ctx.destination);
      effectsGain.connect(ctx.destination);
      applyVolumes();
    } catch {
      unavailable = true;
    }
    return ctx;
  }

  function applyVolumes(): void {
    if (musicGain !== null)
      musicGain.gain.value = musicLevel * (trackVolume / 100);
    if (effectsGain !== null) effectsGain.gain.value = effectsLevel;
  }

  function stopSource(): void {
    if (musicSource === null) return;
    try {
      musicSource.stop();
    } catch {
      // Already stopped/ended -- nothing left to do.
    }
    musicSource = null;
  }

  async function loadTrack(
    audio: AudioContext,
    path: string,
  ): Promise<AudioBuffer | null> {
    const file = await storyboardMusic(path);
    if (!file.ok) {
      onError(`storyboard music ${path}: ${file.error}`);
      return null;
    }
    try {
      return await decodeAudioData(audio, toArrayBuffer(file.data));
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : String(err);
      onError(`storyboard music ${path}: ${message}`);
      return null;
    }
  }

  async function playTrack(
    audio: AudioContext,
    path: string,
    loop: boolean,
    seq: number,
  ): Promise<void> {
    let pending = tracks.get(path);
    if (pending === undefined) {
      pending = loadTrack(audio, path);
      tracks.set(path, pending);
    }
    const buffer = await pending;
    if (buffer === null || stopped || seq !== musicSeq) return;
    try {
      const source = audio.createBufferSource();
      source.buffer = buffer;
      source.loop = loop;
      source.connect(musicGain ?? audio.destination);
      source.start(0);
      musicSource = source;
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : String(err);
      onError(`storyboard music ${path}: ${message}`);
    }
  }

  async function loadSound(
    audio: AudioContext,
    group: number,
    sample: number,
  ): Promise<AudioBuffer | null> {
    const found = await storyboardSound(group, sample);
    if (!found.ok) {
      onError(`storyboard sound ${group},${sample}: ${found.error}`);
      return null;
    }
    const buffer = buildAudioBuffer(audio, found.sound);
    if (buffer === null) {
      onError(`storyboard sound ${group},${sample}: nothing to play`);
    }
    return buffer;
  }

  async function playSound(
    audio: AudioContext,
    group: number,
    sample: number,
    volume: number,
  ): Promise<void> {
    const key = `${group},${sample}`;
    let pending = sounds.get(key);
    if (pending === undefined) {
      pending = loadSound(audio, group, sample);
      sounds.set(key, pending);
    }
    const buffer = await pending;
    if (buffer === null || stopped) return;
    try {
      const source = audio.createBufferSource();
      source.buffer = buffer;
      const level = audio.createGain();
      level.gain.value = volume / 100;
      source.connect(level);
      level.connect(effectsGain ?? audio.destination);
      source.start(0);
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : String(err);
      onError(`storyboard sound ${group},${sample}: ${message}`);
    }
  }

  return {
    play(storyboard, matchShown) {
      if (stopped) return;
      if (matchShown) {
        musicSeq++;
        stopSource();
        return;
      }
      if (storyboard === null) return;
      if (storyboard.id !== storyboardId) {
        sounds.clear();
        storyboardId = storyboard.id;
      }
      if (storyboard.music.length === 0 && storyboard.sounds.length === 0) {
        return;
      }
      const audio = context();
      if (audio === null) return;
      if (audio.state === "suspended") audio.resume().catch(() => {});
      for (const command of storyboard.music) {
        musicSeq++;
        stopSource();
        if (command.kind === "stop") continue;
        trackVolume = command.volume;
        applyVolumes();
        void playTrack(audio, command.path, command.loop, musicSeq);
      }
      for (const cue of storyboard.sounds) {
        void playSound(audio, cue.group, cue.sample, cue.volume);
      }
    },
    setVolumes(volumes) {
      musicLevel = gainOf(volumes.master, volumes.music);
      effectsLevel = gainOf(volumes.master, volumes.effects);
      applyVolumes();
    },
    stop() {
      if (stopped) return;
      stopped = true;
      stopSource();
      if (ctx !== null) ctx.close().catch(() => {});
    },
  };
}
