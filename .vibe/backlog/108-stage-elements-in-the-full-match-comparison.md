---
status: todo
depends_on: []
---
# Stage elements in the full-match comparison

## Description
Split out of item 051 (2026-12-01). The full-match comparison does not cover the stage's background elements yet: Ikemen GO's Lua gives each element's position, velocity and animation element (`stageBgVar(-1, i, …)`), but the game neither moves elements by their `velocity` nor runs BGCtrl, and the stage library gives an animated element's sprite, not its element number. Ikemen GO exposes no visibility flag (BGCtrl `Visible`, `Enable`): that part cannot be compared without patching it.

The recorded stage (Ikemen GO's stage0) has two static elements; a stage with moving, animated and BGCtrl-driven elements is needed for the comparison to say anything.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The game moves stage elements by their velocity and runs BGCtrl as Ikemen GO does
- [ ] The recorder writes each element's position and animation element, and the comparison checks them every frame
- [ ] A recorded match on a stage with moving and animated elements
