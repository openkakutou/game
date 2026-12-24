---
status: todo
depends_on: []
---
# The animations' `Interpolate Offset` (and Blend, Scale, Angle) are not played

## Description
An action can carry `Interpolate Offset`, `Interpolate Blend`, `Interpolate Scale` or `Interpolate Angle` lines: the property moves smoothly from the frame's value to the next frame's across the frame's ticks (Ikemen GO anim.go:219-244, `interpolate_*`). The air parser reads and drops them (`character/air/parser.go` `isInterpolateDirective`), so the lifebar library and the game draw the frames at their written values.

Seen on the default lifebar's FIGHT call (actions 520 to 523 of fight.def: a white quarter of the sprite flies in from (-640,-640) over 10 ticks, the letters hold 32 ticks, then fly out over 10): in the game the first 10 ticks are drawn off screen and the last 10 ticks hold the letters in place, so the call shows whole 8 ticks later and leaves 8 ticks later than in Ikemen GO. Recorded match, Dark Phoenix on JB_Jungle, same picture on both sides at every other tick of the call: Ikemen GO shows the white pieces from tick 187 and the letters whole at 195; the game shows them whole at 194 and never shows the pieces (shares of same pixels 0.99 at 184-186, 0.98 to 0.69 at 187-194, 0.99 at 195; the exit at 227-235 the same). The two films of Dark Phoenix and Kira have 28 and 25 ticks of this cause. The round call and the KO letters of other lifebars are likely to use it too. The start and the end ticks of the calls are right (the game's timing equals the real program's: the round call differs only at its first and last tick).

Needs: the air model to keep the directives (character), the lifebar view to apply them to the frame's offset, scale, angle and blend (lifebar), the game's draw of the fighters' and explods' animations if their actions use them (a real character's .air does).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] `air.Frame` carries the interpolation each directive asks for
- [ ] The default lifebar's FIGHT call shows the white pieces at tick 187 and the letters whole at 195 in the Dark Phoenix film, the film's ticks 189-194 and 228-235 the same picture in both programs
