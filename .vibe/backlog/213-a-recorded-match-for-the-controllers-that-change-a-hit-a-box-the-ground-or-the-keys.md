---
status: in_progress
---
# A Recorded Match for the Controllers That Change a Hit, a Box, the Ground or the Keys

## Description
Item 162 of the engine adds nine controllers of Ikemen GO v1.0.0. None of our recorded matches uses them, so nothing proves they do here what they do there.

## Acceptance Criteria
- [ ] A match recorded on Ikemen GO v1.0.0 uses each of `ModifyHitDef`, `ModifyReversalDef`, `TransformClsn`, `OverrideClsn`, `GroundLevelOffset`, `RoundTimeAdd`, `RoundTimeSet`, `AssertCommand` and `ShiftInput`, and reads what each changes
- [ ] The engine plays it the same, tick for tick
- [ ] A round ends because `RoundTimeSet` put its clock at 0
- [ ] Pictures of the match are kept

## Notes
Model: `probe-named` and `probe-hit` (`native/testdata/differential`, `docs/differential.md`).
