---
status: done
depends_on: []
---
# The animations' `Interpolate Offset` (and Blend, Scale, Angle) are not played

## Description
An action can carry `Interpolate Offset`, `Interpolate Blend`, `Interpolate Scale` or `Interpolate Angle` lines: the property moves smoothly from the frame's value to the next frame's across the frame's ticks (Ikemen GO anim.go:219-244, `interpolate_*`). The air parser reads and drops them (`character/air/parser.go` `isInterpolateDirective`), so the lifebar library and the game draw the frames at their written values.

Seen on the default lifebar's FIGHT call (actions 520 to 523 of fight.def: a white quarter of the sprite flies in from (-640,-640) over 10 ticks, the letters hold 32 ticks, then fly out over 10): in the game the first 10 ticks are drawn off screen and the last 10 ticks hold the letters in place, so the call shows whole 8 ticks later and leaves 8 ticks later than in Ikemen GO. Recorded match, Dark Phoenix on JB_Jungle, same picture on both sides at every other tick of the call: Ikemen GO shows the white pieces from tick 187 and the letters whole at 195; the game shows them whole at 194 and never shows the pieces (shares of same pixels 0.99 at 184-186, 0.98 to 0.69 at 187-194, 0.99 at 195; the exit at 227-235 the same). The two films of Dark Phoenix and Kira have 28 and 25 ticks of this cause. The round call and the KO letters of other lifebars are likely to use it too. The start and the end ticks of the calls are right (the game's timing equals the real program's: the round call differs only at its first and last tick).

What Ikemen GO does (anim.go:397-404 parse, 855-920 `UpdateInterpolation`, 1078 and 1214 draw):
- A directive line `Interpolate Offset|Scale|Angle|Blend` records the index of the frame that FOLLOWS it (`len(frames)` at that point). It is a property of the action, with no values of its own.
- Each tick, for the frame being shown (index d), the target frame n is d+1, or `loopstart` after the last. When n is in the directive's list, the property moves from frame d's value to frame n's by `progress = curelemtime / frame d's Time` (ticks spent in the frame over its length; 0 or no progress when the frame has no time):
  - Offset: `interpolate_offset = (Xoffset_n - Xoffset_d, Yoffset_n - Yoffset_d) * progress`, added to the frame's offset when drawn (the sprite is placed at `Xoffset_d + interpolate_offset_x`).
  - Scale: `scale += (Xscale_n - Xscale_d, Yscale_n - Yscale_d) * progress`.
  - Angle: `angle += (Angle_n - Angle_d) * progress`.
  - Blend: only when the animation has a blend (`curtrans != TransNone`): src and dst alphas `+= (alpha_n - alpha_d) * progress`.
- In `fight.def` action 520 (FIGHT): frame 0 `511,0, -640,-640, 10` then `Interpolate Offset` then frame 1 `510,0, 0,0, 32`: frame 0 slides from (-640,-640) to (0,0) over its 10 ticks; frame 2 `510,0, 0,0, 10`, `Interpolate Offset`, frame 3 `510,0, -640,0, 1` slides out the same way.

Needs: the air model to keep the directives (character), the lifebar view to apply them to the frame's offset, scale, angle and blend (lifebar), the game's draw of the fighters' and explods' animations if their actions use them (a real character's .air does).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] `air.Frame` carries the interpolation each directive asks for (character v0.42.0, `air.Interpolate`)
- [x] The default lifebar's FIGHT call shows the white pieces at tick 187 and the letters whole at 195 in the Dark Phoenix film, the film's ticks 189-194 and 228-235 the same picture in both programs

## Result (2026-12-25)
Character v0.42.0 and lifebar v0.24.0 (`Lifebar.FrameAt`): the FIGHT! pieces fly in and out. The offset is the only interpolation drawn; scale, angle and blend are computed by the library but an op has no angle or per-frame scale (3 of the 14 lifebars of the collection use them: Infinite Dream, Citrix and VHD; XIVI and Citrix also use `Interpolate Offset`). Drawn since lifebar v0.25.0: item 171.

Dark Phoenix's film, equal pictures of 636: 552 on v0.68.0, 550 with the two libraries alone, 568 with the announcer fix. The pieces were still one tick early: Ikemen GO steps the round and fight calls before it counts the intro down (system.go:3335-3341), the game after, so the whole round and fight calls showed one tick before the real program's; the calls now see the clock and the result of the tick before. Ticks 123, 177, 188-194 and 227-235 of the Dark Phoenix film are now the same picture in both programs. Kira's film: 950 of 990 on v0.68.0, 966 now; its ticks 271-276 and 310-317 are equal.
