---
status: done
depends_on: []
---
# What the filmed match of Kira shows

## Description
Kira against Kung Fu Man, same keys, filmed tick by tick in both programs on 2026-12-23 (v0.62.0; the engine's states of the two fighters are Ikemen GO's on every tick, so what differs is the drawing or what the state dump does not hold):
1. **A thrown fighter is drawn with the thrower's sprites** (tick 920 on: a giant Kira in place of Kung Fu Man). Ikemen GO takes the animation of the thrower and the sprites of the fighter itself: `changeAnim2` calls `changeAnimEx(animNo, animPlayerNo, c.playerNo, ...)` (char.go:5074-5081 @ 54d4148a). The game takes both from `anim.Owner` (matchview/fighters.go, SheetOf(anim.Owner)), its size, axis and palette with it, for ghosts and shadows too. Every throw with a ChangeAnim2 is concerned.
2. **The image shown is one tick off:** Kira's arm (tick 330) shows the next element one tick early; Kung Fu Man gets up (state 5120, tick 750) one tick late. Ikemen GO draws the element as it was before the tick's step.
3. **Kira's gauge** (bottom left): the full white bars of its charges are not drawn, the coloured one is.
4. **The lifebar's action messages** ("First attack", "Counter hit": the `[Action]` section) are not drawn; the round call shows "Round 1" where Ikemen GO shows "Get ready" at tick 210.
5. **A helper's `Trans` is never drawn** (seen on Dark Phoenix's film: dark halos around her fire feathers, state 22101): matchview/draw.go gives a helper its tint and remap, not its trans. 310 of the collection's 470 folders have a Trans in a helper's state.
6. The film's replay does not hold player 2's palette (Ikemen GO is run with `-p2.color 2`).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The same film shows the thrown fighter with its own sprites and each element on Ikemen GO's tick
- [x] Points 3 and 4 are explained, and fixed or given their own item

## Result (2026-12-23)
v0.63.0, filmed again (films in ~/.cache/kakutou-fidelity/films, `refilm.sh`): the thrown fighter, the elements, the helpers' trans and the gauge are those of Ikemen GO (the gauge was an engine fault, v2.99.1). The [Action] messages and what is left of the two films are item 158.
