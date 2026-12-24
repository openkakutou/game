---
date: 2026-12-24
status: accepted
---
# A character's sounds are decoded when they are first used

**Context:** Item 157. After the sprites moved to a worker (decision 063), the start of a match was the longest task left. A CPU profile of `Flow.start` natively (heavy character on Otherworldly Forest): `character.LoadFS` 62 %, of which reading the files whole 48 % (`io.ReadAll`'s growing buffer) and decoding every sound 30 %. A match plays a few of a character's 100 to 160 sounds.

**Decision:**
- `character` (branch `lazy-sounds` from v0.36.1) gets `LoadFSLazySounds` and `Character.Sound(group, sample)`. `Load`, `LoadFS` and `LoadBytes` are unchanged. A lazy load reads the `.snd` file's index: `Sounds` lists every (Group, Sample) with no PCM, and `Sound` decodes one the first time it is asked, once (its result kept). Files of known size (sound, state files) are read at their size, not through `io.ReadAll`; a sprite sheet is read where its headers are, through `ReadAt`, when the file has one.
- Errors a creator sees today at load: a file that is not a `.snd`, or whose index does not parse, still fails the load. A sound whose own data does not decode used to show its `Error` in the load's result; it now shows it in the `Sound` returned the first time that sound is asked for (a test pins it). In the game, such a sound is silent, as before; on the web `SoundData` replies the error.
- The game loads fighters with `LoadFSLazySounds`; `Fighter.FindSound` asks `Character.Sound` and keeps the result. `Fighter.WarmSounds` decodes, about 2 ms a tick, the sounds nobody asked for, in the first ticks of a match, so a first cue finds its sound decoded: the largest sounds of heavy characters take 12 to 24 ms natively to decode (measured on ash and c18), over a frame. A sound whose cue comes before it is warmed is decoded in that tick, as a single stutter at most.
- The web: `loadCharacter` replies the sounds as a list; the page's `Sound` objects ask the core (`soundData`) for their format and samples when first read. The core keeps the characters it listed until the match is left.
- The game takes `character` through a `replace` until a release of the library carries the change.

**Not done:** the first cue of a very large sound decoded in a tick before the warm-up reaches it (the decode is not split).
