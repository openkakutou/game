package audio

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	sharedlifebar "github.com/openkakutou/lifebar"
	"github.com/openkakutou/stage"
	"github.com/veandco/go-sdl2/mix"
)

const content = "../../testdata/content"

// newPlayer opens a Player on the dummy driver and records its warnings.
func newPlayer(t *testing.T) (*Player, *[]string) {
	t.Helper()
	t.Setenv("SDL_AUDIODRIVER", "dummy")
	p := New()
	var warns []string
	p.warnf = func(format string, a ...any) { warns = append(warns, fmt.Sprintf(format, a...)) }
	t.Cleanup(p.Close)
	if !p.open {
		t.Fatal("mixer did not open on the dummy driver")
	}
	return p, &warns
}

// playing is how many of the fighters' and the menu's channels play a sound.
func playing(p *Player) int {
	n := 0
	for i := range p.voices {
		if p.voices[i].playing() {
			n++
		}
	}
	for channel := range menuChannels {
		n += mix.Playing(channel)
	}
	return n
}

func soundMs(p *Player, key sampleKey) int { return len(p.samples[key].pcm) / 4 * 1000 / sampleRate }

// sine is one second of 8 kHz mono PCM, long enough to still play when asserted.
func sine() character.Sound {
	pcm := make([]int16, 8000)
	for i := range pcm {
		pcm[i] = int16(8000 * math.Sin(2*math.Pi*440*float64(i)/8000))
	}
	return character.Sound{Group: 5, Sample: 0, SampleRate: 8000, Channels: 1, BitsPerSample: 16, PCM: pcm}
}

// matchFlow walks the real screen flow to a 3-round match on the arena stage,
// swapped for a close-quarters stage so holding "a" KOs quickly.
func matchFlow(t *testing.T) *game.Flow {
	t.Helper()
	fsys := os.DirFS(content)
	chars, _ := game.DiscoverCharacters(fsys, "chars")
	stages, _ := game.DiscoverStages(fsys, "stages")
	builtins, err := mode.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	versus := builtins[slices.IndexFunc(builtins, func(m mode.Mode) bool { return m.ID == "versus" })]
	f := game.NewFlow(fsys, chars, stages, game.DefaultLoader(fsys), []mode.Mode{versus})
	f.Navigate(game.NavConfirm) // title -> main menu
	f.Navigate(game.NavConfirm) // Versus
	f.Navigate(game.NavConfirm)
	f.Navigate(game.NavRight)
	f.Navigate(game.NavConfirm)
	f.Navigate(game.NavConfirm)
	f.SetupRow = game.SetupRowStart
	f.Navigate(game.NavConfirm)
	f.Navigate(game.NavConfirm) // VS screen
	if f.Screen != game.ScreenMatch {
		t.Fatalf("screen = %v, msg %q", f.Screen, f.Message)
	}
	m, err := game.NewMatch(f.Fighters[0], f.Fighters[1], &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -6, Right: 6}}, f.Setup())
	if err != nil {
		t.Fatal(err)
	}
	f.Match = m
	waitForFight(t, m)
	return f
}

// waitForFight plays the round's introduction: the fixture's fighters have no
// state 5900, so they answer to nothing before the fight.
func waitForFight(t *testing.T, m *game.Match) {
	t.Helper()
	for m.RoundState() < 2 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
}

// tapTicks counts hold calls so the attack button alternates pressed and
// released: engine reads a held button as one press, as Ikemen GO does
// (input.go:2621-2625), so repeated attacks need repeated presses.
var tapTicks int

func hold() [2]input.TickInput {
	tapTicks++
	if tapTicks%2 == 0 {
		return [2]input.TickInput{}
	}
	return [2]input.TickInput{{Buttons: map[string]bool{"a": true}}, {}}
}

func tickUntil(t *testing.T, f *game.Flow, done func() bool) {
	t.Helper()
	for i := 0; i < 6000 && !done(); i++ {
		f.Tick(hold())
	}
	if !done() {
		t.Fatalf("condition never reached, screen = %v", f.Screen)
	}
}

