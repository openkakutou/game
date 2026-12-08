---
date: 2026-12-08
status: accepted
---
# Character storyboards are played by the core and drawn from a shared list
**Context:** Backlog item 092: Arcade plays the player character's intro before the first fight and its ending after the final win, as Ikemen GO does (external/script/default.lua:7-25 @ 54d4148a), on native and web.
**Decision:** The mode file asks for them with two flow screens, `intro` and `ending`, listed by Arcade, Team Arcade and Team Co-op (the modes where Ikemen GO enables them, main.lua:2185-2188 and 2585-2588). The core plays the storyboard (scenes, fades, layers, background, music, sounds, skip and cancel, a port of src/storyboard.go) and `native/internal/storyboardview` turns it into one list of ops that native paints and the web receives in the frame reply, as ADR 040 does for the lifebar. Its images and sounds are read only when it starts (`character.LoadStoryboardFiles`). Ikemen GO's fallback to the motif's default ending is not applied: the screenpack format has no default ending. The storyboard sees menu inputs only: start (pause) skips a scene, an attack button or cancel ends it. The background sections, named by the scene's `bg.name`, are read with the stage library after renaming their headers to the stage prefix.
**Reason:** One player for both builds keeps the timing rules in one place; reading the images at load cost every fight about 0.2 to 0.4 s and 60 to 120 MB per character.
**Rejected alternatives:** A mode rule flag (the flow order is the mode file's job, and the screens make the order visible); playing the storyboard in TypeScript (a second copy of Ikemen GO's rules); a stage-library API for prefixed backgrounds now (a cross-repo change for 8 of 33 real storyboards; the header rename is marked as a shortcut to replace).
