#!/usr/bin/env bash
# The true frame times of the two matches of internal/framecheck on the machine's graphics card, native then in
# Chromium, in one table (backlog items 207 and 208, decision 212, docs/testing.md). Run it on the reference machine
# before each release and keep the table with the release's checks.
#   native/scripts/framecheck.sh [TABLE_FILE]     default: native/dist/framecheck.md
# It refuses a software renderer (the list is cmd/framecheck-report's) and exits non-zero when, after the first round
# of a match, more than 2 % of the frames of the native program took more than 16.6 ms, or more than 2 % of the 60 Hz
# periods went by in the page with no animation frame. The browser check serves the page on port 4174 and fails when
# something already listens there; it also fails when the page asked for a file the server did not have.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
native="$(cd "$here/.." && pwd)"
repo="$(cd "$native/.." && pwd)"
table="${1:-$native/dist/framecheck.md}"
work="$native/dist/framecheck"
rounds=5

# The figures mean nothing on a busy machine.
load="$(cut -d' ' -f1 /proc/loadavg)"
cores="$(nproc)"
if awk -v l="$load" -v c="$cores" 'BEGIN { exit !(l > c / 4) }'; then
  echo "WARNING: load average $load on $cores cores: the figures are not those of a quiet machine ($(uptime))" >&2
fi

rm -rf "$work"; mkdir -p "$work" "$(dirname "$table")"
"$here/build.sh" linux
render_gid="$(getent group render | cut -d: -f3)"
export QV_DOCKER_ARGS="--device /dev/dri --group-add ${render_gid} -e SDL_VIDEODRIVER=offscreen"

"$here/docker.sh" go run ./cmd/framecheck-files -out dist/framecheck/files -rounds "$rounds"
mapfile -t matches < "$work/files/matches.txt"

# Native: refuse a software renderer before the long runs.
renderer="$("$here/docker.sh" dist/openkakutou-linux-amd64 -content dist/framecheck/files/content -replay dist/framecheck/files/${matches[0]}.replay -nosound -nojoy -frames 1 2>&1 | grep '^renderer:' || true)"
echo "$renderer"
"$here/docker.sh" go run ./cmd/framecheck-report -renderer "${renderer#renderer: }" ||
  { echo "framecheck: the native program has no graphics card here: run it on the reference machine, where /dev/dri holds the GPU" >&2; exit 1; }

for match in "${matches[@]}"; do
  "$here/docker.sh" dist/openkakutou-linux-amd64 -content "dist/framecheck/files/content" \
    -replay "dist/framecheck/files/$match.replay" -nosound -nojoy -bench 3600 -benchout "dist/framecheck/$match-native.json" \
    | grep '^bench after round 1'
done

# Browser: the same replays, Chromium on the graphics card, on a port of its own (playwright.framecheck.config.ts).
(cd "$repo" && FRAMECHECK_TIMES="$work" npx playwright test --config playwright.framecheck.config.ts)

browser="$(sed -n 's/.*"browser":"\([^"]*\)".*/\1/p' "$work/${matches[0]}-web.json")"
machine="Machine: $(uname -sr), $(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2 | sed 's/^ //'), load average $load on $cores cores.
Versions: game $(git -C "$repo" describe --tags --always --dirty), $browser, $("$here/docker.sh" go version | cut -d' ' -f3), node $(node --version).
Matches: $rounds rounds, the first one left out; the native time is a tick, the drawing and glFinish; the web time is the core's frame, the page's drawing and a read of one pixel of every WebGL context (the wait for the card, shown apart). The native program is judged on the frames over 16.6 ms, the web page on the 60 Hz periods with no animation frame, in a second run of the match with no wait of ours."
args=()
for match in "${matches[@]}"; do
  args+=("$match native=dist/framecheck/$match-native.json" "$match web=dist/framecheck/$match-web.json")
done
"$here/docker.sh" go run ./cmd/framecheck-report -out "dist/framecheck/table.md" -machine "$machine" "${args[@]}" && status=0 || status=$?
cp "$work/table.md" "$table"
echo "table written to $table"
exit "$status"
