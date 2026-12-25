---
status: done
---
# A character's `.def` is read once

## Description
Step 4 of roadmap decision `055`: `select.go` read again the `.def` that `character` had just read, for `displayname`, `lifebarname`, `pal.defaults` and `[Palette Keymap]`, which `character` v0.43.0 gives. A fault in one reader had to be corrected in both.

## Acceptance Criteria
- [x] The game has no reader of a character's `.def`; the names and authors of the select screens (stages included, read by the same `def.Parse`), the lifebar's name, the default palettes and the buttons' palettes come from the library
- [x] Same names, authors, sprite files, default palettes and keymaps on the 717 `.def` under `chars/` and the 58 under `stages/` of the played collection

## Notes
- `character` v0.43.0 also reads three command files of the collection as Ikemen GO does: `JOJO.cmd` and `joseph.cmd` (`time = 12f`: 12 ticks, was 15) and `mario.cmd` (30, was 15).
- A `displayname` written empty shows the `name`: the library does not tell it from an absent one. Ikemen GO shows no name at all.
- Left, outside this repository: the engine still marks the times written as 0 with its own reading (`loader_zerotime.go`), so `time = 0]` (`cpu7` of Honda, Bison, Zangief, Nool) needs the engine's next release; `stageVersions` (`shadow.go`) stays until `stage` gives the two versions it reads.
