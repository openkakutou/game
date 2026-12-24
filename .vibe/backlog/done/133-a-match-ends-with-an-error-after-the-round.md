---
status: done
depends_on: []
---
# A match can end with "the round is over"

## Description
Black Manta (`DC Comics/Black Manta` of the `ikemen-quick-versus` collection) against Kung Fu Man, both played by the computer at level 8, seed 1234, one round: at tick 6644 `Match.StepSlots` returns the engine's error "the round is over", where the match should be over (`Match.Over`). Seen in every run of the 628 characters since engine v2.85.2, and the only one of them to stop on an error. The match lasts longer than the 99 seconds of its clock: the round probably ends without the game seeing it. Not verified: what a player sees then.

## Acceptance Criteria
- [ ] The cause is known, with a test that reproduces it without the real character
- [ ] The match ends with its result on screen

## Result (2026-12-24)
Not reproduced: Black Manta against Kung Fu Man with the same seed and levels ended by KO at tick 1680 with engine 2.102.1. The error is what the runner returns when a tool goes on stepping a round that ended in a draw by the clock without asking for the next one; the game's own flow asks for it (a test holds it).
