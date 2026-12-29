---
status: todo
depends_on: []
---
# Kakou, a character of our own

## Description
OpenKakutou ships no complete character: the test videos use characters of the Product Owner's collection, which the repository may not hold, or Kung Fu Man, who uses few of the features. Kakou is an original training robot, made for the project (Product Owner, 2026-12-28).

- **Models:** made by the Product Owner with a paid Meshy account, whose terms (section 3.2) give the output to its owner: a detailed textured one, and one of 10,000 triangles with a skeleton of 50 bones, fingers included.
- **Animations:** the 25 CC0 clips of `native/testdata/model3d/mannequin` (see its `CREDITS`), none from Meshy's library.
- **Look:** cartoon, black outlines and flat colours, chosen by the Product Owner among trials. A second colour, blue and white.
- **Two versions of one character:** 2D sprites rendered from the detailed model, and a 3D one from the light model.

```mermaid
flowchart LR
  detailed["Detailed model"] -->|takes the bone weights of| rigged
  light["Light model with Meshy's skeleton"] --> rigged["Bones named as our mannequin's"]
  clips["CC0 clips"] --> rigged
  rigged --> render["Cartoon render, one picture a frame"] --> sff["Sprites and palettes (sff)"]
  rigged --> glb["3D model (glb)"]
  moves["Moves: air, cns, cmd"] --> twoD["Kakou 2D"]
  moves --> threeD["Kakou 3D"]
  sff --> twoD
  glb --> threeD
```

The tool that makes a character from its models is part of the work: the Product Owner means to supply others.

🔒 MUST: Ikemen GO v1.0.0 is the reference (roadmap decision 056): the 2D version loads and fights there too.

## Acceptance Criteria
- [ ] Stands, walks, runs, jumps, crouches, guards and takes every kind of hit, each shown to the Product Owner before the rest is made
- [ ] Punches and kicks standing, crouching and in the air; a throw; an energy projectile; a counter; a super with a time stop
- [ ] Two colours, told apart when it fights itself
- [x] The same moves in 3D, with a shadow, the feet on the ground (decision 207; nine recorded matches played in 2D and in 3D)
- [ ] The 2D version plays the same match on Ikemen GO v1.0.0 and on the engine, tick for tick, kept as a permanent test
- [ ] What its files use of the controllers and triggers is measured, and what they leave out is listed
- [ ] The models' provenance and the clips' licence are written next to the files
- [ ] A second model goes through the tool without a change to it
