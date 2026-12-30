---
status: done
depends_on: []
---
# The portrait of the bars follows RemapSprite

## Description
Found by reading, in the review of Kagé's matches (2026-12-30). In Ikemen GO v1.0.0 the portrait beside the life bar follows a `RemapSprite` of its character (`FightScreenFace.step`, `src/fightscreen.go:1801-1810`): a remap of 9000,0 changes the face. The game remaps its palettes only (`native/internal/lifebarhud/face.go`).

Not seen in a match: no character of the project remaps its portrait. Whether one of the collection does was not checked.

## Acceptance Criteria
- [x] A character that remaps its portrait shows the new one in the bars, in both builds, as in a match recorded on Ikemen GO v1.0.0

## Done
Shown by the match `kage-faces` (Kagé v0.2.0), recorded on Ikemen GO v1.0.0; with the `preset` and `redirectid` of `RemapSprite`, and no KO mark without a portrait.
