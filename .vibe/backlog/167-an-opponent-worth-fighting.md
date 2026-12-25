---
status: todo
---
# An opponent worth fighting: the mannequin's own AI and more moves

## Description
The computer's mannequin barely fights: with no AI of its own it is played by random presses, as Ikemen GO plays such a character. Ten seeds of a minute against a player who stands still: 0 to 3 blows each, two seeds with none (2026-12-24). It needs states of its own gated on `AILevel` (come closer, attack in reach, guard, step back), harder with the level.

The character the web game ships with has a jab, a cross, a kick and a crouching punch. It has no throw, no special, no sweep and no air attack; the model's `Hit_*`, `Trip` and `Jump` clips are unused. The desktop game draws a mirror match's second mannequin in the first palette (`gfx/body.go`), and a phone cannot play the web game: there is no touch input.

## Acceptance Criteria
- [x] At level 4 the computer wins a round in a minute against a player who stands still, on 20 seeds of 20, and a player who fights back can win
- [x] A sweep, an air attack, a throw and one special move, each with its command in the move list
- [x] The desktop game draws the second palette of a 3D character

## Result (2026-12-25)

The mannequin has its own AI (`AILevel` states in `mannequin.cmd`, the walk-up states 700 and 701 in `mannequin.cns`), a sweep, a jump kick, a throw, a dive and a chain, with sparks, sounds, a move list (`movelist.dat`) and the page's help in English and French. The desktop game draws the second palette of a mirror match (`gfx/body.go`, probed by `captures.sh`).

Twenty seeds per row (`native/internal/game/opponent_test.go`, `OPPONENT_TABLE=1 go test ./internal/game -run PrintTable`), the computer on the right, a round of a minute, the seed being the match's random seed (`Setup.Seed`):

| level | other side | computer wins | other side wins | first blow, median s | round, median s |
|---|---|---|---|---|---|
| 1 | stands still | 20 | 0 | 5.4 | 46.0 |
| 1 | presses x every 0.5 s | 12 | 8 | 1.4 | 42.9 |
| 1 | walks in and throws | 0 | 20 | 1.4 | 29.7 |
| 1 | chains jab, cross, kick | 5 | 15 | 0.9 | 19.4 |
| 1 | same AI | 10 | 10 | 1.5 | 58.3 |
| 4 | stands still | 20 | 0 | 1.5 | 23.4 |
| 4 | presses x every 0.5 s | 20 | 0 | 1.4 | 29.7 |
| 4 | walks in and throws | 6 | 14 | 0.8 | 30.9 |
| 4 | chains jab, cross, kick | 20 | 0 | 0.8 | 18.9 |
| 4 | same AI | 9 | 11 | 1.3 | 39.6 |
| 8 | stands still | 20 | 0 | 1.3 | 21.4 |
| 8 | presses x every 0.5 s | 20 | 0 | 1.3 | 24.8 |
| 8 | walks in and throws | 11 | 9 | 0.8 | 16.4 |
| 8 | chains jab, cross, kick | 20 | 0 | 0.8 | 15.2 |
| 8 | same AI | 9 | 11 | 1.2 | 50.9 |

Open: the match is not seeded in the game itself (`Setup.Seed` is never set, so the engine's generator starts at the same value every match): a player who does the same thing meets the same computer every time. A win by the first player in the real browser (Chromium, through the page's keys) stayed on the KO banner for more than 1500 frames, where the same match through `core.wasm` under Node and natively reaches the results at tick 2357.
