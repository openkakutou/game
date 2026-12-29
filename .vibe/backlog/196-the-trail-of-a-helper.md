---
status: todo
depends_on: []
---
# The trail of a helper

## Description
Ikemen GO gives every char its own `AfterImage`, a helper as well (`c.aimg`, v1.0.0, `char.go:12999-13007`). Here `game.Match.AfterImages` has one trail per player slot. Until 0.82.0 a helper's `AfterImage` put the trail on its player; since then the engine leaves it out (`handOnEvents`, `helper.go`) and the helper has none. An explod with `syncid` copies the trail of its char too (`char.go:2030-2052`).

## Acceptance Criteria
- [ ] A helper's trail is drawn on the helper, in both builds, compared with Ikemen GO v1.0.0 in a film of one of our characters
