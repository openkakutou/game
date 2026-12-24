---
status: todo
depends_on: []
---
# The round's fade-in from black is not drawn

## Description
Ikemen GO fades the fight screen in from black over the first ticks of a match (the lifebar's `[Round]` `fadein.*` keys, fightscreen.go:3546 `readLbFade("fadein.")`, stepped at 3576, drawn at 4295-4298). Dark Phoenix's film (JB_Jungle, default lifebar): at tick 10 the real picture is dark and the game's is at full brightness; ticks 1 to 29 never show the same picture (ps/films8/phoenix/open.png, top row). The game draws no fade at the start of a round.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The lifebar library reads `fadein.*` (time, colour) and the game draws the fade over the first ticks
- [ ] Ticks 1 to 29 of the Dark Phoenix film show the same picture in both programs
