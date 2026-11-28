---
status: todo
depends_on: [071, 027, 093]
---
# Vulkan backend for the native renderer, OpenGL as fallback

## Description
Decision 033 (amending decision 028 point 3): Vulkan becomes the native renderer's default backend on every native target, with OpenGL as the fallback. Ikemen GO ships a Vulkan 1.3 renderer next to OpenGL 3.3 and OpenGL ES 3.2 (`src/render_vk.go`, through `github.com/Eiton/vulkan`; the only renderer on iOS). Add a Vulkan backend inside `internal/gfx`, drawing the same 2D screens and 3D characters as the OpenGL backend: Windows and Linux directly, Android where the device offers Vulkan, macOS through MoltenVK. OpenGL 3.3 core (desktop) and OpenGL ES 3 (Android, item 093) remain the fallback when Vulkan is unavailable or fails to start.

Start by deciding whether a `Renderer` interface is introduced inside `gfx` and how both backends are kept at parity.

## Acceptance Criteria
- [ ] A Vulkan backend renders every screen and a match, 2D and 3D characters, with the same `-capture` screenshots as OpenGL (within the 071 tolerance)
- [ ] Vulkan is the default; `video.json` can select OpenGL; an unavailable or failing Vulkan falls back to OpenGL (OpenGL ES 3 on Android) with a notice
- [ ] The Android build (item 093) and the macOS build (MoltenVK) run on Vulkan
- [ ] The frame-budget benchmark (item 025) runs on both backends

## Notes
- 2026-11-28: scheduled by decision 033: no longer behind a trigger, done right after the Android build (item 093).
