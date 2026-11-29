# Module: roster
**Role:** Fetches and validates the deploy-time roster manifest, then discovers the actual roster: for each entry, fetches its character files, mounts them into the game core and asks the core for the character's name — every entry resolves independently into an ok/error result, and the match later reads the very files discovery mounted. `fetchCharacterFiles()` returns an entry's `.def`/`.air`/`.sff`/`.cns` (a failed fetch rejects) plus its `.snd` and `.cmd` when listed, those two degrading to absent on a failed fetch (backlog item 013).
**Files:** `src/roster/manifest.ts`, `src/roster/discovery.ts`
**Exports:** `fetchRosterManifest(options?): Promise<RosterManifestResult>`, `RosterManifestEntry`, `fetchCharacterFiles(entry, fetchBytes): Promise<CoreFile[]>`, `discoverRoster(entries, deps): Promise<DiscoveredCharacter[]>`, `DiscoveredCharacter`, `DiscoverRosterDeps` (`fetchBytes`, `mountFiles`, `characterName`)
**Depends on:** `modules/wasm.md`
