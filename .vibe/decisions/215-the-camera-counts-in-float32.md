---
date: 2027-01-01
status: accepted
---
# The Camera Counts in float32

**Context:** Ikemen GO v1.0.0 computes its camera in float32, the game did in float64. As the camera moves, the zoom of v1.0.0 slides from 1 to 0.9999995, even on a stage that does not zoom: the edges of the screen, and a fighter stopped by one, stand a hair farther. A trigger that cuts the distance to a whole number shows it (`probe-match-throws`).

**Decision:** The camera of the fight (`StageCamera`, `CameraState`, `CameraTargets`) is in float32, each formula in the order of v1.0.0's, its scale kept with the depth of the stage in it. It is turned to float64 once, where it leaves. What only draws takes a scale within 0.00001 of 1 as 1 (`Unzoomed`).

```mermaid
flowchart LR
  F["fighters (engine)"] -->|CameraTargetOf| C["camera of the fight, float32<br/>Follow, or Hold when frozen"]
  C -->|Screen: edges| F
  C -->|CameraPos, CameraZoom| F
  C -->|DrawnCamera| D["drawing, float64<br/>Unzoomed: 0.9999995 is 1"]
```

**Reason:** Of the 97,427 recorded ticks, 97,419 now have the camera of v1.0.0 to the last bit, for 85,263 before, and no recorded fight differs any more by its place. The drawing keeps a scale of 1, or every sprite would be resampled for a shift nobody sees.

**Rejected alternatives:** Rounding only the edges: the slide of the zoom comes from each step of the camera, it cannot be added after. Drawing with the scale as it slides: six kept pictures had their edges redrawn, for less than a thousandth of a pixel.

**Known limits:** The same bits are promised on amd64 and in the web build only: on arm64 the compiler may join a multiplication and an addition (engine's backlog 171). Of the 8 ticks left, 6 are a last frame Ikemen GO plays after the match; the other 2 (`fight-kage-brakk`, 1491 and 1492) are off by the last bit of the height, cause not found.