func TestNew_OpensMixerWithStereo44kAnd32FighterChannels(t *testing.T) {
	p, warns := newPlayer(t)
	freq, _, ch, _, err := mix.QuerySpec()
	if err != nil || freq != 44100 || ch != 2 {
		t.Errorf("spec = %d Hz, %d ch, err %v; want 44100 Hz, 2 ch", freq, ch, err)
	}
	if n := mix.AllocateChannels(-1); n != 4 {
		t.Errorf("%d channels for the menu sounds, want 4", n)
	}
	if n := len(p.voices); n != 32 { // Ikemen GO's WavChannels
		t.Errorf("%d fighter channels, want 32", n)
	}
	if len(*warns) != 0 {
		t.Errorf("warnings on a healthy open: %v", *warns)
	}
}

func TestNew_WithoutUsableAudioDeviceReturnsSafeNoOpPlayer(t *testing.T) {
	real := openAudio
	openAudio = func() error { return errors.New("no audio device") }
	defer func() { openAudio = real }()
	p := New()
	if p == nil || p.open {
		t.Fatalf("want a non-nil closed Player, got %+v", p)
	}
	f := matchFlow(t)
	p.Update(f) // must not panic
	if mix.PlayingMusic() {
		t.Error("a failed Player must stay silent")
	}
	p.Close()
	p.Close()
}

func TestNilPlayerMethodsAreNoOps(t *testing.T) {
	var p *Player
	p.Update(matchFlow(t))
	p.Close()
}

func TestUpdate_StartsStageMusicOnMatchAndLoopsItAcrossRoundsAndResult(t *testing.T) {
	p, warns := newPlayer(t)
	f := matchFlow(t)
	p.Update(f)
	if !mix.PlayingMusic() {
		t.Fatalf("music not playing at match start; warnings %v", *warns)
	}
	owner := p.owner
	tickUntil(t, f, func() bool { return f.Match.RoundEnded() })
	p.Update(f)
	tickUntil(t, f, func() bool { return f.Match.Progress().RoundsPlayed == 1 && !f.Match.RoundEnded() })
	p.Update(f)
	if !mix.PlayingMusic() || p.owner != owner {
		t.Error("music must keep playing, unchanged, into the next round")
	}
	tickUntil(t, f, func() bool { return f.Screen == game.ScreenResult })
	p.Update(f)
	if !mix.PlayingMusic() || p.owner != owner {
		t.Error("music must keep playing on the result screen")
	}
}

func TestUpdate_HaltsMusicOnBackToSelectAndRestartsItOnRematch(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	p.Update(f)
	tickUntil(t, f, func() bool { return f.Screen == game.ScreenResult })
	f.Navigate(game.NavConfirm) // rematch: new Match
	p.Update(f)
	if !mix.PlayingMusic() || p.owner != f.Match {
		t.Fatal("rematch must restart the music under the new match")
	}
	f.Navigate(game.NavPause) // pause menu
	f.Navigate(game.NavDown)
	f.Navigate(game.NavDown)
	f.Navigate(game.NavConfirm) // Character Change
	p.Update(f)
	if mix.PlayingMusic() || p.owner != nil {
		t.Error("back to select must leave silence and no owner")
	}
}

func TestUpdate_PauseMenuHoldsTheMusicAndContinueResumesIt(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	p.Update(f)
	f.Navigate(game.NavPause)
	p.Update(f)
	if !mix.PausedMusic() {
		t.Fatal("the pause menu must pause the music")
	}
	if !p.held.Load() {
		t.Fatal("the pause menu must hold the fighters' sounds")
	}
	f.Navigate(game.NavConfirm) // Continue
	p.Update(f)
	if mix.PausedMusic() || !mix.PlayingMusic() || p.held.Load() {
		t.Fatal("Continue must resume the music and the sounds")
	}
	f.Navigate(game.NavPause)
	p.Update(f)
	f.Navigate(game.NavDown)
	f.Navigate(game.NavConfirm) // Restart: a new match, music from the start, not paused
	p.Update(f)
	if mix.PausedMusic() || !mix.PlayingMusic() || p.owner != f.Match {
		t.Fatal("Restart must play the music again, unpaused")
	}
}

