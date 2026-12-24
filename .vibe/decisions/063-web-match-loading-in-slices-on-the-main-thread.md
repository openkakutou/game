---
date: 2026-12-24
status: accepted
---
# The web match loads with a loading bar and decodes its stage's sprites in a worker

**Context:** Item 157. On Otherworldly Forest the web's first picture came late and the page froze in long blocks. Measured in Chromium with a GPU (the harness of item 098, a replay of a light character on that stage), before any change: the press on the replay was followed by a 1.0 to 1.5 s freeze (the core starting the match), a 1.2 to 1.5 s one (`loadCharacter`), then the stage's 63 sprites decoded in slices of 80 ms, each of 100 to 260 ms because the slice's budget is checked after a sprite and one sprite of 2985x831 takes 150 ms natively and about twice that in WebAssembly.

**Findings:**
- `loadCharacter` replied a character's sounds as JSON number arrays: 17 MB of JSON for a light character, 91 MB for a heavy one, three quarters of the call's time (a CPU profile of the call, natively: `encoding/json` 76 %), and the numbers then lived in the page's heap. They now travel as one block of bytes (`takeSoundBytes`) the page views as `Int16Array`s.
- The core kept the match's view (the stage's sheet and decoded sprites), its draw list and untaken sprites until the next match replaced them, so two matches' worth of memory were held when the next one loaded. They are now released when a frame no longer shows the match, followed by a collection.
- The big sprites of Otherworldly Forest's sheet are PNG-coded: a CPU profile of their decoding, natively, is `image/png` and `compress/flate`. That decoding is the library's and not splittable.

**Decision (first step):** the page draws a loading bar after each slice of the sprite decoding (`rendering/loading-indicator.ts`), so the screen moves while the match loads, and the sounds and the memory were fixed as above. A slice's budget of 30 ms against 80 ms made no difference to the number of freezes over 100 ms (11 against 13): each was a single big sprite.

**Decision (second step, the worker):**
- The stage's sprites are decoded in a Web Worker (`src/wasm/decode-worker.ts`) running `decode.wasm` (`native/cmd/decode-wasm`, 3.1 MB, the `sff` library through `internal/spritepx`, nothing of the game). The alternative was the whole game core in a worker: every frame call (inputs, the draw list, the saved files, the audio) would then be a message and the page's menus, settings and storyboards would all change; the sprite decoding alone is where the long tasks were.
- The core queues the sprites a match needs, as before. The page asks the core for the queue and the sheet's bytes (`takeStageJobs`), sends both to the worker, and gets the pixels back as transferred buffers, which `matchSprites` hands to the painter with the core's own. `matchLoad` returns how many still wait and, with nothing left for the core, waits for the worker's next result instead of decoding.
- Palettes and remaps are as before: a stage's sprites have none; the fighters' sprites stay decoded lazily in the core, in the frames that draw them.
- When the worker is not there (no `Worker`, its module did not load, it is not ready when the match loads) the queue stays in the core: today's path. When it fails while decoding, the jobs it did not answer go back to the core (`requeueStageJobs`).
- The textures are uploaded as the sprites arrive (`MatchRenderer.takeSprites` after each step), the first drawn first, instead of all at the first picture.
- `LoadCharacter` takes the character a match has just loaded instead of decoding it again.

**Not done:** the core's start of a match (a frame of 0.5 s on a calm machine, 1.1 to 2.5 s under load) is still one task. A CPU profile of it, natively, for a heavy character on Otherworldly Forest: `character.LoadFS` 62 % (reading the files whole, 48 %: `io.ReadAll` and its buffers; decoding the sounds, 30 %; the sprites' headers, 18 %), the state files' parse 17 %. All of it is in the `character` and `engine` libraries; keeping a loaded fighter between two matches was not done: a `Fighter` carries per-match state (palettes, the character's programs) and sharing one between matches is a risk that needs the libraries' agreement.
