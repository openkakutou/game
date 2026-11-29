# Module: stage
**Role:** Fetches and validates the deploy-time stage manifest, then discovers the stage list: for each entry, fetches its `.def`, mounts it into the game core, loads it there for its name, and mounts the sprite sheet it names (resolved beside the `.def` by `resolveStageAssetPath`), since the core's match reads it from the core's file system — every entry resolves independently into an ok/error result. Mirrors `modules/roster.md`.
**Files:** `src/stage/manifest.ts`, `src/stage/discovery.ts`
**Exports:** `fetchStageManifest(options?): Promise<StageManifestResult>`, `StageManifestEntry`, `FetchStageManifestOptions`, `resolveStageAssetPath(stageDefPath, fileName): string`, `discoverStages(entries, deps): Promise<DiscoveredStage[]>`, `DiscoveredStage`, `DiscoverStagesDeps` (`fetchBytes`, `mountFiles`, `loadStage`)
**Depends on:** `modules/wasm.md`
