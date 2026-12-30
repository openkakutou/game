#!/usr/bin/env bash
# Records the Ikemen GO reference trace of the game's match folders
# (docs/differential.md).
#
#   differential/record/record.sh -w WORKDIR [-r RELEASE] MATCHDIR...
#
# Run it from native/. It needs gh (logged in), curl, docker, go, unzip and
# sha256sum. RELEASE is a release of Ikemen GO by its tag: "v1.0.0", the
# reference and the default, another stable one, or "nightly". For each match
# folder it writes ikemen.jsonl and ikemen.commit (the release's commit, its tag
# when it is a stable one, and the SHA-256 of the zip used). It touches nothing
# else of the folder. The engine's recorder
# (engine/differential/record/record.sh) is the same run with the fighters'
# state only.
set -euo pipefail

usage() {
	echo "usage: $0 -w WORKDIR [-r RELEASE] MATCHDIR..." >&2
	exit 2
}

work=""
release="v1.0.0"
while getopts "w:r:" opt; do
	case "$opt" in
	w) work="$OPTARG" ;;
	r) release="$OPTARG" ;;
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
fetch_ikemen "$release"

# skipped_frames STDOUT: how many frames of the match the program skipped, those
# of the first ticks left out: no projectile exists while the match settles.
skipped_frames() {
	awk -F: '
		/^OKGAME_TURN:/ { if (tick > 10) skipped++; tick = $2 }
		/^OKGAME_DRAWN:/ { tick = 0 }
		END { print skipped + 0 }' "$1"
}

for match in "$@"; do
	match="$(cd "$match" && pwd)"
	ikemen_setup "$match"

	frames="$($trace replay -match "$match" -out "$work/match.replay")"

	stdout="$work/$(basename "$match").stdout"
	# A machine that is busy for a moment makes the program skip a frame: the
	# match is played again, three times at most.
	for try in 1 2 3; do
		run_ikemen "$stdout" 600 -e LD_PRELOAD=/usr/local/lib/nodraw.so
		skipped="$(skipped_frames "$stdout")"
		[ "$skipped" -eq 0 ] && break
		echo "$match: $skipped frames skipped (try $try)" >&2
	done
	[ "$skipped" -eq 0 ] || { echo "$match: Ikemen GO skipped frames three times: the trace would depend on the machine" >&2; exit 1; }
	grep -q '^IKEMEN_DUMP:' "$stdout" || { echo "$match: Ikemen GO printed no frame, see $stdout" >&2; exit 1; }

	# A KO's slow motion reads several lines of the script for a tick: such a
	# match has fewer ticks than lines. A folder with a life or rounds to win may have one.
	if [ ${#lives[@]} -ne 0 ] || [ "$rounds" -gt 1 ]; then
		frames=0
	fi
	go run ./cmd/game-trace extract -in "$stdout" -out "$match/ikemen.jsonl" -frames "$frames"
	# Without a count of frames, the rounds won tell that the program went to the end.
	if [ "$rounds" -gt 1 ] && ! tail -n 1 "$match/ikemen.jsonl" | grep -qE "\"rw\":\[($rounds,|[0-9]+,$rounds\])"; then
		echo "$match: the recording stops before a side has won $rounds rounds" >&2
		exit 1
	fi
	{
		printf 'commit %s\n' "$commit"
		[ "$release" = "nightly" ] || printf 'release %s\n' "$release"
		printf 'zip-sha256 %s\n' "$zip_sha"
	} >"$match/ikemen.commit"
	echo "recorded $match (Ikemen GO $release $commit)"
done
