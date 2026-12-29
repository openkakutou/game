---
status: todo
depends_on: []
---
# The common effects last as long as Ikemen GO's

## Description
Our common effects (`common/fightfx.air`, made by `tools/common-assets`) have our own drawings, and their own lengths: the big hit spark 3 lasts 15 ticks here and 17 in Ikemen GO v1.0.0 (its `data/fightfx.air`, read 2026-12-28). An explod counts in `NumExplod` as long as it shows, so a length changes what a character reads. The dust 120 (27 ticks) and the rings of a body that hits the ground, 60 to 62 (10, 10 and 17), are done.

Lengths there, in ticks: 0 to 2: 14; 3: 17; 10: 20; 11, 12: 18; 40: 12; 70 to 72: 15; 100: 30; 101, 102: 31; 130: 22. Numbers 10 to 12, 70 to 72, 100 to 102 and 130 play an effect picked by chance here.

## Acceptance Criteria
- [ ] Each number above lasts as there, checked by a test of the tool
- [ ] 10 to 12, 70 to 72, 100 to 102 and 130 have a drawing of ours that suits what they are for, looked at next to Ikemen GO's in a film
