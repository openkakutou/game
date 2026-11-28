# Module: stage
**Role:** Fetches and validates the deploy-time stage manifest, then discovers the actual stage list: for each entry, fetches its `.def` file, mounts it into the game core and loads it there for its name — every entry resolves independently into an ok/error result. The stage's sprite sheet and music are mounted at match start, not here. Mirrors `modules/roster.md`'s shape for the character roster.
**Files:** `src/stage/manifest.ts`, `src/stage/discovery.ts`
**Exports:** `fetchStageManifest(options?): Promise<StageManifestResult>`, `StageManifestEntry`, `discoverStages(entries, deps): Promise<DiscoveredStage[]>`, `DiscoveredStage`, `DiscoverStagesDeps` (`fetchBytes`, `mountFiles`, `loadStage`)
**Depends on:** `modules/wasm.md`
