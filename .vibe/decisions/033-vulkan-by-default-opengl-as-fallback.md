---
date: 2026-11-28
status: accepted
---
# Vulkan is the native renderer's default backend, OpenGL its fallback

**Context:** Decision `028` (point 3) deferred Vulkan (item 072) until a trigger fired, and roadmap decision `051` kept it deferred when it scheduled Android. The Product Owner settled it on 2026-11-28: the game will need Vulkan in any case, with an OpenGL fallback.

**Decision:** This amends `028` point 3 and roadmap `051`'s Vulkan line; the rest of both stands (OpenGL 3.3 core first, item 071; the OpenGL ES 3 path for Android, item 093).
- Item 072 is scheduled, no longer behind a trigger: right after the Android build (item 093), so the backend is written once for desktop and Android.
- **Vulkan is the default** on every native target: Windows and Linux directly, Android where the device offers Vulkan, macOS through MoltenVK. **OpenGL is the fallback**: OpenGL 3.3 core on desktop, OpenGL ES 3 on Android, used when Vulkan is unavailable or fails to start, and selectable in `video.json`. This is how Ikemen GO offers its renderers (`Video.RenderMode`, OpenGL ES 3.2 or Vulkan 1.3 on Android, `src/util_android.go:150-161` at `54d4148a`).
- Both backends draw the same frames, checked by the `-capture` screenshots and the frame-budget benchmark (item 025) on both.

**Reason:** Product Owner direction: Vulkan matters for performance (2026-11-28). Also, OpenGL is deprecated on macOS and absent on iOS; a Vulkan backend with an OpenGL fallback covers every target Ikemen GO covers.

**Rejected alternatives:** *Keep the triggers of `028`* — the Product Owner wants Vulkan regardless. *Vulkan only* — machines and devices without a working Vulkan driver would not run the game. *Vulkan before the Android build* — the Android path (item 093) would then be written against two backends at once.
