package game

import (
	"github.com/openkakutou/engine/v2/round"
	sharedlifebar "github.com/openkakutou/lifebar"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// selectLifebar discovers the lifebars of root and selects name.
func selectLifebar(root, name string) (*HUDLifebar, []string) {
	fsys := os.DirFS(root)
	entries, problems := DiscoverLifebars(fsys)
	hud, notices := SelectLifebar(fsys, entries, name)
	return hud, append(problems, notices...)
}

func TestSelectLifebarUsesTheNamedFolderWhateverItsCase(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "lifebars", "default", "fight.def"), "[Lifebar]\n")
	put(t, filepath.Join(root, "lifebars", "VHD", "FIGHT.DEF"), "[Files]\nsff = FightHD.sff\n[Lifebar]\n")
	put(t, filepath.Join(root, "lifebars", "VHD", "fighthd.sff"), "x")

	hud, notices := selectLifebar(root, "vhd")
	if hud == nil || filepath.Base(filepath.Dir(hud.Def)) != "VHD" {
		t.Fatalf("hud = %+v, notices %v", hud, notices)
	}
	if hud.Sprites != "lifebars/VHD/fighthd.sff" {
		t.Errorf("sprites found case-insensitively: %q", hud.Sprites)
	}
	if len(notices) != 0 {
		t.Errorf("notices = %v", notices)
	}
}

func TestSelectLifebarFallsBackToDefault(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "lifebars", "default", "fight.def"), "[Files]\nsff = gone.sff\n[Lifebar]\n")
	put(t, filepath.Join(root, "lifebars", "broken", "fight.def"), "nothing")

	hud, notices := selectLifebar(root, "missing")
	if hud == nil || filepath.Base(filepath.Dir(hud.Def)) != "default" {
		t.Fatalf("hud = %+v", hud)
	}
	if hud.Sprites != "" {
		t.Errorf("a missing sprite file is dropped, got %q", hud.Sprites)
	}
	all := strings.Join(notices, "\n")
	for _, want := range []string{`"broken" skipped`, `"missing" not found`, `"gone.sff" not found`} {
		if !strings.Contains(all, want) {
			t.Errorf("notices lack %q:\n%s", want, all)
		}
	}
}

func TestSelectLifebarWithoutLifebarsKeepsBuiltInBars(t *testing.T) {
	root := t.TempDir()
	hud, notices := selectLifebar(root, "default")
	if hud != nil || len(notices) != 0 {
		t.Fatalf("hud %v notices %v", hud, notices)
	}
	hud, notices = selectLifebar(root, "gone")
	if hud != nil || len(notices) != 1 || !strings.Contains(notices[0], `lifebar "gone" not found`) {
		t.Fatalf("a missing selection: hud %v notices %v", hud, notices)
	}
}

func TestSelectLifebarLoadsItsFontsAndNamesTheMissingOnes(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "lifebars", "default", "fight.def"), "[Files]\nfont1 = num1.fnt\nfont2 = NUM1.DEF\nfont3 = gone.fnt\n[Lifebar]\n")
	for _, f := range []string{"num1.fnt", "num1.def", "num1.sff"} {
		raw, err := os.ReadFile(filepath.Join(reference, "fonts", f))
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(root, "lifebars", "default", "font", f), string(raw))
	}
	hud, notices := selectLifebar(root, "default")
	if hud == nil {
		t.Fatalf("no lifebar, notices %v", notices)
	}
	_, has1 := hud.Resources.Fonts[1]
	_, has2 := hud.Resources.Fonts[2]
	if !has1 || !has2 {
		t.Fatalf("fonts 1 (v1 in font/) and 2 (v2, other case) must load: %+v, notices %v", hud, notices)
	}
	if _, has3 := hud.Resources.Fonts[3]; has3 || len(notices) != 1 || !strings.Contains(notices[0], "font3") || !strings.Contains(notices[0], "built-in font") {
		t.Fatalf("notices = %v, want one naming font3 and the built-in fallback", notices)
	}
}

// A font .def names its glyph file in any case (Ikemen GO matches file names
// whatever their case): Pixel.def's "File = pixel.sff" reads Pixel.sff, as it
// does on Windows and macOS.
func TestSelectLifebarLoadsAFontWhoseGlyphFileHasAnotherCase(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "lifebars", "default", "fight.def"), "[Files]\nfont1 = fonts/Pixel.def\n[Lifebar]\n")
	def, err := os.ReadFile(filepath.Join(reference, "fonts", "num1.def"))
	if err != nil {
		t.Fatal(err)
	}
	glyphs, err := os.ReadFile(filepath.Join(reference, "fonts", "num1.sff"))
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(root, "lifebars", "default", "fonts", "Pixel.def"), strings.Replace(string(def), "File = num1.sff", "File = pixel.sff", 1))
	put(t, filepath.Join(root, "lifebars", "default", "fonts", "Pixel.sff"), string(glyphs))
	hud, notices := selectLifebar(root, "default")
	if hud == nil || len(notices) != 0 {
		t.Fatalf("font 1 must load: %+v, notices %v", hud, notices)
	}
	if _, has := hud.Resources.Fonts[1]; !has {
		t.Fatalf("font 1 must load: %+v, notices %v", hud, notices)
	}
}

