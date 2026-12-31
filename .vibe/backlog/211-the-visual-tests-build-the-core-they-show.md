---
status: todo
---
# The Visual Tests Build the Core They Show

## Description
`npx playwright test` serves the WASM modules it finds in `public/wasm/`, whatever their age (`prepare-visual-fixtures` copies them; `playwright.config.ts` only says in a comment that `npm run wasm:core` must have run). On 2026-12-31 the frame check, which did the same, measured a core older than the page for a whole day: it now builds them. In CI a job of its own builds the core, so building again there would be wasted.

## Acceptance Criteria
- [ ] The ordinary visual run, started on a machine whose modules are older than their sources, builds them or stops and says so
- [ ] The build is not made twice in CI

## Notes
None.
