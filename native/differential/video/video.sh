#!/usr/bin/env bash
# Turns a recorded differential match into a frame-stepped side-by-side video,
# Ikemen GO on the left and OpenKakutou on the right (docs/fidelity-videos.md).
#
#   differential/video/video.sh -w WORKDIR [-r RELEASE] [-pictures] MATCHDIR -out video.mp4
#   differential/video/video.sh -w WORKDIR -pictures MATCHDIR           the images alone, in WORKDIR/frames
#   differential/video/video.sh -w WORKDIR -pictures -at N,N... MATCHDIR    those of these ticks, however far
#   differential/video/video.sh ... -boxes ...                          both with their hit and hurt boxes shown
#
# RELEASE is a release of Ikemen GO by its tag: "v1.0.0", the reference and the
# default, another stable one, or "nightly".
#
# With -pictures both draw the lifebar of the kept pictures (testdata/pictures/lifebar) and the effects of the game's
# common/, so that nothing but the two programs differs (docs/differential.md).
#
# Run it from native/. It needs gh (logged in), curl, docker, go, unzip and
# sha256sum, and writes video.mp4 and video.captions.txt (the credits of the
# characters, stage and lifebar). It touches nothing in MATCHDIR. WORKDIR
# holds the Ikemen GO release (kept by record.sh too), the captured images
# and the Go caches; the images of a long match take a few hundred MB.
set -euo pipefail

usage() {
	echo "usage: $0 -w WORKDIR [-r RELEASE] [-pictures [-at TICK,TICK...]] [-boxes] MATCHDIR -out VIDEO.mp4" >&2
	exit 2
}

work=""
release="v1.0.0"
out=""
pictures=""
at=""
boxes=""
args=()
while [ $# -gt 0 ]; do
	case "$1" in
	-w) work="${2:-}"; shift 2 || usage ;;
	-r) release="${2:-}"; shift 2 || usage ;;
	-pictures) pictures=1; shift ;;
	-boxes) boxes=1; shift ;;
	-at) at="${2:-}"; shift 2 || usage ;;
	-out) out="${2:-}"; shift 2 || usage ;;
	*) args+=("$1"); shift ;;
	esac
done
[ -n "$work" ] && [ ${#args[@]} -eq 1 ] || usage
case "$out" in
*.mp4) ;;
"") [ -n "$pictures" ] || usage ;;
*) usage ;;
esac
# Ticks apart make no video.
[ -z "$at" ] || { [ -n "$pictures" ] && [ -z "$out" ]; } || usage

native="$(pwd)"
[ -f "$native/differential/video/video.sh" ] || { echo "run $0 from native/" >&2; exit 2; }
match="$(cd "${args[0]}" && pwd)"
mkdir -p "$work"
work="$(cd "$work" && pwd)"
if [ -n "$out" ]; then
	mkdir -p "$(dirname "$out")"
	out="$(cd "$(dirname "$out")" && pwd)/$(basename "$out")"
fi
# shellcheck source=../record/ikemen.sh
. "$native/differential/record/ikemen.sh"

# Ikemen GO draws a screenshot per simulation tick at most 999 times
# (image.go: the numbers go from 000 to 998).
# shortcut: a video has at most 999 frames, when Ikemen GO names more screenshots.
max_frames=999

# The recording image of the fidelity-video skill (Go, SDL2, Xvfb, ffmpeg and
# fonts): the same tag, so that the two share it.
skill="$native/../.claude/skills/fidelity-video/scripts"
base="openkakutou-native:$(sha256sum "$native/Dockerfile" | cut -c1-12)"
docker image inspect "$base" >/dev/null 2>&1 || docker build -t "$base" -f "$native/Dockerfile" "$native"
video_image="okvideo:$(sha256sum "$skill/Dockerfile" | cut -c1-12)"
docker image inspect "$video_image" >/dev/null 2>&1 || docker build --build-arg BASE="$base" -t "$video_image" -f "$skill/Dockerfile" "$skill"

