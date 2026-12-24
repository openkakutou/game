---
status: todo
---
# An opponent worth fighting: the mannequin's own AI and more moves

## Description
The computer's mannequin barely fights: with no AI of its own it is played by random presses, as Ikemen GO plays such a character. Ten seeds of a minute against a player who stands still: 0 to 3 blows each, two seeds with none (2026-12-24). It needs states of its own gated on `AILevel` (come closer, attack in reach, guard, step back), harder with the level.

The character the web game ships with has a jab, a cross, a kick and a crouching punch. It has no throw, no special, no sweep and no air attack; the model's `Hit_*`, `Trip` and `Jump` clips are unused. The desktop game draws a mirror match's second mannequin in the first palette (`gfx/body.go`), and a phone cannot play the web game: there is no touch input.

## Acceptance Criteria
- [ ] At level 4 the computer wins a round in a minute against a player who stands still, on 20 seeds of 20, and a player who fights back can win
- [ ] A sweep, an air attack, a throw and one special move, each with its command in the move list
- [ ] The desktop game draws the second palette of a 3D character
