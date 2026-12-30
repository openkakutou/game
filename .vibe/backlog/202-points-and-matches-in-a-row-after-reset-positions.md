---
status: todo
depends_on: []
---
# Points and matches in a row after Reset Positions in a later round

## Description
Found while reading `Match.ResetPositions` for engine 141, not played. Started again in round 2 or later, a round takes what the match started with, not what it had as the round began: `applyStart` puts `ScoreBefore` back to the points of the run (those of round 1 are lost), `ConsecutiveWins` back to the count before the match (a round lost in round 1 is forgotten), and gives again the life and power of `Setup.Start`, which are for round 1 only. The rounds won and drawn are right since engine 141.

Only a mode file that puts `resetPositions` in the pause menu of a match with rounds meets it: of the built-in modes, only training has it, and it has no rounds.

## Acceptance Criteria
- [ ] A round 2 started again keeps the points and the matches in a row it began with, and its fighters start with the life and power of a second round
