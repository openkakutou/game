---
status: todo
---
# Engine 2.102: power kept across rounds, round end from the lifebar

## Description
Engine 2.102.1 (its decision 060) needs its host for four things, or the game stays as it is today:
- the next round of a one-on-one match starts with `RoundRunner.NextRound`, so that each fighter keeps its power (Ikemen GO resets it in round 1 only); today both start again at zero;
- the clock of the match follows `FightTime` (the tick after a KO counts);
- the lifebar's `over.hittime` and `over.forcewintime` (fight.def, src/fightscreen.go:3445 @ 54d4148a) go to `round.Timings`: a hit that lands late takes no life any more;
- replays of the previous version are refused (ReplayFormat).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A match of two rounds, native and web, starts its second round with the power of the end of the first, as a recording of Ikemen GO shows
- [ ] The two values of the lifebar are the ones the round uses, with a lifebar that writes them
- [ ] The recorded matches are at least as close to Ikemen GO as before
- [ ] The lifebar is told when a fighter is hit (received hits, or a get-hit state, before the KO is over), so that the trailing life waits as in Ikemen GO (lifebar library after 0.15.0)
- [ ] On GMS, the timer reads 95 at tick 442 as in the real program, or the reason why its round starts at another tick is known (96 here; the other lifebars are equal)
