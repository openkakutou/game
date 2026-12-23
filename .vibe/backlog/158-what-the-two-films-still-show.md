---
status: in_progress
---
# What the two films still show

## Description
Kira and Dark Phoenix against Kung Fu Man, v0.63.0 beside Ikemen GO:
1. **The lifebar's [Action] messages** ("First attack", "Counter hit", "Just defended", "Danger") are not drawn. In Ikemen GO data/action.zss runs in state -4 and calls the `lifebarAction` controller (bytecode.go:13040-13070). Needed: the engine reports each message (side, text or sprite, what it refreshes); the lifebar library, which reads `[Action]`, composes the sliding boxes from a list of messages by side.
2. **"Round 1" where Ikemen GO says "Get ready"** (Kira tick 210, Dark Phoenix tick 150): not looked into; the film runs with `-rounds 1`.
3. **The portrait** keeps the palette of the select screen; Ikemen GO redraws it with the last RemapPal (fightscreen.go:1924-1927). `SheetPalettes.Drawn` and `ResolveSpriteRemapped` give the picture; the lifebar's face op needs the palette in its key, native and web.
4. **Kung Fu Man gets up later** (Kira, tick 750).
5. **Kira's grab, tick 920:** Kung Fu Man is behind her hand here, before it in Ikemen GO.
6. "Fight!" at tick 210 of Dark Phoenix is drawn at another moment of its animation.
7. A lifebar's bars are over Kira where they are behind her in Ikemen GO (tick 810).
The sparks and the dust are OpenKakutou's own pictures: not a difference to correct.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The two films show the same messages, round call, portrait and drawing order in both programs
- [ ] Each point left different has its cause written
