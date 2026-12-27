---
status: todo
depends_on: [180]
---
# The fights follow the rest of Ikemen GO v1.0.0's rules

## Description
Engine v2.113.0 plays 222 recorded matches of real characters as Ikemen GO v1.0.0 plays them, tick for tick (engine decisions 065 to 068). The game must take it and give it what it asks of a host:
- the KO flag, training without KO (`TickConfig.NoKO`) and the common constants of v1.0.0;
- a camera that follows the helpers a `ScreenBound` puts on it (`CameraTarget.Helpers`);
- how far the view's edges can go (`TickConfig.ViewLimits`, Ikemen GO v1.0.0 `camera.go:112-123`).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility (roadmap decisions 038 and 056).

## Acceptance Criteria
- [x] The game plays with engine v2.113.0, in both builds
- [x] The camera follows the helpers that ask for it, and `projstagebound` is counted from the view's limits, each with a test
- [x] Replays of earlier versions are refused (`ReplayFormat` 22)
