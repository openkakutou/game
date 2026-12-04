---
date: 2026-12-04
status: accepted
---
# Team matches through the engine's team runner, team modes offered by the mode file
**Context:** Item 083 adds Ikemen GO's team menu (Single, Simul, Turns, Tag) on the select screen and team matches with their HUD, for later team modes (084, 085).
**Decision:** A mode file lists, per side, the team modes it offers (`rules.sides[i].teams`, Single only when absent, so every built-in mode stays as it was, as Ikemen GO's Arcade and Versus are). A match with a team side runs through the engine's `TeamRunner`; a one-on-one match keeps the `RoundRunner` path, so its replies, differential traces and equivalence stay identical.
**Reason:** Ikemen GO decides the team menu per mode (`external/script/main.lua`), and modes are data here (decision 021, roadmap 030); the engine owns team rules (roadmap 050; Ratio is out, roadmap 052), so the game only feeds it members and inputs.
**Rejected alternatives:** Team menu on every Versus match (not what Ikemen GO's Versus does, and would change every existing session); one team runner for every match, Single included (would change the one-on-one replies and traces the differential tests pin).
