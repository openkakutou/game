#!/usr/bin/env bash
# Deterministic in-program screenshots of a Linux build, for comparing two
# renderers pixel by pixel (backlog item 071): every capture is taken with
# -frames N -capture, so no key press and no clock is involved.
#   native/scripts/captures.sh <binary> <out dir>
# Runs inside the native toolchain container (native/scripts/docker.sh).
# Compare two runs with:
#   compare -metric AE <a>/<name>.png <b>/<name>.png null:
set -euo pipefail
bin="$1"; out="$2"
rm -rf "$out"; mkdir -p "$out"
Xvfb :98 -screen 0 1280x800x24 >/dev/null 2>&1 &
xvfb=$!; trap 'kill $xvfb 2>/dev/null || true' EXIT
export DISPLAY=:98 LIBGL_ALWAYS_SOFTWARE=1
sleep 1

# The game writes config/ on first launch: each run reads a fresh copy.
fixture="$out/.fixture"; reference="$out/.reference"
cp -r testdata/content "$fixture"
mkdir -p "$reference"; cp -r testdata/reference/chars testdata/reference/stages testdata/reference/common "$reference/"

shot() { # name content frames args...
  local name="$1" content="$2" frames="$3"; shift 3
  rm -rf "$content/config"
  "$bin" "$@" -content "$content" -width 960 -height 720 -frames "$frames" -capture "$out/$name.png" >"$out/$name.log" 2>&1
}
# The first frames depend on how fast the files load: none is taken before 90.
shot title-90 "$fixture" 90
shot title-180 "$fixture" 180
for frames in 120 240 600 900; do
  shot fixture-match-$frames "$fixture" $frames fighter rival -s arena -rounds 1
  shot kfm-match-$frames "$reference" $frames kfm kfm_zss -s stage0 -rounds 1 -maxpowermode
done
# Two CPUs fighting: hits, sparks, blends, palette effects, the screen shake.
for frames in 250 350 450 550 650 750 850 950; do
  shot kfm-cpu-$frames "$reference" $frames kfm kfm_zss -s stage0 -rounds 1 -maxpowermode -p1.ai 8 -p2.ai 8
  shot fixture-cpu-$frames "$fixture" $frames fighter rival -s arena -rounds 1 -p1.ai 8 -p2.ai 8
done
rm -rf "$fixture" "$reference"
ls "$out"/*.png
