#!/usr/bin/env bash
# Runs inside the container (see smoke.sh).
set -euo pipefail
out=dist/smoke; rm -rf "$out"; mkdir -p "$out"
Xvfb :99 -screen 0 1280x800x24 >/dev/null 2>&1 &
xvfb=$!; trap 'kill $xvfb 2>/dev/null || true' EXIT
export DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1
sleep 1

# Every run uses a copy of the fixture: the game writes config/ files on first
# launch and when the player changes a setting.
content="$out/content"
cp -r testdata/content "$content"

# 1. Whole flow, driven by real key events.
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/run.log" 2>&1 &
pid=$!
sleep 2
shot() { import -window root "$out/$1.png"; }
key() { xdotool key --clearmodifiers "$@"; sleep 0.4; }
# shot_when NAME X,Y COLOUR: a shot taken once the pixel has the colour (every screen fades in), or after 10 s as it is (the check then says so).
shot_when() {
  for _ in $(seq 20); do
    shot "$1"
    [ "$(convert "$out/$1.png" -format "%[hex:u.p{$2}]" info:)" = "$3" ] && return
    sleep 0.5
  done
}
shot_when 0a-title 500,244 F0384A
key Return; shot_when 0b-main-menu 500,244 F0384A    # title -> main menu
key Down Down Down Down Down Down Down Down Down Return   # Versus: Arcade, Free Battle, Survival, Survival Co-op, Team Arcade, Team Co-op, Team Versus, Time Attack, Training, Versus, Versus Co-op, Watch in file-name order
shot_when 1-select-p1 200,100 2B0C15
key Return; shot_when 2-select-p2 200,100 2B0C15
key Right Return; shot_when 3-stage 200,100 16161C
key Return; shot_when 4-setup 200,100 16161C
key Return; shot_when 4b-versus 200,100 16070C       # start (cursor is on "Start"): the VS screen
key Return                       # skip the VS screen: the match
sleep 3; shot 5-match   # the intro and the calls hold the fight for 2.35 s (141 ticks)
xdotool keydown f; sleep 1; xdotool keyup f; shot 6-match-attack
key Escape; sleep 0.5; shot 6b-pause      # pause menu over the frozen match
sleep 1; shot 6c-pause-held
cmp -s "$out/6b-pause.png" "$out/6c-pause-held.png" || { echo "the match moved while paused"; exit 1; }
key Return; sleep 0.5                     # Continue
kill -0 $pid                     # still running = no crash
kill $pid; wait $pid 2>/dev/null || true

# Audio: the mixer opened on the dummy driver, the stage music loaded without
# a warning, and the fighters' PlaySnd reached the player (the fixture
# characters have no sound bank, so it logs the expected "no such sample").
grep -q '^audio: dummy$' "$out/run.log" || { echo "mixer did not open on the dummy driver:"; cat "$out/run.log"; exit 1; }
! grep -qE 'audio: (cannot|some|music|could not)' "$out/run.log" || { echo "audio warning during the match:"; cat "$out/run.log"; exit 1; }
grep -q 'audio: skipping sound 5,0' "$out/run.log" || { echo "PlaySnd never reached the audio player:"; cat "$out/run.log"; exit 1; }
# The screenpack's menu audio: the built-in theme (Ogg Vorbis, so the mixer's
# decoder works), and the confirm (title) and move (select) sounds, each
# loaded once on first use, with no warning (checked above).
for loaded in "menu music loaded: sounds/theme.ogg" "menu sound loaded: sounds/confirm.ogg" "menu sound loaded: sounds/move.ogg"; do
  grep -q "audio: $loaded" "$out/run.log" || { echo "missing in the log: audio: $loaded"; cat "$out/run.log"; exit 1; }
done
! grep -q "built-in Versus mode" "$out/run.log" || { echo "the Versus mode was not read from modes/:"; cat "$out/run.log"; exit 1; }
! grep -q "built-in Watch mode" "$out/run.log" || { echo "the Watch mode was not read from modes/:"; cat "$out/run.log"; exit 1; }

# The stage's own sky sprite (#5A96E6) must be drawn, not the flat fallback backdrop (sampled
# well above the horizon: the fixture stage zooms, which moves it).
sky=$(convert "$out/5-match.png" -format '%[hex:u.p{200,200}]' info:)
[ "$sky" = "5A96E6" ] || { echo "stage background layer missing: top-left pixel is $sky, want 5A96E6"; exit 1; }

