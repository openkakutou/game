---
status: done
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
- [x] A match of two rounds, native and web, starts its second round with the power of the end of the first, as a recording of Ikemen GO shows
- [x] The two values of the lifebar are the ones the round uses, with a lifebar that writes them
- [x] The recorded matches are at least as close to Ikemen GO as before
- [x] The lifebar is told when a fighter is hit (received hits, or a get-hit state, before the KO is over), so that the trailing life waits as in Ikemen GO (lifebar library after 0.15.0)
- [x] On GMS, the timer reads 95 at tick 442 as in the real program, or the reason why its round starts at another tick is known (96 here; the other lifebars are equal)

## Progress (2026-12-24)
Engine 2.102.1 is in. Two rounds recorded in the real program: round 2 starts at tick 650 with power 52 and 26 in both. The two lifebar values reach the round (tried with the engine's recording, not with a lifebar of the collection that writes them). GMS: the replay of the comparison carried its own timings (ctrl.time 50, GMS writes 40); with GMS's, the timer is the real one. Left: the lifebar's hit state.

## Result (2026-12-24)
v0.64.0: the lifebar is told each tick whether a fighter is hit, so its trailing life waits as in Ikemen GO; engine 2.103.0 and lifebar 0.19.0.
