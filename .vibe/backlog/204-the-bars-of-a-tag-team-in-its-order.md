---
status: todo
depends_on: []
---
# The bars of a Tag team in its order

## Description
Found by reading, in the review of item 203 (2026-12-30). When a Tag team changes its order (`TagIn` and `TagOut` with `memberno`), Ikemen GO v1.0.0 gives each fighter the bars of its new place (`teamOrder`, fightscreen.go:5445). The game keeps a fighter on the bars of its slot, drawn (`lifebarhud`) and heard (`LevelSounds`), though the engine follows the order (`ChangeTagOrder`, engine `tag.go`).

Not seen in a match yet: a character that does it has to be found or made first.

## Acceptance Criteria
- [ ] After a change of order, each fighter's bars are at the place Ikemen GO v1.0.0 gives them, in a match recorded there
