#!/usr/bin/env bash
# Unzip a release zip and run its Linux program from there: once as the player
# finds it (no character yet), once with the fixture's characters and stage
# put in its folders.   Usage: package-check.sh ZIP
# The Windows and macOS programs are only checked to be in place.
set -euo pipefail
native="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
zip="$(realpath "${1:?usage: package-check.sh ZIP}")"
check="$native/dist/package-check"
rm -rf "$native/dist/package-check"
mkdir -p "$check"
unzip -q "$zip" -d "$check"
game="$check/OpenKakutou"
for f in openkakutou.exe SDL2.dll SDL2_mixer.dll README.txt LICENSE.txt licenses/SDL.txt common/common1.cns.zss common/fightfx.sff common/LICENSES.md chars stages lifebars screenpacks/default/screenpack.json modes/versus.jsonc; do
  test -e "$game/$f" || { echo "missing from the zip: $f"; exit 1; }
done
test -x "$game/openkakutou" || { echo "the Linux program is not executable"; exit 1; }

"$native/scripts/docker.sh" bash -c '
  set -euo pipefail
  Xvfb :99 -screen 0 1280x800x24 >/dev/null 2>&1 &
  xvfb=$!; trap "kill $xvfb 2>/dev/null || true" EXIT
  export DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1
  sleep 1
  check=/src/native/dist/package-check
  game=$check/OpenKakutou
  cd /
  "$game/openkakutou" -frames 60 -capture "$check/empty.png" 2>&1 | tee "$check/empty.log"
  ! grep -E "built-in|refused" "$check/empty.log" || { echo "a mode or the screenpack was not read from the folder"; exit 1; }
  cp -r /src/native/testdata/content/chars/* "$game/chars/"
  cp -r /src/native/testdata/content/stages/* "$game/stages/"
  "$game/openkakutou" -p1 fighter -p2 rival -s arena -frames 200 -capture "$check/match.png" 2>&1 | tee "$check/match.log"
  for shot in empty match; do
    colours=$(identify -format %k "$check/$shot.png")
    echo "$shot: $colours colours"
    [ "$colours" -gt 20 ] || { echo "$shot.png is blank"; exit 1; }
  done
'
