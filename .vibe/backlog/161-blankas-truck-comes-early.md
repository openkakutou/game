---
status: todo
depends_on: []
---
# Blanka's truck comes 20 to 30 ticks early

## Description
Blanka (SFA) against the reference kung fu man on `stages/stage0.def`, palettes 1 and 2, 120 to 200 ticks into the round: the truck (a helper that makes an explod) enters the screen 20 to 30 ticks before it does in Ikemen GO. The fighters themselves are equal to the real program for those 200 ticks (the dump of the fighters' states, position, state number and animation, matches tick for tick), so the difference is in what the helper or the explod does: its start tick, its speed, or the tick its animation begins.

Next steps, in this order:
1. dump the helpers and the explods of the real program with `okgame.lua` (id, state number, position, animation, `time`) for ticks 120 to 200, and the same from the game's `RunGame` frame;
2. find the first tick where one differs, then the controller (`Helper`, `Explod`, `ModifyExplod`, `PosSet`, `VelSet`) that sets it;
3. fix in the engine (`../engine`) with a test from the dump.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038). The character is in the `ikemen-quick-versus` corpus (`Street Fighter/Blanka (SFA)`), not in this repository.

## Acceptance Criteria
- [ ] The first tick where a helper or an explod of Blanka differs from the real program is known
- [ ] The truck enters at the tick the real program shows it (film, native and web)
- [ ] The differential test of Blanka against kung fu man holds the helpers too
