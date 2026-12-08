---
status: done
depends_on: [071, 084, 085, 086, 087, 088, 089, 090, 091, 092]
---
# Android build: OpenGL ES 3 renderer path and APK

## Description
Roadmap decision `051`: Android ships after the complete game. Add an OpenGL ES 3 path to the native renderer of item 071 in `internal/gfx` (same code, GLSL ES 300 shaders next to GLSL 330 core), build the game for Android (arm64, and the ABIs the toolchain framing settles), package an APK, and map touch and gamepad input. The packaging toolchain (SDL2's Android project, gomobile or another) is settled by a spike in this item's framing. Folder access is item 048.

## Acceptance Criteria
- [ ] One renderer draws the same frames under OpenGL 3.3 core and OpenGL ES 3 (screenshot comparison on the visual fixtures)
- [ ] CI builds a signed debug APK
- [ ] The APK starts a match in an Android emulator in CI
- [ ] A gamepad and an on-screen touch layout drive a match

## Notes
Real-device verification is item 094.
