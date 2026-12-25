---
status: done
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
| 1 | stands still | 20 | 0 | 5.4 | 46.6 |
| 1 | presses x every 0.5 s | 5 | 15 | 1.4 | 42.9 |
| 1 | walks in and throws | 0 | 20 | 1.4 | 29.7 |
| 1 | chains jab, cross, kick | 1 | 19 | 0.9 | 18.6 |
| 1 | same AI | 14 | 6 | 1.5 | 49.3 |
| 2 | stands still | 20 | 0 | 5.2 | 34.4 |
| 2 | presses x every 0.5 s | 12 | 8 | 1.4 | 49.9 |
| 2 | walks in and throws | 0 | 20 | 1.4 | 29.7 |
| 2 | chains jab, cross, kick | 0 | 20 | 0.9 | 22.5 |
| 2 | same AI | 12 | 8 | 1.6 | 45.3 |
| 3 | stands still | 20 | 0 | 2.1 | 30.0 |
| 3 | presses x every 0.5 s | 18 | 2 | 1.4 | 42.8 |
| 3 | walks in and throws | 0 | 20 | 1.4 | 32.9 |
| 3 | chains jab, cross, kick | 9 | 11 | 0.9 | 26.2 |
| 3 | same AI | 10 | 10 | 1.5 | 45.6 |
| 4 | stands still | 20 | 0 | 1.6 | 27.2 |
| 4 | presses x every 0.5 s | 20 | 0 | 1.4 | 38.2 |
| 4 | walks in and throws | 0 | 20 | 0.9 | 33.3 |
| 4 | chains jab, cross, kick | 12 | 8 | 0.9 | 28.2 |
| 4 | same AI | 10 | 10 | 1.5 | 45.6 |
| 8 | stands still | 20 | 0 | 1.3 | 21.3 |
| 8 | presses x every 0.5 s | 20 | 0 | 1.3 | 23.1 |
| 8 | walks in and throws | 11 | 9 | 0.8 | 14.6 |
| 8 | chains jab, cross, kick | 20 | 0 | 0.8 | 14.9 |
| 8 | same AI | 11 | 9 | 1.2 | 44.8 |

The first tuning, whose chances rose evenly with the level, was too hard at the default level: against the chain the computer won 5, 11, 19, 20 and 20 rounds at levels 1, 2, 3, 4 and 8, against the button presser 12, 20, 20, 20 and 20. The chances that decide a round (the first blow, the guard, how often it attacks) now rise slowly up to level 4, then fast, and the dive starts at level 5. The default level itself stays Ikemen GO's 4, for every character.

Settled since:

- **A round that waited on the KO.** The round's end waits for the knocked out fighter to reach the state 5150, 900 ticks at most (`over.forcewintime`). The common state 5110 goes there when the animation 5170 ends, and the mannequin's never ended (last frame of time -1, on `main` too). So every knockout of a mannequin, won or lost, web or desktop, waited those 900 ticks. In Chromium the results came 1283 frames after the KO, the recorded script stopping before; 541 frames now.
- **The seed.** The game takes the seed from the clock when it starts and lets it run on (`Flow.SeedRandom`), as Ikemen GO does.
- **Looked at in Chromium:** the move list, the sweep, the jump kick and the throw at their contact. No hit spark was drawn on the web for any character (the page did not load `common/fightfx.*`), and once loaded they stood on a black patch (the addition over a lifebar layer): both corrected. The dojo's camera now follows a jump.

Open: a player who only walks in and throws beats every level up to 4 (20 of 20) and half of the time level 8; the sweep is a low kick from standing, the model having no crouching one; the web does not play the common hit sounds; in Training the pause menu's last entries are drawn below its panel (the screenpack library's `pause.json`, sized for six).

## Result (2026-12-25)
v0.70.0, with engine v2.108.0. At level 4 the mannequin wins 20 rounds of 20 against a player who stands still and 12 of 20 against one who chains. The web shows the common hit sparks; matches are seeded from the clock; a win no longer waits 15 seconds.
