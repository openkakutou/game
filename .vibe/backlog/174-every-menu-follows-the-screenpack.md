---
status: todo
---
# Every menu follows the screenpack's `order` and `hidden`

## Description
The format gives the two lists to every menu; the game reads the team menu's and the title's (item 173). Still in the game's own order: the pause menu (its documented example orders it: `["continue", "moveList", "restart"]`), the options, the results (`rematch`, `back`), the continue screen (`yes`, `no`) and the bonus games and replays lists, which the title's menu part draws.
Also seen: `docs/format.md` of `screenpack` does not name the title's `replays` entry, which can be hidden and ordered like the others.

## Acceptance Criteria
- [ ] The pause, options, results and continue menus follow both lists, by the ids `docs/format.md` gives them (to write there for the pause and options entries)
- [ ] An entry needed to leave a screen (`back`, `continue` on pause) cannot be hidden
- [ ] Native and web
