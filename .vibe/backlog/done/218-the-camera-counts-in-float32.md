---
status: done
---
# The Camera Counts in float32

## Description
Ikemen GO v1.0.0 computes its camera in float32 (`Camera.action`, camera.go:280-530), the game in float64. As the camera moves, the zoom of v1.0.0 slides from 1 to 0.9999995, on a stage that does not zoom too: the edges of the screen are then 0.00005 farther, and a fighter stopped by one stands 0.0002 farther in a space of 1280. A trigger that cuts the position to a whole number shows it: `StageFrontEdgeDist` reads 383 for 382 in `probe-match-throws`, from tick 841 to the end of the throw.

## Acceptance Criteria
- [x] `probe-match-throws` is identical on its 1,088 ticks, and no other recorded match has fewer identical ticks than before
- [x] The kept pictures are unchanged, or each change is shown to be that of v1.0.0
- [x] The speed and memory figures hold

## Notes
- Found from the engine's item 143, which supposed a sum of the fighters' positions.
- Three kept pictures changed by the edges of a sprite (`brakk-throws` 842 and 961, `kage-walls` 421): filmed again, the same as Ikemen GO. Decision 215.
