---
status: done
---
# A lifebar's sprites turn, scale and fade between two frames

## Description
lifebar v0.25.0 draws the `Interpolate Scale`, `Angle` and `Blend` lines of an action. A turned sprite's op (codes 0 and 10) ends with six more numbers, the transform to give each corner of its box (`docs/draw-list.md` of `lifebar`). The page refused a whole frame whose lifebar op had an unexpected length, so the version, the bridge and the two painters change together.

## Acceptance Criteria
- [x] The bridge accepts 8, 10 and 16 fields for the codes 0 and 10 only
- [x] The web painter turns every pass of a blend, and inverts the bounds of the four moved corners for a subtract
- [x] The native painter moves the four corners of the quad
- [x] VHD's "Round 1", Citrix's and Infinite Dream's FIGHT, native and web, beside the real program's pictures

## Result (2026-12-25)
v0.71.0, with lifebar v0.25.0, character v0.43.0 and screenpack v0.18.0.
