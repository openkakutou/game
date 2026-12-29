#!/usr/bin/env bash
# Deterministic in-program screenshots of a Linux build, for comparing two
# renderers pixel by pixel (backlog item 071): every capture is taken with
# -frames N -capture, so no key press and no clock is involved.
#   native/scripts/captures.sh <binary> <out dir>
# CAPTURE_DISPLAY is the X display it opens, 98 by default: two runs at once need two.
# Runs inside the native toolchain container (native/scripts/docker.sh).
# Compare two runs with:
#   compare -metric AE <a>/<name>.png <b>/<name>.png null:
set -euo pipefail
bin="$1"; out="$2"
rm -rf "$out"; mkdir -p "$out"
display=":${CAPTURE_DISPLAY:-98}"
Xvfb "$display" -screen 0 1280x800x24 >/dev/null 2>&1 &
xvfb=$!; trap 'kill $xvfb 2>/dev/null || true' EXIT
export DISPLAY="$display" LIBGL_ALWAYS_SOFTWARE=1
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
# A 3D character (the mannequin, which needs the common states of the
# reference content) against Kung Fu Man on each side, with and without the
# Clsn boxes (-clsn): the 3D body stands where its boxes are and faces the
# opponent on both sides; the boxes of a sprite fighter follow its sprites.
cp -r testdata/model3d/mannequin "$reference/chars/mannequin"
shot mannequin-p1-240 "$reference" 240 mannequin kfm -s stage0 -rounds 1
shot mannequin-p1-clsn-240 "$reference" 240 mannequin kfm -s stage0 -rounds 1 -clsn
shot mannequin-p2-clsn-240 "$reference" 240 kfm mannequin -s stage0 -rounds 1 -clsn
shot fixture-clsn-240 "$fixture" 240 fighter rival -s arena -rounds 1 -clsn
# A mirror match of a 3D character: the second fighter wears the second palette.
shot mannequin-mirror-240 "$reference" 240 mannequin mannequin -s stage0 -rounds 1
# The same in the cartoon look, which the file of a model asks for: the mannequin's with that property added.
cp -r "$reference/chars/mannequin" "$reference/chars/cartoon"
mv "$reference/chars/cartoon/mannequin.def" "$reference/chars/cartoon/cartoon.def"
perl -0777 -i -pe '
  my ($length) = unpack("x12 V", $_);
  my $json = substr($_, 20, $length);
  $json =~ s/"rootBone"/"cartoon":{"outline":0.02},"rootBone"/ or die "no rootBone in the model\n";
  $json .= " " x (-length($json) % 4);
  substr($_, 12, 8 + $length) = pack("V", length $json) . "JSON" . $json;
  substr($_, 8, 4) = pack("V", length $_);' "$reference/chars/cartoon/mannequin.glb"
shot cartoon-mirror-240 "$reference" 240 cartoon cartoon -s stage0 -rounds 1
# A 3D stage (a small model of flat colours, testdata/stage3d, no art): the floor, the wall, a
# textured and a masked quad, a mirrored and a back-facing single-sided quad, a skinned quad, then a
# blended and an additive one over them. The fighters stand in front of it.
cp testdata/stage3d/hall3d.def testdata/stage3d/hall3d.glb "$fixture/stages/"
shot hall3d-240 "$fixture" 240 fighter rival -s hall3d -rounds 1
# Probe pixels (960x720) of the capture, within 16 of the colour measured on the software renderer:
# the mirrored single-sided quad is seen (magenta), the single-sided quad that faces away is not
# (the wall shows where it would be), the additive quad adds up to yellow, the skinned quad follows its joint (orange, top right).
colour() { # capture x y r g b
  local rgb r g b wr="$4" wg="$5" wb="$6" d
  rgb="$(convert "$out/$1.png" -format "%[fx:int(255*p{$2,$3}.r)] %[fx:int(255*p{$2,$3}.g)] %[fx:int(255*p{$2,$3}.b)]" info:)"
  read -r r g b <<<"$rgb"
  for d in "$((r - wr))" "$((g - wg))" "$((b - wb))"; do
    [ "${d#-}" -le 16 ] || { echo "$1: pixel ($2,$3) is $r,$g,$b, want $wr,$wg,$wb (+-16)" >&2; exit 1; }
  done
}
colour hall3d-240 100 280 243 90 230
colour hall3d-240 20 280 210 161 136
colour hall3d-240 800 300 255 255 138
colour hall3d-240 790 60 255 194 90
# The 3D body must be drawn: probe pixels of the captures (960x720) are the
# mannequin's orange where its body is and the stage's blue where it is not,
# on the right (first capture) and facing left (second, away from the Clsn outlines).
probe() { # capture x y orange|blue|notorange
  local rgb r g b
  rgb="$(convert "$out/$1.png" -format "%[fx:int(255*p{$2,$3}.r)] %[fx:int(255*p{$2,$3}.g)] %[fx:int(255*p{$2,$3}.b)]" info:)"
  read -r r g b <<<"$rgb"
  case "$4" in
    orange) [ "$r" -ge 130 ] && [ "$g" -ge 60 ] && [ "$g" -le 130 ] && [ "$b" -le 50 ] ;;
    blue) [ "$b" -ge 70 ] && [ "$r" -le 40 ] ;;
    notorange) [ "$r" -le 60 ] ;;
  esac || { echo "$1: pixel ($2,$3) is $r,$g,$b, want $4" >&2; exit 1; }
}
for at in 262,290 270,200 250,420; do probe mannequin-p1-240 "${at%,*}" "${at#*,}" orange; done
for at in 600,150 450,300 100,600; do probe mannequin-p1-240 "${at%,*}" "${at#*,}" blue; done
for at in 700,200 690,300 760,480; do probe mannequin-p2-clsn-240 "${at%,*}" "${at#*,}" orange; done
for at in 850,300 500,150 100,600; do probe mannequin-p2-clsn-240 "${at%,*}" "${at#*,}" blue; done
# The mirror: the first fighter is orange, the second is not (blue and yellow).
for at in 262,290 270,200; do probe mannequin-mirror-240 "${at%,*}" "${at#*,}" orange; done
for at in 700,200 690,300; do probe mannequin-mirror-240 "${at%,*}" "${at#*,}" notorange; done
# The cartoon look, facing right then left: the outline on both sides of a leg, the lit tone and the darker one.
for at in 239,350 296,350 661,350 718,350; do colour cartoon-mirror-240 "${at%,*}" "${at#*,}" 28 26 48; done
colour cartoon-mirror-240 270 330 204 103 11
colour cartoon-mirror-240 245 330 169 86 10
colour cartoon-mirror-240 690 330 13 64 204
colour cartoon-mirror-240 705 330 11 54 188
rm -rf "$fixture" "$reference"
ls "$out"/*.png
