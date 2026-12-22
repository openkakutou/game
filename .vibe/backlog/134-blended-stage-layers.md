---
status: todo
depends_on: []
---
# Blended stage layers no longer hide the match

## Description
Every stage layer is drawn opaque. In 13 of the 58 stage files of the `ikemen-quick-versus` collection a blended layer stands in front of the fighters, a colour grading or a fog, and covers everything: Otherworldly Forest is a plain purple screen where Ikemen GO shows the forest and the fighters (stills of item 130, 2026-12-22); JB Jungle, Church Beach, School and xxcolonyxx are among them. 21 files have a blended layer.
The fighters' sprites already blend (`game.SpriteBlend`). Needs the stage library to read the keys (stage#043, published).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The layers blend as in Ikemen GO, in both builds, with a stage's PalFX and animated layers included
- [ ] The 13 stages show the match, checked on captures next to Ikemen GO's for at least three
