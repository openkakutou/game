---
date: 2026-12-04
status: accepted
---
# The lifebar is a draw list the core builds for both builds
**Context:** Backlog item 061: the web build had to show the same MUGEN / Ikemen GO lifebar as the native build, which drew it straight with OpenGL from its own layout code.
**Decision:** The cgo-free package `native/internal/lifebarview` builds the lifebar as a flat list of ops (sheet sprite, face, font glyph, built-in text, clip, no clip) from the flow, meters stepped once per tick. Native paints that list; the core sends the same list in every frame reply, with `lifebarFace` and `lifebarGlyph` for the pixels, and the web paints it on the canvas. The web's DOM bars are hidden while a lifebar is drawn; their round announcement for screen readers stays. Lifebar files reach the web through a deploy-time `lifebar-manifest.json`, like the roster and stage manifests. This drops "no lifebar preview on the Appearance page" from ADR 034's web differences: the web draws the sample too.
**Reason:** ADR 034 already makes the core own all game logic and leaves the hosts to paint; a list of ops keeps the layout, variants, clips and meter easing in one place, so the two builds cannot drift, and native output stayed pixel-identical.
**Rejected alternatives:** Re-implementing the lifebar layout in TypeScript (a second copy of Ikemen GO's rules to keep in step); rendering the lifebar to an RGBA image in Go and sending it each frame (a full-screen copy per frame through the WASM boundary).
