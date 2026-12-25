---
status: done
---
# Web sound cues carry `common` and `stop`

## Description
Found by the audit of 2026-11-21 (medium). The snapshot sends a `game.Cue` as `side`, `group`, `sample` only (`core/tick.go:89-91`), and the web plays every cue from the fighter's own `.snd` (`match-renderer.ts:579-582`). An F-prefixed PlaySnd (kfm.cns:220, 226, 1499: common sounds) plays the character's own sample with the same numbers, and a StopSnd cue (group 0, sample 0, `Stop`) plays sound 0,0 instead of stopping one. Item 055 did this for native only.

🔒 MUST: as in Ikemen GO (roadmap decision `038`).

## Acceptance Criteria
- [x] The snapshot's cue carries `common`, `stop`, `channel` and `lowPriority`; the bridge validates them
- [x] On the web, a common cue plays from the common sound file (or nothing when it is missing), a stop cue stops the fighter's channel, and neither plays the character's sample by mistake
- [x] Lifebar cues are not sent as fighter sounds

## Notes
- 2026-11-29 (closing item 060): the snapshot already carries `common`, `stop`, `channel`, `lowPriority` and `lifebar` (`native/internal/core/snapshot.go:81`, validated by `src/wasm/core-bridge.ts`); the web skips those cues (`playCues` in `src/rendering/match-renderer.ts`), so the first criterion looks met and the Description above (written before) is stale on that point. The web's `sound-lookup.ts` also copies `Fighter.FindSound` (`native/internal/game/audio.go:66-82`) without its empty-sample check, and its 16-voice cap stands in for native's channel slots: prefer the core naming the sound to play.
- 2026-12-25 (done): the page mounts `common/common.snd` (`src/effects/mount.ts`) and asks the core for a cue's sample by the file it names (`SharedSound`, the native `FindCueSound`); the lifebar's cues (the announcer) play from its own sound file. Stops, channels and low priority follow the native rule (`src/audio/sound-channels.ts`), checked on the native's cases.
