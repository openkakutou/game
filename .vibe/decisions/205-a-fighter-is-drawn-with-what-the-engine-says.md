---
date: 2026-12-27
status: accepted
---
# A fighter is drawn with the animation the engine says, and its ghosts are those of before the tick

**Context:** Beside Ikemen GO v1.0.0, tick by tick (roadmap decision 056), a fighter whose blow had landed could be held on the picture before the right one for the whole hit pause, and the ghosts of an afterimage were too bright, one too few and a step too near. The game worked the picture out from the animation's clock alone, one tick back (`ShownTime`).

**Decision:**
- **The engine says it** (`Context.Drawn`). Ikemen GO chooses the element to draw when the animation steps, and also when a ChangeAnim gives an element (`Animation.SetAnimElem`, `anim.go:587-618`). Kung Fu Man's strong punch does the second in its hit pause: `[State 210, 3]` goes to element 6, the arm out, with `ignorehitpause = 1`. No rule on the clock can tell the two apart. The fighters, the helpers, their shadows and the ghosts read this one value; a projectile keeps `ShownTime`, and a 3D body the animation it plays.
- **The ghosts are read before the tick is recorded** (`recAndCue`, `char.go:1547-1590`). The game records in the simulation and reads at the drawing, so `AfterImage.Record` keeps the state of before it. The rule that brought the ghosts of a MUGEN character one step nearer was 54d4148a's and goes.
- **A ghost mixes like a fighter** (`lookOf`): its `trans` and `alpha` become the two weights of an addition, 255 and 128 for `add1`.
- **A pause that holds a fighter holds its trail**; its own hit pause does not.

**Rejected alternative:** draw the animation's own clock whenever it did not move since the last tick: it shows the arm out, and shows the wrong picture of a fighter that a pause holds without a ChangeAnim (Demitri, tick 542 of his film).

**Left out** (`shortcut:` in `afterimage.go`): `palcolor`, `palhue`, `palinvertall`, and `ignorehitpause = 0`.
