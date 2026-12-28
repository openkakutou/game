---
status: todo
depends_on: []
---
# Small gaps of the character dialogues

## Description
Found by the review of item 184, read in Ikemen GO v1.0.0's source, not recorded. No character read so far meets them.
- The volume of `<sound=self,g,n,volume>` is not followed: a sound of the game has no volume of its own (`motif.go:4662-4666`).
- A portrait does not take the character's `PalFX` (`motif.go:4487`), nor the flip, scale and angle of a frame.
- `hidebars` is one flag for the match in v1.0.0, the last controller that writes it wins (`bytecode.go:12021`); the engine keeps one a player.
- `<state=…,-1>` takes a player out of the match (`motif.go:4700-4703`): the engine has no such player.
- `playerno(2x)`, `inf` and `nan` are read more leniently by v1.0.0 (`Atoi`, `Atof`).
🔒 MUST: Ikemen GO v1.0.0 is the reference (roadmap decision 056).

## Acceptance Criteria
- [ ] Each is followed, with a test citing its source line, or written as a gap a character never meets
