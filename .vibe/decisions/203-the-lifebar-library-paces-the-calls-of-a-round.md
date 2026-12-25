---
date: 2026-12-25
status: accepted
---
# The lifebar library paces the calls of a round; the game gives it the clock and how the round was won

**Context:** The game paced the lifebar's calls itself (`announce.go`, a port of `fightscreen.go`) with a copy of rules the library holds, and the copy had drifted: no final round, no team or computer win calls, nothing for the way a round is won, and a win call a tick late. Lifebar 0.26.0 has `view.Announcer` (its decision 013), compared with Ikemen GO's own functions.

**Decision:**
- `announce.go` and its enumerations are gone. `game/roundcalls.go` steps the library's announcer (`StepOutro` on every displayed frame, `StepCalls` once a tick, before the match steps) and fills what the calls read: `Flow.FillCalls`, which `lifebarhud.Fill` calls too, so the calls are paced and drawn from the same values. A win is the library's `view.Win`: no second list of win types.
- The pacing uses a `view.View` of its own over the parsed `fight.def` alone (`HUDLifebar.callRules`): the times and the animations are there, the sprites and the fonts are for the views that draw.
- How a round was won is noted when each fighter falls, from who hit it, whose states it is in and the hit's attribute (`lifeSet`, `char.go:8968-8992`), not `over.hittime` ticks later as before, when another hit could have replaced it. Perfect and clutch are asked at each tick until `over.hittime`, the first yes kept (`roundEndDecision`, `system.go:3541-3643`).
- `clutch.threshold` is set on the match when it starts, from the lifebar on screen, as a replay's KO slow motion is: it changes a picture, never the fight. **`ReplayFormat` stays 18**: nothing of this reaches the simulation, and the setup a replay holds is unchanged.

**What the engine 2.108.0 does not tell, and what the game does:**
- *A time over is decided a tick late.* Ikemen GO finds it in the step that takes the timer to 0 (`system.go:3377-3391`); the engine's clock starts on the next tick. `Match.roundIntro` gives the calls and the win icons the value that tick will have, from a step on a copy of the clock, which also knows the wait for fighters at rest. The poses, the fade and the round's end stay a tick late: they are the engine's. A test fails when the engine catches up.
- *The shutter of a skipped intro* is not exposed: `Match.shutterCloses` recognises it as the one hold of the intro that leaves a copy of the clock unchanged by a step.
- *Not made up for:* a second KO on the tick after the first makes a double KO in Ikemen GO (`s.intro >= -1`, `system.go:3627`), and the winner of a time over is judged again until `over.hittime`; the engine keeps its first decision. `roundfreeze` holds the calls but not the engine's clock; `skiprounddisplay` and `skipfightdisplay` end the calls but do not shorten the intro. A guard that takes the last life is read from `GetHit.Guarded`, the engine having no `guardko`. `WinSpecial`, `WinHyper` and `WinClutch` are always false in the state files, so the side messages 413, 414 and 425 of `action.zss` never come (their calls in the middle do).

**Checked beside the real program** (the nightly of the `ikemen-record` image, 1280x720, its own lifebar, two Kung Fu Men, the same pictures tick by tick): a perfect KO, with and without the poses skipped (WINNER!, the name, PERFECT!!, FIRST ATTACK, DANGER), a time over nobody wins (TIME UP!, DRAW GAME!), then FINAL ROUND, a time over won with 9 % of life left (CLOSE ONE...; that film's pictures are one frame ahead of its trace from its first one), and an intro skipped by a button (GET READY and FIGHT! on the same ticks). In the last one the real program also draws the shutter, two black bands that close and open: the game does not.

**Rejected:** a function variable set by `lifebarhud` to fill the calls from `game` (what the trial integration did): a dependency nothing declares, for values the game package holds.
