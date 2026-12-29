#!/usr/bin/env bash
# Records how loud each tick of the match folders is in Ikemen GO v1.0.0, on
# each side (ikemen-sound.txt, docs/differential.md).
#
#   differential/record/sound.sh -w WORKDIR MATCHDIR...
#
# Run it from native/, on a machine that does nothing else: the sounds play on
# while a late tick waits. It needs what record.sh needs.
set -euo pipefail

usage() {
	echo "usage: $0 -w WORKDIR MATCHDIR..." >&2
	exit 2
}

work=""
while getopts "w:" opt; do
	case "$opt" in
	w) work="$OPTARG" ;;
	*) usage ;;
	esac
done
shift $((OPTIND - 1))
[ -n "$work" ] && [ $# -gt 0 ] || usage

native="$(pwd)"
mkdir -p "$work"
work="$(cd "$work" && pwd)"
# shellcheck source=ikemen.sh
. "$native/differential/record/ikemen.sh"
fetch_ikemen v1.0.0
go build -o "$work/game-trace" ./cmd/game-trace

for match in "$@"; do
	match="$(cd "$match" && pwd)"
	ikemen_setup "$match"
	$trace replay -match "$match" -out "$work/match.replay" >/dev/null
	rm -f "$ikemen/sound.raw"
	# SDL's disk driver writes the samples to a file, at the speed they would be heard.
	mute=()
	run_ikemen /dev/stdout 600 -e LD_PRELOAD=/usr/local/lib/nodraw.so \
		-e SDL_AUDIODRIVER=disk -e SDL_DISKAUDIOFILE=/ikemen/sound.raw |
		"$work/game-trace" sound -match "$match" -raw "$ikemen/sound.raw" -stdout "$work/$(basename "$match").sound.stdout"
	echo "recorded the sound of $match"
done
