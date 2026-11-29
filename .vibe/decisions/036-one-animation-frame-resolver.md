---
date: 2026-11-29
status: accepted
---
# One animation frame resolver, the engine's

**Context:** Closing item 060 (one Go core for both builds). Three pieces of code decided which AIR frame of an animation shows: the engine's `evaluator.ElementAt` (used by the match logic, after Ikemen GO), a TypeScript copy of it on the web, and native's own `currentFrame`. Native's version differed: it showed a held (-1) frame from the first tick even when other frames came before it, skipped a zero-time frame instead of holding it, and could panic on an out-of-range loop start.

**Decision:** One function in the core, `game.CurrentFrame`, built on `evaluator.ElementAt`, picks the frame for native drawing and for the core's snapshot; the web draws the frame the snapshot sends. Native's drawing changes on the animations where its version differed, toward Ikemen GO; the web's does not.

**Reason:** The match logic already reads animation elements through `ElementAt` (AnimElem triggers), so the drawn frame and the frame the triggers see can no longer disagree, and the MUGEN/Ikemen GO compatibility rule picks the engine's behaviour over native's untested one.

**Supersedes:** point 2 of decision 004 (a TypeScript resolver mirroring the engine), which no longer applies.

**Rejected alternatives:** Keeping native's resolver and sending its choice to the web (spreads a behaviour Ikemen GO does not have); keeping a resolver per build with a test comparing them (two copies of one rule to maintain).
