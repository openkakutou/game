# Visual regression fixtures

Real, committed fixture data served by a dedicated Vite config
(`vite.visual.config.ts`'s `publicDir`) to the app's own, otherwise-unmodified
`index.html`/`src/main.ts` entry point during `npm run test:visual` (backlog
item 011). See `.vibe/decisions/008-visual-regression-fixture-serving-strategy.md`
for why this app needs its own fixture-serving strategy, distinct from
sibling apps' upload-driven approach.

## `roster-manifest.json` / `stage-manifest.json`

Fixture manifests in the same shape `src/roster/manifest.ts`/
`src/stage/manifest.ts` validate — deliberately never copies of the real,
deploy-specific (currently empty) `public/roster-manifest.json`/
`stage-manifest.json`.

## `character/`

Two fixture characters (`fighter-a.def` / `fighter-b.def`, distinct names so
the character select baseline shows a roster of two) sharing one minimal `.air`/`.cns`/`.sff`/`.cmd` fixture set copied
from this repo's own `src/wasm/testdata/` — the same fixture bytes the real
game core loads for these screens, except that `fighter.air` adds a standing
action 0 so the match draws the fighters (a character without it draws a placeholder). `portrait-a.png`/`portrait-b.png` are
small real PNGs (not placeholders/broken-image references); the game core draws the portraits from the character's own sprite file, which these fixtures do not have, so the select screen shows them as missing.

## `stage/`

One fixture stage (`training-room.def`, a minimal real `.def` with just
`[Info]`/`[BGDef]` — sufficient to start the flow: it names no sprite sheet) plus its own real
portrait PNG.

## `wasm/`

**Not committed** (gitignored, mirroring `public/wasm/`). Prepared fresh
before each `test:visual` run by `scripts/prepare-visual-fixtures.mjs`,
which copies the already-built game core (`core.wasm` and
`core-wasm_exec.js`) from `public/wasm/` — run `npm run wasm:core` first if
they are not already present.

## Regenerating

Hand-edit the `.def`/JSON files directly for small changes. To replace
`fighter.air`/`fighter.cns`/`fighter.sff`/`fighter.cmd` or the portrait PNGs,
copy from `src/wasm/testdata/` or regenerate small real PNGs — never
fabricate bytes for a format the game core actually parses.

## `stage/`

The fixture stage has a sprite sheet (`stage0.sff`) and layers (a sky, a
parallax cloud, an animated torch), as a real stage has: the match baselines
then show them, and a stage whose sprites miss on the page (the decoding worker
handing them over wrongly) cannot pass unseen.
