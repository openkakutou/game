// Typed mirror of what the game core replies to `loadCharacter` and
// `resolveSprites` (`native/internal/core/drawing.go`): the character's
// name and sounds, under the field names of the `character` library's own
// JSON tags.

/**
 * One decoded MUGEN/Ikemen GO sound effect (`character.Sound`), keyed by
 * `(group, sample)` the same way a `.cns` `PlaySnd` controller (and
 * the game core's sound cues, see `core-types.ts`) references
 * it. `pcm` is interleaved by `channels`, normalized to signed 16-bit
 * regardless of the source file's own bit depth — never a `Uint8Array`
 * (unlike every other binary payload this app's bridges expose, e.g.
 * `resolveSprites`' pixels): `character`'s WASM module marshals `Sound` as
 * part of the whole `Character` JSON via a generic `json.Marshal`, not a
 * dedicated binary-transfer path, so `PCM []int16` arrives as a plain JSON
 * number array.
 */
export interface Sound {
  group: number;
  sample: number;
  sampleRate: number;
  channels: number;
  bitsPerSample: number;
  pcm: number[];
}

/** A collection of `Sound`s sharing the same group index (`character.SoundGroup`). */
export interface SoundGroup {
  index: number;
  sounds: Sound[];
}

/** A loaded character's data the web plays with: its name and its decoded sound effects (backlog item 013). A character with no sound file legitimately has an empty `sounds` array — not an error. How it is drawn is the core's: the frame's scene. */
export interface CharacterSummary {
  name: string;
  sounds: SoundGroup[];
}

/** Result of `loadCharacter`: exactly one of `character`/`error` is meaningful, as a discriminated union instead of a thrown exception. */
export type CharacterResult =
  | { ok: true; character: CharacterSummary }
  | { ok: false; error: string };

/** One `resolveSprites` request result: exactly one of `pixels`/`error` is non-null. `pixels` is a flat, row-major RGBA buffer (`width * height * 4` bytes, straight/non-premultiplied alpha). */
export type SpritePixelResult =
  | { ok: true; pixels: Uint8Array; width: number; height: number }
  | { ok: false; error: string };
