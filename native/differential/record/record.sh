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
record_dir="$native/differential/record"
reference="$native/testdata/reference"
image="ikemen-record"
trace="go run github.com/openkakutou/engine/v2/cmd/ikemen-trace"
mkdir -p "$work"
work="$(cd "$work" && pwd)"

# Which commit the nightly is, read before the download so that a nightly
# published in between shows as a mismatch of the checksums.
commit="$(gh release view nightly -R ikemen-engine/Ikemen-GO --json targetCommitish --jq .targetCommitish)"

download="$work/download"
mkdir -p "$download"
gh release download nightly -R ikemen-engine/Ikemen-GO --clobber --dir "$download" \
	-p Ikemen_GO-dev-linux.zip -p SHA256SUMS.txt
(cd "$download" && grep ' \*\?Ikemen_GO-dev-linux.zip$' SHA256SUMS.txt | sha256sum --check -)
zip_sha="$(sha256sum "$download/Ikemen_GO-dev-linux.zip" | cut -d' ' -f1)"

ikemen="$work/ikemen"
rm -rf "$ikemen"
mkdir -p "$ikemen"
unzip -q "$download/Ikemen_GO-dev-linux.zip" -d "$ikemen"
chmod +x "$ikemen/Ikemen_GO_Linux"

# Both characters and the common states the game loads; the stage must be the
# one the game plays (its sprites aside, the .def is what matters).
mkdir -p "$ikemen/chars"
cp -r "$reference/chars/." "$ikemen/chars/"
cp "$reference/common/common1.cns" "$ikemen/data/common1.cns"
cp "$reference/common/common1.cns.zss" "$ikemen/data/common1.cns.zss"
mkdir -p "$ikemen/external/mods"
cp "$record_dir/okgame.lua" "$ikemen/external/mods/okgame.lua"

docker build -q -t "$image" "$record_dir" >/dev/null

for match in "$@"; do
	match="$(cd "$match" && pwd)"
	p1="" p2="" stage=""
	while IFS== read -r key value; do
		case "$key" in
		p1) p1="$value" ;;
		p2) p2="$value" ;;
		stage) stage="$value" ;;
		esac
	done < <($trace setup -match "$match" -ikemen "$ikemen")
	[ -n "$p1" ] && [ -n "$p2" ] && [ -n "$stage" ] || { echo "$match: ikemen-trace setup gave no p1, p2 and stage" >&2; exit 1; }
	cmp -s "$ikemen/$stage" "$reference/$stage" || { echo "$match: $stage differs from $reference/$stage" >&2; exit 1; }

	frames="$($trace replay -match "$match" -out "$work/match.replay")"

	stdout="$work/$(basename "$match").stdout"
	# Xvfb is started by hand (xvfb-run hung in this image), and the run is
	# capped inside the container, where the timeout reaches it.
	docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
		-v "$ikemen:/ikemen" -v "$work/match.replay:/match.replay:ro" \
		-w /ikemen \
		-e OK_REPLAY=/match.replay -e LIBGL_ALWAYS_SOFTWARE=1 -e SDL_AUDIODRIVER=dummy -e LD_LIBRARY_PATH=lib \
		-e DISPLAY=:99 \
		"$image" \
		bash -c 'Xvfb :99 -screen 0 1280x720x24 >/dev/null 2>&1 & sleep 1; exec timeout 600 ./Ikemen_GO_Linux "$@"' ikemen \
		-p1 "$p1" -p2 "$p2" -p2.color 2 -s "$stage" \
		-rounds 1 -debugdump -nosound -windowed -loadmotif 1 >"$stdout"
	grep -q '^IKEMEN_DUMP:' "$stdout" || { echo "$match: Ikemen GO printed no frame, see $stdout" >&2; exit 1; }

	go run ./cmd/game-trace extract -in "$stdout" -out "$match/ikemen.jsonl" -frames "$frames"
	printf 'commit %s\nzip-sha256 %s\n' "$commit" "$zip_sha" >"$match/ikemen.commit"
	echo "recorded $match (Ikemen GO $commit)"
done
