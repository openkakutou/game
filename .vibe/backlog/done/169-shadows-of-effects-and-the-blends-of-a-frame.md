---
status: done
---
# The shadows of effects, and the blends a frame writes

## Description
Pictures of the real program beside ours, on six characters: explods and projectiles cast no shadow, a fighter being hit did not shake, and the frames that write their own blend (`S`, `A1`, `AS..D..`) were drawn opaque or fully added: Shazam's intro was a black screen.

## Acceptance Criteria
- [x] The shadow and reflection of explods and projectiles, ModifyShadow and ModifyReflection, a helper's own offset
- [x] A frame's own blend is drawn with its weights
- [ ] The rest of the table of decision 054's shadows: angle, shear, projection, window, common effects, screen effects

## Result (2026-12-25)
v0.69.0. Beside the real program, on six characters: Shazam's intro 7 to 45 % of the picture the same before, 93 to 99 % after; the floor under Gohan's effects 87.7 to 90.8 %. ModifyShadow has no picture: no character of the collection uses it.
