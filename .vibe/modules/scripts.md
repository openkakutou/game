# Module: scripts
**Role:** Dev-tooling scripts outside the app bundle. `build-core-wasm.sh` (run by `npm run wasm:core`) builds the game core `core.wasm` and its `core-wasm_exec.js` from `native/` into `public/wasm/`. `prepare-visual-fixtures.mjs` (backlog item 011) copies those two files into `tests/visual/fixtures/wasm/`, the dedicated `publicDir` the visual regression suite's own Vite config serves from — clearing any stale copy first and failing fast with a named error if a source file is missing.
**Files:** `scripts/build-core-wasm.sh`, `scripts/prepare-visual-fixtures.mjs`
**Exports:** `prepareVisualFixtures(options): Promise<string[]>`, `main(overrides): Promise<number>`, `PrepareVisualFixturesError`, `EXIT_CODES` (from `prepare-visual-fixtures.mjs`)
**Depends on:** (none)
