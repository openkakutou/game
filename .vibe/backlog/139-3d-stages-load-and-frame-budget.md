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
