---
status: done
---
# A character that recolours itself keeps its first colour

## Description
Dark Phoenix is red in Ikemen GO and green in the game (films of item 154, ticks 480, 510, 540) when the match gives it palette 1. Read in the character's files: `Phoenix.cns` 887-899 runs `RemapPal` source 1,1 dest 1,2 (`DarkP.act`, the red one) while `var(16) = 2`, which `hyper.cns:189` sets when Phoenix turns into Dark Phoenix; with `var(16) = 0` it maps 1,1 to 1,1. The sheet is SFF v2 with .act palettes (byte 15 of the file).
Cause (read in our code, 2026-12-23): the engine reports `RemapPal` as an event (`statemachine/events.go`) and the game uses it for nothing (`palette.go`, shortcut of ResolveSpriteRemapped). 123 of the 473 character folders of the collection write a RemapPal. Ikemen GO keeps a table source to destination in the character's PalFX (`remapPal`, `forceRemapPal`, char.go:9606-9740), which its helpers without ownpal share. The engine part comes first (its item on RemapPal as state).
The white and lilac suits of Kung Fu Man in the same films come from the film's own set-up (`film.sh` gives `-p2.color 2` to Ikemen GO only).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Dark Phoenix has the colours of Ikemen GO at ticks 40, 120, 480, 510 and 540 with palette 1 (red at each: the green came from the remap that was lost)
- [x] A fixture of our own covers RemapPal on an SFF v1 sheet with ACT palettes
- [x] film.sh gives both programs the same palettes

## Result (2026-12-23)
engine v2.98.0 keeps the remaps, `SheetPalettes` (native/internal/game/palremap.go) resolves them on the sheet, both builds draw them. Dark Phoenix, Hawkeye (palette 3) and Homer (palette 3) wear the colours of the real program on the filmed frames. `PalNo` was never given to the engine: it read as 1. Left: the lifebar's portrait and the points of item 155.
