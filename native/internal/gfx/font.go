package gfx

import "github.com/openkakutou/game/native/internal/pixfont"

// GlyphWidth is the advance in font pixels of one character of the built-in font.
const GlyphWidth = pixfont.GlyphWidth

// TextWidth returns the width in font pixels of s at scale 1.
func TextWidth(s string) int { return pixfont.TextWidth(s) }
