#!/usr/bin/env bash
# Runs inside the native toolchain container, for pictures.sh: pictures-inner.sh TICKS_TO_KEEP MATCH...
set -euo pipefail
keep="$1"; shift
work=.cache/pictures
out=dist/pictures
# Largest difference allowed in a color channel, out of 255: a driver may round a translucent pixel to the next value
# (dialects.sh, which measured it).
allowed=2
Xvfb :96 -screen 0 1280x800x24 >/dev/null 2>&1 &
xvfb=$!; trap 'kill $xvfb 2>/dev/null || true' EXIT
export DISPLAY=:96 LIBGL_ALWAYS_SOFTWARE=1 LP_NUM_THREADS=2
sleep 1

draw() { # match ticks: draws them in $out/match
  local match="testdata/differential/$1" shots="$out/$1" fight=data/fight.def
  [ ! -f "$work/content/data/$1.def" ] || fight="data/$1.def"
  rm -rf "$shots"; mkdir -p "$shots"
  rm -f "$work/$1.replay"
  "$work/game-trace" replay -match "$match" -content testdata/reference -out "$work/$1.replay" >/dev/null || return 1
  timeout 600 dist/openkakutou-linux-amd64 -content "$work/content" -fight "$fight" -width 640 -height 480 \
    -nosound -nojoy -replay "$work/$1.replay" -shots "$shots" -shotticks "$2" >"$shots/run.log" 2>&1 ||
    { echo "$1: the game stopped" >&2; tail -5 "$shots/run.log" >&2; return 1; }
}

compare_match() { # match
  local kept="testdata/differential/$1/pictures" failed=0 picture name ticks largest
  ticks="$(cd "$kept" && printf '%s\n' tick-*.png | sed 's/tick-0*\([0-9]*\)\.png/\1/' | paste -sd,)"
  draw "$1" "$ticks" || return 1
  for picture in "$kept"/tick-*.png; do
    name="$(basename "$picture" .png)"
    if [ ! -f "$out/$1/$name.png" ]; then
      echo "$1 $name: not drawn"; failed=1; continue
    fi
    mv "$out/$1/$name.png" "$out/$1/$name-drawn.png"
    if [ "$(identify -format %wx%h "$picture")" != "$(identify -format %wx%h "$out/$1/$name-drawn.png")" ]; then
      echo "$1 $name: not the size of the kept one"; failed=1; continue
    fi
    largest="$(convert "$picture" "$out/$1/$name-drawn.png" -compose difference -composite -format "%[fx:round(maxima*255)]" info:)"
    if [ "$largest" -le "$allowed" ]; then
      rm "$out/$1/$name-drawn.png"; continue
    fi
    echo "$1 $name: differs, by $largest at most (see native/dist/pictures/$1)"
    cp "$picture" "$out/$1/$name-kept.png"
    convert "$picture" "$out/$1/$name-drawn.png" -compose difference -composite -auto-level "$out/$1/$name-difference.png"
    failed=1
  done
  [ "$failed" = 0 ] && echo "$1: ticks $ticks as kept"
  return "$failed"
}

if [ -n "$keep" ]; then
  draw "$1" "$keep"
  kept="testdata/differential/$1/pictures"
  for tick in ${keep//,/ }; do
    [ -f "$(printf '%s/tick-%04d.png' "$out/$1" "$tick")" ] || { echo "$1 has no tick $tick to keep" >&2; exit 1; }
  done
  mkdir -p "$kept"; rm -f "$kept"/tick-*.png
  for picture in "$out/$1"/tick-*.png; do
    convert "$picture" -strip -define png:compression-level=9 "$kept/$(basename "$picture")"
  done
  ls "$kept"
  exit
fi

# Three matches at a time.
failed=0
running=()
for match in "$@"; do
  if [ "${#running[@]}" -ge 3 ]; then
    wait "${running[0]}" || failed=1
    running=("${running[@]:1}")
  fi
  compare_match "$match" &
  running+=($!)
done
for job in "${running[@]}"; do wait "$job" || failed=1; done
exit "$failed"
