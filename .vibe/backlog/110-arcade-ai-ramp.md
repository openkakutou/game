---
status: todo
depends_on: []
---
# Arcade AI ramp

## Description
Ikemen GO raises the CPU's level match after match in Arcade, Time Attack and Survival: `start.f_aiRamp` (external/script/start.lua:181-232, commit `54d4148a`) starts at Difficulty plus `AIramp.start`'s offset and moves linearly to Difficulty plus `AIramp.end`'s offset between the two match numbers they give, clamped to 1-8 (`Arcade.arcade.AIramp`, `Arcade.team.AIramp`, `Arcade.survival.AIramp` in config.ini, config.go:16-210). The game plays every arcade match at the Difficulty setting. The defaults of those options have to be read in Ikemen GO's default config before changing anything.

Found while closing item 023 (CPU opponent).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Each arcade match's CPU level follows Ikemen GO's ramp from the Difficulty setting, with its default offsets
- [ ] The level never leaves 1-8
- [ ] A one-match arcade and a ramp whose start and end are the same match play at the start level
