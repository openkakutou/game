---
date: 2026-12-29
status: accepted
---
# A 3D body is drawn on a picture, then as a sprite

**Context:** Backlog item 187: Kakou exists as sprites and as a 3D model with the same moves. Played side by side, the 3D one was four times too large (`[Size]` and the localcoord ratio were ignored), had no shadow, no reflection, no trail and no palette effect. Decision 044 drew the body straight on the view, beside the sprite code, so each look of a sprite had to be written a second time.

**Decision:** Every 3D pose shown in a frame is first drawn on a picture of its own. That picture then goes through the match's draw list as any sprite.

```mermaid
flowchart LR
  air["Pose3D frame"] --> posed["game.Match.Posed<br/>model, clip, tick, side"]
  posed --> body["matchview: List.Bodies<br/>matrix, size, joints"]
  body --> picture["Picture drawn first<br/>gfx/body.go, model-painter.ts"]
  posed --> op["matchview: OpSprite<br/>sheet SheetBody"]
  picture -->|is the texture of| op
  op --> looks["Same code as a sprite:<br/>size, shadow, reflection, trail,<br/>PalFX, blend, darkening, zoom"]
```

- **The picture's frame is a constant of the model** (`model3d.Model.Picture`): it holds every pose of every clip, so its size and axis play the part of a sprite's.
- **Facing left, the model is seen from behind and its picture is mirrored,** as a sprite is. The two together are the turn by 180 degrees the format asks for.
- **One picture for all that show the same pose from the same side:** the body and its shadow, for instance.
- **The shaders are written once** (`model3d/bodyshader.go`), and the core hands them to the web with the mesh, as the 3D stage's.
- **The cartoon look** (flat tones and an outline) is asked for by the model's file (`cartoon` in the character repository's 3D specification).
- The picture has twice the window's pixels along each side and is read smoothly, which smooths the edges: a pixel is the average of four points of it. Its colours are premultiplied, which the sprite shader undoes.
- **Pictures are kept by size from one frame to the next,** and freed after 60 frames without use. Beyond 16 bodies in a frame (a long trail), the others have one pixel for one, or they would fill the memory.

**Limits:** a picture has at most 2048 pixels a side, and its detail follows the character's own scale: a pose enlarged by a controller (`AngleDraw`, an explod's `scale`) or by the camera's zoom is magnified as a sprite is.

**Reason:** What a character looks like in a match is decided by the sprite code, checked against Ikemen GO. A 3D body gets it all at once, and whatever is added later.

**Rejected alternatives:**
- *Write the shadow, the trail and the effects for the 3D body:* a second version of each rule, to keep in step by hand.
- *One picture cut to each pose:* smaller, but its size and axis change at each tick and its texture is made again each time.

Replaces, in decision 044, the body drawn on the view in both builds and its single light; in decision 202, the web's multisampled buffer and the rectangle of the joints. Posing once in Go stays.
