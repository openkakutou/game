---
status: done
depends_on: []
---
# Storyboard skip and cancel by the button pressed

## Description
Ikemen GO checks the button actually pressed against a storyboard's `key.skip` and `key.cancel` lists (`sys.uiRawInput(s.SceneDef.Key.Skip, -1)` and `Key.Cancel`, src/storyboard.go:857-865 @ 54d4148a). The game turns every attack button of a pad or of the keyboard into one confirm press, and `StoryboardPlayer.Press` then asks whether the lists name any attack button (native/internal/game/storyboard.go `Press`). With `key.skip = x` and `key.cancel = a`, pressing x both skips and cancels in the game, where Ikemen GO only skips; with `key.cancel = a`, any attack button cancels. No storyboard of the corpus (~/workspace/ikemen-quick-versus) sets `key.skip` or `key.cancel` (grep, 2026-12-17), so only the defaults apply today. Also, Ikemen GO reads every player's buttons (`-1`, src/system.go:1509-1515), while the game reads the keyboard player's attack keys only. Found by the review of item 118.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A storyboard whose `key.skip` and `key.cancel` name different attack buttons skips or cancels by the button pressed, on a pad and on the keyboard, in both builds
- [ ] Which players' buttons count follows Ikemen GO's `uiRawInput(..., -1)`, cited
