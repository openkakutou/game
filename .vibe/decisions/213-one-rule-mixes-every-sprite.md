---
date: 2026-12-31
status: accepted
---
# One rule mixes every sprite of a match
**Context:** item 141. The layers of a stage and of a lifebar were mixed with Ikemen GO v1.0.0's formulas (`BlendPasses`, item 134), the sprites of the fighters with another rule that dropped the alphas of `add`, `sub` and `subadd`, and the second one of `addalpha`.
**Decision:** a fighter, a helper, an explod, a projectile and an afterimage are mixed with `BlendPasses` too, through `SpritePasses`: with the type and the alphas of the controller (`paramTrans`, compiler.go:6391-6505), or, without one or with `default`, those of the animation frame, that `air.Frame.Alphas` alone reads. This replaces the line of decision 058 on `addalpha`: `SpriteBlend` and `AddAlphaBackdrop` are gone, and the darkening blend with them.
**Reason:** two rules for one thing had drifted apart, and three more differences came from texts read twice.
**Rejected alternatives:** adding the missing alphas to the old rule (a second copy of the same formulas).

```mermaid
flowchart LR
    C[Trans, Explod, Projectile, AfterImage<br/>type and alphas] -->|a type of its own| P[SpritePasses]
    F[Animation frame<br/>air.Frame.Alphas] -->|no type, or default| P
    P --> B[BlendPasses]
    L[Stage and lifebar layers] --> B
    B --> N[Native drawing]
    B --> W[Page drawing]
```

The diagram shows where the way a sprite is mixed comes from, and that everything ends in the same rule.
