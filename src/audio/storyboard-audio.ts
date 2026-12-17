// The music and sounds of the storyboard the core plays (the frame's
// `storyboard` commands, see `native/internal/core/storyboard.go`), as the
// native player plays them: a music file at the track's percent of the
// settings' music volume, from its start position, looped between its loop
// points as many times as it says and at its speed (see `musicPlan`), until
// another command or a match replaces it, and the sounds of the storyboard's
// own sound file at their percent of the effects volume, panned and started
// at their sample. The core names a file or a sample; its bytes
// come from the core (`storyboardMusic`, `storyboardSound`), decoded once and
// cached (a sound for the storyboard it belongs to); one that fails is
// reported once and stays silent. Never throws: an unsupported environment, a
// missing or undecodable file degrade to silence for that sound.
import {
  storyboardMusic as defaultStoryboardMusic,
  storyboardSound as defaultStoryboardSound,
} from "../wasm/core-bridge.ts";
import type {
  AudioVolumes,
  StoryboardFrame,
  StoryboardMusicCommand,
  StoryboardSoundCue,
} from "../wasm/core-types.ts";
import {
  buildAudioBuffer,
  defaultCreateAudioContext,
  defaultDecodeAudioData,
  gainOf,
} from "./match-audio.ts";
import { type MusicSegment, musicPlan } from "./storyboard-music-plan.ts";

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

/**
 * Connects a sound to its level through the pan the core worked out (-1 all
 * left to 1 all right, Ikemen GO's `SoundEffect.updatePan`, sound.go:1013-1026
 * @ 54d4148a); a centered sound goes through no panner.
 * shortcut: a StereoPannerNode weighs the sides by the equal-power law, Ikemen
 * GO's mixer by 1-pan and 1+pan (sound.go:964-975); the two differ by at most
 * a few dB at a pan of 0.3; upgrade by splitting the channels and weighing them.
 */
function connectPanned(
  audio: AudioContext,
  source: AudioBufferSourceNode,
  level: GainNode,
  pan: number,
): void {
  if (pan === 0) {
    source.connect(level);
    return;
  }
  const panner = audio.createStereoPanner();
  panner.pan.value = Math.min(Math.max(pan, -1), 1);
  source.connect(panner);
  panner.connect(level);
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
  let musicSources: AudioBufferSourceNode[] = [];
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

  function stopSources(): void {
    for (const source of musicSources) {
      try {
        source.stop();
      } catch {
        // Already stopped/ended -- nothing left to do.
      }
    }
    musicSources = [];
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

  /**
   * Starts one source of the music plan `begin` seconds on the audio clock, at
   * the track's speed. The duration of a source is in seconds of the track,
   * which the speed does not scale, so it lasts duration / speed on the clock.
   */
  function startSegment(
    audio: AudioContext,
    buffer: AudioBuffer,
    segment: MusicSegment,
    freqMul: number,
    begin: number,
  ): AudioBufferSourceNode {
    const source = audio.createBufferSource();
    source.buffer = buffer;
    source.loop = segment.loop;
    source.loopStart = segment.loopStart;
    source.loopEnd = segment.loopEnd;
    source.playbackRate.value = freqMul;
    source.connect(musicGain ?? audio.destination);
    const when = begin + segment.delay / freqMul;
    if (segment.duration === undefined) {
      source.start(when, segment.offset);
    } else {
      source.start(when, segment.offset, segment.duration);
    }
    return source;
  }

  async function playTrack(
    audio: AudioContext,
    command: Extract<StoryboardMusicCommand, { kind: "play" }>,
    seq: number,
  ): Promise<void> {
    let pending = tracks.get(command.path);
    if (pending === undefined) {
      pending = loadTrack(audio, command.path);
      tracks.set(command.path, pending);
    }
    const buffer = await pending;
    if (buffer === null || stopped || seq !== musicSeq) return;
    try {
      const begin = audio.currentTime;
      musicSources = musicPlan(command, buffer.duration).map((segment) =>
        startSegment(audio, buffer, segment, command.freqMul, begin),
      );
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : String(err);
      onError(`storyboard music ${command.path}: ${message}`);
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
    cue: StoryboardSoundCue,
  ): Promise<void> {
    const key = `${cue.group},${cue.sample}`;
    let pending = sounds.get(key);
    if (pending === undefined) {
      pending = loadSound(audio, cue.group, cue.sample);
      sounds.set(key, pending);
    }
    const buffer = await pending;
    if (buffer === null || stopped) return;
    try {
      const source = audio.createBufferSource();
      source.buffer = buffer;
      const level = audio.createGain();
      level.gain.value = cue.volume / 100;
      connectPanned(audio, source, level, cue.pan);
      level.connect(effectsGain ?? audio.destination);
      source.start(0, Math.max(cue.startPosition, 0) / buffer.sampleRate);
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : String(err);
      onError(`storyboard sound ${cue.group},${cue.sample}: ${message}`);
    }
  }

  return {
    play(storyboard, matchShown) {
      if (stopped) return;
      if (matchShown) {
        musicSeq++;
        stopSources();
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
        stopSources();
        if (command.kind === "stop") continue;
        trackVolume = command.volume;
        applyVolumes();
        void playTrack(audio, command, musicSeq);
      }
      for (const cue of storyboard.sounds) {
        void playSound(audio, cue);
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
      stopSources();
      if (ctx !== null) ctx.close().catch(() => {});
    },
  };
}
