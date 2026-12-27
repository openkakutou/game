---
status: done
depends_on: [179]
---
# The side-by-side videos film the stable Ikemen GO

## Description
The matches are recorded on Ikemen GO v1.0.0, the reference (item 179). The videos still film the nightly: `differential/video/video.sh` calls `fetch_ikemen nightly`, because `okgame.lua` films through `-debugdump`, which runs while the match is paused and which v1.0.0 does not have. The `fidelity-video` skill takes the nightly by default too.

## Acceptance Criteria
- [x] `video.sh` films v1.0.0, one image per tick
- [x] The `fidelity-video` skill films v1.0.0 by default
- [x] `docs/fidelity-videos.md` and the skill name the version filmed
