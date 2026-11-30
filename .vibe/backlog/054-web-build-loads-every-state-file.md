---
status: in_progress
depends_on: [060]
---
# Web Build Loads Every State File

## Description
The native game loads every state file of a character the way Ikemen GO does (item 053): `st`, `stN`, `stcommon`, `.cns` and `.zss`. Since items 064 and 067 the web runs the same loader inside `core.wasm` (`native/internal/core/core.go`, `game.DefaultLoader`), but it only mounts what it fetches: `fetchCharacterFiles` (`src/roster/discovery.ts`) fetches the `.def`, `.air`, `.sff`, `.cns`, `.snd` and `.cmd` named by the roster manifest, never the other state files nor `stcommon`/`common/`. A character whose moves live in `st1.cns` or a `.zss` file therefore plays on native but not on the web.

Fetch and mount every file the core's loader asks for (the `.def`'s state files, `stcommon`, the `common/` folder), from the manifest item 068 will generate.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO characters load as in Ikemen GO (roadmap decision `038`).

## Acceptance Criteria
- [x] The `character` WASM returns every state file of the `.def`, `.zss` included — read as: the game core (`core.wasm`, the only WASM the web loads since items 064/067) lists every state file its loader looks for (`missingFiles`)
- [x] The app fetches `stcommon` from the character folder, then from a deployed `common/` folder
- [x] The engine `newMatch` request carries `scripts` (engine `docs/wasm.md`), and the `engine.wasm` in use has that field — obsolete: the web no longer uses `engine.wasm`; the core links the engine natively and loads `.zss` scripts itself
- [x] A `.cns` Kung Fu Man and a `.zss` Kung Fu Man start a match in the web build, checked in the browser

## Notes
Gap found by item 053 (2026-11-18). Needs a roster manifest field and a `common/` deploy folder.

- 2026-11-28: description updated after items 064/067 removed `engine-bridge.ts`; the gap is now in what the web fetches and mounts, not in the loader.
- 2026-11-30: done without a manifest field: the core lists the files its loader probes and discovery fetches them (game decision 037); `common/` is copied into the web build. Checked in Chromium with Ikemen GO's kfm and kfmZ and the corpus character Aino (`st7 = AI/Default_AI.cns`).
