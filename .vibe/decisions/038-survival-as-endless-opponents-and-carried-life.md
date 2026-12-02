---
date: 2026-12-02
status: accepted
---
# Survival is two mode rules: endless opponents and carried life

**Context:** Backlog item 086 adds Ikemen GO's survival (`external/script/main.lua:2475-2517` at commit `54d4148a`): one-round fights against CPU opponents until the first loss, life kept between fights, the wins counted at the end. Modes are data files (roadmap decision `030`), so survival has to be expressible in the mode format.

**Decision:** The format gains `opponents.kind: "endless"` (the whole opponent pool in random order without repeats, drawn again when it runs out, as Ikemen GO's default `survivalmaxmatches = -1` roster, `start.lua:44-66, 1840-1845`) and `rules.persistLife` (Ikemen GO's `main.persistLife`: player 1 starts the next fight with the life the last one left, `start.lua:1744`). A ladder or endless mode whose flow has a `stageSelect` step fights every opponent on the picked stage, as Ikemen GO's survival offers its stage menu (`main.stageMenu = true`). An endless run ends on the `results` screen, which shows the fights won and offers Try again (a new run, same character and stage) or Back to selection.

**Reason:** Two general rules keep survival a data file that other modes (time attack, survival co-op) can reuse, instead of a mode the code recognizes by id. A single fighter gets no life recovery between fights because Ikemen GO recovers only a KOed fighter (`start.lua:1655-1661, 1736-1741`), which in a single-fighter run means the run is already over; team recovery comes with team play.

**Rejected alternatives:** *A `survival` flag that switches several behaviours at once* — hides what it changes and cannot be combined differently by another mode. *A new results screen type for survival* — the screenpack (decision `029`) would need a new screen; the existing results screen carries the count. *Rematch on the survival results* — it would replay the losing fight with the carried life, which no survival run does.
