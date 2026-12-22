---
status: todo
depends_on: []
---
# Two fighters of the same character wear different colours

## Description
With Kung Fu Man against Kung Fu Man and no colour asked for, Ikemen GO gives player 2 another palette (bluish clothes); the game draws both alike (captures of item 127, 2026-12-22, `-p1 kfm -p2 kfm`). The rule is not known: which palette by default for each player (`pal.defaults`), and what happens when both ask for the same one, on the command line, on the select screen, for the CPU and in team modes.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The rule is written from Ikemen GO's source and seen in the real program for the four cases
- [ ] Both builds follow it, replays included
