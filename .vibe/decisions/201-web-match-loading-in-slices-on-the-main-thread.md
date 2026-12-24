---
date: 2026-12-24
status: accepted
---
# The web match loads in slices on the main thread, with a loading bar; no worker for now

**Context:** Item 157. On Otherworldly Forest the web's first picture came late and the page froze in long blocks. Measured in Chromium with a GPU (the harness of item 098, a replay of a light character on that stage), before any change: the press on the replay was followed by a 1.0 to 1.5 s freeze (the core starting the match), a 1.2 to 1.5 s one (`loadCharacter`), then the stage's 63 sprites decoded in slices of 80 ms, each of 100 to 260 ms because the slice's budget is checked after a sprite and one sprite of 2985x831 takes 150 ms natively and about twice that in WebAssembly.

**Findings:**
- `loadCharacter` replied a character's sounds as JSON number arrays: 17 MB of JSON for a light character, 91 MB for a heavy one, three quarters of the call's time (a CPU profile of the call, natively: `encoding/json` 76 %), and the numbers then lived in the page's heap. They now travel as one block of bytes (`takeSoundBytes`) the page views as `Int16Array`s.
- The core kept the match's view (the stage's sheet and decoded sprites), its draw list and untaken sprites until the next match replaced them, so two matches' worth of memory were held when the next one loaded. They are now released when a frame no longer shows the match, followed by a collection.
- The big sprites of Otherworldly Forest's sheet are PNG-coded: a CPU profile of their decoding, natively, is `image/png` and `compress/flate`. That decoding is the library's and not splittable.

**Decision:**
- Decoding stays in slices on the main thread, as before (`matchLoad`), and the page draws a loading bar after each slice (`rendering/loading-indicator.ts`), so the screen moves while the match loads.
- No worker. A worker would need a second WebAssembly instance holding the stage's sheet (another 15 MB module and the sheet's bytes) and a protocol for the sprites' keys and pixels; it would take the single longest freezes (a big PNG sprite, the match's start) off the main thread, and nothing smaller does. It is the next step if a freeze under 100 ms is wanted, and the longest ones stay until then.
- The slice's budget is unchanged: 30 ms against 80 ms made no difference to the number of freezes over 100 ms (11 against 13 in one run on the GPU), each being a single big sprite.
