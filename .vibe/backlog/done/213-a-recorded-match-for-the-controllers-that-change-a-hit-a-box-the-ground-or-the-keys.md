---
status: done
---
# A Recorded Match for the Controllers That Change a Hit, a Box, the Ground or the Keys

## Description
Item 162 of the engine adds nine controllers of Ikemen GO v1.0.0. None of our recorded matches uses them, so nothing proves they do here what they do there.

## Acceptance Criteria
- [x] A match recorded on Ikemen GO v1.0.0 uses each of `ModifyHitDef`, `ModifyReversalDef`, `TransformClsn`, `OverrideClsn`, `GroundLevelOffset`, `RoundTimeAdd`, `RoundTimeSet`, `AssertCommand` and `ShiftInput`, and reads what each changes
- [x] The engine plays it the same, tick for tick
- [x] A round ends because `RoundTimeSet` put its clock at 0
- [x] Pictures of the match are kept

## Notes
Model: `probe-named` and `probe-hit` (`native/testdata/differential`, `docs/differential.md`).
Done by seven matches (`probe-hits`, `probe-boxes`, `probe-ground`, `probe-edges`, `probe-commands`, `probe-shifts`, `probe-clock`); twelve pictures compared with Ikemen GO v1.0.0, eight kept.
