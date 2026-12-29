---
status: todo
depends_on: []
---
# The palette of a 3D character follows RemapPal

## Description
A 3D character's colours are those of its model's material variant "palN", N being the palette it was picked with (`Fighter.PalNo`, `core/model.go`). A `RemapPal` changes nothing: Kakou's shield, which gives it the other palette for a moment, does not show on its 3D version. No reference in Ikemen GO; the 2D version is the model to follow.

Both builds keep one mesh per fighter: they need one per palette a body shows.

## Acceptance Criteria
- [ ] The 3D version of Kakou takes the colours of the palette its RemapPal names, then its own back, in both builds
- [ ] A palette the model has no variant for keeps the colours of the character
