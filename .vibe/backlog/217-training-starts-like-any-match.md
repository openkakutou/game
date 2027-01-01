---
status: todo
---
# Training Starts Like Any Match

## Description
In Training the game puts the fighters straight in state 0. Ikemen GO v1.0.0 sends every fighter through state 5900 in every mode (system.go:2536-2554): it clears the variables, gives the chosen palette and lets a character prepare itself. A character that sets itself up there is not ready in our Training. Not verified: whether v1.0.0 plays the introductions in Training.

## Acceptance Criteria
- [ ] In Training a character runs its state 5900, and what follows is what v1.0.0 shows
- [ ] The remap given by hand in place of 5900 (`resetTraining`, 2027-01-01) is gone

## Notes
- Found by the review of item 215.
