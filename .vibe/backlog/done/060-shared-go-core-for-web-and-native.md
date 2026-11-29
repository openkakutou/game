---
status: done
depends_on: [062, 063, 064, 065, 066, 067]
---
# One Go core shared by the web and native builds

## Description
Roadmap decision `045`. Match flow, CPU opponent, camera, pause, roster/discovery rules, lifebar layout and audio logic exist today in both `src/` (TypeScript) and `native/internal/` (Go). Move everything that does not depend on the platform into one Go package tree in this repo, imported by the native build and compiled to WASM for the web build (like the mode loader of decision `030`). Each build keeps only its adapters: drawing, input devices, audio output, file access and storage.

Prioritized by roadmap decision `048`: no complete-game item (031+) starts before this one is done.

🔒 MUST: no behavior change — the native and web builds play the same match frame for frame before and after (differential tests, engine 036 / game 051, where available).

Split into steps 062 (core without files or drawing), 063 (core WebAssembly build), 064 (web match through the core), 067 (web drawing data through the core), 065 (web screens through the core flow), 066 (equivalence test and docs). This item is done when they are.

## Acceptance Criteria
- [x] One Go implementation of match flow, CPU, camera, pause, roster rules, lifebar layout (via the `lifebar` library once released, roadmap `026`) and audio logic; the TypeScript copies are removed
- [x] The web build runs that core through WASM; native imports it directly
- [x] A test replays the same scripted match through both builds' core entry points and gets identical state
- [x] `CLAUDE.md` and docs describe the core/adapters split

## Progress
- 2026-11-29: closed. Steps 062-067 done; the last TypeScript copy of a match rule, the animation frame resolver, moved into the core (`game.CurrentFrame`, `Match.AnimFrame`, decision 036): native draws and the snapshot sends the same frame, picked as the engine (and Ikemen GO) picks it. Rules the web still writes on its own, or does not draw yet, are tracked as their own items: stage file paths (097), match effects (098, 024), frame offsets and stage tiling (095), fighter space (075), sound cues (077), the lifebar on the web (061), default bindings (101), left stick (099), menu music (100), frame flips and blank frames on native (102).
