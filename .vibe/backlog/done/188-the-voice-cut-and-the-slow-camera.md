---
status: done
depends_on: []
---
# A voice cut as it starts, and the camera of the slow motion

## Description
Found by the matches of twenty more characters (engine decision 071). A character that stops its voice and starts another in the same tick was not heard, the stop being played after the sound. In the slow motion of a KO, Ikemen GO v1.0.0 moves the camera on every frame (`system.go:2894`).
🔒 MUST: Ikemen GO v1.0.0 is the reference (roadmap decision 056).

## Acceptance Criteria
- [x] The stops of a tick are queued before its sounds, those the engine leaves out never heard
- [x] Each frame of a slowed tick shows its own place of the camera

## Result (2026-12-28)
Done with engine v2.116.0. The camera of the slow motion is Ikemen GO v1.0.0's on every tick of `kfm-ko`, `kfm-ko-press` and `kfm-doubleko`, where it differed on 19 to 20 of them.
