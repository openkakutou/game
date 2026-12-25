---
status: done
---
# A stage's `.def` is read once, and what the library now gives is drawn

## Description
stage v0.41.0 reads a stage as Ikemen GO reads it, checked on 676 real stages (its decision 022, step `stage` of roadmap decision 055). The game had readers of its own for the versions, the name, the author, the `[BGDef]` section and a storyboard's background, and drew nothing of what the library did not read.

## Acceptance Criteria
- [x] No reader of a stage's `.def` left in the game: `stageVersions`, `readDefInfo` for a stage, the search for the text `[bgdef]`, `renameBackground`, `authorOf` for the stage, `parseSections` in `addStage`
- [x] Layers with `positionlink` and `maskwindow` are placed as in Ikemen GO
- [x] What a stage leaves bare, the edge a shake uncovers among it, is its `bgclearcolor`, magenta with `debugbg = 1`, black while a fighter asserts nobg
- [x] nobg hides the stage behind the fighters, nofg what is in front of them
- [x] `[Scaling]` sizes the fighters, their helpers, projectiles and shadows on a stage that is not MUGEN 1.0 or 1.1; the start depth of every player counts where `topbound` and `botbound` are apart
- [x] Pictures beside the real program, camera left, middle and right

## Notes
- The page asks the core about a visitor's stage (`readStageFile`), so a stage whose `spr` is written from the game's folder (`spr = stages/x.sff`) is taken where the page refused it.
- Not done: a fighter does not move in depth and no blow misses by it (the engine has no z axis); the collision boxes view stays at the depth 0 on a stage with open bounds; the character's `depth` edge is not subtracted from the bounds.

## Result (2026-12-25)
v0.72.0, with stage v0.41.0, lifebar v0.26.0 and engine v2.109.0.
