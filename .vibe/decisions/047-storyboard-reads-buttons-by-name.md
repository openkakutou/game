---
date: 2026-12-18
status: accepted
---
# A storyboard reads buttons by name, not menu inputs
**Context:** Backlog item 121. ADR 042 fed the storyboard menu inputs only (start skips a scene, an attack button or cancel ends it), which loses which button was pressed. Ikemen GO checks each pressed button token of any controller against the storyboard's own `key.skip` and `key.cancel` lists (`uiRawInput(..., -1)`, src/storyboard.go:857-865 and src/system.go:1404-1515 @ 54d4148a), so with `key.skip = x` and `key.cancel = a`, x only skips.
**Decision:** This replaces only ADR 042's sentence "The storyboard sees menu inputs only"; the rest of ADR 042 stands. On a storyboard, the adapters deliver button names (a, b, c, x, y, z, and s for start) of every keyboard player and every pad, once per press; the web sends them in the frame request (`storyboardButtons`), validated by the core. The core checks each name against `key.skip` and `key.cancel`. Escape (and Backspace) still cancels as Ikemen GO's `sys.esc`. Ikemen GO's d, w and m tokens have no button in the game and never match.
**Reason:** MUGEN/Ikemen GO compatibility is a must (roadmap decision 038); only the pressed button's name can tell a skip key from a cancel key.
**Rejected alternatives:** Keeping menu inputs and mapping confirm to "a" (a pad's c/x/y/z and player 2's keys would still do nothing, and a list naming different attack buttons would still misbehave).
