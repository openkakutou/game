---
status: todo
depends_on: []
---
# A storyboard's backgrounds keep their controllers

## Description
A storyboard scene's background has any name (`bg.name = intro`: `[IntroDef]`, `[Intro x]`, `[IntroCtrlDef x]`). The game renames the headers to the stage's before calling `stage.Parse` (native/internal/game/storyboard_bg.go `renameBackground`) and misses the controller sections that carry a name, so their scrolling, fades and movements do not play: 29 files of the collection, such as `credits.def` of Kung Fu Man and Popeye's `intro.def` (15 groups lost). stage v0.31.0 has `ParseBackground(r, name)`. `controllerStates` (native/internal/storyboardview/view.go) also plays every tick from 0 again: `BGCtrlSimulation.StateInto` goes forward and allocates nothing.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The rename is gone and the 29 files play their controllers
- [ ] Two of them look as in Ikemen GO on captures at three moments, in both builds
