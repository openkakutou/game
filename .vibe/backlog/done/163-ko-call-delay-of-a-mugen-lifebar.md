---
status: done
depends_on: []
---
# The KO call's 10-tick delay is for a MUGEN lifebar only

## Description
Ikemen GO delays the KO, double KO and time over calls of a lifebar by 10 ticks only when its `[Info] ikemenversion` is 0.x or absent (fightscreen.go:3858 and 4159: `if sys.fightScreen.ikemenver[0] == 0 && sys.fightScreen.ikemenver[1] == 0 { delay = 10 }`). The game applies it to every lifebar (`announce.go` `mugenKODelay`, its shortcut says the lifebar library does not report the version). Measured on the default lifebar (ikemenversion 1.0), kung fu man mirror, KO at tick 405, real program with one dump and one picture per drawn frame: the "K.O." letters are leaving the screen at tick 460 in Ikemen GO and still in the middle in the game (`ps/cmp-ikdef.png`), about 10 frames behind; SFZ3 (a MUGEN lifebar) matches since the slow motion counts ticks.

Needs the lifebar library to export whether `ikemenversion` is 0 (it already reads it for the combo syntax, parse.go:128), then `Announcer` takes the delay from it.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The lifebar library exports the version (a release)
- [x] The default lifebar's KO letters leave at the tick the real program's do (460 on the case above), SFZ3's still equal

## Result (2026-12-24)
v0.66.0, with lifebar v0.23.0 (`CallTimes`, since 0.22.0): the default lifebar's K.O. letters leave on the real program's tick.
