---
status: done
depends_on: []
---
# The pictures and the sounds of a reference match

## Description
Decided by the Product Owner on 2026-12-29: Ikemen GO is the witness of a scenario once. When the game plays the scenario as Ikemen GO does, the recording and **screenshots** of the scenario are kept, and the tests need Ikemen GO no more. It is run again only when the scenario changes.

The recording is kept that way already (`ikemen.jsonl`, compared at every tick by the tests). The pictures are not: a match whose numbers are identical says nothing of what is drawn. `kakou-text` was identical on its 579 ticks while the words of its texts were missing on the screen, and only the film, looked at by hand, showed it.

```mermaid
flowchart LR
    change["scenario new or changed"] --> film["film beside Ikemen GO, differences looked at"]
    film -->|"the same, or the difference is written down"| keep["keep our screenshots of a few ticks in the match folder"]
    keep --> test["every push: play the scenario, compare with the screenshots kept"]
```

**The sounds** are kept the same way (agreed the same day): once a scenario sounds as in Ikemen GO, its match folder keeps the exact list of what the game plays, and the tests compare it word for word. A line is a tick, who plays, which sound, on which channel, at which volume, side and speed, and when it stops. The list is of the game's own cues, before any mixing, so nothing in it moves from one run to the next.

Done on 2026-12-29 for the 15 matches of Kakou (`sounds.txt`, `docs/differential.md`). Comparing their loudness first showed two sounds the game played on the wrong side. The pictures followed on 2026-12-30: 77 screenshots, compared in about 40 seconds.

What is there to build on for the pictures: `openkakutou -replay -shots` draws one picture a tick, `scripts/captures.sh` and `scripts/dialects.sh` compare pictures under the software renderer in the repository's image, in the `Native` workflow.

To settle when it is done:
- The films show the lifebar of Ikemen GO's release, which this public repository does not hold: the scenarios need a lifebar that can be in it, and so must their pictures.
- Kakou's sprite file (20 MB) is downloaded from its release, here as in the recorder.

## Acceptance Criteria
- [x] A match folder names the ticks whose screenshots are kept: those where what the scenario shows is on the screen
- [x] A screenshot is kept only after its tick was compared with Ikemen GO v1.0.0's; a difference that stays is written in `docs/differential.md`
- [x] The tests compare the pictures without Ikemen GO, on every push, and a missing text makes `kakou-text` fail
- [x] Every match of Kakou keeps the list of its sounds, and a sound that is wrong, missing, added or one tick late makes its test fail with that line
- [x] The list of a match with sounds of its own is kept only after its loudness was compared with Ikemen GO v1.0.0's, the common sounds included; the lifebar's, which are other files there, are not compared
- [x] A failure gives the picture expected, the one drawn and their difference
- [x] `docs/differential.md` tells when Ikemen GO is run again: a scenario that is new or changes, its characters included
