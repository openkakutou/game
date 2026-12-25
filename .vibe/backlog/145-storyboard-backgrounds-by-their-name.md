---
status: todo
depends_on: []
---
# A storyboard's backgrounds keep their controllers

## Description
A storyboard scene's background has any name (`bg.name = intro`: `[IntroDef]`, `[Intro x]`, `[IntroCtrlDef x]`). The game renamed the headers to the stage's and missed the controller sections that carry a name, so their scrolling, fades and movements did not play: 29 files of the collection, such as `credits.def` of Kung Fu Man and Popeye's `intro.def` (15 groups lost). Item 175 replaced the rename by `stage.ParseBackground(r, name)`; the 29 files have not been looked at since. An element with `positionlink` still starts at its own place in a storyboard (`storyboardview` places elements with `game.LayerOrigin`, not with the library's placement). `controllerStates` (native/internal/storyboardview/view.go) also plays every tick from 0 again: `BGCtrlSimulation.StateInto` goes forward and allocates nothing.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The rename is gone (item 175)
- [ ] The 29 files play their controllers
- [ ] Two of them look as in Ikemen GO on captures at three moments, in both builds
