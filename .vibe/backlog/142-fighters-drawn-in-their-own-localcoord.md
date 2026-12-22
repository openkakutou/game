---
status: in_progress
depends_on: []
---
# Fighters are drawn in their own localcoord

## Description
A character's sprites are drawn at 320 divided by the width of its localcoord in Ikemen GO; the game ignores it. Ash XIII (854x480) fills the height of the screen and goes over it, where he is Kung Fu Man's size in the real program; his guard gauge, an explod, is as wrong (both seen on 2026-12-22). 16 of the collection's 490 characters declare another width than 320, ten of them King of Fighters XIII ones. Needs character#106 and engine#116.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Sprites, explods, helpers, projectiles, shadows, boxes, portraits and names of such a character are at Ikemen GO's size and place, in both builds, on captures next to the real program's
- [ ] The 16 characters have been looked at, in a match each
