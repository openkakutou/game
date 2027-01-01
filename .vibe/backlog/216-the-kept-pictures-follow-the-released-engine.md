---
status: todo
---
# The Kept Pictures Follow the Released Engine, Without Saying So

## Description
`native/scripts/pictures.sh` builds the game in Docker with the engine of `go.mod`, even when it is called with a `GOWORK` that names a local engine. With `-keep`, it then keeps pictures of the old engine as the reference (seen on 2027-01-01: the pictures of `probe-borrow-stop` were kept with the defect the local engine had corrected; the full comparison found it before the release).

## Acceptance Criteria
- [ ] Called with a `GOWORK` other than `off`, `pictures.sh` either draws with that engine or stops and says why
- [ ] `docs/differential.md` says which engine draws the kept pictures

## Notes
- `native/scripts/docker.sh` and `build.sh` choose the engine; `differential/video/video.sh` does use the local one.
