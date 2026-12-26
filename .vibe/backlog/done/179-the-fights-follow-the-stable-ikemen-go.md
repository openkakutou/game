---
status: done
depends_on: []
---
# The fights follow the stable Ikemen GO, v1.0.0

## Description
The reference is the last stable release of Ikemen GO, v1.0.0 (roadmap decision `056`, item `033`). Engine v2.111.0 plays by its rules; the game takes that engine and the release's own `functions.zss` and `system.zss`, whose "Reversal" message goes with the rule on the first action after a hit.

## Acceptance Criteria
- [x] The game runs on engine v2.111.0, on the desktop and on the web
- [x] `common/functions.zss` and `common/system.zss` are those of v1.0.0
- [x] A replay of another engine is refused, not played wrong (`ReplayFormat` 20)
- [x] The 628 matches of the collection raise no new error
- [x] The game's nine recorded matches are recorded on v1.0.0, and the game plays them the same

## Result (2026-12-27)
Engine v2.111.0. The 113 matches recorded on Ikemen GO v1.0.0 play the same on every tick in the engine; the game's nine, recorded again on v1.0.0, keep their figures: six identical, stages that zoom among them, three with the known camera height of the KO's slow motion. The 628 matches of the collection raise no new error; 428 of them play otherwise and 42 end with another winner. The videos still film the nightly: item 180.
