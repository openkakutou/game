---
date: 2026-12-17
status: accepted
---
# AI ramp: Ikemen GO's level table ported as it is built, not as its config comments describe it

**Context:** Backlog item 110: the CPU level rises match after match in the arcade, team arcade, time attack, team co-op, survival and survival co-op modes, as Ikemen GO's `start.f_aiRamp` does (external/script/start.lua:186-234 @ 54d4148a). Running that function through gopher-lua gives, at Difficulty 4, arcade levels 4,4,4,4,5,6 where the example in Ikemen GO's default config says 4,4,4,5,6,6 (src/resources/defaultConfig.ini:357-361): the function's first call starts its loop at 0, so the table is one match later than the comments. The same function, called again when survival draws its opponent pool anew (start.lua:1840-1845), appends levels from the refill match and repeats one level per refill. Decision 030 left the ramp out ("not applied yet"); this decision applies it.

**Decision:**
- **The code is the reference.** `game.extendAIRamp` is a literal port of `start.f_aiRamp`'s table building (same loop bounds, same append on a later call), not a closed formula. The flow builds the table when a run's ladder is drawn, with the ladder's length as the roster length (plus Ikemen GO's infinite-matches entry for endless opponents), extends it when endless opponents are drawn again, and reads the level of match `ladderPos+1` from it. A replayed match after a continue keeps its level, as `matchNo` only moves on a win.
- **A mode rule picks the ramp.** `rules.aiRamp` is `"arcade"` (Ikemen GO's arcade table when player 2's team is Single, its team table otherwise) or `"survival"`; absent, the CPU plays at Difficulty, as in versus, versus co-op and bonus games, which Ikemen GO does not ramp.
- **Defaults only.** The offsets are Ikemen GO's defaults (arcade 2,0 → 4,2; team 1,0 → 3,2; survival 0,-3 → 16,4; ramping on), as constants, with no option in the settings.

**Reason:** MUGEN/Ikemen GO compatibility is a must and Ikemen GO is the reference (roadmap decision 038); a closed formula would match the first pool but drift from Ikemen GO after each survival refill.

**Rejected alternatives:** following the config comments (they disagree with what Ikemen GO plays); a closed formula of the match number (misses the refill repeats); settings options for the offsets (the backlog item asks for the defaults, and the per-character `ai` override of select.def, which the game does not read, stays out of scope).