# The kept pictures are 4:3 (scripts/pictures-inner.sh): in a wider window, Ikemen GO moves the fighters 40 pixels aside
# in a zoom, and colors the black sides in a flash.
[ -z "$pictures" ] || ikemen_size=(960 720)
fetch_ikemen "$release"
ikemen_setup "$match"
$trace replay -match "$match" -out "$work/match.replay" >/dev/null

# Ikemen GO side: it plays the replay, one image per tick (okgame.lua).
rm -f "$ikemen"/Ikemen_GO[0-9]*.png
fight=data/fight.def
if [ -n "$pictures" ]; then
	fight=data/pictures/fight.def
	put_pictures_lifebar "$ikemen/data/pictures"
	if [ -f "$match/faces.txt" ]; then
		add_match_faces "$match" "$native/testdata/pictures/lifebar/fight.def" "$ikemen/$fight"
	fi
	cp "$native/../common/gofx/"* "$ikemen/data/gofx/"
	lifebar_args=(-fight "$fight")
fi
run_ikemen "$work/ikemen.stdout" 900 -e OK_SHOTS=1 -e OK_SHOTS_AT="$at" -e OK_BOXES="$boxes"
grep -q '^OKSHOT ' "$work/ikemen.stdout" || { echo "Ikemen GO shot no image, see $work/ikemen.stdout" >&2; exit 1; }

# Game side: the game plays the same match as a replay, one image per tick,
# with Ikemen GO's lifebar. The content is a copy: the game writes its config.
content="$work/content"
rm -rf "$content" "$work/okshots"
mkdir -p "$content"
cp -r "$native/../common" "$content/common" # the sparks and the action messages, which the reference has not
cp -r "$reference/chars" "$reference/stages" "$reference/common" "$content/"
cp -r "$ikemen/data" "$ikemen/font" "$content/"
fetch_own_pictures "$content/chars"
if [ -n "$pictures" ]; then
	rm -rf "$content/data/pictures"
	cp -r "$ikemen/data/pictures" "$content/data/pictures"
fi
go run ./cmd/game-trace replay -match "$match" -content "$reference" -out "$work/game.replay"
# With a Go workspace (GOWORK), the game is built on the libraries it names, each mounted at its own path.
source_dir=/src/native
mounts=(-v "$native":/src/native:ro -v "$native/../common":/src/common:ro -e GOWORK=off)
workspace="$(go env GOWORK)"
if [ -n "$workspace" ] && [ "$workspace" != off ]; then
	source_dir="$native"
	touch "$workspace.sum" # go writes it in place
	mounts=(-v "$workspace:$workspace:ro" -v "$workspace.sum:$workspace.sum" -e GOWORK="$workspace" -v "$(realpath "$native/../common"):$(realpath "$native/../common"):ro")
	while read -r dir; do
		mounts+=(-v "$dir:$dir:ro")
	done < <(go list -m -f '{{.Dir}}')
fi
docker run --rm --user "$(id -u):$(id -g)" \
	-e HOME=/tmp -e GOMODCACHE=/w/gocache/go-mod -e GOCACHE=/w/gocache/go-build \
	-e LIBGL_ALWAYS_SOFTWARE=1 -e DISPLAY=:99 \
	"${mounts[@]}" -v "$work":/w -w "$source_dir" \
	-e AT="$at" -e BOXES="$boxes" -e FIGHT="$fight" -e WIDTH="${ikemen_size[0]}" -e HEIGHT="${ikemen_size[1]}" "$video_image" bash -c '
		set -euo pipefail
		go build -o /w/openkakutou ./cmd/openkakutou
		Xvfb :99 -screen 0 1280x720x24 >/dev/null 2>&1 &
		sleep 1
		timeout 1800 /w/openkakutou -content /w/content -fight "$FIGHT" -width "$WIDTH" -height "$HEIGHT" \
			-nosound -nojoy -replay /w/game.replay -shots /w/okshots ${AT:+-shotticks "$AT"} ${BOXES:+-clsn}' >"$work/okgame.stdout"
