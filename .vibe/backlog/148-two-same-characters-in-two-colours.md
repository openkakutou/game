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

## Done so far (2026-12-23, decision 056)
The rule is written from the source and followed by the native build, on the command line (seen in the real program, 4 runs), the select screen, the CPU, the teams and the replays.
Left:
- the web: `core/drawing.go fighterOfSheet` finds the fighter by its sprite file, so both get the first one's palette; pass the fighter's slot through `resolveSprites` (wasm main.go, core-bridge.ts, match-renderer.ts);
- see the select screen, the CPU and a team in the real program;
- choose the palette with the button pressed on the select screen, as Ikemen GO does.
