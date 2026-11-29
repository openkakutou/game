---
status: todo
---
# Web plays the screenpack's menu music

## Description
Found while closing item 060 (2026-11-29). Item 070 shipped the screenpack's menu music (tracks, loop start) for native only (`native/internal/audio/audio.go:273-330`). The web plays menu sound cues but no menu music (`src/audio/menu-audio.ts`).

## Acceptance Criteria
- [ ] The core says which menu track plays and from where it loops; the web plays it, as native does
- [ ] Missing or undecodable music degrades to silence