grep -q '^OKSHOT ' "$work/okgame.stdout" || { echo "the game shot no image, see $work/okgame.stdout" >&2; exit 1; }

# These ticks alone: the pictures of both under the number of the tick.
if [ -n "$at" ]; then
	rm -rf "$work/frames"
	mkdir -p "$work/frames/ikemen" "$work/frames/okgame"
	mapfile -t shot_ticks < <(sed -n 's/^OKSHOT \([0-9]*\).*/\1/p' "$work/ikemen.stdout")
	shot=0
	for picture in "$ikemen"/Ikemen_GO[0-9]*.png; do
		name="$(printf '%04d.png' "${shot_ticks[$shot]}")"
		cp "$picture" "$work/frames/ikemen/$name"
		cp "$work/okshots/tick-$name" "$work/frames/okgame/$name"
		shot=$((shot + 1))
	done
	asked="$(tr ',' '\n' <<<"$at" | sort -un | wc -l)"
	[ "$shot" -eq "$asked" ] || { echo "Ikemen GO gave $shot images of the $asked asked" >&2; exit 1; }
	echo "$shot images of each in $work/frames"
	exit
fi

# One image per tick on both sides, a missing one repeating the previous.
frames="$(go run ./cmd/game-trace video-frames \
	-ikemen-out "$work/ikemen.stdout" -ikemen-shots "$ikemen/Ikemen_GO*.png" \
	-game-out "$work/okgame.stdout" -game-shots "$work/okshots/tick-*.png" \
	-max "$max_frames" -dir "$work/frames")"
frames="${frames#frames=}"
if [ -z "$out" ]; then
	echo "$frames images of each in $work/frames"
	exit
fi
identical="$(go run ./cmd/game-trace video-text -match "$match" -content "$reference" -ikemen "$ikemen" \
	-frames "$frames" -dir "$work/text")"
identical="${identical#identical=}"

# Composition: each side 960x540 under its name, the frame counter and the
# status (identical, then diverged) under both. Frame n of the video is tick n+1.
font=/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf
printf 'Ikemen GO' >"$work/text/left.txt"
printf 'OpenKakutou' >"$work/text/right.txt"
status=""
if [ "$identical" -gt 0 ]; then
	status="$status,drawtext=fontfile=$font:textfile=same.txt:fontcolor=0x66dd66:fontsize=26:x=(w-tw)/2:y=624:enable='lt(n,$identical)'"
fi
if [ "$identical" -lt "$frames" ]; then
	status="$status,drawtext=fontfile=$font:textfile=diverged.txt:fontcolor=0xff9966:fontsize=26:x=(w-tw)/2:y=624:enable='gte(n,$identical)'"
fi
side="scale=960:540,pad=960:600:0:60:color=0x111111,drawtext=fontfile=$font"
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp -v "$work":/w -w /w/text "$video_image" \
	timeout 1800 ffmpeg -loglevel error -y \
	-framerate 60 -i /w/frames/ikemen/%04d.png -framerate 60 -i /w/frames/okgame/%04d.png \
	-filter_complex "[0:v]$side:textfile=left.txt:fontcolor=white:fontsize=26:x=(w-tw)/2:y=18[a];[1:v]$side:textfile=right.txt:fontcolor=white:fontsize=26:x=(w-tw)/2:y=18[b];[a][b]hstack,pad=1920:660:0:0:color=0x111111,drawtext=fontfile=$font:text='frame %{eif\\:n+1\\:d} / $frames':fontcolor=0xbbbbbb:fontsize=22:x=20:y=628$status" \
	-r 60 -c:v libx264 -preset medium -crf 23 -pix_fmt yuv420p -movflags +faststart /w/video.mp4
cp "$work/video.mp4" "$out"
cp "$work/text/captions.txt" "${out%.mp4}.captions.txt"
echo "video $out ($frames frames), captions ${out%.mp4}.captions.txt"
