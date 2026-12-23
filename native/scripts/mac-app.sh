#!/usr/bin/env bash
# Build OpenKakutou.app on a Mac, with the SDL2 libraries inside, so it runs
# without Homebrew.   Usage: mac-app.sh VERSION
# Needs: brew install cmake pkg-config dylibbundler (SDL2 is built by mac-sdl.sh)
# Writes native/dist/OpenKakutou.app.tar (a tar keeps the program executable).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
version="${1:?usage: mac-app.sh VERSION}"
app="dist/OpenKakutou.app"
sdl="$PWD/dist/mac-sdl"
if [ ! -e "$sdl/lib/pkgconfig/SDL2_mixer.pc" ]; then
  scripts/mac-sdl.sh "$sdl"
fi
export PKG_CONFIG_PATH="$sdl/lib/pkgconfig" MACOSX_DEPLOYMENT_TARGET=11.0
rm -rf dist/OpenKakutou.app
mkdir -p "$app/Contents/MacOS"
CGO_CFLAGS="-I$sdl/include -I$sdl/include/SDL2" CGO_LDFLAGS="-L$sdl/lib" \
  go build -o "$app/Contents/MacOS/openkakutou" ./cmd/openkakutou
sed "s/@VERSION@/${version#v}/g" packaging/Info.plist > "$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist"
# dylibbundler asks where a library it cannot find is: no input, so it fails.
dylibbundler --search-path "$sdl/lib" --overwrite-dir --bundle-deps --create-dir \
  --fix-file "$app/Contents/MacOS/openkakutou" \
  --dest-dir "$app/Contents/libs" --install-path @executable_path/../libs/ < /dev/null
# Changing a library's paths breaks its signature, and an Apple silicon Mac
# refuses an unsigned program: sign for this machine only ("-").
codesign --force --deep --sign - "$app"
if otool -L "$app/Contents/MacOS/openkakutou" "$app"/Contents/libs/*.dylib | grep -E '^[[:space:]]+(/opt/homebrew|/usr/local|/Users)'; then
  echo "OpenKakutou.app still needs a library of this Mac" >&2
  exit 1
fi
"$app/Contents/MacOS/openkakutou" -h > /dev/null
tar -cf dist/OpenKakutou.app.tar -C dist OpenKakutou.app
