---
status: done
depends_on: [023, 024]
---
# Native renderer on OpenGL 3.3 core

## Description
Decision 028. `native/internal/gfx` draws with OpenGL 2.1 fixed-function (`gl.Ortho`, `gl.MatrixMode`, client-side `gl.VertexPointer`/`gl.ColorPointer`, no shader). Item 027 needs vertex shaders to skin 3D characters on the GPU. Port `gfx` to an OpenGL 3.3 core profile context: shader programs for colored quads, textured sprites and bitmap text, VAO/VBO buffers reused across frames, projection matrices computed in Go. go-gl stays imported by `internal/gfx` only.

🔒 MUST: no visible change — every screen and a match render the same pixels as before.

## Acceptance Criteria
- [x] The SDL context requests OpenGL 3.3 core (forward-compatible, so it also opens on macOS); no fixed-function call remains (`gl.Ortho`, `gl.MatrixMode`, `gl.LoadIdentity`, `gl.EnableClientState`, `gl.VertexPointer`, `gl.ColorPointer`, `gl.TexCoordPointer`)
- [x] `-frames N -capture out.png` screenshots of the title, select, versus and match screens match the OpenGL 2.1 build's (pixel diff within a documented tolerance), in the same test setup as today's captures
- [x] Still one draw call per batch and no per-frame heap allocation in the render loop
- [x] Startup on a machine without OpenGL 3.3 fails with a clear message naming the required version
- [x] `.vibe/modules` and `CLAUDE.md` name OpenGL 3.3 core instead of 2.1
- [x] Textured sprites are batched by texture and blend state like colored quads (audit 2026-11-21: `SpriteSized` and its siblings flush and bind per call, and a tiled stage layer draws one sprite per tile each frame); the three copies of the textured-quad code become one

## Done
2026-12-02 — `internal/gfx` draws through one OpenGL 3.3 core shader program (`batch.go`): colour, texture times colour, glyph atlas pages (one `R8` channel, the core profile has no `ALPHA` texture) and the PalFX add pass; one VAO/VBO streamed each flush; the projection computed in Go; rotation and the screen-shake shift applied to the vertices. Every quad, sprites and screenpack images included, goes into one batch flushed when the texture, shade, blend or wrap changes (the three textured-quad copies are one), and a texture is drawn before it is deleted. The SDL context asks for 3.3 core, forward-compatible; without it the game stops with "this game needs OpenGL 3.3 (core profile), which this machine's graphics driver does not provide" (checked in the smoke test with `MESA_GL_VERSION_OVERRIDE=2.1`).

Pixel check (llvmpipe, Xvfb, `native/scripts/captures.sh`): `-frames` now plays one tick per frame with the screens' clock on frames and a fixed random seed, so captures repeat exactly. 26 captures (title, still matches on the test content and Kung Fu Man, two CPU fights with hits, falls and KO): 0 pixels differ from the OpenGL 2.1 build; tolerance 0. The smoke test's 40 key-driven screenshots (title, menus, select, stage, setup, versus, match, pause, options, controls, appearance, arcade, training, watch): 36 identical; 4 differ by one animated stage element that also differs between two runs of the same build (the moment a held key lands).
