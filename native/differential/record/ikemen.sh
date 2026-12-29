# Sourced by record.sh and ../video/video.sh: the Ikemen GO they both
# run. The caller sets native (the path of native/), work (an absolute folder)
# and the commands' tools (gh, docker, go, unzip, sha256sum).
record_dir="$native/differential/record"
reference="$native/testdata/reference"
image="ikemen-record"
trace="go run github.com/openkakutou/engine/v2/cmd/ikemen-trace"

# The version of Kakou in $reference, whose sprite file there has no picture (PROVENANCE.md).
kakou_version="0.9.0"
kakou_zip_sha="5beedd2999d905c484b2a87a64903772356e61502605ab36eb1b6ae8a06d869c"

# fetch_kakou_pictures CHARS puts Kakou's real sprite file in the characters folder CHARS.
fetch_kakou_pictures() {
	local chars="$1" zip="$work/download/kakou-$kakou_version.zip"
	mkdir -p "$work/download"
	[ -f "$zip" ] || gh release download "v$kakou_version" -R openkakutou/character-kakou -p "kakou-$kakou_version.zip" -O "$zip"
	echo "$kakou_zip_sha  $zip" | sha256sum --quiet --check -
	unzip -qoj "$zip" kakou/kakou.sff -d "$chars/kakou"
}

# fetch_ikemen RELEASE downloads a release of Ikemen GO by its tag ("v1.0.0", or
# "nightly") into $work/ikemen, checks its SHA-256, puts the reference content
# and okgame.lua in it, sets how it draws, and builds the container image. It
# sets ikemen, commit (the release's), zip_sha and dump: a nightly prints what the module returns
# (-debugdump), a stable release has no such option and the module prints it.
fetch_ikemen() {
	local release="$1" zip="Ikemen_GO-$1-linux.zip"
	dump="module"
	if [ "$release" = "nightly" ]; then
		zip="Ikemen_GO-dev-linux.zip"
		dump="program"
	fi
	# Which commit the release is, read before the download so that a nightly
	# published in between shows as a mismatch of the checksums.
	commit="$(gh release view "$release" -R ikemen-engine/Ikemen-GO --json targetCommitish --jq .targetCommitish)"

	local download="$work/download/$release"
	mkdir -p "$download"
	gh release download "$release" -R ikemen-engine/Ikemen-GO --clobber --dir "$download" \
		-p "$zip" -p SHA256SUMS.txt
	(cd "$download" && grep -E "[ *]${zip//./\\.}\$" SHA256SUMS.txt | sha256sum --check -)
	zip_sha="$(sha256sum "$download/$zip" | cut -d' ' -f1)"

	ikemen="$work/ikemen"
	rm -rf "$ikemen"
	mkdir -p "$ikemen"
	unzip -q "$download/$zip" -d "$ikemen"
	chmod +x "$ikemen/Ikemen_GO_Linux"

	# Both characters and the common states the game loads; the stage must be the
	# one the game plays (its sprites aside, the .def is what matters).
	mkdir -p "$ikemen/chars"
	cp -r "$reference/chars/." "$ikemen/chars/"
	fetch_kakou_pictures "$ikemen/chars"
	cp "$reference/common/common1.cns" "$ikemen/data/common1.cns"
	cp "$reference/common/common1.cns.zss" "$ikemen/data/common1.cns.zss"
	# The stages written for the matches (Ikemen GO's own are kept, so that
	# ikemen_setup still checks stage0.def against the committed one).
	cp -rn "$reference/stages/." "$ikemen/stages/"
	mkdir -p "$ikemen/external/mods"
	cp "$record_dir/okgame.lua" "$ikemen/external/mods/okgame.lua"

	# The game views every stage at 4:3 (320x240); Ikemen GO widens its view to the
	# stage's own aspect by default, which the camera's numbers follow. The game
	# filters no picture; Ikemen GO smooths the true colour ones by default, those of
	# the lifebar as soon as it starts.
	# A stable release has no configuration file before its first run: it completes the
	# one it finds with its defaults.
	local config="$ikemen/save/config.ini" key value
	mkdir -p "$ikemen/save"
	[ -f "$config" ] || printf '[Video]\n' >"$config"
	while read -r key value; do
		sed -i "/^$key /d; s/^\[Video\]\$/&\n$key = $value/" "$config"
	done <<-END
		FightAspectWidth 4
		FightAspectHeight 3
		RGBSpriteBilinearFilter 0
		WindowScaleMode 0
	END

	docker build -q -t "$image" "$record_dir" >/dev/null
}

# ikemen_setup MATCHDIR sets p1, p2, stage, rounds, times (-time), lives (-p<n>.life) and powers (-p<n>.power) as Ikemen GO names them, and
# fails unless Ikemen GO's stage is the committed one.
ikemen_setup() {
	local match="$1" key value
	p1="" p2="" stage="" rounds=1 times=()
	while IFS== read -r key value; do
		case "$key" in
		p1) p1="$value" ;;
		p2) p2="$value" ;;
		stage) stage="$value" ;;
		rounds) rounds="$value" ;;
		time) times=(-time "$value") ;;
		esac
	done < <($trace setup -match "$match" -ikemen "$ikemen")
	# The life a match starts a fighter with, so that the round ends by KO, and its power.
	lives=() powers=()
	for key in p1 p2; do
		value="$(sed -n 's/.*"'"$key"'life": *\([0-9]*\).*/\1/p' "$match/match.json")"
		[ -z "$value" ] || lives+=("-$key.life" "$value")
		value="$(sed -n 's/.*"'"$key"'power": *\([0-9]*\).*/\1/p' "$match/match.json")"
		[ -z "$value" ] || powers+=("-$key.power" "$value")
	done
	[ -n "$p1" ] && [ -n "$p2" ] && [ -n "$stage" ] || { echo "$match: ikemen-trace setup gave no p1, p2 and stage" >&2; return 1; }
	cmp -s "$ikemen/$stage" "$reference/$stage" || { echo "$match: $stage differs from $reference/$stage" >&2; return 1; }
}

# run_ikemen STDOUT SECONDS [DOCKER-ARG...] plays $work/match.replay on the
# setup of ikemen_setup, writing Ikemen GO's standard output to STDOUT. Xvfb is
# started by hand (xvfb-run hung in this image), and the run is capped inside
# the container, where the timeout reaches it. Ikemen GO's working folder is
# $ikemen, where its screenshots go. It is silent unless the array mute is empty.
mute=(-nosound)
run_ikemen() {
	local stdout="$1" seconds="$2"
	shift 2
	docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
		-v "$ikemen:/ikemen" -v "$work/match.replay:/match.replay:ro" \
		-w /ikemen \
		-e OK_REPLAY=/match.replay -e OK_DUMP="$dump" -e LIBGL_ALWAYS_SOFTWARE=1 -e SDL_AUDIODRIVER=dummy -e LD_LIBRARY_PATH=lib \
		-e DISPLAY=:99 "$@" \
		"$image" \
		bash -c 'Xvfb :99 -screen 0 1280x720x24 >/dev/null 2>&1 & sleep 1; exec timeout "$0" ./Ikemen_GO_Linux "$@"' "$seconds" \
		-p1 "$p1" -p2 "$p2" -p2.color 2 ${lives[@]+"${lives[@]}"} ${powers[@]+"${powers[@]}"} -s "$stage" \
		-rounds "$rounds" ${times[@]+"${times[@]}"} -debugdump ${mute[@]+"${mute[@]}"} -windowed -loadmotif 1 >"$stdout"
}