# The title and the main menu are drawn from the built-in screenpack (the
# fixture has no screenpacks/), not the old flat backdrop: the logo's red
# and blue rule (#F0384A at 500x244 of the 1280x800 display, #3D8BFF at 760x244) is
# in both, and the gradient background and text give them hundreds of colours.
for shot_name in 0a-title 0b-main-menu; do
  logo=$(convert "$out/$shot_name.png" -format '%[hex:u.p{500,244}]%[hex:u.p{760,244}]' info:)
  [ "$logo" = "F0384A3D8BFF" ] || { echo "$shot_name: the screenpack logo is missing: pixels are $logo, want F0384A3D8BFF"; exit 1; }
  [ "$(identify -format %k "$out/$shot_name.png")" -gt 200 ] || { echo "$shot_name: too few colours for a screenpack screen"; exit 1; }
done

# 1b. Player 2 set to CPU on the setup screen: the CPU must walk on its own.
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 &
pid=$!
sleep 2
key Return; key Down Down Down Down Down Down Down Down Down Return # title, Versus (after Arcade, Free Battle, Survival, Survival Co-op, Team Arcade, Team Co-op, Team Versus, Time Attack, Training)
key Return; key Right Return; key Return   # P1, P2, stage
key Up Right; shot_when 9-setup-cpu 200,100 16161C             # Player 2 row -> CPU
key Down Return                            # Start
key Return                                 # skip the VS screen
sleep 5; shot 10-match-cpu   # the CPU moves once the fight has started (2.35 s)
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
cmp -s "$out/5-match.png" "$out/10-match-cpu.png" && { echo "CPU did not move"; exit 1; }

# 1b2. Watch: the eighth mode of the main menu. The player picks both
# fighters and the stage, and the match runs with nobody pressing a key: two
# captures a few seconds apart differ. That both sides are CPU-driven is
# checked by the game tests (TestWatchMode_...): comparing with the idle
# match capture was flaky under load (same frame when the CPUs had not moved
# yet).
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/watch.log" 2>&1 &
pid=$!
sleep 2
key Return; key Down Down Down Down Down Down Down Down Down Down Down Return # title, Watch
key Return; key Right Return; key Return   # P1, P2, stage
key Return                                 # Start (no Player 2 row)
key Return                                 # skip the VS screen
sleep 2; shot 28-watch-match-a
sleep 3; shot 29-watch-match-b
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
cmp -s "$out/28-watch-match-a.png" "$out/29-watch-match-b.png" && { echo "the two CPUs did not move in Watch"; exit 1; }
! grep -q "built-in Watch mode" "$out/watch.log" || { echo "Watch was not read from modes/:"; cat "$out/watch.log"; exit 1; }

# 1b3. Arcade: the first mode of the main menu (Arcade, Survival, Survival Co-op, Team Arcade, Team Co-op, Team Versus, Time Attack, Training, Versus, Versus Co-op, Watch in
# file-name order). The player picks, the VS screen shows the first opponent
# (the fixture has two characters, so the ladder is the rival alone), a key
# skips it and the match starts.
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/arcade.log" 2>&1 &
pid=$!
sleep 2
key Return; key Return                     # title, Arcade
shot_when 30-arcade-select 200,100 2B0C15
key Return; shot_when 31-arcade-versus 200,100 16070C          # fighter picked: no stage select, no setup, the VS screen
key Return                                 # skip the VS screen
sleep 2; shot_when 32-arcade-match 200,200 5A96E6
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
! grep -q "built-in Arcade mode" "$out/arcade.log" || { echo "the Arcade mode was not read from modes/:"; cat "$out/arcade.log"; exit 1; }
sky=$(convert "$out/32-arcade-match.png" -format '%[hex:u.p{200,200}]' info:)
[ "$sky" = "5A96E6" ] || { echo "the arcade match did not start on the stage: top-left pixel is $sky, want 5A96E6"; exit 1; }

