---
status: done
---
# A match that no longer holds 60 fps fails a check

## Description
`CLAUDE.md` states a frame budget of 16.6 ms, for 60 fps on the slowest committed platform. `-bench` (`native/internal/game/frametimes.go`) measures frame times by hand, and nothing fails when frames get slower. A check covers a whole frame of a match (engine tick, composition, drawing), native and in the browser, on a light match and on a heavy one made with our own characters, and follows the memory the game holds over a long match.

## Acceptance Criteria
- [x] A frame made slower on purpose makes the check fail, which says how many frames went over 16.6 ms; the check does not fail by chance over 20 runs
- [x] The memory held after several rounds does not grow, and a leak put in on purpose makes the check fail
- [x] The true fps of both matches on the reference machine are measured by one command before each release, native and in the browser, and written with the release's checks
- [x] `docs/testing.md` says how to run it

## Notes
- Asked by the Product Owner on 2026-12-31.
- The heavy match has helpers, projectiles, effects, a zoom and a 3D stage.
- A shared CI machine has no graphics card and its speed varies: there, compare with a reference measured in the same run, or count (draw calls, texture uploads, bytes allocated per frame), with a wide margin.
- The engine's own check (engine item 144) counts only the memory a tick asks for.
- Existing pieces: `BenchmarkMatch_ComposesAFrame` (`native/internal/matchview/view_test.go:718`), item 113 on a periodic stall.
- Done on 2026-12-31 (decision 211). The browser does not pass the time limit yet: item 208.
