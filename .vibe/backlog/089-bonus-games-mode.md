---
status: in_progress
depends_on: [023, 024, 051]
---
# Bonus games

## Description
Roadmap decision `050`: Ikemen GO's bonus games (`external/script/main.lua:2217` at the reference commit): characters marked as bonus content are listed as games of their own and played alone. Without `select.def` (decision `029`), the bonus mark comes from the content's `openkakutou.json` sidecar or a mode file; decide which in this item's framing.

## Acceptance Criteria
- [ ] A bonus character is listed on a bonus games menu, not on the normal roster
- [ ] Choosing it starts its game with Ikemen GO's rules for bonus matches
