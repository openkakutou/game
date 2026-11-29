---
status: todo
---
# Native arm64 plays as the web

## Description
Native on arm64 (macOS on Apple silicon, Android) fuses multiply-adds, so its match floats differ in the last digits from amd64 and from the web (WebAssembly does not fuse). Replays and online play need identical results on every CPU. Make the float arithmetic of the core and the engine identical across CPUs (explicit float conversions that stop the fusion, or a build without it), then run the equivalence test of item 066 on arm64 too. See `.vibe/decisions/035`.

## Acceptance Criteria
- [ ] The same scripted session gives byte-identical frame replies natively on arm64 and on amd64
- [ ] `TestEquivalence_WasmRepliesAsNative` runs on arm64 (the macOS CI job) without a tolerance
