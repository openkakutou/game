---
status: todo
depends_on: []
---
# Match load off the first frame

## Description
Measured with the hidden `-bench` flag while shipping item 027: the first drawn frames of a match carry its loading (sprite and model uploads, allocations with 8–13 garbage collections), 82 ms with two 3D characters and up to 252 ms with kfm vs kfm on the reference GPU. A frame that long is visible as a hitch at the start of every match.

## Acceptance Criteria
- [ ] Loading a match's drawing data happens before its first frame is timed (behind the versus screen or spread across frames), and no frame of a match's first second exceeds 16.6 ms on the reference GPU
