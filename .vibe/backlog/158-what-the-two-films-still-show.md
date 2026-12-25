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

## What is left (2026-12-25, engine v2.108.0)
The fighters, the camera, the timer, the combos and the wins of both films are the real program's on every recorded tick (999 of Kira's, 644 of Dark Phoenix's). The pictures that still differ, and why:
- **Dark Phoenix, ticks 449-468 and 549-585:** her flames (Explod of action 1280, `helper.cns:7029`) fly elsewhere. Their `facing`, `vfacing`, `random` and `vel` all draw at random; Ikemen GO evaluates them in the order facing, vfacing, pos, random, velocity, scale (`compiler_functions.go:872-921`), the engine draws `random` last (`statemachine/explod.go:44`). To correct in the engine.
- **Dark Phoenix, ticks 512, 536, 538, 541:** the grass in front, sampled at another fraction of a pixel; just under the 95 % the measure asks.
- The sparks and the dust are OpenKakutou's own pictures.

Two films of a round that ends by KO (Kung Fu Man, KO at tick 260) show, besides:
- **The WINNER! banner comes 60 ticks late and stays 60 too long:** Ikemen GO plays the `bg` and `top` layers of the win call from the moment it waits (`handleRoundOutro`, `fightscreen.go:3938-3943`), the lifebar library from the moment the text shows (`view/elements.go:313-319`): `view.Shown` needs the layers' own time.
- **PERFECT!! is not drawn** (`p1.perfect.*` and the other win types of `[Round]`, `fightscreen.go:3526-3545`, 4262-4284): the lifebar library does not read them.
- **K.O. does not fade in:** the `Interpolate Blend` and `Scale` of its action are drawn since lifebar v0.25.0 (item 171); the film was not compared again.
- **The camera's height during the slow motion**, 0.75 off at most: `Match.HoldFrame` follows the last position where Ikemen GO follows the one between two ticks (`char.go:13004-13016`).
