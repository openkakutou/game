---
status: done
---
# Web finds a stage's files as native does

## Description
Found while closing item 060 (2026-11-29). The web resolves a stage's sprite sheet and music with `resolveStageAssetPath` (`src/stage/manifest.ts:105-113`, used by `src/stage/discovery.ts:105` and `src/rendering/match-renderer.ts`): it keeps only the file's basename and looks only beside the `.def`. Native resolves the path relative to the `.def`, then from the content root (`native/internal/game/layers.go` `stageBases`, `game/paths.go` `joinResolved`). A stage with `bgmusic = sound/x.mp3` or a sheet in a subfolder loads differently in the two builds. A rule of the game written twice (roadmap decision `045`).

🔒 MUST: the web loads the same files as native for the same stage, as Ikemen GO does.

## Acceptance Criteria
- [ ] The core tells the web which stage files to fetch (sheet, music), resolved by the same Go code native uses
- [ ] `resolveStageAssetPath` is gone
- [ ] A test pins a stage whose music sits in a subfolder

## Result (2026-12-24)
The core names the candidate files (beside the `.def`, then the content root), the page fetches the first that answers; `resolveStageAssetPath` is gone. The page cannot find a file whose letter case differs. Tested with the real core, not played in a browser with such a stage.
