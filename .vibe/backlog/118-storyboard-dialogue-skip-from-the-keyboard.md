---
status: todo
depends_on: []
---
# Storyboard dialogue skip from the keyboard

## Description
Ikemen GO's default storyboard keys are `key.skip = s` (start) and `key.cancel = a, b, c, x, y, z, m` (src/resources/defaultStoryboard.ini:2-3 @ 54d4148a). The game turns a controller's start button into the skip (`StoryboardPlayer.Press`, NavPause), but the keyboard has no start key outside a match: Return, Space and Enter are confirm (an attack button, so they cancel the storyboard) and Escape cancels (native/internal/gfx/input.go `navFor`). A keyboard player can therefore never finish a typing line or move to the next dialogue line; the only choice is to cancel the whole storyboard. Seen while checking item 112 in the native game (Scarlet Witch intro, 2026-12-17).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A keyboard player has a start key during a storyboard, as Ikemen GO's keyboard config gives one (its default key for start to be read in Ikemen GO's config), and it skips as `key.skip` says
- [ ] Attack keys still cancel as `key.cancel` says, and the web build behaves the same
