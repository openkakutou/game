# Sourced by ikemen.sh and scripts/pictures.sh: what they draw with. The sprite files of the project's own characters,
# which testdata/reference has without their pictures (PROVENANCE.md), and the lifebar of the kept pictures. The caller
# sets native (the path of native/) and work, an absolute folder. It needs curl, unzip and sha256sum.

# The project's own characters: name, version, SHA-256 of the archive of its release.
own_characters="
kakou 0.10.0 a0c1c0b200742bd1b2c61ea50ce7b35ca1ca3dff842f3ae57dc062737825e1e4
brakk 0.1.0 804f99c862f917443cec6131c98809e9234892e0e55d31f2a7d004d00340239f
kage 0.2.0 fb8dad6384d8ca4e89e96ab4fe97f0a6bd874b37a26da0b48ead6225ee9b3ff0
"

# fetch_own_pictures CHARS puts their real sprite files in the characters folder CHARS.
fetch_own_pictures() {
	local chars="$1" name version sha zip
	mkdir -p "$work/download"
	while read -r name version sha; do
		[ -n "$name" ] || continue
		zip="$work/download/$name-$version.zip"
		[ -f "$zip" ] || curl -fsSL --retry 5 --retry-all-errors -o "$zip" \
			"https://github.com/openkakutou/character-$name/releases/download/v$version/$name-$version.zip"
		echo "$sha  $zip" | sha256sum --quiet --check -
		unzip -qoj "$zip" "$name/$name.sff" -d "$chars/$name"
	done <<<"$own_characters"
}

# put_pictures_lifebar DIR makes DIR the lifebar of the kept pictures, with the effects of the game's common/.
put_pictures_lifebar() {
	rm -rf "$1"
	mkdir -p "$1"
	cp "$native/testdata/pictures/lifebar/"* "$native/testdata/reference/fonts/jg.fnt" "$1/"
	cp "$native/../common/fightfx.sff" "$native/../common/fightfx.air" "$native/../common/common.snd" "$1/"
}

# add_match_faces MATCHDIR FROM TO writes FROM, the pictures' fight.def, as TO with the portraits of that match: its
# faces.txt are the lines of [Face], which the lifebar of the other matches leaves empty.
add_match_faces() {
	sed "/^\[Face\]/r $1/faces.txt" "$2" >"$3"
}
