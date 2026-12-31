---
status: todo
---
# The Matches of the Frame Check with Their Sparks and Sounds

## Description
The files `framecheck.WriteFiles` gives the two matches of the frame check hold no `common/fightfx.air`, `fightfx.sff` nor `common/common.snd`: on the page the matches measured show no hit spark and play no common sound, unlike on a real site. The check lets these missing files through by name (`tests/framecheck/missing-files.ts`, `OPTIONAL`). A slow spark would not be seen.

## Acceptance Criteria
- [ ] Both matches of the check draw their hit sparks, natively and in the page, with the files of `common/`
- [ ] These files are no longer in the list of the files that may be missing
- [ ] The counts (`tests/visual/match-counts.json`, the native ones) are recorded again, the difference explained

## Notes
Found on 2026-12-31 while repairing the check (item 208).
