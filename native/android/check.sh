#!/usr/bin/env bash
# Runs the APK on a booted Android emulator or device (adb connected) and
# checks that a match starts and that the touch layout drives it (backlog
# item 093). Used by CI (.github/workflows/android.yml) and locally.
#   native/android/check.sh <apk> <content folder> <out dir>
# The quick versus arguments come through the "args" extra (GameActivity).
set -euo pipefail
apk="$1"; content="$2"; out="$3"
pkg=org.openkakutou.game
mkdir -p "$out"
adb uninstall $pkg >/dev/null 2>&1 || true # each build has its own debug key
adb install "$apk"
# The content goes to the app's internal folder through run-as (a debug APK
# allows it): the emulator's shell cannot write in the app's external folder,
# the default game folder.
folder=/data/data/$pkg/files/content
adb push "$content" /data/local/tmp/openkakutou-content >/dev/null
adb shell run-as $pkg mkdir -p "$(dirname "$folder")"
adb shell run-as $pkg cp -r /data/local/tmp/openkakutou-content "$folder"
adb shell am force-stop $pkg # a running game would keep its arguments
adb logcat -c
adb shell am start -W -n $pkg/.GameActivity --es args "'fighter rival -s arena -rounds 1 -content $folder'"
sleep 8
shot() { adb exec-out screencap -p >"$out/$1.png"; }
shot 1-match
adb logcat -d -s openkakutou:I SDL:V >"$out/logcat.txt" || true
grep -q 'renderer: .*OpenGL ES 3' "$out/logcat.txt" || { echo "the game did not report an OpenGL ES 3 renderer:"; cat "$out/logcat.txt"; exit 1; }
adb shell pidof $pkg >/dev/null || { echo "the game is not running:"; cat "$out/logcat.txt"; exit 1; }
# The arena stage's sky (#5A96E6) is only drawn during a match.
colours=$(convert "$out/1-match.png" -format %c histogram:info:)
grep -qi '#5A96E6' <<<"$colours" || { echo "no match on screen (the arena sky #5A96E6 is missing): $out/1-match.png"; exit 1; }

# Touch: a first tap in the middle shows the layout; a tap on its Start
# button (top right, its centre 0.10 of the screen's shorter side from the
# top and right edges) pauses the match, which then stays frozen.
size=$(adb shell wm size | tail -1 | grep -o '[0-9]*x[0-9]*')
w=${size%x*}; h=${size#*x}
if [ "$w" -lt "$h" ]; then t=$w; w=$h; h=$t; fi # the activity is landscape
adb shell input tap $(( w / 2 )) $(( h / 2 ))
sleep 1
shot 2-layout
adb shell input tap $(( w - h / 10 )) $(( h / 10 ))
sleep 1
shot 3-paused
sleep 2
shot 4-still-paused
cmp -s "$out/1-match.png" "$out/2-layout.png" && { echo "a tap did not show the touch layout"; exit 1; }
cmp -s "$out/2-layout.png" "$out/3-paused.png" && { echo "the Start button changed nothing on screen"; exit 1; }
cmp -s "$out/3-paused.png" "$out/4-still-paused.png" || { echo "the match kept moving after the Start button: not paused"; exit 1; }
adb logcat -d -s openkakutou:I >"$out/logcat.txt" || true
adb shell pidof $pkg >/dev/null || { echo "the game stopped after a touch:"; cat "$out/logcat.txt"; exit 1; }
echo "match started under OpenGL ES 3 and the touch layout paused it: $out"