func TestUpdate_RematchRestartsMusicThatHadStopped(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	p.Update(f)
	tickUntil(t, f, func() bool { return f.Screen == game.ScreenResult })
	mix.HaltMusic()
	f.Navigate(game.NavConfirm)
	p.Update(f)
	if !mix.PlayingMusic() {
		t.Error("rematch must start the music again")
	}
}

func TestUpdate_MissingMusicFileLeavesSilenceAndWarnsOnceNamingThePath(t *testing.T) {
	p, warns := newPlayer(t)
	f := matchFlow(t)
	f.Stage.MusicFile = "nope.ogg"
	for i := 0; i < 3; i++ {
		p.Update(f)
	}
	if mix.PlayingMusic() {
		t.Error("missing music must stay silent")
	}
	if len(*warns) != 1 || !strings.Contains((*warns)[0], "nope.ogg") {
		t.Errorf("warnings = %v, want exactly one naming nope.ogg", *warns)
	}
}

func TestUpdate_GarbageMusicFileLeavesSilence(t *testing.T) {
	p, warns := newPlayer(t)
	f := matchFlow(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "bad.mp3"), []byte("this is not audio at all"))
	f.FS = os.DirFS(dir)
	f.StageDefPath = "stage.def"
	f.Stage.MusicFile = "bad.mp3"
	p.Update(f)
	if mix.PlayingMusic() || len(*warns) != 1 {
		t.Errorf("playing=%v warnings=%v, want silence and one warning", mix.PlayingMusic(), *warns)
	}
}

func TestUpdate_StageWithoutMusicStaysSilentWithoutWarning(t *testing.T) {
	p, warns := newPlayer(t)
	f := matchFlow(t)
	f.Stage.MusicFile = ""
	p.Update(f)
	if mix.PlayingMusic() || len(*warns) != 0 {
		t.Errorf("playing=%v warnings=%v", mix.PlayingMusic(), *warns)
	}
}

func withSample(f *game.Flow, side int) {
	f.Fighters[side].Char.Sounds = []character.SoundGroup{{Index: 5, Sounds: []character.Sound{sine()}}}
}

// attackFrames ticks the match holding the attack, calling Update each frame,
// for n frames.
func attackFrames(p *Player, f *game.Flow, n int) {
	for i := 0; i < n; i++ {
		f.Tick(hold())
		p.Update(f)
	}
}

func TestUpdate_CueWithKnownSamplePlaysOnAChannel(t *testing.T) {
	p, warns := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	for i := 0; i < 30 && playing(p) == 0; i++ {
		attackFrames(p, f, 1)
	}
	if n := playing(p); n != 1 {
		t.Errorf("playing channels = %d, want 1; warnings %v", n, *warns)
	}
	if c := p.samples[(sampleKey{group: 5, sample: 0})]; c == nil {
		t.Error("the decoded sample must be cached")
	}
}

// playUntilCached drives attacks until a sample is audible and cached.
func playUntilCached(t *testing.T, p *Player, f *game.Flow) {
	t.Helper()
	for i := 0; i < 60 && (playing(p) == 0 || p.samples[sampleKey{group: 5, sample: 0}] == nil); i++ {
		attackFrames(p, f, 1)
	}
	if playing(p) == 0 || p.samples[sampleKey{group: 5, sample: 0}] == nil {
		t.Fatal("test setup: a sample should be playing and cached")
	}
}