# 1b3b. Survival: the second mode. The player picks a fighter and the stage,
# the VS screen shows the first opponent, a key skips it and the one-round
# match starts on the picked stage.
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/survival.log" 2>&1 &
pid=$!
sleep 2
key Return; key Down Down Return                # title, Survival
key Return; shot_when 32a-survival-stage 200,100 16161C         # fighter picked: the stage select
key Return; shot_when 32b-survival-versus 200,100 16070C        # stage picked: the VS screen
key Return                                 # skip the VS screen
sleep 2; shot_when 32c-survival-match 200,200 5A96E6
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
! grep -q "built-in Survival mode" "$out/survival.log" || { echo "the Survival mode was not read from modes/:"; cat "$out/survival.log"; exit 1; }
sky=$(convert "$out/32c-survival-match.png" -format '%[hex:u.p{200,200}]' info:)
[ "$sky" = "5A96E6" ] || { echo "the survival match did not start on the stage: top-left pixel is $sky, want 5A96E6"; exit 1; }

# 1b3c. Time Attack: the third mode. The player picks a fighter, the VS screen
# shows the first opponent of the ladder, a key skips it and the match starts
# on a drawn stage.
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/timeattack.log" 2>&1 &
pid=$!
sleep 2
key Return; key Down Down Down Down Down Down Down Return           # title, Time Attack
key Return; shot_when 32d-timeattack-versus 200,100 16070C      # fighter picked: the VS screen
key Return                                 # skip the VS screen
sleep 2; shot_when 32e-timeattack-match 200,200 5A96E6
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
! grep -q "built-in Time Attack mode" "$out/timeattack.log" || { echo "the Time Attack mode was not read from modes/:"; cat "$out/timeattack.log"; exit 1; }
sky=$(convert "$out/32e-timeattack-match.png" -format '%[hex:u.p{200,200}]' info:)
[ "$sky" = "5A96E6" ] || { echo "the time attack match did not start on the stage: top-left pixel is $sky, want 5A96E6"; exit 1; }

# 1b3d. Versus Co-op with the keyboard alone: players 3 and 4 have no pad, so
# the shared menu picks their members and the CPU plays them. Each side takes
# a Simul of 2, four picks, the stage, the setup, the VS screen, the match.
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/versuscoop.log" 2>&1 &
pid=$!
sleep 2
key Return; key Down Down Down Down Down Down Down Down Down Down Return   # title, Versus Co-op
shot_when 32f-versuscoop-team-menu 200,100 2B0C15
key Return                                 # side 1: Simul of 2
key Return; key Return                     # players 1 and 3 (no pad: the shared menu)
key Return                                 # side 2: Simul of 2
key Return; key Return                     # players 2 and 4 (no pad: the shared menu)
shot_when 32g-versuscoop-stage 200,100 16161C
key Return; key Return                     # the stage, the setup: the VS screen
key Return                                 # skip the VS screen
sleep 2; shot_when 32h-versuscoop-match 200,200 5A96E6
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
! grep -q "built-in Versus Co-op mode" "$out/versuscoop.log" || { echo "the Versus Co-op mode was not read from modes/:"; cat "$out/versuscoop.log"; exit 1; }
sky=$(convert "$out/32h-versuscoop-match.png" -format '%[hex:u.p{200,200}]' info:)
[ "$sky" = "5A96E6" ] || { echo "the versus co-op match did not start on the stage: top-left pixel is $sky, want 5A96E6"; exit 1; }
! cmp -s "$out/32g-versuscoop-stage.png" "$out/32h-versuscoop-match.png" || { echo "the versus co-op picks did not reach the match"; exit 1; }

# 1b4. Training: the fourth mode of the main menu. Both fighters and the stage
# are picked, the match starts at once (no setup, no VS screen) and runs: P1's
# attack (state 200) plays sound 5,0, which the fixture lacks, so the game logs
# it. The log is checked, not the picture: the attack misses the distant
# dummy and ends in 5 ticks, so a capture after it only differs when a HUD
# animation happens to change phase (item 082). The
# pause menu then offers Reset Positions and Dummy after Restart (the capture
# is read by hand: Continue, Restart, Reset Positions, Dummy: Stand, ...).
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/training.log" 2>&1 &
pid=$!
sleep 2
key Return; key Down Down Down Down Down Down Down Down Return      # title, Training
key Return; key Right Return; key Return   # P1, P2 (the dummy), stage
sleep 2; shot 33-training-match
# A loaded machine can miss one press: up to 5 tries, each waiting up to 2 s
# for the log line, before failing.
attacked() { grep -q 'audio: skipping sound 5,0 of player 1' "$out/training.log"; }
for try in 1 2 3 4 5; do
  xdotool keydown f; sleep 0.2; xdotool keyup f
  for wait in 1 2 3 4 5 6 7 8 9 10; do attacked && break; sleep 0.2; done
  attacked && break
  [ "$try" = 5 ] && { echo "the Training match did not run: no attack after 5 presses"; cat "$out/training.log"; exit 1; }
