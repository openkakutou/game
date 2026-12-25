---
status: done
---
# The title's menu follows the screenpack's `order` and `hidden`

## Description
`docs/format.md` of `screenpack` gives every menu an `order` and a `hidden` list of entry ids. The game read them for the team menu only: a title with `"hidden": ["arcade", "survival"]` still showed them (`screenpack-editor` item 012).

## Acceptance Criteria
- [x] The title's menu shows the entries of `order` first, then the others in the game's order, without those of `hidden`; its ids are the modes' (`arcade`, `versus`...), `replays`, `options` and `exit`
- [x] An unknown id changes nothing; a menu that hides everything hides nothing (the title is the only way to a match)
- [x] The cursor stays on its entry when another screenpack is chosen, and comes back on the mode that was left
- [x] Native and web

## Notes
- A hidden Watch mode still plays the title's demo.
- The other menus: item 174.
