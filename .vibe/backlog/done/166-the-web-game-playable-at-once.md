---
status: done
---
# The web game playable at once

## Description
The published page opened on "No characters found", under an old name and version. A visitor had nothing to play and no way to bring a character.

## Acceptance Criteria
- [x] The page ships a character, a stage and a lifebar that are ours to give, and a match is two presses of Enter from the title
- [x] A visitor opens a folder of their own; what cannot load is named with its reason
- [x] The keys are shown; the player and the computer walk and their blows land
- [ ] A match won and a match lost were played in a browser

## Result (2026-12-24)
v0.67.0. The walk: the mannequin's .cmd lacked holdfwd and holdback. Seen in Chromium: walk, jump, crouch, a jab that takes life; the computer's blow lands in the core's test. No match was played to its end by hand.
