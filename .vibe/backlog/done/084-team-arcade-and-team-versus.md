---
status: done
depends_on: [083]
---
# Team Arcade and Team Versus modes

## Description
Roadmap decision `050`: Ikemen GO's team arcade and team versus (`external/script/main.lua:2161`, `:2673` at the reference commit) as mode definitions (decision `030`), reusing Arcade (item 044) and Versus (item 033) with team selection (item 083).

## Acceptance Criteria
- [x] Both modes appear on the main menu from their mode files
- [x] Team Arcade runs a ladder of team matches with Ikemen GO's rules for the CPU team's size and mode
- [x] Team Versus runs a two-player team match in each of the five team modes (four: Ratio is out, roadmap decision 052)
