---
status: todo
depends_on: []
---
# Bitmap-font storyboard text turns and shears

## Description
Item 112 applies a storyboard text layer's angle, xangle, yangle, xshear and focal length to TrueType text (Ikemen GO `transformTextQuad`, src/render.go:489 @ 54d4148a), but not to text in a bitmap font (.fnt v1 or v2), which Ikemen GO draws through its sprite path (`RenderSprite` with the glyph's own matrices, src/font.go). Such text is drawn unturned. No storyboard of the corpus (~/workspace/ikemen-quick-versus) uses a bitmap font for its text (every text layer uses a TrueType Font.def), so nothing real shows it yet.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A bitmap-font text layer with an angle, a shear or a projection is drawn as Ikemen GO draws it, in both builds, each formula with a test citing its source line