func TestUpdate_OwnerChangeSilencesEffectsAndEmptiesTheChunkCache(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	playUntilCached(t, p, f)
	f.Navigate(game.NavPause) // pause menu
	f.Navigate(game.NavDown)
	f.Navigate(game.NavDown)
	f.Navigate(game.NavConfirm) // Character Change: the owner becomes nil
	p.Update(f)
	if n := playing(p); n != 0 {
		t.Errorf("playing channels = %d, want 0 after the owner changed", n)
	}
	if len(p.samples) != 0 {
		t.Errorf("cached chunks = %d, want 0 after the owner changed", len(p.samples))
	}
	if p.owner != nil {
		t.Error("owner must be nil on the select screen")
	}
}

func TestUpdate_RematchWithAnotherSampleBankPlaysTheNewSampleNotTheCachedOne(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0) // 1 s sample
	playUntilCached(t, p, f)
	if ms := soundMs(p, sampleKey{group: 5, sample: 0}); ms < 990 || ms > 1010 {
		t.Fatalf("test setup: first chunk = %d ms, want about 1000", ms)
	}
	oldOwner := p.owner
	loadFighter := f.Loader.Fighter
	f.Loader.Fighter = func(def string) (*game.Fighter, error) {
		fighter, err := loadFighter(def)
		if err == nil {
			short := sine()
			short.PCM = short.PCM[:4000] // 0.5 s
			fighter.Char.Sounds = []character.SoundGroup{{Index: 5, Sounds: []character.Sound{short}}}
		}
		return fighter, err
	}
	tickUntil(t, f, func() bool { return f.Screen == game.ScreenResult })
	f.Navigate(game.NavConfirm) // rematch: a new Match with freshly loaded fighters
	p.Update(f)
	if p.owner == oldOwner || p.owner != f.Match {
		t.Fatal("test setup: the rematch must hand the player a new owner")
	}
	if n := playing(p); n != 0 {
		t.Fatalf("playing channels = %d right after the rematch, want 0", n)
	}
	waitForFight(t, f.Match)
	playUntilCached(t, p, f)
	if ms := soundMs(p, sampleKey{group: 5, sample: 0}); ms < 490 || ms > 510 {
		t.Errorf("cached chunk = %d ms, want about 500 (the new bank), not the previous match's 1000", ms)
	}
	if n := playing(p); n != 1 {
		t.Errorf("playing channels = %d, want exactly 1", n)
	}
}

func TestUpdate_EffectsBeyondThePoolCutTheOldestSilently(t *testing.T) {
	p, warns := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	attackFrames(p, f, 300) // one cue per attack, the 1 s sample outlives them all
	if n := playing(p); n > mixChannels {
		t.Errorf("playing channels = %d, want at most %d", n, mixChannels)
	}
	if p.started <= mixChannels {
		t.Fatalf("test setup: %d effects started, want more than the %d channels", p.started, mixChannels)
	}
	if p.dropped != 0 {
		t.Errorf("dropped = %d, want 0: as Ikemen GO, a new effect cuts the oldest one", p.dropped)
	}
	if len(*warns) != 0 {
		t.Errorf("cutting an effect must be silent, got %v", *warns)
	}
}

func TestUpdate_SameChannelCutsTheFightersPreviousSound(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	c := voiceCue(1)
	c.Channel = 0
	p.playCue(f, c)
	p.playCue(f, c)
	if n := playing(p); n != 1 {
		t.Errorf("playing channels = %d, want 1: channel 0 is cut, not doubled", n)
	}
	c.LowPriority = true
	p.playCue(f, c)
	if p.dropped != 1 {
		t.Errorf("dropped = %d, want 1: lowpriority waits for the busy channel", p.dropped)
	}
	c.Channel, c.LowPriority = -1, false
	p.playCue(f, c)
	if n := playing(p); n != 2 {
		t.Errorf("playing channels = %d, want 2: channel -1 never cuts", n)
	}
}

