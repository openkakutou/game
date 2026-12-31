// Command openkakutou is the native (Windows/Mac/Linux) OpenKakutou game:
// raw go-gl + SDL2, importing character/stage/sff/engine as Go packages.
//
// Its command line is Ikemen GO's (see -h and docs/command-line.md): given
// two characters, it starts one match without menus (quick versus) and
// quits when the match ends.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/audio"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/gfx"
	"github.com/openkakutou/game/native/internal/host"
	"github.com/openkakutou/game/native/internal/touch"
	"github.com/openkakutou/game/native/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "openkakutou:", err)
		os.Exit(1)
	}
}

// intFlag reads flag name as an integer of at least minimum, or fallback when
// it is absent.
func intFlag(flags map[string]string, name string, fallback, minimum int) (int, error) {
	raw, ok := flags[name]
	if !ok {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < minimum {
		return 0, fmt.Errorf("%s %q: must be a number of at least %d", name, raw, minimum)
	}
	return n, nil
}

// tickList is the numbers of raw, separated by commas.
func tickList(raw string) ([]int, error) {
	if raw == "" {
		return nil, nil
	}
	var ticks []int
	for _, field := range strings.Split(raw, ",") {
		tick, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("-shotticks %q: must be numbers separated by commas", raw)
		}
		ticks = append(ticks, tick)
	}
	return ticks, nil
}

