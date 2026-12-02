---
date: 2026-12-03
status: accepted
---
# Time Attack is a recorded run time, kept as a best time per character

**Context:** Backlog item 087 adds Ikemen GO's time attack (`external/script/main.lua:2602-2640` at commit `54d4148a`): the Arcade ladder against the clock, the total time shown at the end and kept between sessions. Ikemen GO sums the fight time of every round of every match of the run (`src/hiscore_rank.go:60-105`, `MatchTime` from the round timer, `system.go:3259-3266, 3376-3381`), lost matches before a continue included, ranks a run only once it is cleared (`hiscore_rank.go:179-182`), and keeps a ranking table in `save/stats.json` keyed by the character's `.def` file name.

**Decision:** The mode format gains `rules.recordTime`. The match counts a tick as fight time when its round is fighting and no pause or super pause runs; the flow adds each match's fight time to the run (a continue keeps it, a new ladder draw resets it) and, when the ladder is cleared, offers it to the records: it replaces the character's best time in the mode when faster. A ladder whose flow has no `victory` step ends on `results`, which shows the clear time (`mm:ss.xx`) and the best time and offers Try again / Back to selection. Records live in `save/records.json` (best time in ticks per mode id and character key); natively the host writes it, on the web the core hands each written file over in the frame reply (`saves`) and the page keeps it in `localStorage`, mounting it back before the next `startFlow`.

**Reason:** One rule keeps time attack a data file (decisions `030`, `038`). The sum of all matches is what Ikemen GO stores as the run's time; its on-screen clear time (`timeTotal`) can drop a match after a continue, a bookkeeping quirk not reproduced. Counting ticks instead of reading the timer back keeps untimed rounds working (Ikemen GO's `curPlayTime`) and needs nothing from the engine; it differs only when a `Timer`-changing controller runs mid-round. A generic `saves` channel lets the web persist without waiting for the web settings work (item 069), which can reuse it.

**Rejected alternatives:** *A full ranking table with name entry* — Ikemen GO's hiscore screen is a separate feature; the acceptance criteria ask for the best time only. *A dedicated time attack results screen* — the screenpack (decision `029`) would need a new screen; the existing results screen carries the time. *Web persistence through the settings concerns of item 069* — would block this item on the options screen work.
