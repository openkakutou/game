---
date: 2026-12-29
status: accepted
---
# An AllPalFX is over everything the match draws
**Context:** the film of Kakou's shield on Ikemen GO v1.0.0 shows a stage under a BGPalFX and an AllPalFX at once. Decision 058 left the two unstacked: one effect for the stage, given to a sprite only when it had none.
**Decision:** the match keeps `BGPalFX` and `AllPalFX` apart. `Tint.Stacked` puts one over another with Ikemen GO's numbers (`synthesize`, image.go:351): additions summed, multiplications multiplied. Whatever the match draws goes through it: each sprite's own effect, the stage, the colour that fills the screen, the lifebar's draw list.
**Reason:** it is what v1.0.0 does (`getSynFx`, image.go:95), and one function serves both builds.
**Rejected alternatives:** a full-screen pass over the finished picture (cheaper to write, but an addition under a transparent or additive sprite is not the same picture); tinting the strips beside a 4:3 picture as v1.0.0 does (outside the match, and the web has none).

```mermaid
flowchart LR
    own["the sprite's own PalFX"] --> sprite["fighters, helpers, explods, projectiles"]
    bg["BGPalFX"] --> stage["the stage"]
    bar["the lifebar's own effects"] --> lifebar["the lifebar"]
    all["AllPalFX, over each"] --> sprite & stage & lifebar & fill["EnvColor, what the stage leaves bare, hit sparks, afterimages"]
```
