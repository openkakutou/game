#!/usr/bin/env bash
# One renderer, two dialects (backlog item 093): builds the OpenGL 3.3 core and
# the OpenGL ES 3 binaries, takes the deterministic captures of each
# (captures.sh) and fails when a capture differs by more than a rounding.
#   native/scripts/dialects.sh
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
"$here/build.sh" linux linux-gles
"$here/docker.sh" bash -c '
  set -euo pipefail
  scripts/captures.sh dist/openkakutou-linux-amd64 dist/captures-gl33 >/dev/null
  scripts/captures.sh dist/openkakutou-linux-amd64-gles dist/captures-gles >/dev/null
  grep -h "^renderer:" dist/captures-gl33/title-90.log dist/captures-gles/title-90.log
  # Largest difference allowed in a color channel, out of 255: the two dialects
  # share one shader, but the driver may round a translucent pixel to the next
  # value (kfm-cpu-750, the afterimages of a special move: 1233 pixels differ by
  # 1, llvmpipe, measured 2026-12-22; with engine 2.106.0 the same capture shows
  # 162 pixels that differ by 2, measured 2026-12-24). 1 in two captures of the
  # cpu match, 0 in the others.
  allowed=2
  failed=0
  for gl33 in dist/captures-gl33/*.png; do
    name="$(basename "$gl33" .png)"
    largest="$(convert "$gl33" "dist/captures-gles/$name.png" -compose difference -composite -format "%[fx:round(maxima*255)]" info:)"
    echo "$name: largest difference $largest"
    if [ "$largest" -gt "$allowed" ]; then failed=1; fi
  done
  exit $failed'
