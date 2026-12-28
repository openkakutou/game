---
status: done
depends_on: []
---
# The hit counter is a frame early

## Description
On the film of Kakou's super beside Ikemen GO v1.0.0 (2026-12-28), our counter went from 4 to 5 a frame before Ikemen GO's, with the damage of the fourth hit, and its shake was a frame ahead. Ikemen GO steps its lifebar after the fighters have acted and before it finds the hits of the tick (`system.go:2879-2889`); the game read the counts after them.

## Acceptance Criteria
- [x] The counter, its damage and the life bar's trailing part read what Ikemen GO v1.0.0 reads (`Context.BeforeHits`, engine v2.118.0), seen on a film
- [x] A test holds it
