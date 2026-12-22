---
status: todo
depends_on: []
---
# A stage that names another stage file for each round

## Description
`cvs2london.def` names, in its `[Info]` section, `round1def = stages/cvs2london1.def` and `round2def = stages/cvs2london2.def`. The game does not read these keys. It is the only one of the 58 stage files of the `ikemen-quick-versus` collection to name any (grep of `round<N>def` over its stages folder, 2026-12-22). The stage library reads them since its item 045 (`Stage.RoundDefs`, `Stage.RoundLoop`).

What Ikemen GO does (src/stage.go:1264-1284, src/system.go:2418-2447, src/common.go:646-776 @ 54d4148a):
- Only the main stage reads the keys: a key whose name matches `^round[0-9]+def$` (the number read as an integer, so `round02def` is round 2) in its `[Info]` section, and `roundloop`. A stage loaded for a round ignores its own.
- Each file is looked for as `SearchFile` does, with the stage file's folder, the content's root and `data/` as roots and `stages/` as the default folder (quotes, `"` or `'`, removed first). Verified in the real program (docker image ikemen-record, 2026-12-22): with `cvs2london.def` and its two round files side by side in `stages/v/`, as the collection holds them, Ikemen GO refuses the stage with "failed to load stages/cvs2london1.def: open stages/cvs2london1.def: no such file or directory"; with the two files copied to `stages/` it finds them (and then stops on the next missing file of the sub-stage, `cvs2london.glb`, which sits next to it).
- A file that cannot be loaded makes the whole stage fail to load, with that message. The collection's copy of Cvs2 London is therefore refused as it stands, in Ikemen GO.
- Round 1 always plays the main stage. At the start of each later round (not after a round reset), the stage of the round's number replaces the current one if the main stage named one; a round without an entry keeps the stage of the round before it (not the main one). Read in system.go:2418-2447, not run.
- With `roundloop = 1`, the rounds take the stages in turn instead: the main stage (key 0) and the named ones sorted by their number, one a round, back to the first after the last. The number in the key is then only an order, not a round.
- The key is `[Info]`'s first one when two spell the same number differently (`round2def`, `round02def`): Ikemen GO keeps whichever its map visits last, which is not defined; the library keeps both, in file order.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A stage that names round files loads them as Ikemen GO finds them, in both builds; a file that is not found refuses the stage with Ikemen GO's message, or the divergence is written in an ADR with a reason
- [ ] The stage of each round is Ikemen GO's: the main one in round 1, the named one of the number after it, the previous one when none is named, the turns of `roundloop`; a round reset keeps the stage
- [ ] A match of Cvs2 London with its round files at the content's root shows the other stage in round 2, next to the real program's capture
- [ ] The collection's copy, files beside the stage, is refused or opened with the divergence decided in the item above