func TestUpdate_CharacterWithoutThatSampleIsSkippedAndWarnedOnce(t *testing.T) {
	p, warns := newPlayer(t) // fixture characters carry no sound bank
	f := matchFlow(t)
	attackFrames(p, f, 60) // several attacks, each cues 5,0
	if playing(p) != 0 {
		t.Error("an unknown sample must not play")
	}
	if len(*warns) != 1 || !strings.Contains((*warns)[0], "5") {
		t.Errorf("warnings = %v, want exactly one", *warns)
	}
}

func TestUpdate_UndecodableSampleIsSkippedAndCachedAsFailure(t *testing.T) {
	p, warns := newPlayer(t)
	f := matchFlow(t)
	bad := sine()
	bad.Channels = 0 // present in the bank but cannot be wrapped as a WAV
	f.Fighters[0].Char.Sounds = []character.SoundGroup{{Index: 5, Sounds: []character.Sound{bad}}}
	attackFrames(p, f, 60)
	if playing(p) != 0 || len(*warns) != 1 {
		t.Errorf("playing=%d warnings=%v, want silence and one warning", playing(p), *warns)
	}
	if c, ok := p.samples[sampleKey{group: 5, sample: 0}]; !ok || c != nil {
		t.Errorf("failure must be cached as a nil chunk, got %v ok=%v", c, ok)
	}
}

func TestUpdate_LeavesCuesUnplayedWhenNoMatchIsShown(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	p.Update(f)
	m := f.Match
	for f.Match.State.Fighters[0].StateNo != 200 {
		f.Tick(hold())
	}
	f.Tick(hold())
	f.Screen = game.ScreenSelect
	p.Update(f)
	if playing(p) != 0 {
		t.Error("nothing may play once the match is gone")
	}
	if len(m.DrainCues(nil)) == 0 {
		t.Error("test setup: an attack cue should have been pending")
	}
}

func TestClose_IsIdempotentAndReleasesTheMixer(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	p.Update(f)
	attackFrames(p, f, 30)
	if playing(p) == 0 {
		t.Fatal("test setup: a sample should be playing")
	}
	p.Close()
	p.Close()
	if _, _, _, open, _ := mix.QuerySpec(); open != 0 {
		t.Errorf("mixer still open after Close (open=%d)", open)
	}
	p.Update(f) // after Close: no-op, no panic
}

func TestUpdate_WithNoStateChangeDoesNotAllocate(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	p.Update(f)
	if n := testing.AllocsPerRun(50, func() { p.Update(f) }); n != 0 {
		t.Errorf("idle Update allocs = %v, want 0", n)
	}
}

