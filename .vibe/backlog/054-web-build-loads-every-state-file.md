---
status: todo
depends_on: [060]
---
# Web Build Loads Every State File

## Description
The native game loads every state file of a character the way Ikemen GO does (item 053): `st`, `stN`, `stcommon`, `.cns` and `.zss`. Since items 064 and 067 the web runs the same loader inside `core.wasm` (`native/internal/core/core.go`, `game.DefaultLoader`), but it only mounts what it fetches: `fetchCharacterFiles` (`src/roster/discovery.ts`) fetches the `.def`, `.air`, `.sff`, `.cns`, `.snd` and `.cmd` named by the roster manifest, never the other state files nor `stcommon`/`common/`. A character whose moves live in `st1.cns` or a `.zss` file therefore plays on native but not on the web.

Fetch and mount every file the core's loader asks for (the `.def`'s state files, `stcommon`, the `common/` folder), from the manifest item 068 will generate.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO characters load as in Ikemen GO (roadmap decision `038`).

## Acceptance Criteria
- [ ] The `character` WASM returns every state file of the `.def`, `.zss` included
- [ ] The app fetches `stcommon` from the character folder, then from a deployed `common/` folder
- [ ] The engine `newMatch` request carries `scripts` (engine `docs/wasm.md`), and the `engine.wasm` in use has that field
- [ ] A `.cns` Kung Fu Man and a `.zss` Kung Fu Man start a match in the web build, checked in the browser

## Notes
Gap found by item 053 (2026-11-18). Needs a roster manifest field and a `common/` deploy folder.

- 2026-11-28: description updated after items 064/067 removed `engine-bridge.ts`; the gap is now in what the web fetches and mounts, not in the loader.
