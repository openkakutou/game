---
status: todo
depends_on: [023, 024, 051]
---
# Time Attack mode

## Description
Roadmap decision `050`: Ikemen GO's time attack (`external/script/main.lua:2602` at the reference commit): an arcade ladder against the clock, the total time shown at the end and kept as a best time per character.

## Acceptance Criteria
- [ ] The run's total time counts as Ikemen GO counts it
- [ ] The result screen shows the time and the best time for the character
- [ ] Best times persist between sessions (native settings folder, browser storage on web)
