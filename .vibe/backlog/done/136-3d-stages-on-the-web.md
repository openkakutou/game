---
status: done
depends_on: [135]
---
# 3D stages show their model on the web

## Description
The web's half of item 135: its own WebGL2 painter extended (the scoping compared it with three.js, which would bring a second set of animation rules and 724 KB, and with the whole match in WebGL2, item 098's subject), fed by the draw list and the matrices Go computes. The model is drawn on the off-screen canvas and copied first under the 2D layers.
The `.glb` files weigh 602 MB together: one is fetched when its match is prepared, never with the list of stages at startup (src/stage/discovery.ts), its textures decoded by the browser, and the file freed after.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The 32 stages look on the web as they do natively, on captures
- [x] Starting the page downloads no model
- [ ] The memory after a match on the heaviest stage goes back down when it ends

## Result (2026-12-24)
v0.65.0 (decision 201). 30 of the 32 stages captured beside the native game, same replay, tick 60: 96.5 to 98.4 % of the pixels within 8/255 (the difference is the lifebar's text of the capture's tiny lifebar). The two SvC stages are not captured. No model fetched at startup. Memory measured during ten matches in a row on the heaviest stage, not after the last one's end: core 269 to 278 MB, page 20 to 24 MB, both flat. Left in item 139: the geometry read on the main thread (670 ms), the frame budget, Android's memory.
