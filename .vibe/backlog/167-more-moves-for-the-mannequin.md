---
status: todo
---
# More moves for the mannequin

## Description
The character the web game ships with has a jab, a cross, a kick and a crouching punch. It has no throw, no special, no sweep and no air attack; the model's `Hit_*`, `Trip` and `Jump` clips are unused. The desktop game draws a mirror match's second mannequin in the first palette (`gfx/body.go`), and a phone cannot play the web game: there is no touch input.

## Acceptance Criteria
- [ ] A sweep, an air attack, a throw and one special move, each with its command in the move list
- [ ] The desktop game draws the second palette of a 3D character
