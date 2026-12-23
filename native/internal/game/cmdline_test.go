package game

import (
	"github.com/openkakutou/game/native/internal/mode"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

// Quick versus follows Ikemen GO's command line (commit 54d4148a):
// processCommandLine (src/main.go:241-361) for the parsing, main.f_commandLine
// (external/script/main.lua:1023-1256) for the match.

func TestParseArgs_TwoLeadingNamesAreP1AndP2(t *testing.T) {
	cl := ParseArgs([]string{"kfm", "kfm", "-s", "Training", "-rounds", "3"})
	want := map[string]string{"-p1": "kfm", "-p2": "kfm", "-s": "Training", "-rounds": "3"}
	if !mapsEqual(cl.Flags, want) {
		t.Errorf("flags = %v, want %v", cl.Flags, want)
	}
}

func TestParseArgs_NamesAfterAFlagAreNotPlayers(t *testing.T) {
	// main.go:351: positional names count only before the first flag.
	cl := ParseArgs([]string{"-nosound", "kfm", "kfm"})
	if _, ok := cl.Flags["-p1"]; ok {
		t.Errorf("flags = %v: a name after a flag must not become -p1", cl.Flags)
	}
	if cl.Flags["-nosound"] != "true" {
		t.Errorf("-nosound = %q, want true (a boolean flag takes no value)", cl.Flags["-nosound"])
	}
}

func TestParseArgs_NegativeNumberIsAValueAndALastFlagWithoutValueIsTrue(t *testing.T) {
	cl := ParseArgs([]string{"-p1", "kfm", "-time", "-1", "-p2", "kfm", "-p2.ai", "4", "-loadmotif"})
	if cl.Flags["-time"] != "-1" || cl.Flags["-p2.ai"] != "4" || cl.Flags["-loadmotif"] != "true" {
		t.Errorf("flags = %v", cl.Flags)
	}
}

func TestParseArgs_PowerShellSplitPlayerOptionIsJoined(t *testing.T) {
	// main.go:244-259: PowerShell may pass "-p1.ai" as "-p1" ".ai".
	cl := ParseArgs([]string{"kfm", "kfm", "-p1", ".ai", "3"})
	if cl.Flags["-p1.ai"] != "3" {
		t.Errorf("flags = %v, want -p1.ai 3", cl.Flags)
	}
}

func TestParseArgs_HelpFlags(t *testing.T) {
	for _, h := range []string{"-h", "-?", "-%"} {
		if !ParseArgs([]string{"kfm", h}).Help {
			t.Errorf("%s: Help = false", h)
		}
	}
	if ParseArgs([]string{"-height", "720"}).Help {
		t.Error("-height is not help")
	}
}

func TestQuickVersusFrom_NeedsBothPlayers(t *testing.T) {
	_, ok, _, err := QuickVersusFrom(ParseArgs([]string{"-p1", "kfm"}))
	if ok || err != nil {
		t.Errorf("ok, err = %v, %v, want false, nil: one player starts the menus", ok, err)
	}
	_, ok, _, _ = QuickVersusFrom(ParseArgs([]string{"kfm", "kfm", "-loadmotif"}))
	if ok {
		t.Error("-loadmotif: quick versus starts only without it (main.lua:1255)")
	}
}

func TestQuickVersusFrom_DefaultsAndOptions(t *testing.T) {
	qv, ok, notices, err := QuickVersusFrom(ParseArgs([]string{"kfm", "Ryu", "-s", "Training", "-rounds", "3", "-time", "60",
		"-p2.ai", "8", "-p1.life", "500", "-p2.power", "3000"}))
	if err != nil || !ok {
		t.Fatalf("ok, err = %v, %v", ok, err)
	}
	if qv.P1 != "kfm" || qv.P2 != "Ryu" || qv.Stage != "Training" {
		t.Errorf("qv = %+v", qv)
	}
	s := qv.Setup()
	// -rounds is the rounds to win (main.lua:1110-1115, setMatchWins): 3 wins = best of 5.
	if s.Rounds != 5 || s.TimeLimitSeconds != 60 || !s.CPU()[1] || s.CPU()[0] {
		t.Errorf("setup = %+v", s)
	}
	if s.Start[0].Life != 500 || s.Start[1].Power != 3000 || s.Start[1].Life != 0 {
		t.Errorf("start = %+v", s.Start)
	}
	if s.AILevel[1] != 8 || len(notices) != 0 {
		t.Errorf("AI level = %v, notices = %v; want level 8 and no notice", s.AILevel, notices)
	}

	qv, _, _, _ = QuickVersusFrom(ParseArgs([]string{"kfm", "kfm"}))
	if s := qv.Setup(); s.Rounds != 3 || s.TimeLimitSeconds != 99 || s.CPU() != [2]bool{} {
		t.Errorf("defaults = %+v, want best of 3 (2 wins), 99 s, both human (Ikemen GO's defaults)", s)
	}
	qv, _, _, _ = QuickVersusFrom(ParseArgs([]string{"kfm", "kfm", "-time", "-1"}))
	if qv.Setup().TimeLimitSeconds != 0 {
		t.Error("-time -1: want no time limit")
	}
}

func TestQuickVersusFrom_UnsupportedOptionsAreNamedNotFatal(t *testing.T) {
	_, ok, notices, err := QuickVersusFrom(ParseArgs([]string{"kfm", "kfm", "-p3", "kfm", "-tmode1", "1", "-p1.guardPoints", "3", "-zzz", "1"}))
	if !ok || err != nil {
		t.Fatalf("ok, err = %v, %v", ok, err)
	}
	for _, flag := range []string{"-p3", "-tmode1", "-p1.guardPoints", "-zzz"} {
		if !slices.ContainsFunc(notices, func(n string) bool { return strings.Contains(n, flag) }) {
			t.Errorf("notices = %v, want one naming %s", notices, flag)
		}
	}
}

func TestQuickVersusFrom_InvalidValuesAreErrorsNamingTheOption(t *testing.T) {
	for _, args := range [][]string{
		{"-rounds", "0"}, {"-rounds", "x"}, {"-time", "0"}, {"-time", "-2"},
		{"-p1.ai", "-1"}, {"-p1.life", "0"}, {"-p2.life", "x"}, {"-p1.power", "-1"},
	} {
		_, _, _, err := QuickVersusFrom(ParseArgs(append([]string{"kfm", "kfm"}, args...)))
		if err == nil || !strings.Contains(err.Error(), args[0]) {
			t.Errorf("%v: err = %v, want one naming %s", args, err, args[0])
		}
	}
}

// contentTree builds root/chars/kfm/kfm.def, root/chars/Ryu/Ryu Groove.def,
// root/stages/Training.def, root/stages/stage0.def.
func contentTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, p := range []string{"chars/kfm/kfm.def", "chars/Ryu/Ryu Groove.def", "stages/Training.def", "stages/stage0.def", "stages/Dojo/Dojo.def"} {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestResolveCharDef_FollowsIkemenGOsSearch(t *testing.T) {
	root := contentTree(t)
	cases := map[string]string{
		"kfm":                        "chars/kfm/kfm.def", // folder name (system.go:5414-5422)
		"KFM":                        "chars/kfm/kfm.def", // case-insensitive, as the rest of the content
		"Ryu/Ryu Groove.def":         "chars/Ryu/Ryu Groove.def",
		"Ryu/Ryu Groove":             "chars/Ryu/Ryu Groove.def", // a path without .def tries the file first
		"chars/kfm/kfm.def":          "chars/kfm/kfm.def",
		`Ryu\Ryu Groove.def`:         "chars/Ryu/Ryu Groove.def",
		filepath.Join(root, "chars"): "",
	}
	for decl, want := range cases {
		got, err := ResolveCharDef(os.DirFS(root), decl)
		if want == "" {
			if err == nil {
				t.Errorf("%q: got %q, want an error", decl, got)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v, want %s", decl, got, err, want)
		}
	}
	if _, err := ResolveCharDef(os.DirFS(root), "nobody"); err == nil || !strings.Contains(err.Error(), "nobody") {
		t.Errorf("missing: err = %v, want one naming it", err)
	}
}

func TestResolveStageDef_FollowsIkemenGOsSearch(t *testing.T) {
	root := contentTree(t)
	for decl, want := range map[string]string{
		"Training":            "stages/Training.def", // system.go:5476-5480
		"training.def":        "stages/Training.def",
		"Dojo":                "stages/Dojo/Dojo.def",
		"stages/Training.def": "stages/Training.def",
	} {
		got, err := ResolveStageDef(os.DirFS(root), decl)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v, want %s", decl, got, err, want)
		}
	}
	if _, err := ResolveStageDef(os.DirFS(root), "nowhere"); err == nil {
		t.Error("missing stage: want an error")
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func quickFlow(t *testing.T) *Flow {
	t.Helper()
	fsys := os.DirFS(content)
	stages, _ := DiscoverStages(fsys, "stages")
	return NewFlow(fsys, nil, stages, DefaultLoader(fsys), []mode.Mode{versusMode(t)})
}

func TestStartQuickVersus_StartsTheMatchWithoutMenus(t *testing.T) {
	f := quickFlow(t)
	q, _, _, _ := QuickVersusFrom(ParseArgs([]string{"fighter", "rival", "-rounds", "1", "-time", "-1", "-p2.ai", "1", "-p1.life", "300"}))
	notices := f.StartQuickVersus(q)
	if f.Screen != ScreenMatch || f.Match == nil {
		t.Fatalf("screen = %v (%s), want the match", f.Screen, f.Message)
	}
	if len(notices) != 0 {
		t.Errorf("notices = %v", notices)
	}
	if s := f.Match.Setup; s.Rounds != 1 || s.TimeLimitSeconds != 0 || f.cpus[1] == nil || f.cpus[0] != nil {
		t.Errorf("setup = %+v, cpus = %v", s, f.cpus)
	}
	if h := f.Match.State.Fighters[0].Health; h != 300 {
		t.Errorf("P1 life = %d, want 300", h)
	}
}

func TestStartQuickVersus_QuitsWhenTheMatchEndsOrThePlayerLeaves(t *testing.T) {
	f := quickFlow(t)
	q, _, _, _ := QuickVersusFrom(ParseArgs([]string{"fighter", "rival", "-rounds", "1"}))
	f.StartQuickVersus(q)
	f.Match.Over = true
	f.Match.LastRound.Outcome = 1
	f.Match.roundOver = true
	f.RoundOverTicks = 1
	f.Tick([2]input.TickInput{})
	if !f.Quit || f.Screen == ScreenResult {
		t.Errorf("Quit, screen = %v, %v, want the game to quit after the match (main.lua:1252)", f.Quit, f.Screen)
	}

	f = quickFlow(t)
	f.StartQuickVersus(q)
	f.Navigate(NavPause) // pause menu: Continue, Restart, Exit
	f.Navigate(NavUp)    // wraps to Exit
	f.Navigate(NavConfirm)
	if !f.Quit {
		t.Error("Exit from a quick versus match must quit, there is no menu to go back to")
	}
}

func TestStartQuickVersus_UnknownStageFallsBackWithANoticeAndUnknownCharacterIsAnError(t *testing.T) {
	f := quickFlow(t)
	q, _, _, _ := QuickVersusFrom(ParseArgs([]string{"fighter", "rival", "-s", "nowhere"}))
	notices := f.StartQuickVersus(q)
	if f.Screen != ScreenMatch || len(notices) != 1 || !strings.Contains(notices[0], "nowhere") {
		t.Errorf("screen, notices = %v, %v, want the match on the default stage and a notice naming nowhere", f.Screen, notices)
	}

	f = quickFlow(t)
	q, _, _, _ = QuickVersusFrom(ParseArgs([]string{"fighter", "nobody"}))
	f.StartQuickVersus(q)
	if f.Screen != ScreenError || !strings.Contains(f.Message, "nobody") {
		t.Errorf("screen, message = %v, %q, want an error naming nobody", f.Screen, f.Message)
	}
}

func TestQuickVersusFrom_TheVideoOptionsAreHiddenButKnown(t *testing.T) {
	cl := ParseArgs([]string{"-replay", "m.replay", "-shots", "out"})

	_, _, notices, err := QuickVersusFrom(cl)

	if err != nil || len(notices) != 0 {
		t.Errorf("notices %v, err %v, want none: the options drive the run", notices, err)
	}
	if strings.Contains(HelpText, "-replay") || strings.Contains(HelpText, "-shots") {
		t.Error("the help names the hidden video options")
	}
}

func TestQuickVersusFrom_ClsnAndBenchAreKnownOptions(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		flag string
		want string
	}{
		{"-clsn takes no value", []string{"kfm", "kfm", "-clsn", "5", "-s", "Training"}, "-clsn", "true"},
		{"-bench takes its seconds", []string{"kfm", "kfm", "-bench", "5", "-s", "Training"}, "-bench", "5"},
	} {
		cl := ParseArgs(c.args)
		qv, ok, notices, err := QuickVersusFrom(cl)

		if !ok || err != nil || len(notices) != 0 {
			t.Errorf("%s: ok, notices, err = %v, %v, %v, want a match and no notice", c.name, ok, notices, err)
		}
		if qv.Stage != "Training" {
			t.Errorf("%s: stage = %q, want Training: the option swallowed the next argument", c.name, qv.Stage)
		}
		if c.flag != "" && cl.Flags[c.flag] != c.want {
			t.Errorf("%s: %s = %q, want %q", c.name, c.flag, cl.Flags[c.flag], c.want)
		}
	}
}

// -pN.color asks for a palette (main.lua:1060); without it the same character
// twice wears 1 then 2, as Ikemen GO's quick versus gives them.
func TestQuickVersusFrom_ReadsThePalettesAsked(t *testing.T) {
	q, ok, notices, err := QuickVersusFrom(ParseArgs([]string{"-p1", "fighter", "-p2", "fighter", "-p2.color", "4"}))
	if !ok || err != nil || len(notices) != 0 {
		t.Fatalf("ok %v, err %v, notices %v", ok, err, notices)
	}
	if q.Colors != [2]int{0, 4} {
		t.Errorf("Colors = %v, want [0 4]", q.Colors)
	}
	if _, _, _, err := QuickVersusFrom(ParseArgs([]string{"-p1", "a", "-p2", "b", "-p1.color", "0"})); err == nil {
		t.Error("-p1.color 0 must be refused: palettes count from 1")
	}
}

func TestStartQuickVersus_TheSameCharacterTwiceWearsTwoPalettes(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want [2]int
	}{
		{"no colour asked", []string{"-p1", "fighter", "-p2", "fighter"}, [2]int{1, 2}},
		{"player 2 asks for 4", []string{"-p1", "fighter", "-p2", "fighter", "-p2.color", "4"}, [2]int{1, 4}},
		{"two characters", []string{"-p1", "fighter", "-p2", "rival"}, [2]int{1, 1}},
	} {
		f := quickFlow(t)
		q, _, _, _ := QuickVersusFrom(ParseArgs(c.args))
		f.StartQuickVersus(q)
		if f.Match == nil {
			t.Fatalf("%s: no match (%s)", c.name, f.Message)
		}
		if got := [2]int{f.Fighters[0].PaletteNo, f.Fighters[1].PaletteNo}; got != c.want {
			t.Errorf("%s: palettes = %v, want %v", c.name, got, c.want)
		}
	}
}
