---
date: 2026-11-30
status: accepted
---
# The web fetches the files the core's loader probes

**Context:** Backlog item 054. The web plays through `core.wasm`, whose files are only those the page mounts; a static host cannot list a folder, and the roster manifest names only a character's `.def`, `.air`, `.sff`, `.cns`, `.snd` and `.cmd`. A character whose states live in `stN`, `.zss` files or a `stcommon` from `common/` was incomplete on the web.

**Decision:** The core answers `missingFiles(def)`: it runs the match's own character loader (the `game.DefaultLoader` the match builds, with `common/` as search folder) over a wrapper of its file system that records every exact path the loader looked for and did not find; a missing folder on the way to a missing state file (`st7 = AI/Default_AI.cns` with no `AI/` file mounted yet) is lent to the loader as an empty folder for another pass, so the full file path is what gets listed, and a path the loader resolved under another case is not listed. Roster discovery fetches those paths, mounts the ones the server has, remembers the others as absent, and asks again until no new path comes back (4 rounds at most). The repo's `common/` is copied into the web build's `common/` folder, and the dev and preview servers answer a missing path with a 404 (`appType: "mpa"`) so that a probe never mounts `index.html`.

**Reason:** The search order (character folder, then `common/`, the `<entry>.zss` fallback, Ikemen GO's rules) stays written once, in the engine loader the match runs, so the web loads exactly what native loads; it needs no manifest change and keeps working once item 068 generates the manifests. Same pattern as stage discovery, where the core names the sprite file to fetch.

**Rejected alternatives:** listing every state file in the roster manifest (a hand-written second source of truth that fails silently when wrong); re-implementing the search in TypeScript (the same rule in two languages with nothing keeping them aligned). Known limit: a `.def` spelling a file not yet mounted with a different case than the hosted file finds it on native, not on the web (a static host cannot list a folder).
