---
date: 2026-12-17
status: accepted
---
# Storyboard text and layer effects decided in Go, TrueType rasterized with Ikemen GO's own library

**Context:** Backlog item 112: storyboard text layers, windows, transforms, motion, fade animations, clearalpha/cleartrans, music options and web subtractive blending. Every text layer of the corpus uses a TrueType font (`Font.def` with `Type = truetype`), which `bmfont` refused. Ikemen GO rasterizes TrueType with `github.com/golang/freetype` at 72 DPI with full hinting (src/font_gl33.go:455-470, go.mod:10 @ 54d4148a).

**Decision:**
- Every effect is computed in Go and carried by the storyboard draw list (ADR 042): text as glyph ops (font, raster size, rune, color, clip), sprites and glyphs as quads (their four corners after offset, scale, angle, shear and projection), and a clip window. The native and web painters only apply those fields. A layer's palfx is read but never shown, as in Ikemen GO at the reference commit, where the storyboard reset clears it (src/storyboard.go:693-720, src/image.go:81-92).
- `bmfont` rasterizes TrueType fonts with `github.com/golang/freetype` and the options Ikemen GO uses, at the raster size of `ttfRasterSize`, one glyph cached per rune and size. The web gets glyph pixels from the core, as for the lifebar (ADR 040).
- The web canvas has only affine transforms: a quad with a perspective projection (xangle, yangle, focal length) is drawn on the web with the affine transform of three of its corners.

**Reason:** MUGEN/Ikemen GO compatibility is a must (roadmap decision 038): the same rasterizer and hinting gives the same glyph advances, so the same wrap points, as Ikemen GO. One Go draw list keeps both builds the same (ADR 035).

**Rejected alternatives:** `golang.org/x/image/font/opentype` (already a dependency, but it does not run TrueType hinting, so advances and wrap points can differ from Ikemen GO); each build drawing its own text with its platform fonts (two rasterizers, against ADR 040).
