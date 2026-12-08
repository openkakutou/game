#!/usr/bin/env bash
# Builds SDL2 and SDL2_mixer for one Android ABI into /opt/android-deps/<abi>
# (run by native/android/Dockerfile).  Usage: build-deps.sh <abi>
set -euo pipefail
abi="$1"; prefix="/opt/android-deps/$abi"; api=24
common=(-G Ninja -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_PREFIX="$prefix"
  -DCMAKE_TOOLCHAIN_FILE="$ANDROID_NDK_HOME/build/cmake/android.toolchain.cmake"
  -DANDROID_ABI="$abi" -DANDROID_PLATFORM="android-$api")
cmake -S /opt/sdl2-src -B "/tmp/sdl2-$abi" "${common[@]}" -DSDL_SHARED=ON -DSDL_STATIC=OFF -DSDL_TEST=OFF
cmake --build "/tmp/sdl2-$abi" && cmake --install "/tmp/sdl2-$abi"
cmake -S /opt/sdl2-mixer-src -B "/tmp/mixer-$abi" "${common[@]}" -DCMAKE_PREFIX_PATH="$prefix" -DCMAKE_FIND_ROOT_PATH="$prefix" \
  -DBUILD_SHARED_LIBS=ON -DSDL2MIXER_VENDORED=OFF -DSDL2MIXER_SAMPLES=OFF \
  -DSDL2MIXER_OPUS=OFF -DSDL2MIXER_FLAC=OFF -DSDL2MIXER_MOD=OFF -DSDL2MIXER_MIDI=OFF -DSDL2MIXER_WAVPACK=OFF \
  -DSDL2MIXER_VORBIS=STB -DSDL2MIXER_MP3=ON -DSDL2MIXER_MP3_MINIMP3=ON -DSDL2MIXER_MP3_MPG123=OFF
cmake --build "/tmp/mixer-$abi" && cmake --install "/tmp/mixer-$abi"
# go-gl's OpenGL ES binding loads its functions through EGL (build tag egl):
# the NDK has libEGL but no pkg-config file for it.
cat >"$prefix/lib/pkgconfig/egl.pc" <<PC
Name: egl
Description: Android NDK EGL
Version: 1.4
Libs: -lEGL
PC
rm -rf "/tmp/sdl2-$abi" "/tmp/mixer-$abi"
test -f "$prefix/lib/libSDL2.so" && test -f "$prefix/lib/libSDL2_mixer.so"
