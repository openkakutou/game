---
date: 2026-11-29
status: accepted
---
# Native and web replies are compared exactly, on amd64

**Context:** Item 066 (step 5 of 060). The web and the native game now run the same Go core (roadmap decision 045), so a difference between them can only come from the build: the compiler, the CPU's arithmetic or an adapter. Nothing checked it.

**Decision:**
- `native/internal/core/equivalence_test.go` replays one scripted session (title, main menu, Versus, both players pick Kung Fu Man, stage, setup, VS screen, a full match with held inputs for both players until a round is won and the results screen shows, then a few frames of it) through the core in the test's process and through `core.wasm` under Node (`native/cmd/core-wasm/replay.mjs`), and requires every frame reply to be the same string. A difference fails naming the first differing frame, its request and both replies around the differing byte. The session asserts it reached the match and the results and that both fighters lost health, so a scenario stalled on an error screen fails.
- The test runs on amd64 only; elsewhere it skips with that reason. Locally it skips when `node` is not on PATH; with `CI` set a missing Node fails. CI runs it in the `core-wasm` job; the Docker job (no Node) and the macOS job (arm64) skip it.

**Reason:** arm64 fuses multiply-adds in native code and WebAssembly does not, so the same float arithmetic gives results differing in the last digits (a golden fixture already failed on macOS for it). Exact equality is the point of sharing one core: replays and online play need identical results.

**Rejected alternatives:** *A tolerance on numbers* — hides real drift between the builds, and a tolerance wide enough for the fused results would also accept a wrong build. *Removing the fusion from the engine and the core now* — touches arithmetic across several repositories; tracked as item 096, which also brings the test to arm64.
