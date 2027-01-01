---
date: 2027-01-01
status: accepted
---
# Borrowed sprites wear the colours of their sheet

**Context:** since engine 2.151.0 a fighter can be drawn with the sprites of another player (`spriteplayerno`, `readplayerid`). Decision 059 said that what is drawn always comes from the fighter's own sheet, with its own palette remaps. Kept as they were, these remaps were replayed on the other's sheet: a fighter in palette 2 drew the other in palette 2.

**Decision:** `Match.drawnRemaps` (`native/internal/game/palborrowed.go`) says which remaps a fighter, a helper, a shadow, a reflection or an afterimage is drawn with, from who is drawn and whose sprites.

```mermaid
flowchart TD
  D[a thing to draw] --> O{its own sprites?}
  O -->|yes| M[its own remaps]
  O -->|no| N{as many palettes<br/>in both sheets?}
  N -->|yes| M
  N -->|no| P{a helper without ownpal?}
  P -->|no| W[the remaps of the sprites' owner]
  P -->|yes| F[the first palette of the sheet]
```

**Reason:** Ikemen GO v1.0.0 swaps the palette map of what it draws into the sheet only when both have the same length (`SwapPalMap`, image.go:558-564), else it draws with the sheet's own map, set to the owner's palette when the sprites are borrowed (`animSpriteSetup`, char.go:7424-7437). Seen on v1.0.0 with `probe-borrow` and `probe-borrow-even`.

**Rejected alternative:** the owner's remaps in every case: wrong between two characters with as many palettes, a mirror match first.

**Known limits:** backlog item 215. **Amends** decision 059, "Whose sprites".
