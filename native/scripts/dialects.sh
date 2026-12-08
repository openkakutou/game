#!/usr/bin/env bash
# One renderer, two dialects (backlog item 093): builds the OpenGL 3.3 core and
# the OpenGL ES 3 binaries, takes the deterministic captures of each
# (captures.sh) and fails when a capture differs.
#   native/scripts/dialects.sh
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
"$here/build.sh" linux linux-gles
"$here/docker.sh" bash -c '
  set -euo pipefail
  scripts/captures.sh dist/openkakutou-linux-amd64 dist/captures-gl33 >/dev/null
  scripts/captures.sh dist/openkakutou-linux-amd64-gles dist/captures-gles >/dev/null
  grep -h "^renderer:" dist/captures-gl33/title-90.log dist/captures-gles/title-90.log
  # Differing pixels allowed per capture: llvmpipe draws the 26 captures of both
  # dialects identically (0 differing pixels each, measured 2026-12-08).
  tolerance=0
  failed=0
  for gl33 in dist/captures-gl33/*.png; do
    name="$(basename "$gl33" .png)"
    differing="$(compare -metric AE "$gl33" "dist/captures-gles/$name.png" null: 2>&1 || true)"
    echo "$name: $differing differing pixels"
    if [ "$differing" -gt "$tolerance" ]; then failed=1; fi
  done
  exit $failed'
