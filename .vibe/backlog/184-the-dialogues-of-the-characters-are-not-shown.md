---
status: todo
depends_on: []
---
# The dialogues of the characters are not shown

## Description
The engine plays a character's `Dialogue` (Ikemen GO) and holds the round meanwhile, but the game draws nothing: it only holds the round call (`native/internal/game/roundcalls.go`, `dialogueActive`). Seen with a Tag side of `kfm` then `kfm_zss` against `kfm`: `kfm_zss` says three lines, and the player sees "ROUND 1" alone for 17 seconds.

Recorded on Ikemen GO v1.0.0 (engine `testdata/differential/kfm-tag-dialogue`): the fight starts at tick 1030 there too when no button is pressed, at 208 without the dialogue. b, c, x, y, z and start end it at once, a skips a line.

No character of the collection read so far has the word `dialogue` in its states; only our own Kung Fu Man ZSS. The dialogue of a match's end is engine item 131.
🔒 MUST: Ikemen GO v1.0.0 is the reference (roadmap decision 056): `[Dialogue Info]` of the motif, `motif.go` (`MotifDialogue`).

## Acceptance Criteria
- [ ] The lines, the portraits and the names are shown as v1.0.0 shows them, natively and on the web, with the defaults of a screenpack that has no `[Dialogue Info]`
- [ ] The buttons end or skip it as the engine already does, a pad and the touch buttons included
- [ ] A picture beside Ikemen GO