func writeFile(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDriver_ReportsTheDummyDriverWhenOpenAndOffWhenNot(t *testing.T) {
	p, _ := newPlayer(t)
	if got := p.Driver(); got != "dummy" {
		t.Errorf("open player driver = %q, want dummy", got)
	}
	var none *Player
	if got := none.Driver(); got != "off" {
		t.Errorf("nil player driver = %q, want off", got)
	}
}

func TestSetVolumes_MasterMultipliesMusicAndEffects(t *testing.T) {
	p, _ := newPlayer(t)
	p.SetVolumes(game.Audio{Master: 50, Music: 50, Effects: 100})
	if got := mix.VolumeMusic(-1); got != 32 {
		t.Errorf("music volume = %d, want 32 (128 x 50%% x 50%%)", got)
	}
	if got := mix.Volume(0, -1); got != 64 {
		t.Errorf("menu sounds volume = %d, want 64 (128 x 50%% x 100%%)", got)
	}
	if got := p.voices[mixChannels-1].volume.get(); got != 0.5 {
		t.Errorf("fighters' volume = %v, want 0.5", got)
	}
	p.SetVolumes(game.Audio{Master: 100, Music: 0, Effects: 100})
	if got := mix.VolumeMusic(-1); got != 0 {
		t.Errorf("music volume = %d, want 0", got)
	}
	if got := mix.Volume(menuChannels-1, -1); got != 128 {
		t.Errorf("menu sounds volume of the last channel = %d, want 128", got)
	}
}

// demoFlow is a flow on the title with the Watch mode and a demo that starts
// after 3 idle ticks; ticking it 3 times starts the demo match.
func demoFlow(t *testing.T) *game.Flow {
	t.Helper()
	fsys := os.DirFS(content)
	chars, _ := game.DiscoverCharacters(fsys, "chars")
	stages, _ := game.DiscoverStages(fsys, "stages")
	builtins, err := mode.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	watch := builtins[slices.IndexFunc(builtins, func(m mode.Mode) bool { return m.ID == "watch" })]
	f := game.NewFlow(fsys, chars, stages, game.DefaultLoader(fsys), []mode.Mode{watch})
	f.Rand = func(int) int { return 0 }
	f.Demo = game.Demo{Enabled: true, IdleTicks: 3, FightTicks: 1000}
	var none [game.Players]input.TickInput
	for range 3 {
		f.TickAll(&none)
	}
	if f.Screen != game.ScreenMatch {
		t.Fatalf("screen = %v, msg %q, want the demo match", f.Screen, f.Message)
	}
	return f
}

// Ikemen GO's demo: fight.playbgm = 0 (no stage music) and the fight's sounds
// stay on (music.go:437 @ 54d4148a only gates the music).
func TestUpdate_DemoPlaysTheMatchCuesWithoutTheStageMusic(t *testing.T) {
	p, _ := newPlayer(t)
	f := demoFlow(t)
	if f.Stage.MusicFile == "" {
		t.Fatal("test setup: the stage must have music")
	}
	f.Match.QueueLifebarSound(sharedlifebar.SoundRef{Group: 5, Number: 7})
	p.Update(f)
	if mix.PlayingMusic() {
		t.Error("the stage music plays in a demo")
	}
	if _, tried := p.samples[sampleKey{group: 5, sample: 7, lifebar: true}]; !tried {
		t.Error("the demo match's cue was not played (its sample was never looked up)")
	}
	if left := f.Match.DrainCues(nil); len(left) != 0 {
		t.Errorf("cues left pending: %v", left)
	}
}

// A demo is a match of its own: what the player cached for its fighters (a
// sample, or the record of a failed load) must not serve the next demo's, whose
// characters sit in the same sheets.
func TestUpdate_ADemoEndingForgetsTheSoundsItCached(t *testing.T) {
	p, _ := newPlayer(t)
	f := demoFlow(t)
	key := sampleKey{group: 5, sample: 7, lifebar: true}
	f.Match.QueueLifebarSound(sharedlifebar.SoundRef{Group: 5, Number: 7})
	p.Update(f)
	if _, cached := p.samples[key]; !cached {
		t.Fatal("test setup: the demo's cue should have been looked up")
	}
	f.Navigate(game.NavConfirm) // any key: back to the title
	p.Update(f)
	if len(p.samples) != 0 {
		t.Errorf("cached chunks = %d after the demo, want 0", len(p.samples))
	}
	if n := playing(p); n != 0 {
		t.Errorf("playing channels = %d after the demo, want 0", n)
	}
}

func TestUpdate_ANewDemoStartsWithNoCachedSound(t *testing.T) {
	p, _ := newPlayer(t)
	f := demoFlow(t)
	f.Match.QueueLifebarSound(sharedlifebar.SoundRef{Group: 5, Number: 7})
	p.Update(f)
	// The next demo begins before the player saw a frame of the title.
	f.Navigate(game.NavConfirm)
	var none [game.Players]input.TickInput
	for range 3 {
		f.TickAll(&none)
	}
	if f.Screen != game.ScreenMatch {
		t.Fatalf("screen = %v, want the second demo", f.Screen)
	}
	p.Update(f)
	if len(p.samples) != 0 {
		t.Errorf("cached chunks = %d in the second demo, want 0", len(p.samples))
	}
}
