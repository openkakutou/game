---
status: todo
depends_on: [135]
---
# 3D stages load without a freeze and keep the frame budget

## Description
Decoding a stage's textures takes 27 ms to 3.2 s in Go, one at a time, and up to 247 MB of memory with mipmaps (measured by the scoping of item 135). Loading today happens within the first frame (item 114). cvs2aomori asks for 2221 draws; grouping the consecutive draws of one material, with the node matrices in a texture, makes it 170, and Permafrost 53 instead of 467.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The match starts without a frozen frame, on the heaviest stage
- [ ] A frame stays within 16 ms on the reference machine and on the web, measured
- [ ] Android's memory is measured on its emulator at least, textures reduced if needed

## Notes
2026-12-25, decision 202. Thread time a frame in Node, the core as WebAssembly, C18 against C18, on a loaded machine: `stageFrame` on cvs2aomori goes from 7.7 to 1.0 ms, Permafrost from 2.7 to 0.4, Face the Surging Waves from 1.9 to 0.4. In Chromium on the GPU, one tick a frame, the page's main thread takes 10.0 to 10.4 ms of processor time a frame on cvs2aomori instead of 12.8 to 13.6 (three alternated runs); on the two others it stays at about 10, the gain being under the runs' noise. The matrices are bit for bit the same on the 31 models, and so are the pictures of the 12 stages compared on the web and of the 10 compared natively.

Left:
- The 60 frames a second were not observed on these stages: the machine had a load of 45 to 70 on 8 cores for the whole session, and a 2D match did not hold them either. To measure again on a calm machine.
- What a frame costs most is now the fight, not the stage: one tick of C18 against C18 takes 5 to 6 ms in WebAssembly, of Ash against Ash 11 to 14, on any stage (the triggers' evaluation, `engine/v2/evaluator`), and a late frame plays up to 5 of them. That is the engine library's work.
- Without a graphics card, the quick match goes from about 1 to 2 frames a second under that load. What is left there is the copy of the match's canvas to the page's (twice a frame, the lifebar being painted between the two): without them and the bodies it reached 5.6. Showing the match's canvas under the page's, or a smaller picture on a software renderer, would be the next step.
