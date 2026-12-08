---
date: 2026-12-08
status: accepted
---
# Android: the Go game as SDL's libmain.so, one renderer with an OpenGL ES 3 dialect

**Context:** Backlog item 093 (roadmap decision 051): build the game for Android, draw it with OpenGL ES 3 from the same renderer, drive it by touch and gamepad, and check it in CI on an emulator. The packaging toolchain was left to this item.

**Decision:**
- **Renderer:** the GL calls go through `native/internal/gfx/gl`, two build-tagged files that re-export the same names from go-gl's `v3.3-core` (desktop) or `v3.1/gles2` (tag `gles` or `android`), with the shader header, the SDL context attributes and the version name per dialect. A test requires both files to declare the same names. Linux builds the ES dialect too (`-tags gles,egl`), and `native/scripts/dialects.sh` compares the 26 deterministic captures of both builds: 0 pixels may differ.
- **Packaging:** as Ikemen GO's Android build (`build/build_android.sh`, `build/docker/android/Dockerfile` @ 54d4148a), the game is built with `-buildmode=c-shared` as `libmain.so` exporting `SDL_main`, which SDL's Java activity loads after `libSDL2.so` and `libSDL2_mixer.so`. The toolchain image (`native/android/Dockerfile`) builds SDL2 2.30.9 and SDL2_mixer 2.8.0 with the NDK for arm64-v8a (devices) and x86_64 (the emulator), and Gradle packages a debug-signed APK. SDL's Java sources come from the image's SDL sources, never copied into the repo. The program's output goes to logcat.
- **Game folder:** until item 048 adds the folder picker, it is the app's own external files folder (no permission, reachable over USB), passed as `-content`; an explicit `-content` in the launch arguments wins. Android plays fullscreen and in landscape by default.
- **Touch:** a cgo-free layout (`native/internal/touch`): directional pad, a b c / x y z, Start. It shows on the first touch, hides when a key or a gamepad button is used, drives the keyboard's player, and counts a tap shorter than a frame. Gamepads are SDL game controllers, as on desktop.
- **CI:** `.github/workflows/android.yml` builds the APK and runs `native/android/check.sh` in an x86_64 emulator: a quick versus match must be on screen under OpenGL ES 3, and a tap on the touch Start must pause it.

**Reason:** following Ikemen GO keeps the same SDL-based stack on every platform (decision 022 of the roadmap) and one renderer (decision 051). Building the ES dialect on Linux lets every CI run prove both dialects draw the same frames without a device.

**Rejected alternatives:** *gomobile* — it brings its own app and GL bindings, not SDL, so input, audio and windowing would be written twice. *Cloning Ikemen GO's Android wrapper project (ikemen-droid)* — another project's identity and build; SDL's own activity with a 40-line subclass is enough. *A second renderer copy for ES* — Ikemen GO keeps two files, but ours differ only in the import line and three values, so one shared code with a re-export package keeps one copy. *Pushing the test content into the external folder in CI* — the emulator's shell cannot write there since Android 11, so the check copies it into the app's internal folder (debug APK, `run-as`) and passes `-content`.
