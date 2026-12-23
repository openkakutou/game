#!/usr/bin/env bash
# Build SDL2 and SDL2_mixer from their official sources on a Mac, with the
# mixer's built-in decoders (Ogg Vorbis, MP3, FLAC, WAV) only. Homebrew's
# SDL2_mixer needs some twenty libraries, one of them (readline) under the GPL,
# which cannot be shipped with the game.   Usage: mac-sdl.sh PREFIX
# Same versions as the Windows DLLs (native/Dockerfile).
set -euo pipefail
prefix="${1:?usage: mac-sdl.sh PREFIX}"
work="$(mktemp -d)"
trap 'rm -rf "${work:?}"' EXIT

fetch() { # URL SHA256 FOLDER
  curl -fsSL --retry 3 -o "$work/source.tgz" "$1"
  echo "$2  $work/source.tgz" | shasum -a 256 -c -
  tar -xzf "$work/source.tgz" -C "$work"
  test -d "$work/$3"
}
build() { # FOLDER [CMAKE OPTION...]
  local source="$work/$1"; shift
  cmake -S "$source" -B "$source/build" -DCMAKE_BUILD_TYPE=Release \
    -DCMAKE_INSTALL_PREFIX="$prefix" -DCMAKE_PREFIX_PATH="$prefix" \
    -DCMAKE_INSTALL_NAME_DIR="$prefix/lib" -DCMAKE_OSX_DEPLOYMENT_TARGET=11.0 \
    -DCMAKE_POLICY_VERSION_MINIMUM=3.5 "$@"
  cmake --build "$source/build" --parallel
  cmake --install "$source/build"
}

fetch https://github.com/libsdl-org/SDL/releases/download/release-2.30.9/SDL2-2.30.9.tar.gz \
  24b574f71c87a763f50704bbb630cbe38298d544a1f890f099a4696b1d6beba4 SDL2-2.30.9
build SDL2-2.30.9 -DSDL_STATIC=OFF -DSDL_TEST=OFF
fetch https://github.com/libsdl-org/SDL_mixer/releases/download/release-2.8.0/SDL2_mixer-2.8.0.tar.gz \
  1cfb34c87b26dbdbc7afd68c4f545c0116ab5f90bbfecc5aebe2a9cb4bb31549 SDL2_mixer-2.8.0
build SDL2_mixer-2.8.0 -DSDL2MIXER_SAMPLES=OFF -DSDL2MIXER_MOD=OFF -DSDL2MIXER_MIDI=OFF \
  -DSDL2MIXER_OPUS=OFF -DSDL2MIXER_WAVPACK=OFF
