# Sourced by ikemen.sh and scripts/pictures.sh: what they draw with. Kakou's sprite file, which testdata/reference has
# without its pictures (PROVENANCE.md), and the lifebar of the kept pictures. The caller sets native (the path of
# native/) and work, an absolute folder. It needs curl, unzip and sha256sum.
kakou_version="0.9.0"
kakou_zip_sha="5beedd2999d905c484b2a87a64903772356e61502605ab36eb1b6ae8a06d869c"

# fetch_kakou_pictures CHARS puts Kakou's real sprite file in the characters folder CHARS.
fetch_kakou_pictures() {
	local chars="$1" zip="$work/download/kakou-$kakou_version.zip"
	mkdir -p "$work/download"
	[ -f "$zip" ] || curl -fsSL --retry 5 --retry-all-errors -o "$zip" \
		"https://github.com/openkakutou/character-kakou/releases/download/v$kakou_version/kakou-$kakou_version.zip"
	echo "$kakou_zip_sha  $zip" | sha256sum --quiet --check -
	unzip -qoj "$zip" kakou/kakou.sff -d "$chars/kakou"
}

# put_pictures_lifebar DIR makes DIR the lifebar of the kept pictures, with the effects of the game's common/.
put_pictures_lifebar() {
	rm -rf "$1"
	mkdir -p "$1"
	cp "$native/testdata/pictures/lifebar/"* "$native/testdata/reference/fonts/jg.fnt" "$1/"
	cp "$native/../common/fightfx.sff" "$native/../common/fightfx.air" "$native/../common/common.snd" "$1/"
}
