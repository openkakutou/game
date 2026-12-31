---
date: 2026-12-31
status: accepted
---
# The frames of a match are counted on each push, and timed before each release
**Context:** `CLAUDE.md` sets a frame budget of 16.6 ms, and nothing failed when frames got slower or a match kept memory (backlog item 207). The machines of the CI have no graphics card and a speed that varies.
**Decision:** two checks on the same two matches, a light one and a heavy one with our own characters (`internal/framecheck`).

- On each push, what a frame asks for is **counted**: memory allocated, draw calls, bytes and textures sent to the graphics card, memory held from one round to the next. Native and in the browser, against recorded figures that a change must not exceed.
- Before each release, the frames are **timed** on the reference machine with its graphics card (`native/scripts/framecheck.sh`): more than 2 % of them over 16.6 ms, and it fails.

**Reason:** a count is the same on every machine and never fails by chance; a time says what the player feels, and is only worth something on a known machine.
**Rejected alternatives:** a time limit in the CI (it would fail by chance, or be too wide to catch anything); a ratio of two times taken in the same run (it moves with the load of the machine too).

```mermaid
flowchart LR
    M[two scripted matches<br/>internal/framecheck] --> C[on each push:<br/>counts, native and browser]
    M --> T[before a release, on the reference machine:<br/>times, native and browser]
    C --> R[recorded figures]
    T --> L[limit: 2 % of the frames over 16.6 ms]
```

The diagram shows that both checks play the same matches, and what each one is held to.
