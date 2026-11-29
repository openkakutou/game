---
date: 2026-11-29
status: accepted
---
# The web runs the core's screen flow and paints its draw list on the canvas

**Context:** Item 065 (step 4 of 060). The web had its own HTML screens chained in TypeScript (roster, stage, setup, result overlay, pause menu) while native runs `game.Flow` (title, main menu, modes, select, stage, setup, VS, match, pause, result, continue, victory, options) and draws each screen from the screenpack through `ui` (ADR 025). Roadmap decision 029 rejects HTML for in-game screens.

**Decision:**
- The code that turns a `Flow` into `ui.Layout` calls (formerly `gfx/packscreens.go`, with the screen clock and the active/preview pack choice) moves into `ui`, cgo-free; `gfx` only paints the list. The tick accumulator moves from `gfx` to `game`.
- The core owns one `game.Flow` over the mounted content and answers each frame with one JSON reply (written with the hand-built appender of `snapshot.go`): the screen, the draw list (ops and glyphs), the match state when a match is on, and the cues. The match runs inside the flow (`Flow.Tick`), so the web match plays as native's; the core's separate `StartMatch`/`NextRound`/`CloseMatch` session goes. Screenpack files and portraits are fetched from the core by id, decoded once and kept by the web.
- TypeScript keeps a canvas executor for the four ops, a keyboard/gamepad → menu-input adapter, the match drawing and the HUD. The HTML screens are removed.
- Web differences from native, until their items land: no Quit entry (a tab has no program to quit), no Controls page (item 069), no Video page (window size, fullscreen and vsync mean nothing in a tab), settings kept for the session only (item 069), no lifebar preview on the Appearance page. The Audio volumes apply on the web as on native. In-game text is English, as native.

**Reason:** One flow, one layout, two thin painters: the web and native show the same screens in the same order for the same inputs, and complete-game items are built once (roadmap 045).

**Rejected alternatives:** *A shared host-session package also driving the native loop* — rewrites a working native loop now; revisit with item 069's persistence. *A binary draw list in WASM memory* — optimises an unmeasured cost on screens that are not the hot path, and adds a byte format to keep in step in Go and TypeScript. *Keeping the HTML screens and calling the flow from them* — two looks, against roadmap 029.

Supersedes ADRs 001, 002, 003, the web-screen part of 010, and for the web match: points 1, 7 and 8 of 004 (the TypeScript match session, its constants and its tick accumulator), point 1 of 005 (the `.cmd` is only mounted for the core) and points 2, 3 and 5 of 009 (the HUD now follows the core's snapshot every frame, with its maxima).
