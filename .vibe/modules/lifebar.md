# Module: lifebar
**Role:** Fetches and validates the deploy-time lifebar manifest (`public/lifebar-manifest.json`: each entry an `id` folder and the files in it, relative paths only), then fetches each file and mounts it into the game core at `lifebars/<id>/<file>` before the flow starts, so the core's lifebar discovery and selection (the same as native) find them. A failed file is reported and skipped; the game still starts, with the DOM bars when no lifebar is usable. Mirrors `modules/stage.md`.
**Files:** `src/lifebar/manifest.ts`, `src/lifebar/discovery.ts`
**Exports:** `fetchLifebarManifest(options?): Promise<LifebarManifestResult>`, `LifebarManifestEntry`, `FetchLifebarManifestOptions`, `discoverLifebars(entries, deps): Promise<string[]>`, `DiscoverLifebarsDeps` (`fetchBytes`, `mountFiles`)
**Depends on:** `modules/wasm.md`