done
shot 34-training-match-attack
key Escape; sleep 0.5; shot 35-training-pause
[ "$(identify -format %k "$out/35-training-pause.png")" -gt 200 ] || { echo "35-training-pause: too few colours for the pause menu"; exit 1; }
key Down Down Return; sleep 0.5            # Reset Positions: closes the menu
shot 36-training-reset
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
! grep -q "built-in Training mode" "$out/training.log" || { echo "the Training mode was not read from modes/:"; cat "$out/training.log"; exit 1; }

# 1b6. Replays: the entry after the last mode opens the replays menu (only
# Back while no match was finished), and Escape returns to the main menu.
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/replays.log" 2>&1 &
pid=$!
sleep 2
key Return; shot_when 33a-main-menu 500,244 F0384A
key Down Down Down Down Down Down Down Down Down Down Down Down Return; shot_when 33b-replays 500,244 F0384A   # Replays (after the twelve modes)
key Escape; shot_when 33c-replays-back 500,244 F0384A
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
cmp -s "$out/33a-main-menu.png" "$out/33b-replays.png" && { echo "the Replays entry opened no menu"; exit 1; }
cmp -s "$out/33b-replays.png" "$out/33c-replays-back.png" && { echo "Escape did not leave the replays menu"; exit 1; }

# 1c. Options: the first launch wrote the default settings files; Options >
# Audio, Music one step down, Back, Quit must save config/audio.json with it.
for f in gameplay audio video; do
  [ -f "$content/config/$f.json" ] || { echo "first launch did not write config/$f.json"; exit 1; }
done
grep -q '"music": 100' "$content/config/audio.json" || { echo "default audio.json is wrong:"; cat "$content/config/audio.json"; exit 1; }
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/options.log" 2>&1 &
pid=$!
sleep 2
key Return                       # title -> main menu
key Down Down Down Down Down Down Down Down Down Down Down Down Down Return; shot_when 13-options 200,100 16161C # Options (after Arcade, Free Battle, Survival, Survival Co-op, Team Arcade, Team Co-op, Team Versus, Time Attack, Training, Versus, Versus Co-op, Watch, Replays)
key Down Return; shot_when 14-options-audio 200,100 16161C
key Down Left; shot_when 15-options-audio-music 200,100 16161C
key Escape Escape                # leave Audio (saves), leave Options
key Down Return                  # Quit
wait $pid || { echo "the game did not quit cleanly from the main menu:"; cat "$out/options.log"; exit 1; }
grep -q '"music": 90' "$content/config/audio.json" || { echo "audio.json was not saved with music 90:"; cat "$content/config/audio.json"; exit 1; }
grep -q '"master": 100' "$content/config/audio.json" || { echo "audio.json lost master:"; cat "$content/config/audio.json"; exit 1; }

# 1d. Controls: Options > Controls > Player 1, the row of "a" waits for a key,
# U binds it; leaving saves config/controls.json (linux, P1 keyboard a = "U").
for f in controls; do
  [ -f "$content/config/$f.json" ] || { echo "first launch did not write config/$f.json"; exit 1; }
