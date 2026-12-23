#!/usr/bin/env bash
# Assemble the release zip: one folder that runs on every desktop system
# (roadmap decisions 031 and 033).   Usage: package.sh VERSION [MAC_APP_TAR]
# Takes the Linux and Windows programs build.sh left in native/dist/, and
# OpenKakutou.app from MAC_APP_TAR (made by mac-app.sh; left out when absent).
# Writes native/dist/OpenKakutou-VERSION.zip.
set -euo pipefail
native="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
version="${1:?usage: package.sh VERSION [MAC_APP_TAR]}"
mac_tar="${2:-}"
work="$(mktemp -d)"
trap 'rm -rf "${work:?}"' EXIT
root="$work/OpenKakutou"

mkdir -p "$root"/{chars,stages,lifebars,screenpacks,modes,licenses}
for folder in chars stages lifebars; do
  # An empty folder is lost by some unzip programs.
  echo "Put your $folder here, one folder each." > "$root/$folder/PUT-YOUR-$(echo "$folder" | tr '[:lower:]' '[:upper:]')-HERE.txt"
done
# The modes and the screenpack the game holds inside, as files to copy and
# change (roadmap decision 031, point 5).
cp "$native"/internal/mode/*.jsonc "$root/modes/"
pack="$("$native/scripts/docker.sh" go list -m -f '{{.Dir}}' github.com/openkakutou/screenpack | sed 's|^/src/native|.|')"
cp -R "$native/$pack/default" "$root/screenpacks/default"
chmod -R u+w "$root/screenpacks/default"
cp -R "$native/../common" "$root/common"
cp "$native/../LICENSE" "$root/LICENSE.txt"
cp "$native/packaging/README.txt" "$root/README.txt"
cp "$native/packaging/SDL-license.txt" "$root/licenses/SDL.txt"
install -m 755 "$native/dist/openkakutou-linux-amd64" "$root/openkakutou"
install -m 644 "$native/dist/openkakutou-windows-amd64.exe" "$root/openkakutou.exe"
install -m 644 "$native/dist/SDL2.dll" "$native/dist/SDL2_mixer.dll" "$root/"
if [ -n "$mac_tar" ]; then
  tar -xf "$mac_tar" -C "$root"
  test -x "$root/OpenKakutou.app/Contents/MacOS/openkakutou"
fi

out="$native/dist/OpenKakutou-$version.zip"
rm -f "$out"
(cd "$work" && zip -qry "$out" OpenKakutou)
echo "$out"
