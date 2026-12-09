---
status: todo
depends_on: []
---
# Periodic frame stall on the reference GPU

## Description
Measured while shipping item 027 with the hidden `-bench` flag (docs/testing.md), at 1920×1080, vsync off, on the reference low-end GPU (Radeon Vega 10, Mesa radeonsi, SDL offscreen driver): about 1 % of fight frames take 16–30 ms, every 0.5 s of wall clock, for sprite characters (kfm vs kfm: 100 of 6755 fight frames) as well as 3D ones (mannequin vs mannequin: 74 of 6902). The mean frame is 4.2 ms. Each slow frame is spent waiting for the GPU to finish (tick < 2 ms, draw < 1 ms, no garbage collection). The cause is not located: the driver path, the iGPU's clock management, or the game.

## Acceptance Criteria
- [ ] The stall is reproduced or ruled out in a real window (not the offscreen driver) and in a bare clear-only loop, to tell the game from the driver
- [ ] If the game causes it, a fight at 1080p on the reference GPU has no frame over 16.6 ms; otherwise the finding and its source are written in docs/testing.md
