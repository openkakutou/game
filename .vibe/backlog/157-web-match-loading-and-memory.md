---
status: in_progress
---
# The web match: loading and memory

## Description
Left by item 098:
- on Otherworldly Forest (63 sprites, 15 million pixels) the first picture comes at 3.7 s against 2.2 s with the build before the list; equal on stage0. How the earlier build was quicker is not known. One sprite of 2985x831 takes 278 ms in one call, the page is frozen that long;
- the browser's memory grows by about 110 MB from the second to the tenth match (1378 to 1484 MB); not measured on the earlier build;
- without a GPU a step takes about 150 ms on that stage (decision 060).

## Acceptance Criteria
- [ ] The first picture on Otherworldly Forest is no later than 2.2 s, or a loading state is shown and the reason written
- [ ] Twenty matches in a row do not grow the memory past what the first five took

## Progress (2026-12-24)
Decision 063. First picture (two runs, a real GPU, a loaded machine): a light character on stage0 from 2.7-3.0 to 1.4-1.5 s, a heavy one from 6.0-8.7 to 1.7-2.3 s; on Otherworldly Forest from 4.8-5.1 to 2.4-3.9 s and from 6.5-7.5 to 3.7-4.0 s, a loading bar shown. Twenty matches: the core's memory flat at 262 MB (331 before), the JS heap 56 to 59 MB. Left: freezes over 100 ms (the core starting the match 0.5 to 1.4 s, one large PNG sprite 150 to 280 ms, the upload of the textures 300 to 440 ms): decoding in a worker.