done
grep -q '"a": "F"' "$content/config/controls.json" || { echo "default controls.json is wrong:"; cat "$content/config/controls.json"; exit 1; }
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/controls.log" 2>&1 &
pid=$!
sleep 2
key Return                       # title -> main menu
key Down Down Down Down Down Down Down Down Down Down Down Down Down Return # Options (after Arcade, Free Battle, Survival, Survival Co-op, Team Arcade, Team Co-op, Team Versus, Time Attack, Training, Versus, Versus Co-op, Watch, Replays)
key Down Down Down Return; shot_when 16-options-controls 200,100 16161C
key Return; shot_when 17-controls-player1 200,100 16161C
key Down Down Down Down Return; shot_when 18-controls-waiting 200,100 16161C   # the row of "a"
key u; shot_when 19-controls-bound 200,100 16161C
key Escape Escape Escape         # leave Player 1 (nothing saved yet), Controls (saves), Options
key Down Return                  # Quit
wait $pid || { echo "the game did not quit cleanly after rebinding:"; cat "$out/controls.log"; exit 1; }
sed -n '/"linux"/,/"p2"/p' "$content/config/controls.json" | grep -q '"a": "U"' || { echo "controls.json was not saved with P1 a = U:"; cat "$content/config/controls.json"; exit 1; }
# A second launch loads and resolves it without a notice, then a match plays
# (the idle animation loops, so a screenshot cannot tell the attack from it:
# the binding itself is covered by the file check above and the unit tests).
./dist/openkakutou-linux-amd64 -content "$content" -width 960 -height 720 >"$out/rebound.log" 2>&1 &
pid=$!
sleep 2
key Return; key Down Down Down Down Down Down Down Down Down Return # title, Versus (after Arcade, Free Battle, Survival, Survival Co-op, Team Arcade, Team Co-op, Team Versus, Time Attack, Training)
key Return; key Right Return; key Return   # P1, P2, stage
key Return                                 # start
key Return                                 # skip the VS screen
sleep 2
xdotool keydown u; sleep 0.3; shot 20-rebound-new-key; xdotool keyup u
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
! grep -q 'controls.json' "$out/rebound.log" || { echo "the rebound controls.json was refused:"; cat "$out/rebound.log"; exit 1; }
sed -n '/"linux"/,/"p2"/p' "$content/config/controls.json" | grep -q '"a": "U"' || { echo "controls.json lost the binding"; exit 1; }

