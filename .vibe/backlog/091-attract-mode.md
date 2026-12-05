---
status: in_progress
depends_on: [023, 024, 051]
---
# Attract mode on the title screen

## Description
Roadmap decision `050`: Ikemen GO's demo (`external/script/main.lua:2236` at the reference commit). After the title screen sits idle, a CPU vs CPU match plays (Watch, item 046) and any key brings the title back; the idle delay and on/off come from the screenpack's title screen.

## Acceptance Criteria
- [ ] After the configured idle time a random CPU vs CPU match starts
- [ ] Any key or button returns to the title screen
