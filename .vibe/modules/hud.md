# Module: hud
**Role:** The in-match HUD: each player's lifebar and power bar and the round display (round number, round wins, best-of). Built once as plain DOM (`createHud({ bestOf })`, each bar a `role="progressbar"` with its real range and an `aria-valuetext`) and mutated in place by `update(snapshot)` every frame. It draws the core's validated snapshot as it is, turning health and power into bar percentages of each fighter's own `lifeMax`/`powerMax`. A round-number or win-count change fires one `aria-live` announcement; labels re-translate in place on a locale switch; `dispose()` releases that subscription. `setBarsHidden(hidden)` hides only the bars while the core's lifebar is drawn; the announcement keeps working.
**Files:** `src/hud/hud-renderer.ts`
**Exports:** `createHud(options): Hud`, `Hud` (`element`, `update(snapshot)`, `dispose()`), `HudOptions`
**Depends on:** `modules/i18n.md` (`t`, `onLocaleChange`), `modules/wasm.md` (`MatchSnapshot`, type only)
