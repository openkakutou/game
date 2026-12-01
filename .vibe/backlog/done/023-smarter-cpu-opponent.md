---
status: done
depends_on: [051]
---
# Smarter CPU opponent with difficulty levels

## Description
The CPU is a minimal approach-and-attack bot. Add blocking, anti-air, varied attack choice and a difficulty setting chosen on the match setup screen.

## Acceptance Criteria
- [x] Easy/Normal/Hard selectable in setup (read as the Difficulty 1-8 setting, decision 030)
- [x] CPU blocks and reacts to attacks according to level (as Ikemen GO: see Done)
- [x] Behaviour is deterministic under a fixed random seed for tests

## Notes
Cross-repo: blocking needs engine#023 (guarding).
Combat-completeness milestone, roadmap decision `036`: comes after the engine steps.

## Blocked
2026-11-20 — Game side done (decision 030): the CPU jams buttons as Ikemen GO and gives the character's state machine its AI level (Difficulty 1-8 in Gameplay options, `-ailevel`, `-p<n>.ai`), replacing Easy/Normal/Hard in the setup. Left to the engine: characters' own AI files (kfm_zss AI.zss needs engine item 056), blocking (engine item 023). `TestAILevel_KungFuMansOwnAIPlaysOnlyWithALevel` is skipped until then. Not yet: Ikemen GO's arcade difficulty ramp; the web build's CPU always plays at level 4.
- 2026-11-21: engine v2.27.0 runs kfm_zss's own AI: at a level it acts on its own (test un-skipped). Left: blocking (engine item 023), screen edges from the match camera (item 074).
- 2026-11-28: back to `todo`. Both waits are met: engine item 023 (guard) is done and this repo's item 074 (screen edges from the match camera) is done. Left: blocking driven by the AI level, and the "Easy/Normal/Hard" criterion now reads as the Difficulty 1-8 setting of decision 030.

## Done
2026-12-02 — Ikemen GO has no blocking rule of its own for the CPU (source read, commit `54d4148a`): it guards when its randomly jammed direction is back while the opponent attacks (the engine's guard, engine item 023), and through the character's own AI, which plays at the AI level (`AILevel` trigger). The direction jam does not depend on the level; only the buttons and the character's AI do. The game already did both; two Ikemen GO rules were missing and are added: the CPU presses nothing and releases every jam during intros and win poses (`AiInput.Update`, input.go:1956-1962), and presses nothing while the character asserts `noaibuttonjam` (`InputUpdate`, input.go:2784-2792). `TestCPU_GuardsWithItsJammedBackDirection` checks a CPU Kung Fu Man guards P1's jabs. The arcade's rising AI level is item 110; the web's Difficulty setting comes with item 069.
