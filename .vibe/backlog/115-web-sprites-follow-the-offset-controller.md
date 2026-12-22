---
status: blocked
depends_on: []
---
# Web sprites follow the Offset controller

## Description
Found while reviewing item 027. The native build draws a fighter's sprite moved by its `Offset` controller's drawing offset (`fighterAt`, `native/internal/gfx/screens.go`), and both builds now move a 3D body by it (`game.Match.BodyPlacement`). The web build draws sprite fighters from the snapshot's position only: the snapshot carries no drawing offset (`native/internal/core/snapshot.go`), so a character using `Offset` is drawn elsewhere on the web than natively.

🔒 MUST: the web draws what the native build draws (the equivalence the project keeps, decision 035); `Offset` follows Ikemen GO (char.go:10441-10445 @ 54d4148a).

## Acceptance Criteria
- [ ] The core's snapshot gives the web the drawing offset (or the offset-adjusted position) of each fighter
- [ ] A sprite fighter under an `Offset` is drawn at the same place on the web as natively, covered by a test

## Blocked
Taken over by item 098, which composes the match once for both builds (roadmap decision 053); closed with it.
