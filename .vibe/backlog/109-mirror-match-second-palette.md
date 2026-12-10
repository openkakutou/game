---
status: todo
depends_on: []
---
# Mirror match: the second fighter takes another palette

## Description
Seen in the fidelity video of 2026-12-02 (Kung Fu Man against Kung Fu Man, stage Training, Ikemen GO nightly 35d1f0d): Ikemen GO draws P2 with Kung Fu Man's alternate (blue) palette, the game draws both fighters with the same one, so the two are hard to tell apart.

Ikemen GO picks a palette per character reference and never gives a palette already assigned to the same character: `start.f_selectPal` (external/script/start.lua:541-575, commit `54d4148a`) builds the palettes already used by that character (`f_setAssignedPal`) and, when the wanted one is taken, cycles to the next available one (list 1 to 6, or the character's `Pal.Defaults`). The game always applies the character's first `.act` palette (native/internal/game/match.go:85, `firstActPalette`). The exact cycling order, `Pal.Defaults` and what happens past 6 have to be read in that source before changing anything.

Related: item 073 (character `.act` palettes, SFF v2 palette selection, the select screen's choice).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] When both sides play the same character, P2 gets the palette Ikemen GO gives it (the next available one), in every mode that starts a match
- [ ] Two different characters both keep their default palette
- [ ] A character with a single palette keeps it on both sides
- [ ] Checked in the game against Ikemen GO with a fidelity video on Kung Fu Man against Kung Fu Man

- 2026-12-11: item 073 made the palette a per-fighter number (`Fighter.PaletteNo`), but the web core finds a fighter by its sprite file path (`core/drawing.go` `fighterOfSheet`), so two fighters sharing one file get the first one's palette there: give each slot its own resolution when the palettes differ.
