---
status: todo
depends_on: [135]
---
# 3D stages play their node animations

## Description
29 of the 32 stages move. All animations play together, a tick being 1/60 s, each looping on its own length; translation, rotation and scale, LINEAR or STEP (src/model.go:2623-2790 @ 54d4148a). The model starts again each round when `resetBG` is 1 (src/system.go:2545). When two rotation keys have a negative dot product Ikemen GO takes the inverse instead of the opposite (src/model.go:2683): 12 stages have such keys.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] 25 stages show Ikemen GO's picture at several ticks, in both builds
- [ ] Sampling allocates nothing per frame