// The lifebar's [Round] times run the round clock (fightscreen.go:3349-3449);
// the unset ones are round.DefaultTimings (the nightly's fight.def), and
// callfight.time 0 means no hold.
func TestSetup_RoundTimingsDefaultTheUnsetOnes(t *testing.T) {
	got := Setup{Timings: round.Timings{CtrlTime: 12, OverTime: 99}}.roundTimings()
	// Without a lifebar the KO slow motion is the nightly's: 60 ticks at 0.25, eased back over 45.
	want := round.Timings{StartWaitTime: 30, CtrlTime: 12, OverWaitTime: 45, OverWinTime: 45, OverTime: 99, Slow: round.Slow{Time: 60, FadeTime: 45, Speed: 0.25}}
	if got != want {
		t.Errorf("timings = %+v, want %+v", got, want)
	}
}

func TestSetup_NoLifebarTimingsAreTheEnginesDefaultsWhole(t *testing.T) {
	got := Setup{}.roundTimings()
	want := round.Timings{StartWaitTime: 30, CtrlTime: 50, OverWaitTime: 45, OverWinTime: 45, OverTime: 300, CallTime: 60, FadeOut: 30, Slow: round.Slow{Time: 60, FadeTime: 45, Speed: 0.25}}
	if got != want {
		t.Errorf("timings = %+v, want %+v", got, want)
	}
}

// fightscreen.go:3684 and 3769: the round call shows once round.time has
// passed, then the fight call waits callfight.time more.
func TestFlow_LifebarCallTimesHoldTheIntroForRoundThenCallFightTime(t *testing.T) {
	cases := []struct {
		name                 string
		roundTime, callFight int
		want                 int
	}{
		{"callfight alone", 0, 60, 60},
		{"round time first", 20, 60, 80},
		{"no hold", 0, 0, 0},
		{"a negative time holds nothing", -5, 30, 30},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newTestFlow(t)
			f.Lifebar = &HUDLifebar{Lifebar: &sharedlifebar.Lifebar{Round: sharedlifebar.Round{
				CtrlTime: 40, RoundTime: c.roundTime, CallFightTime: c.callFight,
			}}}
			noTeams, teamMatch := [2]Team{}, false
			got := f.matchSetup(noTeams, teamMatch).Timings
			if got.CallTime != c.want || got.CtrlTime != 40 {
				t.Errorf("timings = %+v, want CallTime %d and CtrlTime 40", got, c.want)
			}
		})
	}
}

// A replay holds the setup's rounds, timings and power, not the lifebar's KO
// slow motion; it changes the pace of the frames, never the ticks, so the
// lifebar of the match being played gives it (SFZ3: slow.time 40, not the 60 of
// the default).
func TestFlow_AReplayPlaysTheKOSlowMotionOfTheLifebar(t *testing.T) {
	f := newTestFlow(t)
	f.Lifebar = &HUDLifebar{Lifebar: &sharedlifebar.Lifebar{Round: sharedlifebar.Round{
		SlowTime: 40, SlowFadeTime: 30, SlowSpeed: 0.5,
	}}}
	f.replay = &replayPlayer{setup: Setup{Rounds: 1}}
	got := f.matchSetup([2]Team{}, false).Slow
	want := SlowMotion{Time: 40, FadeTime: 30, Speed: 0.5}
	if got != want {
		t.Errorf("slow motion = %+v, want %+v", got, want)
	}
}

// A lifebar that names one of the fonts Ikemen GO keeps in its own font folder
// and has no copy is not told its font is missing: the game finds it.
func TestSelectLifebarFindsTheFontsOfIkemenGOsOwnFolder(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "lifebars", "default", "fight.def"), "[Files]\nfont1 = font/default-3x5.def\nfont2 = default-3x5-bold.def\n[Lifebar]\n")
	hud, notices := selectLifebar(root, "default")
	if hud == nil {
		t.Fatalf("no lifebar, notices %v", notices)
	}
	if len(notices) != 0 {
		t.Errorf("notices = %v, want none: Ikemen GO's own fonts are not missing", notices)
	}
	if got := hud.Resources.Fonts[1].Engine; got != "default-3x5.def" {
		t.Errorf("font 1 = %+v, want Ikemen GO's default-3x5.def", hud.Resources.Fonts[1])
	}
}
