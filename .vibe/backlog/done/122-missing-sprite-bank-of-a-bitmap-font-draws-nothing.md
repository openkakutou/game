---
status: done
depends_on: []
---
# A missing sprite bank of a bitmap font draws nothing

## Description
For a v2 bitmap font with `BankType = sprite`, Ikemen GO draws a text asking for a bank (sprite group) the font lacks as blank space: `bt = bank` (src/font.go:663-665 @ 54d4148a) indexes `images`, a group with no sprites has no entry (font.go:467-468), and every non-space character is then turned into a space (font.go:671-676). The game's `bmfont` falls back to bank 0 for any missing bank (native/internal/bmfont/bmfont.go `bank()`), which is right for palette banks only (font.go:666-668). So a lifebar, screen or storyboard text in a missing sprite bank shows bank 0's glyphs where Ikemen GO shows nothing. Found by the review of item 119 (2026-12-18).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A text in a sprite bank the font lacks draws blank space advancing as Ikemen GO does, in the lifebar and the storyboards, in both builds
- [ ] A palette-bank font still falls back to bank 0
