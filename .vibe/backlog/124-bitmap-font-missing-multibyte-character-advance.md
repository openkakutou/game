---
status: todo
depends_on: []
---
# A bitmap font's missing multi-byte character advances as Ikemen GO

## Description
When a character of a text is missing from a bitmap font, Ikemen GO's DrawText replaces only its first byte with a space and keeps its continuation bytes (src/font.go:670-675 @ 54d4148a). Each leftover byte is then read as U+FFFD, which has no glyph but still adds the font's `Spacing[0]` plus the text spacing (font.go:763), and TextWidth counts it the same way (font.go:546-557). The game's `bmfont` (`measure`, `place` in native/internal/bmfont/bmfont.go) counts a missing multi-byte character as one space, so a line holding a non-ASCII character the font lacks (a name such as "Kyō") is narrower than in Ikemen GO by one `Spacing[0]` per continuation byte, and an aligned line starts elsewhere. Since item 122 every character of a missing sprite bank is missing, so whole lines are affected. Whether real lifebars or storyboards hit this case is not verified. Found by the review of item 122 (2026-12-18).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A missing multi-byte character advances and aligns as Ikemen GO's DrawText and TextWidth do, in the lifebar and the storyboards, each rule tested with its source line
