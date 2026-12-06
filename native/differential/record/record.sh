#!/usr/bin/env bash
# Records the Ikemen GO reference trace of the game's match folders
# (docs/differential.md).
#
#   differential/record/record.sh -w WORKDIR MATCHDIR...
#
# Run it from native/. It needs gh (logged in), docker, go, unzip and
# sha256sum. For each match folder it writes ikemen.jsonl and ikemen.commit
# (two lines: the nightly's commit, and the SHA-256 of the zip used). It
# touches nothing else of the folder. The engine's recorder
# (engine/differential/record/record.sh) is the same run with the fighters'
# state only.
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
fetch_ikemen

for match in "$@"; do
	match="$(cd "$match" && pwd)"
	ikemen_setup "$match"

	frames="$($trace replay -match "$match" -out "$work/match.replay")"

	stdout="$work/$(basename "$match").stdout"
	run_ikemen "$stdout" 600
	grep -q '^IKEMEN_DUMP:' "$stdout" || { echo "$match: Ikemen GO printed no frame, see $stdout" >&2; exit 1; }

	go run ./cmd/game-trace extract -in "$stdout" -out "$match/ikemen.jsonl" -frames "$frames"
	printf 'commit %s\nzip-sha256 %s\n' "$commit" "$zip_sha" >"$match/ikemen.commit"
	echo "recorded $match (Ikemen GO $commit)"
done
