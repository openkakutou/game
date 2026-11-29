---
status: todo
---
# Web comments that describe what is gone

## Description
Found by the audit of 2026-11-21 (medium). Several `src/` headers state things the code contradicts:
- `src/main.ts:281-286` (`showMatchSetup`) and `src/setup/setup-screen.ts:2-4`: the HUD and player input "aren't wired in yet" / "(not yet built)"; both are built and wired by `renderMatch`.
- `src/result/result-screen.ts:23`: "e.g. call `resetRound`"; no such function exists, the callback is wired to `nextRound`.
- `src/types/web-ui-kit.d.ts:1-5`: "installed package (v0.5.0)", while `package.json` pins `^0.23.1`.

## Acceptance Criteria
- [ ] Each comment says what the code does today, or is removed
- [ ] `web-ui-kit.d.ts` is deleted if the installed kit now ships its types

## Notes
- 2026-11-29: the `animation-resolution.ts` bullet is gone with the file (game ADR 036, the core sends each fighter's frame); `tick-scheduling.ts` no longer exists either.
