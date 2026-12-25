---
status: in_progress
---
# The shadows of effects, and the blends a frame writes

## Description
Pictures of the real program beside ours, on six characters: explods and projectiles cast no shadow, a fighter being hit did not shake, and the frames that write their own blend (`S`, `A1`, `AS..D..`) were drawn opaque or fully added: Shazam's intro was a black screen.

## Acceptance Criteria
- [x] The shadow and reflection of explods and projectiles, ModifyShadow and ModifyReflection, a helper's own offset
- [x] A frame's own blend is drawn with its weights
- [ ] The rest of the table of decision 054's shadows: angle, shear, projection, window, common effects, screen effects
