---
status: in_progress
depends_on: [023, 024, 051]
---
# Team select screen and team HUD

## Description
Roadmap decision `050`. Before a team match, each side picks its team mode (Single, Simul, Turns, Tag; Ratio is out, roadmap decision `052`) and its fighters, as Ikemen GO's select screen does (`external/script/start.lua` at the reference commit); during the match the HUD draws every fighter of a side through the lifebar's team layouts. Built in the shared core (roadmap decision `045`), drawn on native and web.

Needs `engine` item 089 (several fighters per side) and `lifebar` item 004 (team layouts) released.

## Acceptance Criteria
- [ ] The select screen offers the four team modes and the number of fighters each allows, from the screenpack's select screen
- [ ] A Simul and a Tag match show every fighter's bars from the selected lifebar's team layouts
- [ ] Turns shows who is next and updates when a fighter enters
- [ ] Native and web draw the same screens (item 066's equivalence test)

## Notes
The engine's team API arrived with `engine` item 089: `TeamRunner` (Simul, Tag, Turns), `LoadTagFighterProgram` and `LoadTurnsFighterProgram` (every fighter of a match with a Turns side loads Ikemen GO's `system.zss`), and `TurnsMatchWins`. Bumping the engine past v2.81.0 also changes `differential.Frame.P` from two fighters to a list, which `native/internal/differential` reads: `run.go` steps the match with the script's tick inputs (now 4 per tick) and reads `frame.P` as a list, so the bump breaks that package's build and empties its frames until it is adapted.

## Blocked
2026-12-03 - Needs `screenpack#010` (team menu and per-member portraits): the screenpack format has no team menu, and the first criterion asks for one from the screenpack's select screen; unknown fields are refused. Also needs `game#061`: the web match does not draw the real lifebar yet, so it cannot draw the team layouts of the second criterion.
2026-12-04 - `screenpack` v0.8.0 (its item 010) adds the team menu (`characterSelect.teamMenu`) and the member portraits (`teamPortraits` on the select and VS screens); the game pins it. Still needs `game#061`.
2026-12-04 - Unblocked: `game#061` is done, the web draws the real lifebar through the shared core.