# 1e. Portraits: the fixture characters have none, so this run adds Kung Fu Man
# (testdata/reference, with the sprites 9000,0 and 9000,1). Hovering him draws his large
# portrait on the left: the pixel 342x288 is part of it (skin, not the
# background gradient the fixture fighter leaves there).
portraits="$out/content-portraits"
cp -r testdata/content "$portraits"
mkdir -p "$portraits/chars/kfm"
cp testdata/reference/chars/kfm/* "$portraits/chars/kfm/"
cp -r testdata/reference/common "$portraits/common"   # his states need common1.cns to start a match
./dist/openkakutou-linux-amd64 -content "$portraits" -width 960 -height 720 >"$out/portraits.log" 2>&1 &
pid=$!
sleep 2
key Return; key Down Down Down Down Down Down Down Down Down Return # title, Versus: the select, on the fighter
shot_when 21-select-no-portrait 200,100 2B0C15
key Right; shot 22-select-portrait         # Kung Fu Man
# 1e2. Move list: Kung Fu Man (no movelist file) on both sides; the pause menu's
# Move List (4th entry) shows the commands of his .cmd over the match.
key Return; key Return; key Return         # P1, P2, stage
key Return; key Return                     # Start, skip the VS screen
sleep 2
key Escape; key Down; key Down; key Down; key Return; sleep 0.5; shot_when 23-movelist 1057,200 F59E0B
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
before=$(convert "$out/21-select-no-portrait.png" -format '%[hex:u.p{342,288}]' info:)
after=$(convert "$out/22-select-portrait.png" -format '%[hex:u.p{342,288}]' info:)
[ "$before" != "$after" ] || { echo "Kung Fu Man's large portrait is not drawn: pixel 342x288 is still $after"; exit 1; }

# The move list is the screenpack's: a long list (his .cmd has more than the 14
# visible lines) shows the scrollbar, whose thumb (#F59E0B) sits at the top of
# the track at pixel 1057x200 of the 1280x800 display; text and the dimmed match
# give hundreds of colours.
thumb=$(convert "$out/23-movelist.png" -format '%[hex:u.p{1057,200}]' info:)
[ "$thumb" = "F59E0B" ] || { echo "23-movelist: the scrollbar thumb is missing: pixel is $thumb, want F59E0B"; exit 1; }
[ "$(identify -format %k "$out/23-movelist.png")" -gt 200 ] || { echo "23-movelist: too few colours for the move list"; exit 1; }

# 1f. Appearance: a second screenpack, alt, is the built-in one with its
# background image replaced by a flat #204060. Options > Appearance >
# Screenpack Right previews it (the page itself is drawn with alt, and the
# lifebar row draws a sample lifebar, P1's full bar being yellow #FAD23C),
# leaving the page applies and saves it, and a relaunch opens on its look.
alt="$out/content-alt"
cp -r testdata/content "$alt"
mkdir -p "$alt/screenpacks"
cp -r "$(go list -m -f '{{.Dir}}' github.com/openkakutou/screenpack)/default" "$alt/screenpacks/alt"
chmod -R u+w "$alt/screenpacks"
convert -size 8x8 xc:'#204060' "$alt/screenpacks/alt/images/background.png"
./dist/openkakutou-linux-amd64 -content "$alt" -width 960 -height 720 >"$out/appearance.log" 2>&1 &
pid=$!
sleep 2
key Return                       # title -> main menu
key Down Down Down Down Down Down Down Down Down Down Down Down Down Return # Options (after Arcade, Free Battle, Survival, Survival Co-op, Team Arcade, Team Co-op, Team Versus, Time Attack, Training, Versus, Versus Co-op, Watch, Replays)
key Down Down Down Down Return; shot_when 23-appearance-default 200,100 16161C   # Appearance, drawn with the default pack
key Right; shot_when 24-appearance-preview-alt 200,100 204060                    # Screenpack: alt
key Down; shot_when 25-appearance-lifebar-sample 310,440 FAD23C # Lifebar row: the sample, once loaded
key Escape; sleep 0.5; shot_when 26-options-after-alt 200,100 204060             # leave the page: applied and saved
key Escape                       # leave Options
key Down Return                  # Quit
wait $pid || { echo "the game did not quit cleanly after choosing a screenpack:"; cat "$out/appearance.log"; exit 1; }
grep -q '"screenpack": "alt"' "$alt/config/appearance.json" || { echo "appearance.json was not saved with screenpack alt:"; cat "$alt/config/appearance.json"; exit 1; }
grep -q '"lifebar": "default"' "$alt/config/appearance.json" || { echo "appearance.json lost the lifebar:"; cat "$alt/config/appearance.json"; exit 1; }
before=$(convert "$out/23-appearance-default.png" -format '%[hex:u.p{200,100}]' info:)
preview=$(convert "$out/24-appearance-preview-alt.png" -format '%[hex:u.p{200,100}]' info:)
[ "$before" = "16161C" ] || { echo "23-appearance-default: the default pack's background is missing: pixel is $before, want 16161C"; exit 1; }
[ "$preview" != "$before" ] || { echo "the preview did not draw the alt screenpack: pixel is still $preview"; exit 1; }
# The sample is drawn in the page's lower half (half the screen lower than
# in a match: 360 px at 720), not over the page heading.
sample=$(convert "$out/25-appearance-lifebar-sample.png" -format '%[hex:u.p{310,440}]' info:)
[ "$sample" = "FAD23C" ] || { echo "the sample lifebar is not drawn: pixel is $sample, want FAD23C"; exit 1; }
heading=$(convert "$out/25-appearance-lifebar-sample.png" -format '%[hex:u.p{310,80}]' info:)
[ "$heading" != "FAD23C" ] || { echo "the sample lifebar still covers the page heading"; exit 1; }
applied=$(convert "$out/26-options-after-alt.png" -format '%[hex:u.p{200,100}]' info:)
[ "$applied" = "$preview" ] || { echo "the applied pack does not look like its preview: $applied vs $preview"; exit 1; }
! grep -q 'alt' "$out/appearance.log" || { echo "the alt screenpack raised a notice:"; cat "$out/appearance.log"; exit 1; }
./dist/openkakutou-linux-amd64 -content "$alt" -width 960 -height 720 >"$out/appearance2.log" 2>&1 &
pid=$!
sleep 2
shot_when 27-title-alt 200,100 204060
kill -0 $pid
kill $pid; wait $pid 2>/dev/null || true
relaunch=$(convert "$out/27-title-alt.png" -format '%[hex:u.p{200,100}]' info:)
[ "$relaunch" = "$preview" ] || { echo "the relaunch did not open on the alt screenpack: pixel is $relaunch, want $preview"; exit 1; }
! grep -qi 'screenpack' "$out/appearance2.log" || { echo "the relaunch raised a screenpack notice:"; cat "$out/appearance2.log"; exit 1; }

# 2. Deterministic in-program capture (the title screen) and error screen.
./dist/openkakutou-linux-amd64 -content "$content" -frames 5 -capture "$out/7-capture.png"
./dist/openkakutou-linux-amd64 -content /nonexistent -frames 5 -capture "$out/8-error.png"

# 2b. A driver without OpenGL 3.3 core: the game stops with a message naming
# the version it needs (backlog item 071).
if MESA_GL_VERSION_OVERRIDE=2.1 ./dist/openkakutou-linux-amd64 -content "$content" -frames 5 -capture "$out/8b-gl21.png" >"$out/gl21.log" 2>&1; then
  echo "the game started on OpenGL 2.1"; exit 1
fi
grep -q 'needs OpenGL 3.3' "$out/gl21.log" || { echo "no clear OpenGL 3.3 message:"; cat "$out/gl21.log"; exit 1; }

# 3. Quick versus: two characters on the command line start the match with
# no menu (Ikemen GO's command line), so frame 40 already shows the match, still
# in its intro, not the menu.
./dist/openkakutou-linux-amd64 fighter rival -content "$content" -s arena -rounds 1 -p2.ai 1 -frames 40 -capture "$out/11-quick-versus.png"
cmp -s "$out/7-capture.png" "$out/11-quick-versus.png" && { echo "quick versus showed the menu"; exit 1; }

# 4. The HUD draws the content's lifebars/default (testdata, original art):
# P1's full life bar is its yellow front sprite (#FAD23C), not the built-in bars.
# Frame 40: the round fades in from black over its first 30 ticks.
./dist/openkakutou-linux-amd64 fighter rival -content "$content" -s arena -width 960 -height 720 -frames 40 -capture "$out/12-lifebar.png"
bar=$(convert "$out/12-lifebar.png" -format '%[hex:u.p{150,40}]' info:)
[ "$bar" = "FAD23C" ] || { echo "lifebar not drawn: P1 bar pixel is $bar, want FAD23C"; exit 1; }

# 4b. The run-wide Ikemen GO options are accepted with no notice, and
# -togglelifebars hides the bars drawn in step 4.
./dist/openkakutou-linux-amd64 fighter rival -content "$content" -s arena -width 960 -height 720 \
  -setvolume 50 -nojoy -maxpowermode -fight lifebars/default/fight.def -r default -togglelifebars \
  -frames 40 -capture "$out/12b-options.png" >"$out/options.log" 2>&1
! grep -q 'is not supported yet\|not found' "$out/options.log" || { echo "run options raised a notice:"; cat "$out/options.log"; exit 1; }
hidden=$(convert "$out/12b-options.png" -format '%[hex:u.p{150,40}]' info:)
[ "$hidden" != "FAD23C" ] || { echo "-togglelifebars: the life bar is still drawn"; exit 1; }

# Options, controls, match setup and VS are drawn from the screenpack too: its
# ground (#16161C at 200x100; player 1's red side on the select and the versus) and the
# hundreds of colours of anti-aliased text; the pause menu, drawn over the
# frozen match, has the same colour count (the old one had about 26).
for shot_name in 1-select-p1 2-select-p2 3-stage 13-options 14-options-audio 15-options-audio-music 16-options-controls 17-controls-player1 18-controls-waiting 19-controls-bound 4-setup 4b-versus 9-setup-cpu 31-arcade-versus; do
  bg=$(convert "$out/$shot_name.png" -format '%[hex:u.p{200,100}]' info:)
  want=16161C
  case $shot_name in
    *select-p*) want=2B0C15 ;;
    *versus) want=16070C ;;
  esac
  [ "$bg" = "$want" ] || { echo "$shot_name: the screenpack background is missing: pixel is $bg, want $want"; exit 1; }
  [ "$(identify -format %k "$out/$shot_name.png")" -gt 200 ] || { echo "$shot_name: too few colours for a screenpack screen"; exit 1; }
done
[ "$(identify -format %k "$out/6b-pause.png")" -gt 200 ] || { echo "6b-pause: too few colours for the screenpack pause menu"; exit 1; }

# The error screen (a capture taken 5 frames in, so still fading in) is the
# screenpack's too: its text and fading background make hundreds of colours
# where the old bitmap one had 4.
[ "$(identify -format %k "$out/8-error.png")" -gt 200 ] || { echo "8-error: too few colours for the screenpack error screen"; exit 1; }
for f in "$out"/*.png; do
  colors=$(identify -format %k "$f")
  echo "$(basename "$f"): $colors colors"
  [ "$colors" -gt 2 ] || { echo "blank screenshot: $f"; exit 1; }
done
echo "smoke OK"
