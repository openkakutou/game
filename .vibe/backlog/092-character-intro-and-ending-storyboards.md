---
status: todo
depends_on: [023, 024, 051]
---
# Character intro and ending storyboards in Arcade

## Description
Roadmap decision `050`: Arcade plays the player character's intro storyboard before the first match and its ending after the last, as Ikemen GO does. Needs `character` item 095 (storyboard parsing) released; play it in the shared core (roadmap decision `045`), drawn and heard on native and web.

🔒 MUST: storyboards that play in Ikemen GO play here the same way (roadmap decision `038`).

## Acceptance Criteria
- [ ] Arcade shows the intro before the first match and the ending after the final win, skipped when the character has none
- [ ] Scenes, layers, timing, fades and music follow Ikemen GO
- [ ] A key skips the storyboard as Ikemen GO allows
