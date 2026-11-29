// Typed mirror of what the game core replies to `loadCharacter` and
// `resolveSprites` (`native/internal/core/drawing.go`): the character's
// name, sprite metadata and sounds, under the field names of
// the `character` and `sff` libraries' own JSON tags.

/** A frame's mirroring axis (`air.Flip`): "" none, "H" horizontal, "V" vertical, "HV" both. */
export type Flip = "" | "H" | "V" | "HV";

/** A frame's blending mode token (`air.BlendMode`), e.g. "A" additive, "S" subtractive. "" means normal blending. */
export type BlendMode = string;

/** A single sprite's metadata (`sff.Sprite`) — dimensions and axis (pivot) point, never decoded pixel data (see `resolveSprites` for that). */
export interface Sprite {
  group: number;
  image: number;
  width: number;
  height: number;
  axisX: number;
  axisY: number;
  palette: number;
}

/** A group of sprites sharing the same `group` index (`sff.SpriteGroup`). */
export interface SpriteGroup {
  index: number;
  sprites: Sprite[];
}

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

/** A loaded character's data the web draws and plays with: its name, sprite metadata (for placement/axis lookup) and its decoded sound effects (backlog item 013). A character with no sound file legitimately has an empty `sounds` array — not an error. */
export interface CharacterSummary {
  name: string;
  sprites: SpriteGroup[];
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
