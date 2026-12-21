---
status: done
depends_on: []
---
# Storyboard videos, 3D models, the waitforloading end and the motif fade sound

## Description
Item 112 left these storyboard features of Ikemen GO out (native/internal/game/storyboard.go header shortcut):
- **Videos:** a scene layer that plays a video file.
- **3D models:** `model` of the scene definition (storyboard.go loadFiles, `loadglTFModel`, src/storyboard.go:575-590 @ 54d4148a) and the backgrounds that draw from it.
- **waitforloading:** a storyboard that ends only once the match it hides has loaded (storyboard.go:932 and the `loadEnding` path).
- **Fade sound source:** Ikemen GO plays a storyboard fade's `snd` from the motif's system sound file (src/rect.go:118-125), which the OpenKakutou screenpack format has no equivalent of; the game plays it from the storyboard's own sound file.
- **Wide localcoords:** layers and fade animations are placed without Ikemen GO's `Anim.offsetX` and the `(gameWidth-320)/2` term, which only matter for a localcoord wider than 4:3 (src/anim.go, LayerProperties.draw src/storyboard.go:1113-1168).
How often real storyboards use each is not checked yet.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each listed feature plays as Ikemen GO plays it, in both builds, each with a test citing its source line, or is recorded in an ADR as a deliberate divergence
