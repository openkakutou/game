---
status: todo
depends_on: []
---
# The number over a fighter that a Tag change brings in

## Description
`common/tag.zss:55-71` draws an effect named with `GO` over the fighter that comes in: actions 5600 to 5608 of Ikemen GO v1.0.0's `data/gofx`. Our own `common/gofx/`, made by `tools/common-assets` and read by both builds, holds the effects of a dizziness and of a broken guard (5300 to 5308, 5400 to 5402, 5410) but not these, so a player who adds nothing sees no number.

Ikemen GO's `data/gofx` is not to be copied here before its licence is known to allow it.

## Acceptance Criteria
- [ ] `common/gofx/` holds the actions 5600 to 5608, made by `tools/common-assets`
- [ ] A Tag change shows the number over the fighter that comes in, natively and on the web
