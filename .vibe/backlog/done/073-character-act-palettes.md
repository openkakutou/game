---
status: done
---
# Character .act palettes

## Description
The desktop game draws every sprite with the palette embedded in the sprite file and never reads a character's `.act` palettes (`pal1` to `pal12` in the `.def`). Ikemen GO (char.go:4743-4800, commit `54d4148a`) replaces, for an SFF v1 character, the first physical palette (sprite 0's and every sprite sharing it) with the selected `.act` (pal 1 unless `Pal.Defaults` or the player picks another); sprites with their own palette keep it. SFF v2 characters select among their own palettes. Seen on the corpus Ryu (SVC): his hadouken shows in a colour that looks wrong.

MUST: Ikemen GO behaviour (roadmap decision `038`).

## Acceptance Criteria
- [x] An SFF v1 character's shared-palette sprites use its selected `.act` palette, own-palette sprites keep theirs
- [x] An SFF v2 character uses its selected palette
- [x] The palette choice of the select screen (once it exists) picks which one — no such choice exists yet: `Fighter.PaletteNo` is the single number it will set (moved to items 070 and 109)
- [x] Checked in the game against Ikemen GO (fidelity video) — on a corpus SFF v2 character (Young Link, pal1 .act): same colours in both engines; the SFF v1 path, unchanged here, was not filmed again in this run

## Notes
Needs the `sff` library to tell which v1 sprites share the first palette (its palette chain, `v1PaletteSource`, is unexported today).

## Progress
2026-11-21 - Desktop: the first readable .act is the default palette, applied to the SFF v1 sprites sharing the first palette (sff v0.9.0 ResolveCharacterSpritePixels). Left: SFF v2 palette selection, the select screen choice, the fidelity check.

## Done
2026-12-11: SFF v2 characters use their `.act` palettes as Ikemen GO (char.go loadPalettes 4744-4914): pal(n) overwrites the sheet palette (1,n), the selected palette (default 1, rolling over to the first existing one) replaces (1,1) and the banks linked to it; one rule in `Fighter.ResolveSprite`, used by the desktop renderer, the lifebar face and the web core. Fidelity video Young Link vs Young Link on Training: same colours as Ikemen GO.
