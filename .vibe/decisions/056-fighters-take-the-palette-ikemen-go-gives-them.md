---
date: 2026-12-23
status: accepted
---
# A fighter takes the palette Ikemen GO gives it; the order of two same characters on the command line is player 1 first

**Context:** Backlog item 148. Kung Fu Man against Kung Fu Man shows two palettes in Ikemen GO (the second one has bluish clothes) and one in the game. `Fighter.PaletteNo` existed since item 073 but nothing set it.

**The rule, from Ikemen GO's source (@ 54d4148a).**
- *Command line* (`main.f_commandLine`, main.lua:1056-1066): `-pN.color` (or `.pal`) when given; else palette 1, or, when an earlier player has the same character name *as typed* (`t_assignedPals[v]`, so `kfm` and `kfm/kfm.def` are two), the first of 1 to 12 that player does not wear. The players are read with `pairs(flags)` over a table `getCommandLineFlags` fills from a Go map (script.go:3557-3566): the order is not fixed.
- *Select screen, CPU opponent, team members* (`start.f_selectPal`, start.lua:541-651): with a button pressed, the palette the character's keymap gives (`[Palette Keymap]`), or, when another fighter of that character wears it, the next one of 1 to 6 (or 1 to 12 from a palette above 6, or the `pal.defaults` above 6) the character has. With none pressed (the CPU, a player who did not choose) the first of the character's `pal.defaults` that no other fighter of that character wears (`f_setAssignedPal`, start.lua:526, over both sides), else a random one of its palettes still free, else a random one. `pal.defaults` is `[Info] pal.defaults`, kept as far as each number is at most the *count* of palettes the character has (not the palette's number: script.go:3475-3486), 1 when none is left. The palettes of a character are the `palN` files of its .def plus, in an SFF v2, the sheet's palettes (1, N) (system.go:5188-5214).
- A character with one palette keeps it on both sides (all the rules end on it).

**Seen in the real program** (nightly @ 54d4148a, Docker, `-p1 chars/kfm/kfm.def -p2 chars/kfm/kfm.def`, same replay, tick 330): in 4 runs Kung Fu Man wore palette 1 on player 1 and 2 on player 2 in three, and the other way round in one. Not seen yet: the select screen, the CPU and the team modes (they need menu inputs the recorded runs do not give).

**Decision:** one place decides, `Flow.start` (every mode, the quick versus, the replays go through it): `paletteOf` gives each fighter, in player order (side 1 then side 2, leader then members), the replay's palette, else the one quick versus computed (`commandLinePalettes`: player 1 first, so player 1 keeps palette 1 and player 2 takes the second; `-p<n>.color` is read), else `paletteTable.pick` (the rule of `start.f_selectPal` with no button, drawing from the flow's random source). A replay file holds the palette of each character (`palettes` of its sides) and plays them back; one saved without plays every fighter in palette 1, as it was shown then, and the format number stays 9 since the palette changes no rule of the fight. Both builds read `Fighter.PaletteNo` (the portrait, the native sprites).

**Reason:** the quick versus order of Ikemen GO is a coin toss; a fixed one keeps a replay, a capture and a test the same every time, and matches the item's capture (player 2 bluish). The rest is Ikemen GO's rule as written.

**Rejected alternatives:** drawing the order at random as Ikemen GO does (a capture would change from run to run); a palette chosen in the draw code (each renderer would repeat the rule).

**Known limits:** the select screen has no palette button yet, so a player cannot choose (the rule of a pressed button is not written); the sprites of the web version are asked by sheet file, so two fighters of one character get the first one's palette there (the portraits are right): `ResolveSprites` must be given the slot (core/drawing.go `fighterOfSheet`, `src/rendering/match-renderer.ts`); the order of two same characters on the command line when `-p1` and `-p2` name them differently stays Ikemen GO's (both palette 1).

**Amendment (2027-01-01, the colours at the start, item 215).** The palette chosen is no longer drawn by right with an SFF v2 sheet. As in Ikemen GO v1.0.0 (system.go:2524-2530), its sprites start in their own palette, and the `RemapPal` of the common state 5900 gives the one chosen; a character whose 5900 has none stays in its first colours (the game's `probe-colours`). The textures are still loaded in the palette chosen, as nearly every fighter wears it: the fighter that does not is the one that pays for a second texture.

```mermaid
flowchart LR
  C[palette chosen] --> T[texture loaded in it]
  C -->|PalNo| R["RemapPal in 5900"]
  R -->|the usual fighter| D[drawn with the texture loaded]
  N["no RemapPal, or remaps cleared"] --> O["drawn in the sheet's own palette:<br/>a second texture"]
```

`PalNo` gives the first palette that exists when the one chosen does not (char.go:4528-4550), as the drawing did already.
