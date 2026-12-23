---
status: todo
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
