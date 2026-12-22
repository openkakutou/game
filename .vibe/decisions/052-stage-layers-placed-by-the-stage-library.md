---
date: 2026-12-22
status: accepted
---
# Stage layers are placed by the stage library, drawn by each build

**Context:** Backlog items 140 and 131. The native build placed a stage's 2D layers with its own formulas (`game.LayerOrigin`, `ElementScale`, `LayerZoom`, `TileRun`, and the size and step computations of `gfx/screens.go`), which missed the stage's scale, the layers' zoom, the ground line, the parallax trapezoid and the windows; the web build placed them in TypeScript, in the lower right quarter of the view. The stage library (v0.29.0) now has the placement written from Ikemen GO's stage.go:570-760, anim.go and render.go @ 54d4148a: `PlaceBGElements`, with `BGCtrlSimulation` for the controllers.

**Decision:** `game.StageLayers` (cgo-free, `stagelayers.go`) is the one place the game feeds the library: one `BGCtrlSimulation` per match (a rematch is a new match, so it starts again), `StateAt(tick)` once a frame, the sprite each element shows from `AnimElapsed` and the animation, its size and axis from the sheet, the camera as the match has it (`X` the camera, `Y` its height already times the zoom, the zoom) on the 320 by 240 view. The native renderer draws what the placement says: tiles, the window as a clip, mirrored sprites as negative sizes, and a parallax quad row by row, each row showing the texture's whole width between the quad's edges, as Ikemen GO's sprite shader does (a single pair of triangles would shear it). A sprite that cannot be read draws nothing, as Ikemen GO's `anim.spr != nil` test does (no grey placeholder). The quad's left texture edge is moved right and its bottom edge up by 0.000002 as Ikemen GO does (render.go:388-398): without it, a pixel whose centre falls between two texels of art drawn at a whole multiple picks either at random (78 % of the pixels near Ikemen GO's picture on JB Jungle's still, 99.6 % with it).

**Kept:** `StageScale`, `StageGroundShift`, `GroundLine`, `CameraGround`, `ZoomPoint` place the fighters, not the layers. `LayerOrigin`, `ElementScale` and `TileRun` stay while the storyboard's background (`storyboardview`) uses them: it is drawn by Ikemen GO's `BGDef.draw`, not by the stage's `draw`.

**Reason:** One placement, written once from Ikemen GO's lines and tested in the library, instead of one per build and the viewer.