func run() error {
	cl := game.ParseArgs(os.Args[1:])
	if cl.Help {
		fmt.Println(game.HelpText)
		return nil
	}
	frames, err := intFlag(cl.Flags, "-frames", 0, 0)
	if err != nil {
		return err
	}
	capture := cl.Flags["-capture"]
	// -replay and -shots are the fidelity videos' (docs/fidelity-videos.md),
	// left out of the help: -replay FILE plays a replay file, and -shots DIR
	// then steps one tick per frame and saves an image of each tick, or with
	// -shotticks N,N... saves those ticks alone, then stops
	// (scripts/pictures.sh).
	replayFile, shotDir := cl.Flags["-replay"], cl.Flags["-shots"]
	if shotDir != "" && replayFile == "" {
		return errors.New("-shots needs -replay")
	}
	shotTicks, err := tickList(cl.Flags["-shotticks"])
	if err != nil {
		return err
	}
	if shotDir != "" {
		if err := os.MkdirAll(shotDir, 0o755); err != nil {
			return err
		}
	}

	// -bench SECONDS is the frame time measure (docs/testing.md), left out of
	// the help: one tick per frame, vsync off, each frame waited for on the
	// GPU, a summary printed after SECONDS or when a -replay ends, and the one of the frames after the first
	// round; -benchout FILE writes those frames' times (cmd/framecheck-report reads them).
	benchSeconds, err := intFlag(cl.Flags, "-bench", 0, 0)
	if err != nil {
		return err
	}

	root := cl.Flags["-content"]
	if root == "" {
		exe, err := os.Executable()
		if err == nil {
			exe, err = filepath.EvalSymlinks(exe)
		}
		if err != nil {
			return fmt.Errorf("locating the program: %w", err)
		}
		root = host.ContentRoot(exe)
	}

	host.MapPaths(cl, root)
	quick, isQuick, notices, err := game.QuickVersusFrom(cl)
	if err != nil {
		return err
	}
	for _, n := range notices {
		fmt.Fprintln(os.Stderr, "openkakutou:", n)
	}
	run, err := game.RunOptionsFrom(cl)
	if err != nil {
		return err
	}
	fsys := host.Open(root)
	warn := func(msg string) { fmt.Fprintln(os.Stderr, "openkakutou:", msg) }
	settings := game.LoadSettings(fsys, game.SettingsPlatform(runtime.GOOS), host.ConfigWriter(root), warn)
	// -width and -height override the saved window size for this run only.
	width, err := intFlag(cl.Flags, "-width", settings.Video.WindowWidth, 1)
	if err != nil {
		return err
	}
	height, err := intFlag(cl.Flags, "-height", settings.Video.WindowHeight, 1)
	if err != nil {
		return err
	}

	// A missing folder is reported on the error screen, naming it.
	var chars, stages []game.Entry
	charsDir, stagesDir, folderErr := game.ContentFolders(fsys, root)
	if folderErr == nil {
		var charErr, stageErr error
		chars, charErr = game.DiscoverCharacters(fsys, charsDir)
		stages, stageErr = game.DiscoverStages(fsys, stagesDir)
		folderErr = errors.Join(charErr, stageErr)
	}
	packNames, packProblems := ui.DiscoverPacks(fsys)
	for _, n := range packProblems {
		warn(n)
	}
	// A selected screenpack or lifebar that is gone falls back to the default,
	// with a notice on stderr and on the options screen.
	loadPack := func(name string) *ui.Pack {
		p, notices := ui.LoadPack(fsys, name)
		for _, n := range notices {
			warn(n)
		}
		return p
	}
	// -r and -fight pick the screenpack and lifebar of this run only.
	packName := settings.Appearance.Screenpack
	if run.Screenpack != "" {
		packName = run.Screenpack
	}
	pack, packNotices := ui.LoadPack(fsys, packName)
	modes, modeNotices := game.DiscoverModes(fsys)
	for _, n := range modeNotices {
		fmt.Fprintln(os.Stderr, "openkakutou:", n)
	}
	flow := game.NewFlow(fsys, chars, stages, game.DefaultLoader(fsys, game.CommonFolder(fsys)), modes)
	for _, n := range game.RosterNotices(modes, chars, stages) {
		warn(n)
	}
	lifebars, lifebarProblems := game.DiscoverLifebars(fsys)
	for _, n := range lifebarProblems {
		warn(n)
	}
	hud, lifebarNotices := game.SelectLifebar(fsys, lifebars, settings.Appearance.Lifebar)
	if run.Fight != "" {
		fight, fightNotices := game.LoadLifebarDef(fsys, run.Fight)
		lifebarNotices = append(lifebarNotices, fightNotices...)
		if fight != nil {
			hud = fight
		}
	}
	flow.Settings = settings
	flow.Records = game.LoadRecords(fsys, host.ConfigWriter(root), warn)
	flow.Replays = game.LoadReplays(fsys, host.ConfigWriter(root), host.ConfigRemover(root), warn)
	flow.MaxPowerMode, flow.HideLifebars, flow.RunAILevel = run.MaxPowerMode, run.HideLifebars, run.AILevel
	_, flow.ClsnDisplay = cl.Flags["-clsn"]
	// The arcade ladder, the stages, the CPUs and the matches; a fixed seed under -frames,
	// so that a capture is the same on every run.
	seed := uint64(time.Now().UnixNano())
	if frames > 0 {
		seed = 1
	}
	flow.SeedRandom(seed)
	defer flow.SaveOpenConcern() // a closed window keeps the changes of the open screen
	settings.NoteScreenpack(packNotices)
	settings.NoteLifebar(lifebarNotices)
	flow.Packs, flow.Lifebars, flow.Lifebar = packNames, lifebars, hud
	// The screenpack's select screens say how their rosters are ordered.
	pack.Arrange(flow)
	switch {
	case replayFile != "":
		data, err := os.ReadFile(replayFile)
		if err != nil {
			return err
		}
		replay, err := game.ParseReplay(data)
		if err != nil {
			return fmt.Errorf("%s: %w", replayFile, err)
		}
		flow.PlayReplay(replay)
	case isQuick:
		for _, n := range flow.StartQuickVersus(quick) {
			fmt.Fprintln(os.Stderr, "openkakutou:", n)
		}
	case folderErr != nil:
		flow.Screen = game.ScreenError
		flow.Message = fmt.Sprintf("Cannot read the content: %v. Use -content to point at the content folder.", folderErr)
	}

	win, err := gfx.NewWindow("OpenKakutou", int32(width), int32(height))
	if err != nil {
		return err
	}
	defer win.Close()
	fmt.Println("renderer:", win.Renderer())
	applyVideo := func(w, h int) {
		v := settings.Video
		if err := win.ApplyVideo(v.Fullscreen, v.VSync && benchSeconds == 0, int32(w), int32(h)); err != nil {
			warn(err.Error())
		}
	}
	applyVideo(width, height)
	renderer := gfx.NewRenderer(win, pack, loadPack)
	drawn := 0 // frames drawn, the screens' clock under -frames
	if frames > 0 || shotDir != "" || benchSeconds > 0 {
		renderer.Clock = func() int { return drawn * 1000 / 60 }
	}

	var aud *audio.Player // nil plays nothing (-nosound)
	if _, off := cl.Flags["-nosound"]; !off {
		aud = audio.New()
		_, aud.NoMusic = cl.Flags["-nomusic"]
	}
	defer aud.Close()
	fmt.Println("audio:", aud.Driver())
	aud.SetPack(pack)
	// -setvolume sets the master volume until the player changes the audio options.
	volumes := settings.Audio
	if run.Volume >= 0 {
		volumes.Master = run.Volume
	}
	aud.SetVolumes(volumes)
	audioGen, videoGen, windowGen, appearanceGen := settings.AudioGen, settings.VideoGen, settings.WindowGen, settings.AppearanceGen

	pads := gfx.NoGamepads() // -nojoy: controllers are never opened
	if !run.NoJoy {
		pads = gfx.NewGamepads()
	}
	defer pads.Close()
	bindings := gfx.NewBindings()
	fingers := touch.NewPad() // the on-screen controls, shown once a finger touches the screen
	bindings.Update(settings) // the first PollEvents already reads the bound start
	var held [game.Players]input.TickInput
	var acc float64
	shotTick := 0 // the replay tick the last image shows
	var frameTimes, afterFirstRound game.FrameTimes
	rounds, roundOver := 0, false
	byPhase := map[string]*game.FrameTimes{}
	var memStats runtime.MemStats
	var gcCount uint32
	benchEnd := time.Now().Add(time.Duration(benchSeconds) * time.Second)
	last := time.Now()
	for n := 0; !flow.Quit && gfx.PollEvents(flow, pads, bindings, fingers); n++ {
		now := time.Now()
		ticks := game.Ticks(&acc, float64(now.Sub(last).Microseconds())/1000)
		if frames > 0 || shotDir != "" || benchSeconds > 0 {
			ticks = 1 // -frames: one tick per frame, so a capture is the same on every run
		}
		last = now
		bindings.Update(settings)
		gfx.Held(&held, pads, bindings, fingers)
		flow.Pads[2], flow.Pads[3] = pads.Has(2), pads.Has(3)
		for i := 0; i < ticks; i++ {
			flow.TickAll(&held)
		}
		if ticks > 0 {
			fingers.Settle() // a tick has read the lifted fingers' taps
		}
		if settings.AudioGen != audioGen {
			audioGen = settings.AudioGen
			aud.SetPack(pack)
			aud.SetVolumes(settings.Audio)
		}
		if settings.AppearanceGen != appearanceGen {
			// Leaving Options > Appearance with a change: the screens, the
			// menu audio and the roster order follow the new screenpack.
			appearanceGen = settings.AppearanceGen
			pack = renderer.SetPack(flow.ScreenpackChoice())
			pack.Arrange(flow)
			aud.SetPack(pack)
		}
		if settings.VideoGen != videoGen {
			videoGen = settings.VideoGen
			if settings.WindowGen != windowGen { // else keep the size, which -width/-height may have set
				windowGen = settings.WindowGen
				width, height = settings.Video.WindowWidth, settings.Video.WindowHeight
			}
			applyVideo(width, height)
		}
		aud.Update(flow)
		tickTime := time.Since(now)
		phase := benchPhase(flow)
		if len(shotTicks) > 0 {
			if shotTick >= slices.Max(shotTicks) {
				break
			}
			// The frame of another tick is drawn all the same: the lifebar moves on with each.
			win.DiscardPixels(!slices.Contains(shotTicks, flow.ReplayTicks()))
		}
		win.BeginFrame()
		renderer.Draw(flow)
		win.DrawTouch(fingers)
		drawn++
		if shotDir != "" && flow.ReplayTicks() > shotTick && flow.ReplayTickEnds() {
			shotTick = flow.ReplayTicks()
			if len(shotTicks) == 0 || slices.Contains(shotTicks, shotTick) {
				if err := win.SavePNG(filepath.Join(shotDir, fmt.Sprintf("tick-%04d.png", shotTick))); err != nil {
					return err
				}
				fmt.Printf("OKSHOT %d\n", shotTick)
			}
		}
		lastFrame := frames > 0 && n+1 >= frames
		if lastFrame && capture != "" {
			if err := win.SavePNG(capture); err != nil { // before the swap: the back buffer is still defined
				return err
			}
		}
		win.EndFrame()
		if benchSeconds > 0 {
			drawTime := time.Since(now) - tickTime
			win.Finish()
			frame := time.Since(now)
			frameTimes.Add(frame)
			if byPhase[phase] == nil {
				byPhase[phase] = &game.FrameTimes{}
			}
			byPhase[phase].Add(frame)
			if rounds > 0 && flow.Screen == game.ScreenMatch {
				afterFirstRound.Add(frame)
			}
			if flow.Match != nil {
				ended := flow.Match.RoundEnded()
				if ended && !roundOver {
					rounds++
				}
				roundOver = ended
			}
			runtime.ReadMemStats(&memStats) // after the timed part
			if frame > 16600*time.Microsecond {
				fmt.Printf("slow: frame %d at %.2f s, %s, %.2f ms = tick %.2f + draw %.2f + finish %.2f, GCs since the last frame %d\n",
					n, time.Since(benchEnd.Add(-time.Duration(benchSeconds)*time.Second)).Seconds(), phase,
					float64(frame)/1e6, float64(tickTime)/1e6, float64(drawTime)/1e6, float64(frame-tickTime-drawTime)/1e6, memStats.NumGC-gcCount)
			}
			gcCount = memStats.NumGC
			replayOver := replayFile != "" && flow.Screen != game.ScreenMatch
			if time.Now().After(benchEnd) || replayOver {
				fmt.Println("bench:", frameTimes.Summary())
				fmt.Println("bench after round 1:", afterFirstRound.Summary())
				if err := writeBenchTimes(cl.Flags["-benchout"], win.Renderer(), &afterFirstRound); err != nil {
					return err
				}
				for name, times := range byPhase {
					fmt.Printf("bench %s: %s\n", name, times.Summary())
				}
				break
			}
		}
		if shotDir != "" && flow.Screen != game.ScreenMatch {
			break // the replay is over
		}
		if lastFrame {
			break
		}
	}
	return nil
}

// writeBenchTimes writes the times of the frames after the first round to file (nothing when file is empty), the
// input of cmd/framecheck-report.
func writeBenchTimes(file, renderer string, times *game.FrameTimes) error {
	if file == "" {
		return nil
	}
	data, err := json.Marshal(struct {
		Renderer string    `json:"renderer"`
		FramesMS []float64 `json:"frames_ms"`
	}{renderer, times.Millis()})
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}

// benchPhase names what the frame shows: the screen, and in a match the
// round state (0 to 4, Ikemen GO's RoundState: 2 is the fight).
func benchPhase(flow *game.Flow) string {
	if flow.Match == nil {
		return fmt.Sprintf("screen %d", flow.Screen)
	}
	return fmt.Sprintf("round state %d", flow.Match.RoundState())
}
