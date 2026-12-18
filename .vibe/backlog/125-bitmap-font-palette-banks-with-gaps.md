---
status: todo
depends_on: []
---
# Bitmap font palette banks with gaps as Ikemen GO

## Description
For a v2 bitmap font with palette banks, Ikemen GO builds one palette per palette of the font's sff (`NumberOfPalettes`, src/font.go:487-508 @ 54d4148a): a missing palette 0,i takes palette 0,0, and a text falls back to bank 0 only when its bank is beyond that count (font.go:666). The game's `bmfont` (`v2Palettes` in native/internal/bmfont/bmfont.go) stops at the first missing palette 0,n, so a font whose sff holds 0,0 and 0,2 draws a bank-2 text in bank 0's colors where Ikemen GO uses palette 0,2; a font missing 0,0 loses every palette. Whether real fonts have such gaps is not verified. Found by the review of item 122 (2026-12-18).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A palette font's banks follow the sff's palettes as Ikemen GO builds them, a missing palette taking palette 0,0, with a test citing the source lines
