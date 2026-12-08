#!/usr/bin/env bash
# Build the Android APK (backlog item 093) into native/dist/openkakutou-android-debug.apk:
# the Go game as libmain.so for each ABI (arm64-v8a for devices, x86_64 for
# the emulator), next to SDL2 and SDL2_mixer, packaged and signed with the
# debug key by Gradle. Runs in the Android toolchain image (native/android/Dockerfile),
# built on first use like docker.sh's.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
image="${QV_ANDROID_IMAGE:-openkakutou-android:$(cat "$here/android/Dockerfile" "$here/android/build-deps.sh" | sha256sum | cut -c1-12)}"
if ! docker image inspect "$image" >/dev/null 2>&1; then
  docker build -t "$image" -f "$here/android/Dockerfile" "$here/android"
fi
mkdir -p "$here/.cache/go-mod" "$here/.cache/go-build" "$here/.cache/gradle" "$here/dist"
exec docker run --rm --user "$(id -u):$(id -g)" \
  -e HOME=/tmp -e GOMODCACHE=/src/native/.cache/go-mod -e GOCACHE=/src/native/.cache/go-build \
  -e GRADLE_USER_HOME=/src/native/.cache/gradle \
  -v "$here":/src/native -w /src/native "$image" bash -c '
set -euo pipefail
api=24
jni=android/app/src/main/jniLibs
rm -rf "$jni"
for abi in arm64-v8a x86_64; do
  case "$abi" in
    arm64-v8a) goarch=arm64; triple=aarch64-linux-android ;;
    x86_64) goarch=amd64; triple=x86_64-linux-android ;;
  esac
  deps=/opt/android-deps/$abi
  mkdir -p "$jni/$abi"
  # gles2 + egl: the renderer'\''s OpenGL ES dialect, its functions loaded through EGL.
  CGO_ENABLED=1 GOOS=android GOARCH=$goarch \
  CC="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/${triple}${api}-clang" \
  PKG_CONFIG_LIBDIR="$deps/lib/pkgconfig" CGO_LDFLAGS="-L$deps/lib" \
    go build -tags egl -buildmode=c-shared -trimpath -ldflags=-s -o "$jni/$abi/libmain.so" ./cmd/openkakutou
  rm -f "$jni/$abi/libmain.h"
  cp "$deps/lib/libSDL2.so" "$deps/lib/libSDL2_mixer.so" "$jni/$abi/"
done
(cd android && gradle --no-daemon -q assembleDebug)
cp android/app/build/outputs/apk/debug/app-debug.apk dist/openkakutou-android-debug.apk
ls -l dist/openkakutou-android-debug.apk
'
