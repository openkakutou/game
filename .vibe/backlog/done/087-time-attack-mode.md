---
status: done
depends_on: [023, 024, 051]
---
# Time Attack mode

## Description
Roadmap decision `050`: Ikemen GO's time attack (`external/script/main.lua:2602` at the reference commit): an arcade ladder against the clock, the total time shown at the end and kept as a best time per character.

## Acceptance Criteria
- [x] The run's total time counts as Ikemen GO counts it
- [x] The result screen shows the time and the best time for the character
- [x] Best times persist between sessions (native settings folder, browser storage on web)

## Done
Shipped as `rules.recordTime` and the built-in Time Attack mode (ADR 039, `docs/modes.md`). Best times are kept in `save/records.json` natively (a save beside `config/`, as Ikemen GO keeps `save/stats.json`) and in `localStorage` on the web. Not done: Ikemen GO's ranking table and name entry (hiscore screen), and the AI ramp (item 110).
