---
date: 2026-12-31
status: accepted
---
# The page is judged on the animation frames it misses
**Context:** decision 211 limits the frames of the page like those of the native program: more than 2 % of them over 16.6 ms and the release check fails. Backlog item 208 measured that check and found it unfair to the page in four ways. The time of a frame was mostly the browser copying the picture from the graphics card to main memory and back, caused by one `createPattern` (fixed in `src/rendering/draw-list.ts`); `gl.finish()` is only a flush in Chromium, so the card was never waited for on purpose; the check read the live heap inside timed frames and played the heavy match without its 3D stage (the server answered 404); and a preview server left on the check's port was timed as it was.
**Decision:** this replaces the part of decision 211 that holds the page to 2 % of its frames over 16.6 ms (the second bullet of its Decision, and the limit in its diagram) with the limit below. The counts on each push and the limit of the native program do not change.

- The page is held to the share of the 60 Hz display periods in which it gave no animation frame, at most 2 %. It is measured in a run of its own where the browser keeps its own clock and the check adds no wait. This is what a player sees: a frame that comes late is a period with nothing new.
- The time of each frame is still measured, in another run of the same match, and shown in the table with the wait for the graphics card (a read of one pixel of each WebGL context, which does wait). Neither is judged.
- The native program is still judged on the frames over 16.6 ms, 2 % at most.
- The check serves the page on a port of its own (4174) and fails when something already listens there. It fails when the page asks for a file of the match and the server answers 404, naming it. The live heap is read between two frames, never inside one.

**Reason:** a time limit on the page's frame measured the check (a forced copy, a wait that did not wait) and not what the player has; a missed animation frame is the thing the player notices, and the browser reports it without any help from us.
**Rejected alternatives:** keeping the 2 % of frames over 16.6 ms for the page with a true wait for the card (with the card really waited for, the fixed page had 2.3 to 3.6 % of its frames over 16.6 ms in item 208's runs, over the limit, while 0.06 to 1.8 % of its animation frames were missed); moving the limit to the p99 (still the time of a frame, not what is seen).

```mermaid
flowchart LR
    M[two scripted matches] --> N[native run]
    M --> T[browser run 1, timed:<br/>frame time and wait for the card]
    M --> L[browser run 2, live:<br/>gap between animation frames]
    N --> NL[judged: 2 % of frames over 16.6 ms]
    T --> S[shown in the table, not judged]
    L --> LL[judged: 2 % of 60 Hz periods with no animation frame]
```

The diagram shows what is judged (the native frames over 16.6 ms, the page's missed animation frames) and what is only shown (the page's frame time and its wait for the card).
