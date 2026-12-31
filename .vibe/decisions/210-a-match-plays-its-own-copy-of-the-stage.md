---
date: 2026-12-31
status: accepted
---
# A match plays its own copy of the stage
**Context:** In Ikemen GO v1.0.0 a character changes the stage it fights on: its moving background (`ModifyStageBG`, `ModifyBGCtrl`) and its settings (`ModifyStageVar`), which it reads back at once (`StageBGVar`, `StageVar`). In the game the background was moved by the drawing, after the characters' turn, and every match shared the stage that was read from the files.
**Decision:** `game.Match` holds a copy of the stage and the background that runs (`stage.BGPlay`). It runs the background one tick before the characters, unless the match stands still. The engine sees both through what the match gives it (`MatchInfo.Background`, `MatchInfo.ChangeStage`); the drawing only reads them (`Match.Stage`). A change lasts until the match ends, the rounds after it included, and the next match starts from the files again. A change of the camera's settings makes the camera forget the height it followed, as v1.0.0 does by copying the stage's camera over its own (src/bytecode.go:14459-14462).
The rules Ikemen GO applies as it reads the file (the version's `[Scaling]`, the zoom of `autozoom`, limits that make no arena) are applied once, on the copy: a character that writes a setting later is not held to them.
**Reason:** a character must read the tick it is in and see its change drawn in the same tick, in both builds; and a change must not leak into the next match.
**Rejected alternatives:** the background in the engine (it would have to know how a background moves, against the split of engine decision 073); putting the shared stage back at the end of a match (one way out forgotten and the next match is wrong).

```mermaid
flowchart LR
    F[stage read from the files] -->|copied when the match starts| M[game.Match: its own stage<br/>and stage.BGPlay]
    M -->|1. one tick of the background| M
    M -->|2. the characters' turn| E[engine]
    E -->|reads and changes| M
    M -->|3. drawn| V[matchview, both builds]
```
