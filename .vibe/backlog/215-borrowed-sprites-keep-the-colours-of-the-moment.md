---
status: todo
---
# Borrowed Sprites Keep the Colours of the Moment

## Description
A fighter drawn with the sprites of a character that has another number of palettes wears, in Ikemen GO v1.0.0, the colours that character had when the sprites were borrowed: `animSpriteSetup` writes them in the sheet (char.go:7424-7437). The game follows the owner's colours as they change. No character of the collection borrows sprites (`spriteplayerno`, `readplayerid`: no file names them, 2027-01-01), so this can wait.

## Acceptance Criteria
- [ ] The pictures of `probe-borrow` are those of Ikemen GO v1.0.0 at tick 300 (the owner changes its palette after the borrowing) and at tick 415 (the helper without `ownpal` wears the last colours borrowed, not the first of the sheet)
- [ ] A character with an SFF v2 that leaves state 5900 before its `RemapPal` is drawn in its first palette, as v1.0.0 does, not in the selected one

## Notes
- Both seen by filming v1.0.0 (`docs/differential.md`). The sheet's map stays changed for the rest of the match there.
- Second criterion filmed again on 2027-01-01: Kagé with common states that have no 5900 is orange (palette 1) in v1.0.0 and blue (palette 2, the one chosen) in the game. `Fighter.ResolveSprite` gives a v2 sheet the chosen palette by itself (`internal/game/palette.go`); v1.0.0 does so for a v1 sheet only (system.go:2524-2530).
