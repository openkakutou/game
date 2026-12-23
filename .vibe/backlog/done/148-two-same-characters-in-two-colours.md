---
status: done
depends_on: []
---
# Two fighters of the same character wear different colours

## Description
With Kung Fu Man against Kung Fu Man and no colour asked for, Ikemen GO gives player 2 another palette (bluish clothes); the game draws both alike (captures of item 127, 2026-12-22, `-p1 kfm -p2 kfm`). The rule is not known: which palette by default for each player (`pal.defaults`), and what happens when both ask for the same one, on the command line, on the select screen, for the CPU and in team modes.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The rule is written from Ikemen GO's source and seen in the real program for the four cases
- [x] Both builds follow it, replays included

## Result (2026-12-23)
Decisions 056 and 057. Both builds give each fighter its own palette, the command line, the select screen (the attack key that confirms chooses it), the CPU, the teams and the replays follow Ikemen GO. The command line, the select screen in versus and arcade, and a simul team of two were seen in the real program (its palette menu, `paletteselect` 3 in its newest screenpack, was turned off: this game has none). What is left is item 151.
