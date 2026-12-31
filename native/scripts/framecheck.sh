#!/usr/bin/env bash
# The true frame times of the two matches of internal/framecheck on the machine's graphics card, native then in
# Chromium, in one table (backlog item 207, docs/testing.md). Run it on the reference machine before each release
# and keep the table with the release's checks.
#   native/scripts/framecheck.sh [TABLE_FILE]     default: native/dist/framecheck.md
# It refuses a software renderer (llvmpipe, softpipe, SwiftShader) and exits non-zero when more than 2 % of the
# frames after the first round of a match took more than 16.6 ms on a platform.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
native="$(cd "$here/.." && pwd)"
repo="$(cd "$native/.." && pwd)"
table="${1:-$native/dist/framecheck.md}"
work="$native/dist/framecheck"
matches=(brakk-brakk kakou-kage-hall3d)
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

# Native: refuse a software renderer before the long runs.
renderer="$("$here/docker.sh" dist/openkakutou-linux-amd64 -content dist/framecheck/files/content -replay dist/framecheck/files/${matches[0]}.replay -nosound -nojoy -frames 1 2>&1 | grep '^renderer:' || true)"
echo "$renderer"
case "${renderer,,}" in
  ''|*llvmpipe*|*softpipe*|*swiftshader*)
    echo "framecheck: the native program has no graphics card here (${renderer:-no renderer line}): run it on the reference machine, where /dev/dri holds the GPU" >&2
    exit 1 ;;
esac

for match in "${matches[@]}"; do
  "$here/docker.sh" dist/openkakutou-linux-amd64 -content "dist/framecheck/files/content" \
    -replay "dist/framecheck/files/$match.replay" -nosound -nojoy -bench 3600 -benchout "dist/framecheck/$match-native.json" \
    | grep '^bench after round 1'
done

# Browser: the same replays, Chromium on the graphics card.
(cd "$repo" && FRAMECHECK_TIMES="$work" npx playwright test tests/visual/match-times.spec.ts)

browser="$(sed -n 's/.*"browser":"\([^"]*\)".*/\1/p' "$work/${matches[0]}-web.json")"
machine="Machine: $(uname -sr), $(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2 | sed 's/^ //'), load average $load on $cores cores.
Versions: game $(git -C "$repo" describe --tags --always --dirty), $browser, $("$here/docker.sh" go version | cut -d' ' -f3), node $(node --version).
Matches: $rounds rounds, the first one left out; the native time is a tick, the drawing and glFinish; the web time is the core's frame, the page's drawing and gl.finish() on every context."
args=()
for match in "${matches[@]}"; do
  args+=("$match native=dist/framecheck/$match-native.json" "$match web=dist/framecheck/$match-web.json")
done
"$here/docker.sh" go run ./cmd/framecheck-report -out "dist/framecheck/table.md" -machine "$machine" "${args[@]}" && status=0 || status=$?
cp "$work/table.md" "$table"
echo "table written to $table"
exit "$status"
