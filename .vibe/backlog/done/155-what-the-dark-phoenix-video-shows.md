---
status: done
depends_on: [154]
---
# What the filmed match of Dark Phoenix shows

## Description
Dark Phoenix against Kung Fu Man on JB Jungle, same keys, filmed on 2026-12-23 (v0.62.0; films and `film.sh` in ~/.cache/kakutou-fidelity/films):
1. **One wing of fire out of two** (ticks 330, 390, 510): Ikemen GO shows a left and a right one, the game only the left. The cause is not known (an explod or a helper mirrored, or counted twice under one id).
2. **Blue rings that Ikemen GO does not show** (from tick 450): the character asks for common `F` animations the stock fightfx lacks. Ikemen GO makes no explod then (commitExplod, char.go:7385-7394); the game's own `common/fightfx.air` answers 276 numbers (tools/common-assets/CENSUS.md), a generic picture for each. The engine takes the known numbers in `FighterProgram.CommonAnims` (v2.96.0), which the game does not fill: it should give those of the fightfx Ikemen GO would load, the lifebar's own `fightfx.air` when its `[Files]` names one, else the 19 of the stock file (engine: differential/fightfx.go). The same goes for hit sparks and sounds asked by a number the stock files lack: to check.
3. **The lifebar shows `name` where Ikemen GO shows `displayname`** ("Phoenix" for "Dark Phoenix", "kira" for "Kira").
4. The fall of Kung Fu Man differs at tick 630 and the pose of tick 270: to check again after item 154, whose tick offset may explain them.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The same film shows both wings, no ring, and the display names
- [x] What remains different on the film is listed with its cause

## Added 2026-12-23
- The lifebar's portrait keeps the palette chosen at the select screen; Ikemen GO redraws it with the character's current remap (`gi().remappedpal`, fightscreen.go:1924-1927): Dark Phoenix's is green here, red there.
- Homer against Kung Fu Man with the same inputs: Ikemen GO shows "FIGHT!" at tick 300 while the game is already fighting; at 500 the two matches are different. Cause not looked for (the intro, or the engine).

## Result (2026-12-23)
v0.63.0: both wings (engine v2.99.1: a helper did not know its own id in its first state's header), no ring (the 19 numbers of the stock fightfx, or the lifebar's own), the display name, and common explods that go at the end of their animation (engine v2.100.0). What is left is item 158; Homer's first tick is in the engine's item 117.
