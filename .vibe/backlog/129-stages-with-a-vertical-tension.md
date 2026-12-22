---
status: todo
depends_on: []
---
# Camera height on stages with a vertical tension

## Description
A stage that writes `tensionlow` makes Ikemen GO's camera keep the fighters within `tensionhigh` and `tensionlow` of the screen's top and bottom instead of following by `verticalfollow` (src/stage.go:1442-1445, src/camera.go:508-543 @ 54d4148a). The game always uses `verticalfollow` (item 106), so the height is wrong on these stages as soon as a fighter jumps: 14 of the 58 stage files of the `ikemen-quick-versus` collection, among them Dengeki_Subway.
Waits for the stage library to read the two keys (stage#037, published).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The camera's height on such a stage is Ikemen GO's, checked against a recording of a match with a jump, in both builds
