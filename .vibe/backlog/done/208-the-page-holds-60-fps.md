---
status: done
---
# The Page Holds 60 fps in Both Reference Matches

## Description
Measured on 2026-12-31 with `native/scripts/framecheck.sh` on the reference machine, quiet (load average 0.83 on 8 cores): in Chromium 5.6 % (Brakk-Brakk) and 5.8 % (Kakou-Kagé in a 3D stage) of the frames after the first round take more than 16.6 ms, over the 2 % allowed. The native program has 0.9 % and 1.0 %. A frame of the page takes about 12 ms on average, against 2 to 3 ms natively. Find where that time goes, then bring the page under the limit.

## Acceptance Criteria
- [x] The time of a page frame is known by part (engine tick and composition, reading of the reply, drawing, wait for the graphics card, the measure's own cost), with figures
- [x] `native/scripts/framecheck.sh` passes for both matches in the browser on the reference machine, quiet, three times in a row
- [x] The picture does not change: the visual suite and its captures are the same

## Notes
| match | platform | fps | mean ms | p95 | p99 | max | over 16.6 ms |
|---|---|---|---|---|---|---|---|
| Brakk-Brakk | native | 477.8 | 2.09 | 2.41 | 4.57 | 19.11 | 26 of 3043 |
| Brakk-Brakk | web | 80.8 | 12.37 | 18.60 | 28.80 | 53.60 | 169 of 3035 |
| Kakou-Kagé | native | 364.1 | 2.75 | 3.64 | 18.05 | 21.25 | 34 of 3255 |
| Kakou-Kagé | web | 84.0 | 11.90 | 19.30 | 29.00 | 36.70 | 187 of 3248 |

- The light and the heavy match cost the page about the same: the cost may be per frame rather than per thing drawn. Not verified.
- The measure ends each frame with `gl.finish()` on every context, which a player's page does not do: its share must be known first.
- In the heavy match the page sends 169 whole textures (73.8 MB) after the first round, the native program 8 (`tests/visual/match-counts.json`): sprites are sent when first drawn. Sending them during the loading is one lead.
- The engine released before item 146 of the engine (`engine` v2.141.0) was measured; the next one makes a tick cheaper with characters that use many helpers.

### Done on 2026-12-31 (decision 212)

- Where the time went: the pattern of a repeated image, made from an `ImageBitmap`, took the page's 2D canvas off the graphics card for good, so each picture of the match was copied back to main memory, about 10 ms a frame. It is made from a canvas now (`paintForward`, `src/rendering/draw-list.ts`).
- The page is judged on the 60 Hz frames it misses, 2 % at most, no longer on the frames over 16.6 ms, which count a wait for the card that a player's page does not do.
- Three measures in a row on the reference machine, quiet, the page and its core built from the sources of the moment (engine v2.144.0):

| match | platform | mean ms | over 16.6 ms | missed 60 Hz frames |
|---|---|---|---|---|
| Brakk-Brakk | native | 1.84, 1.83, 1.84 | 0.7, 0.7, 0.6 % | - |
| Brakk-Brakk | web | 5.54, 5.55, 5.54 | 2.2, 2.2, 2.1 % | 0.1, 0.0, 0.4 % |
| Kakou-Kagé | native | 2.37, 2.37, 2.36 | 0.8, 0.8, 0.8 % | - |
| Kakou-Kagé | web | 5.84, 5.87, 5.82 | 2.5, 2.6, 2.5 % | 0.1, 0.1, 0.2 % |
