---
status: in_progress
depends_on: []
---
# The lifebar is composed by its library

## Description
lifebar v0.12.0 has the game's composer as its package `view` (its decision 006), used by the lifebar viewer and editor: the same 183,523 operations on 17 lifebars. The game still has its own copy (`native/internal/lifebarview`, the lifebar part of `bmfont`): two to keep alike by hand. The game keeps what depends on the match (`collect`, the announcer's pacing, the combo's slide, the winners' names, `LoadFace`), fills a `view.State`, draws with `view.Draw`, and sends the web `List.AppendJSON`. `bmfont` stays for the storyboards' TrueType texts.
The library also draws the guard, stun and red life bars, which the game does not: they come with the engine's values, compared with the real program.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] `lifebarview` is gone; the captures of the lifebar are unchanged in both builds
- [ ] The guard, stun and red life bars show for a character that uses them, next to a capture of the real program

## What is left (2026-12-25)
The library paces the calls of a round too (lifebar v0.26.0, decision 203): the game keeps no rule of `fight.def` for them, only the match's clock, how the round was won and the names. `lifebarview` is gone; its captures before and after were not compared again here. The second criterion stays open: the red life bar is given (`RedLife`), the guard and stun bars are not, and none was compared with a capture of the real program.
