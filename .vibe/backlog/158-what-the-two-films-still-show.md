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

Two films of a round that ends by KO (Kung Fu Man, KO at tick 260), lifebar v0.26.0 (2026-12-25), against the same pictures of the real program:
- **WINNER!, the winner's name, PERFECT!!, the K.O. and its fade, the win icon and the side messages (FIRST ATTACK, PERFECT, DANGER) are the same pictures at the same ticks**: 492 of 511 ticks of one film and 138 of 156 of the other have 95 % or more of their pixels within 8 of 255, all the others in the slow motion.
- **What is left: the camera's height during the slow motion** (ticks 268 to 311), 0.75 off at most: `Match.HoldFrame` follows the last position where Ikemen GO follows the one between two ticks (`char.go:13004-13016`).

Two films of a time over: TIME UP!, DRAW GAME! and, in the next round, FINAL ROUND are the same pictures at the same ticks; the poses, and with them the start of the next round, are a tick late (the engine's clock, decision 203). In the one won with 9 % of life left, the side message "CLUTCH" is not drawn: the trigger `winClutch` is always false in the engine (`evaluator/triggers.go:133`), as are `winSpecial` and `winHyper`.

Settled on 2026-12-27 (engine decision 064), beside Ikemen GO v1.0.0:
- **Dark Phoenix's flames and the end of her fight** (it left the real one at tick 788): Ikemen GO draws one random number as the stage's music starts, each round (`music.go:415-417`), and JB Jungle has a music. The game draws it too (`music_draw.go`); her fight is now the real program's on the 1205 ticks to the KO. The differential run did not know either that Ikemen GO's own fightfx lacks some F animations (`LimitCommonAnims`), which the match on screen did.
- **CLUTCH** is shown: `winClutch`, `winSpecial` and `winHyper` are in the engine, with the lifebar's `clutch.threshold`.
- **COUNTER HIT** comes back on a second counter.
- **Her flames**: the ones left wrong once the numbers agreed were those with `vfacing = -1`, which the game drew upright.

Left on 2026-12-27, all measured or read beside Ikemen GO v1.0.0:
- the camera's height in the KO slow motion and the poses a tick late after a time over (above); the next round, its FIGHT! included, is that tick late too;
- the timer's last ten seconds pulse one tick ahead (they were two); cause not proved;
- `palcolor`, `palhue`, `palinvertall` and `ignorehitpause = 0` of an AfterImage, and the `dir` of a shake, are not applied;
- a stage with several musics, or one for the last round, low life or the victory, draws more random numbers there than here.
- settled later that day (engine v2.113.0): the end of the time is decided in its own tick, so the poses and the next round are no longer a tick late (`Match.roundIntro` is gone).
