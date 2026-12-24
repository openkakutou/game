---
status: todo
depends_on: []
---
# round.final needs Ikemen GO's draw games limit

## Description
Ikemen GO plays the lifebar's `round.final` call (and its sound) instead of `round.default` when `roundIsFinal` holds (`system.go:1997-2011`): not the first round, both teams on their decisive round (`wins >= matchwins - 1`, system.go:2537), and both teams at their draw limit (`maxDrawsReached`: `draws >= limit`, system.go:1990-1993). The limit is the option `Options.Match.MaxDrawGames` (config.go:64, default 1 in `resources/defaultConfig.ini:47`). The game has no draw count and no such option, so `announce.go` never plays `round.final` (its shortcut says so), and the lifebar's final-round call is never seen.

What it takes: a count of draw games in the match (a round that nobody wins), the option with its default, `roundIsFinal` in the announcer next to `single`, and the call's layers (`round.final.bg*`, `round.final.top`) drawn like the other calls. Not small: the draw count is the match's, kept from one round to the next (and a test on a real three-round match with a draw, filmed on both sides, must prove the tick the call starts).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] `Match` counts the draw games and reads the limit (default 1)
- [ ] The announcer plays `round.final` (text, layers, sound) on the round `roundIsFinal` selects, as Ikemen GO does
- [ ] A recorded match with a draw then a decisive round shows the call on the same tick in both programs
