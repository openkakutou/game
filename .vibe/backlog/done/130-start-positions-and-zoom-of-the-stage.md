---
status: done
depends_on: []
---
# Fighters start where the stage says, at its start zoom

## Description
The game always starts the fighters 70 units on each side of the centre. Ikemen GO starts them at the stage's `p1startx`, `p2startx` (and y, and facing). In the 58 stage files of the `ikemen-quick-versus` collection, 24 ask for another place (counted on 2026-12-22), for example -320 of 1280, which is 80 units.
18 of these files also write `startzoom`, the camera's zoom on the first frame: 1 in 10 of them, 0.83 to 0.9 in the 8 others. The stage library gives both since v0.24.0 (`Stage.PlayerStarts`, `ResolveCameraZoom`).
`CameraTension` (native/internal/game/camera.go) also takes a written `tension = 0` for an absent one and uses 50: Otherworldly Forest's camera differs from Ikemen GO's from tick 284.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each round, training reset and team match starts the fighters where Ikemen GO does on that stage, facing included
- [x] The first frame's camera is Ikemen GO's on a stage with `startzoom`
- [x] A written `tension = 0` is followed
- [x] A recording on a stage with other start positions matches

## Result
`starts-mirror`, recorded in Ikemen GO with nothing forced, matches on 1385 frames of 1424, the others being the pushed fighters of engine#106. Checked by unit tests only, not by a recording: `starty`, partners, Turns members, `zoomoutspeed`, `boundhighzoomdelta`, `verticalfollowzoomdelta`, `tensionvel`, `autocenter`. Not done: `zoomanchor`, the wider bounds `autozoom` gives. A stage that writes no `p1facing` gives a fighter its side's usual facing, where Ikemen GO's cannot move; no stage of the collection does.
