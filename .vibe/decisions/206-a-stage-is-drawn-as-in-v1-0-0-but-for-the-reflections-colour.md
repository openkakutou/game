---
date: 2026-12-27
status: accepted
---
# A stage is drawn as in Ikemen GO v1.0.0, but for the reflections' colour
**Context:** the same 46 stages were filmed at the same three ticks in Ikemen GO v1.0.0 (81c6da71), in a development version of November 2026 (fbc481fa) and in the game v0.75.0. 23 were equal; the others differed by six rules of ours, and two of them by the colour of the fighters' reflections, which v1.0.0 and the later version draw differently.
**Decision:**
- *Floors in perspective.* Each vertex of a trapezoid carries its distance from the left edge and the width of its row, and the fragment shader divides them, natively and on the web. Both change evenly over the shape, so the place in the texture is right at every pixel, as in Ikemen GO's shader (src/shaders/sprite.frag.glsl:81-89 @ v1.0.0).
- *Ticks.* The stage's layers are asked for the match's tick less one: the library's first tick is 0 (stage decision 023).
- *Ground.* The ground line follows the element `zoffsetlink` names, before the zoom, for all that stands on the stage (src/stage.go:1855-1858, src/camera.go:207-213).
- *Shadows.* A shadow's colour is taken at its weight twice (src/anim.go:1139-1144, sprite.frag.glsl:122-129), and the stage's `xshear` slants shadows and reflections from the ground up (src/anim.go:1620-1689).
- *Reflections' colour: ours is kept, on purpose.* v1.0.0 exchanges red and blue (src/anim.go:1844-1856, src/render.go:685-689): stageZ asks for orange (256,128,0) and gets a grey blue. Ikemen GO corrected it later (54d4148a, src/anim.go:2183-2187), and our reflections are as in that correction. The Product Owner agreed on 2026-12-27.
**Reason:** compatibility is judged on the last stable release (roadmap decision 056); copying a fault its authors have since corrected would make a stage look otherwise than its author wrote it, in 5 of the 676 stages of two real collections.
**Rejected alternatives:** thinner bands for the floors (a quarter of a pixel gives the same picture for up to 2048 quads a copy); one draw call a copy with the edges as uniforms, as Ikemen GO does (a floor of tiles would break the batch at each).

```mermaid
flowchart LR
    sim[stage library<br/>state at tick - 1] --> place[placement, blend, angle]
    sim --> ground[ground of zoffsetlink]
    place --> view[matchview: list of ops]
    ground --> view
    view --> native[native painter]
    view --> web[web painter]
```
