---
status: todo
depends_on: [135]
---
# 3D stages show their model on the web

## Description
The web's half of item 135: its own WebGL2 painter extended (the scoping compared it with three.js, which would bring a second set of animation rules and 724 KB, and with the whole match in WebGL2, item 098's subject), fed by the draw list and the matrices Go computes. The model is drawn on the off-screen canvas and copied first under the 2D layers.
The `.glb` files weigh 602 MB together: one is fetched when its match is prepared, never with the list of stages at startup (src/stage/discovery.ts), its textures decoded by the browser, and the file freed after.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The 32 stages look on the web as they do natively, on captures
- [ ] Starting the page downloads no model
- [ ] The memory after a match on the heaviest stage goes back down when it ends
