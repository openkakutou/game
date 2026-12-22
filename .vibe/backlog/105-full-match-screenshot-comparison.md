---
status: todo
depends_on: []
---
# Stills compared with Ikemen GO on real stages and characters

## Description
No check compares a picture with Ikemen GO's: the recorded matches compare numbers, the captures compare the builds with each other or with themselves. Side-by-side stills showed at first glance, on 2026-12-22, fighters starting at the wrong place on 24 of 58 stages (item 130), a stage drawn three times too large and flat parallax (131), and a lifebar with an empty portrait (132).
The two obstacles once noted here are gone since the comparison videos (dac4f4f): Ikemen GO takes a picture per tick (`okgame.lua`, `OK_SHOTS`), and so does the game (`-replay`, `-shots`); see docs/fidelity-videos.md.
Two renderers never give the same pixels: the comparison is coarse (reduced, by region) and each still has a score that may only improve, as the recorded matches do. The real stages' art is not committed; the reference pictures can be (roadmap decision 044).
The recorded matches also force the fighters' start positions (engine/differential/setup.go:107), which hid item 130.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] One command compares the first tick of a fight, and one later, on a dozen real stages and characters, and saves both pictures and their difference when a score drops
- [ ] Run on v0.56.0 it reports items 130, 131 and 132
- [ ] One recorded match keeps its stage's own start positions
- [ ] CI compares with the committed references
