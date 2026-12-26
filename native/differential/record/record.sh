#!/usr/bin/env bash
# Records the Ikemen GO reference trace of the game's match folders
# (docs/differential.md).
#
#   differential/record/record.sh -w WORKDIR [-r RELEASE] MATCHDIR...
#
# Run it from native/. It needs gh (logged in), docker, go, unzip and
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
# The game views every stage at 4:3 (320x240); Ikemen GO widens its view to the
# stage's own aspect by default, which the camera's numbers follow.
# A stable release has no configuration file before its first run: it completes the
# one it finds with its defaults.
if [ -f "$ikemen/save/config.ini" ]; then
	sed -i 's/^FightAspectWidth .*/FightAspectWidth = 4/; s/^FightAspectHeight .*/FightAspectHeight = 3/' "$ikemen/save/config.ini"
else
	mkdir -p "$ikemen/save"
	printf '[Video]\nFightAspectWidth = 4\nFightAspectHeight = 3\n' >"$ikemen/save/config.ini"
fi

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
	# match has fewer ticks than lines.
	[ ${#lives[@]} -eq 0 ] || frames=0
	go run ./cmd/game-trace extract -in "$stdout" -out "$match/ikemen.jsonl" -frames "$frames"
	{
		printf 'commit %s\n' "$commit"
		[ "$release" = "nightly" ] || printf 'release %s\n' "$release"
		printf 'zip-sha256 %s\n' "$zip_sha"
	} >"$match/ikemen.commit"
	echo "recorded $match (Ikemen GO $release $commit)"
done
