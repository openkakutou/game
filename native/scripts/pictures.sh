#!/usr/bin/env bash
# The pictures of the reference matches (docs/differential.md): plays each match in the game and compares the ticks
# kept in its folder (pictures/tick-NNNN.png) with what is drawn now, without Ikemen GO.
#   native/scripts/pictures.sh [MATCHDIR...]              compare (default: every match that keeps pictures)
#   native/scripts/pictures.sh -keep N,N... MATCHDIR      draw these ticks and keep them in place of the old ones
# A tick that differs leaves dist/pictures/MATCH/tick-NNNN-{kept,drawn,difference}.png.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
native="$(cd "$here/.." && pwd)"
keep=""
if [ "${1:-}" = "-keep" ]; then
  keep="$2"; shift 2
  [ $# -eq 1 ] || { echo "-keep takes one match folder" >&2; exit 2; }
fi
names=()
if [ $# -gt 0 ]; then
  for match in "$@"; do names+=("$(basename "$match")"); done
else
  for pictures in "$native"/testdata/differential/*/pictures; do names+=("$(basename "$(dirname "$pictures")")"); done
fi

"$here/build.sh" linux
work="$native/.cache/pictures"
rm -rf "$work/content"
mkdir -p "$work/content"
cp -r "$native/../common" "$work/content/common"
cp -r "$native/testdata/reference/." "$work/content/"
# shellcheck source=../differential/record/drawing.sh
. "$native/differential/record/drawing.sh"
fetch_own_pictures "$work/content/chars"
put_pictures_lifebar "$work/content/data"
for name in "${names[@]}"; do
  match="$native/testdata/differential/$name"
  [ ! -f "$match/faces.txt" ] || add_match_faces "$match" "$work/content/data/fight.def" "$work/content/data/$name.def"
done

"$here/docker.sh" go build -o .cache/pictures/game-trace ./cmd/game-trace
exec "$here/docker.sh" bash scripts/pictures-inner.sh "$keep" "${names[@]}"
