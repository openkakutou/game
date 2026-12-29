---
status: todo
depends_on: []
---
# The bars a fighter hides

## Description
Found by the review of `Text` (2026-12-29). A fighter may hide the bars with `AssertSpecial`: `nobardisplay` for all, `nolifebardisplay`, `nopowerbardisplay`, `noguardbardisplay`, `nostunbardisplay`, `nofacedisplay`, `nonamedisplay`, `nowinicondisplay`, `nocombodisplay`, `nolifebaraction` for one part of its own. The game shows them all the same: outside the engine's list of flags, only `Match.HidesWithBars` reads `nobardisplay`, for the texts with `hidewithbars`.

In Ikemen GO v1.0.0, `FightScreen.draw` (fightscreen.go:5632-5835) leaves out with `nobardisplay` everything from the life bars to the win counts, and keeps the combo, the actions, the mode and the round. The sounds of the power bar's levels stay silent too (fightscreen.go:1030).

631 state files of the collection `ikemen-quick-versus` contain `nobardisplay` (counted with grep, 2026-12-29): supers and introductions, probably, not looked at one by one.

## Acceptance Criteria
- [ ] `nobardisplay` hides what v1.0.0 hides, and keeps the rest, in both builds
- [ ] Each flag of one part hides that part of the fighter who asserts it
- [ ] The level sounds are silent under `nobardisplay` and `nopowerbardisplay`
- [ ] A film of a match where a fighter hides the bars is the same beside v1.0.0
