---
status: todo
depends_on: [092]
---
# Storyboard text layers and the remaining layer effects

## Description
Item 092 plays character intros and endings without some storyboard features. In the corpus (~/workspace/ikemen-quick-versus), 18 scenes have text layers, whose dialogue is not shown yet. Still missing:
- **Text:** text layers with the typewriter, the dialogue skip order, and fonts loaded from the storyboard.
- **Layer effects:** palfx; layer windows; angle, shear and focal length; velocity, accel and friction; the frame offset multiplied by the layer scale (src/anim.go:1092 @ 54d4148a).
- **Fades and clear:** fade animations and sounds; clearalpha and cleartrans.
- **Music:** loop points, start position, loop count, and pan.
- **Web:** subtractive blending on the canvas.

🔒 MUST: storyboards that play in Ikemen GO play the same way (roadmap decision 038).

## Acceptance Criteria
- [ ] A corpus storyboard with text layers shows its dialogue as Ikemen GO does, and skip follows the dialogue order of src/storyboard.go
- [ ] The listed layer effects, fades and music options follow Ikemen GO, each with a test citing its source line
