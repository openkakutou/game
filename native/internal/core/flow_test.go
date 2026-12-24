package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/game/native/internal/ui"
)

const flowReq = `{"characters":[{"id":"fighter","files":{"def":"chars/fighter/fighter.def"}},{"id":"rival","files":{"def":"chars/rival/rival.def"}}],
"stages":[{"id":"arena","files":{"def":"stages/arena.def"}},{"id":"close","files":{"def":"stages/close.def"}}],"viewWidth":640,"viewHeight":480,"nowMs":1796484612000}`

const kfmFlowReq = `{"characters":[{"id":"kfm","files":{"def":"chars/kfm/kfm.def"}}],
"stages":[{"id":"arena","files":{"def":"stages/arena.def"}}],"viewWidth":640,"viewHeight":480,"nowMs":1796484612000}`

// startedFlow is a Core with the test content and a flow started on flowReq.
func startedFlow(t *testing.T) *Core {
	t.Helper()
	c := loaded(t)
	if got := decode(t, c.StartFlow(flowReq)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	return c
}

// frameOf is a decoded frame reply.
type frameOf struct {
	Screen        string         `json:"screen"`
	Pack          string         `json:"pack"`
	Audio         map[string]int `json:"audio"`
	AppearanceGen int            `json:"appearanceGen"`
	Ops           [][]any        `json:"ops"`
	Glyphs        []float64      `json:"glyphs"`
	Match         map[string]any `json:"match"`
	Defs          []string       `json:"defs"`
	Banner        string         `json:"banner"`
	Cues          [][]string     `json:"cues"`
	Saves         [][]string     `json:"saves"`
}

func frame(t *testing.T, c *Core, req string) frameOf {
	t.Helper()
	raw := c.Frame(req)
	var f frameOf
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		t.Fatalf("not JSON: %q: %v", raw, err)
	}
	if f.Screen == "" {
		t.Fatalf("not a frame: %s", raw)
	}
	return f
}

// texts are the strings the frame's text ops draw, in paint order.
func (f frameOf) texts() []string {
	var out []string
	for _, op := range f.Ops {
		if op[0].(float64) != 2 {
			continue
		}
		first, n := int(op[10].(float64)), int(op[11].(float64))
		var sb strings.Builder
		for i := first; i < first+n; i++ {
			sb.WriteRune(rune(f.Glyphs[2*i]))
		}
		out = append(out, sb.String())
	}
	return out
}

// menuDowns are the "down" inputs that take the main menu's cursor from the
// first mode to the mode id ("replays" for Replays, "options" for Options),
// the built-in modes being the menu's entries in file-name order.
func menuDowns(t *testing.T, id string) []string {
	t.Helper()
	modes, err := mode.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	// Bonus Games is hidden while no bonus character is installed.
	modes = slices.DeleteFunc(modes, func(m mode.Mode) bool { return m.Rules.Bonus })
	at := slices.IndexFunc(modes, func(m mode.Mode) bool { return m.ID == id })
	switch id {
	case "replays":
		at = len(modes)
	case "options":
		at = len(modes) + 1
	}
	if at < 0 {
		t.Fatalf("no main menu entry %q", id)
	}
	return slices.Repeat([]string{"down"}, at)
}

// enterEntry opens the main menu from the title, enters the entry id and
// sends the inputs after it.
func enterEntry(t *testing.T, c *Core, id string, then ...string) frameOf {
	t.Helper()
	inputs := append([]string{"confirm"}, menuDowns(t, id)...)
	inputs = append(inputs, "confirm")
	return press(t, c, append(inputs, then...)...)
}

func press(t *testing.T, c *Core, inputs ...string) frameOf {
	t.Helper()
	var f frameOf
	for _, in := range inputs {
		f = frame(t, c, `{"menu":{"`+in+`":true}}`)
	}
	return f
}

// fixture compares got with testdata/<name>; UPDATE_FIXTURES=1 rewrites it.
// The TypeScript tests of the web read the same files.
func fixture(t *testing.T, name, got string) {
	t.Helper()
	file := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_FIXTURES") != "" {
		if err := os.WriteFile(file, []byte(got+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := sameFrame(strings.TrimSpace(string(want)), got); err != nil {
		t.Errorf("%s differs from the frame (%v):\n got %s\nwant %s\n(UPDATE_FIXTURES=1 rewrites it, then the web's tests need to follow)", name, err, got, want)
	}
}

// floatTolerance absorbs the last digits a float32 layout can differ by
// between CPUs (arm64 fuses multiply-adds), far below a pixel.
const floatTolerance = 1e-3

// sameFrame reports how two JSON replies differ, numbers compared within
// floatTolerance.
func sameFrame(want, got string) error {
	var w, g any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		return fmt.Errorf("want: %w", err)
	}
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		return fmt.Errorf("got: %w", err)
	}
	return sameValue("$", w, g)
}

func sameValue(at string, w, g any) error {
	switch wv := w.(type) {
	case float64:
		gv, ok := g.(float64)
		if !ok || math.Abs(wv-gv) > floatTolerance {
			return fmt.Errorf("%s: %v, want %v", at, g, w)
		}
		return nil
	case []any:
		gv, ok := g.([]any)
		if !ok || len(gv) != len(wv) {
			return fmt.Errorf("%s: %v, want %d items", at, g, len(wv))
		}
		for i := range wv {
			if err := sameValue(fmt.Sprintf("%s[%d]", at, i), wv[i], gv[i]); err != nil {
				return err
			}
		}
		return nil
	case map[string]any:
		gv, ok := g.(map[string]any)
		if !ok || len(gv) != len(wv) {
			return fmt.Errorf("%s: keys %v, want %v", at, slices.Sorted(maps.Keys(gv)), slices.Sorted(maps.Keys(wv)))
		}
		for k, item := range wv {
			if err := sameValue(at+"."+k, item, gv[k]); err != nil {
				return err
			}
		}
		return nil
	}
	if w != g {
		return fmt.Errorf("%s: %v, want %v", at, g, w)
	}
	return nil
}

func TestFrame_TitleListsThePressStartScreen(t *testing.T) {
	c := startedFlow(t)
	raw := c.Frame(`{}`)
	fixture(t, "frame-title.json", raw)
	f := frame(t, c, `{}`)
	if f.Screen != "title" || f.Pack != "default" || f.Match != nil || f.Defs != nil || len(f.Cues) != 0 {
		t.Errorf("frame = %+v", f)
	}
	if !slices.Equal(f.texts(), []string{"PRESS START", "PRESS START"}) { // the shadow, then the text
		t.Errorf("texts = %q, want PRESS START", f.texts())
	}
	first := f.Ops[0]
	if first[0] != 1.0 || first[14] != "images/background.png" || first[13] != 0.0 {
		t.Errorf("first op = %v, want the background image of the pack's own files", first)
	}
}

func TestFrame_ConfirmOpensTheMainMenuWithoutQuit(t *testing.T) {
	c := startedFlow(t)
	f := press(t, c, "confirm")
	// The default pack shows 6 entries at once: Options is below them.
	want := []string{"Arcade", "Free Battle", "Survival", "Survival Co-op", "Team Arcade", "Team Co-op"}
	if !slices.Equal(f.texts(), want) {
		t.Errorf("menu = %q, want %q", f.texts(), want)
	}
	if !slices.Equal(f.Cues[0], []string{"confirm", "title"}) || len(f.Cues) != 1 {
		t.Errorf("cues = %v, want the confirm sound once", f.Cues)
	}
	fixture(t, "frame-menu.json", c.Frame(`{}`))
	last := press(t, c, "up") // wraps to the last entry: Options, no Quit
	if want := []string{"Training", "Versus", "Versus Co-op", "Watch", "Replays", "Options"}; !slices.Equal(last.texts(), want) {
		t.Errorf("menu on the last entry = %q, want %q", last.texts(), want)
	}
}

func TestFrame_VersusWalksFromTheMenuToTheMatch(t *testing.T) {
	c := startedFlow(t)
	var screens []string
	for _, step := range [][]string{
		{"confirm"}, append(menuDowns(t, "versus"), "confirm"),
		{"confirm", "right", "confirm"}, // both fighters: player 2 picks the second one, rival
		{"confirm"},                     // the stage
		{"confirm"},                     // the setup opens on Start
	} {
		screens = append(screens, press(t, c, step...).Screen)
	}
	want := []string{"title", "characterSelect", "stageSelect", "matchSetup", "versus"}
	if !slices.Equal(screens, want) {
		t.Fatalf("screens = %q, want %q", screens, want)
	}
	f := frame(t, c, `{}`)
	for i := 0; f.Screen == "versus" && i < 600; i++ {
		f = frame(t, c, `{"elapsedMs":16.7}`)
	}
	if f.Screen != "match" || f.Match == nil || len(f.Ops) != 0 {
		t.Fatalf("after the VS screen: screen %q, match %v, %d ops; want the match with no screenpack op", f.Screen, f.Match != nil, len(f.Ops))
	}
	if f.Match["round"] != 1.0 || fmt.Sprint(f.Match["roundsToWin"]) != "[2 2]" || len(f.Match["fighters"].([]any)) != 2 {
		t.Errorf("match = %v", f.Match)
	}
	wantDefs := []string{"chars/fighter/fighter.def", "chars/rival/rival.def", "stages/arena.def"}
	if !slices.Equal(f.Defs, wantDefs) {
		t.Errorf("defs = %q, want %q", f.Defs, wantDefs)
	}
	fixture(t, "frame-match.json", c.Frame(`{}`))

	before := f.Match["tick"].(float64)
	f = frame(t, c, `{"elapsedMs":34,"p1":{"buttons":{"a":true}}}`) // two 60 Hz ticks
	if got := f.Match["tick"].(float64) - before; got != 2 {
		t.Errorf("ticks run = %v, want 2 for 34 ms", got)
	}
}

func TestFrame_BackPausesTheMatch(t *testing.T) {
	c := startedFlow(t)
	enterEntry(t, c, "versus", "confirm", "confirm", "confirm", "confirm")
	f := frame(t, c, `{"elapsedMs":16.7}`)
	for i := 0; f.Screen == "versus" && i < 600; i++ {
		f = frame(t, c, `{"elapsedMs":16.7}`)
	}
	f = press(t, c, "back")
	if f.Screen != "pause" || f.Match == nil {
		t.Fatalf("screen %q, match %v; want the pause menu over the match", f.Screen, f.Match != nil)
	}
	if !slices.Contains(f.texts(), "PAUSE") {
		t.Errorf("texts = %q, want the PAUSE title", f.texts())
	}
	paused := f.Match["tick"]
	f = frame(t, c, `{"elapsedMs":100}`)
	if f.Match["tick"] != paused {
		t.Errorf("the match advanced while paused: %v -> %v", paused, f.Match["tick"])
	}
}

func TestFrame_OptionsHaveNeitherControlsNorVideoAndKeepTheChanges(t *testing.T) {
	c := startedFlow(t)
	f := enterEntry(t, c, "options")
	if f.Screen != "options" {
		t.Fatalf("screen = %q, want options", f.Screen)
	}
	want := []string{"Gameplay", "Audio", "Appearance", "Back"}
	if got := f.texts(); !slices.Equal(got[len(got)-4:], want) {
		t.Errorf("rows = %q, want them to end with %q (no Controls, no Video)", got, want)
	}
	press(t, c, "confirm") // Gameplay: Rounds is the first row
	press(t, c, "right")
	if got := c.flow.settings.Gameplay.Rounds; got != 5 {
		t.Errorf("rounds after one right = %d, want 5 (from 3)", got)
	}
	press(t, c, "back")
	f = press(t, c, "confirm") // Gameplay again
	if got := f.texts(); !slices.Contains(got, "5") || slices.Contains(got, "3") {
		t.Errorf("values shown after coming back = %q, want the 5 rounds kept", got)
	}
}

func TestFrame_CarriesTheAudioVolumesAndFollowsTheAudioOptions(t *testing.T) {
	c := startedFlow(t)
	f := frame(t, c, `{}`)
	want := map[string]int{"master": 100, "music": 100, "effects": 100}
	if !maps.Equal(f.Audio, want) {
		t.Fatalf("audio = %v, want the defaults %v", f.Audio, want)
	}
	enterEntry(t, c, "options")
	press(t, c, "down", "confirm") // Audio
	press(t, c, "left")            // the first row: Master
	f = frame(t, c, `{}`)
	if f.Audio["master"] >= 100 || f.Audio["music"] != 100 || f.Audio["effects"] != 100 {
		t.Errorf("audio after lowering the master = %v, want master below 100 only", f.Audio)
	}
	if got := c.flow.settings.Audio.Master; f.Audio["master"] != got {
		t.Errorf("frame master = %d, settings have %d", f.Audio["master"], got)
	}
}

func TestStartFlow_RejectsBadRequests(t *testing.T) {
	c := loaded(t)
	cases := map[string]struct{ req, want string }{
		"not json":      {`{`, "invalid request"},
		"trailing data": {flowReq + `{}`, "invalid request"},
		"no view":       {strings.Replace(flowReq, `"viewWidth":640`, `"viewWidth":0`, 1), "viewWidth and viewHeight"},
		"unmounted def": {strings.Replace(flowReq, "chars/rival/rival.def", "chars/ghost/ghost.def", 1), `character "rival"`},
		"unmounted map": {strings.Replace(flowReq, "stages/close.def", "stages/none.def", 1), `stage "close"`},
		"no id":         {strings.Replace(flowReq, `"id":"fighter"`, `"id":""`, 1), "has no id"},
	}
	for name, tc := range cases {
		if got := reason(t, c.StartFlow(tc.req)); !strings.Contains(got, tc.want) {
			t.Errorf("%s: reason = %q, want it to contain %q", name, got, tc.want)
		}
	}
}

func TestFrame_RejectsBadRequests(t *testing.T) {
	c := loaded(t)
	if got := reason(t, c.Frame(`{}`)); !strings.Contains(got, "no flow started") {
		t.Errorf("before startFlow: %q", got)
	}
	c = startedFlow(t)
	for _, req := range []string{``, `{`, `{"menu":{"jump":true}}`, `{"menu":{"up":1}}`, `{"p5":{}}`, `{"elapsedMs":-1}`, `{"elapsedMs":"x"}`, `{}x`,
		`{"p1":{"jump":true}}`, `{"p1":{"buttons":{"q":true}}}`, `{"p1":{"up":"yes"}}`, `{"p1":{"buttons":{"a":1}}}`,
		`{"p1":{"u\u0070":true}}`, `{"p1":{"up":true`, `{"p1":`, `{"p2":{"buttons":{"a":true}`,
		`{"storyboardButtons":["q"]}`, `{"storyboardButtons":["d"]}`, `{"storyboardButtons":[1]}`, `{"storyboardButtons":"a"}`,
		`{"storyboardButtons":["a"`, `{"storyboardButtons":["a",]}`, `{"storyboardButtons":["a" "b"]}`, `{"storyboardButtons":[,]}`, `{"storyboardButtons":["a`} {
		if got := reason(t, c.Frame(req)); !strings.Contains(got, "invalid request") {
			t.Errorf("Frame(%q) reason = %q, want invalid request", req, got)
		}
	}
}

// A frame's request allocates nothing for the storyboard buttons it lists.
func TestFrame_StoryboardButtonsCostNoAllocation(t *testing.T) {
	c := startedFlow(t)
	req := `{"storyboardButtons":["a","s","x"],"elapsedMs":16.7}`
	c.Frame(req) // grows the buffers
	if got := testing.AllocsPerRun(50, func() { c.Frame(req) }); got != 1 {
		t.Errorf("a frame with storyboard buttons allocates %v times, want 1 (the reply)", got)
	}
}

func TestFrame_AnEmptyRosterShowsTheErrorScreen(t *testing.T) {
	c := loaded(t)
	c.StartFlow(strings.Replace(flowReq, flowReq[strings.Index(flowReq, `"characters":[`):strings.Index(flowReq, `,
"stages"`)], `"characters":[]`, 1))
	f := frame(t, c, `{}`)
	if f.Screen != "error" || !slices.Contains(f.texts(), "SOMETHING WENT WRONG") {
		t.Errorf("screen %q, texts %q; want the error screen", f.Screen, f.texts())
	}
}

func TestPackFile_ReadsTheDrawnPacksFiles(t *testing.T) {
	c := startedFlow(t)
	frame(t, c, `{}`)
	png, err := c.PackFile(0, "images/logo.png")
	if err != nil || !bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")) {
		t.Errorf("logo = %d bytes, err %v; want a PNG", len(png), err)
	}
	font, err := c.PackFile(0, "fonts/NotoSans-Bold.ttf")
	if err != nil || !bytes.HasPrefix(font, []byte{0, 1, 0, 0}) {
		t.Errorf("font = %d bytes, err %v; want a TrueType file", len(font), err)
	}
	for _, tc := range []struct {
		source int
		name   string
	}{{0, "images/none.png"}, {1, "../x"}, {2, "images/logo.png"}, {-1, "images/logo.png"}} {
		if data, err := c.PackFile(tc.source, tc.name); err == nil {
			t.Errorf("PackFile(%d, %q) = %d bytes, want an error", tc.source, tc.name, len(data))
		}
	}
	if _, err := New().PackFile(0, "images/logo.png"); err == nil {
		t.Error("PackFile before startFlow: want an error")
	}
}

func TestPackSound_ReadsTheFileOfAMenuSoundOnAScreen(t *testing.T) {
	c := startedFlow(t)
	frame(t, c, `{}`)
	for _, name := range []string{"move", "confirm", "cancel"} {
		data, found, err := c.PackSound("title", name)
		if err != nil || !found || !(bytes.HasPrefix(data, []byte("RIFF")) || bytes.HasPrefix(data, []byte("OggS"))) {
			t.Errorf("PackSound(title, %s) = %d bytes, found %v, err %v; want a WAV or Ogg file", name, len(data), found, err)
		}
	}
	if data, found, err := c.PackSound("title", "nosuchsound"); found || err != nil || data != nil {
		t.Errorf("PackSound of an unknown sound = %d bytes, found %v, err %v; want none, no error", len(data), found, err)
	}
	if _, _, err := New().PackSound("title", "confirm"); err == nil {
		t.Error("PackSound before startFlow: want an error")
	}
}

func TestPortrait_DecodesTheCharactersPortraits(t *testing.T) {
	c := loaded(t)
	withKFM(t, c)
	if got := decode(t, c.StartFlow(kfmFlowReq)); got["ok"] != true {
		t.Fatal(got)
	}
	large := c.Portrait(0, true)
	if large.Err != "" || large.Width != 120 || large.Height != 140 || len(large.Pixels) != 120*140*4 {
		t.Errorf("large = %dx%d, %d bytes, err %q; want 120x140 RGBA", large.Width, large.Height, len(large.Pixels), large.Err)
	}
	small := c.Portrait(0, false)
	if small.Err != "" || small.Width != 25 || small.Height != 25 {
		t.Errorf("small = %dx%d, err %q; want 25x25", small.Width, small.Height, small.Err)
	}
}

func TestPortrait_ReportsMissingOnes(t *testing.T) {
	c := startedFlow(t)
	if got := c.Portrait(0, true); got.Err == "" || got.Pixels != nil {
		t.Errorf("a character without portrait: %+v, want an error", got)
	}
	for _, n := range []int{-1, 2} {
		if got := c.Portrait(n, true); !strings.Contains(got.Err, "no character") {
			t.Errorf("Portrait(%d).Err = %q, want no character", n, got.Err)
		}
	}
	if got := New().Portrait(0, true); got.Err == "" {
		t.Error("Portrait before startFlow: want an error")
	}
}

func TestPortraitSizes_DecodesAtMostTheBudgetPerFrame(t *testing.T) {
	c := loaded(t)
	withKFM(t, c)
	var chars []string
	for range 2 * ui.PortraitsPerFrame {
		chars = append(chars, `{"id":"kfm","files":{"def":"chars/kfm/kfm.def"}}`)
	}
	req := `{"characters":[` + strings.Join(chars, ",") + `],"stages":[{"id":"arena","files":{"def":"stages/arena.def"}}],"viewWidth":640,"viewHeight":480,"nowMs":1796484612000}`
	if got := decode(t, c.StartFlow(req)); got["ok"] != true {
		t.Fatal(got)
	}
	sizes := c.flow.portraits
	shown := func() int {
		n := 0
		for i := range len(chars) {
			if _, _, ok := sizes.PortraitSize(i, true); ok {
				n++
			}
		}
		return n
	}
	sizes.newFrame()
	if got := shown(); got != 8 {
		t.Errorf("first frame shows %d portraits, want 8", got)
	}
	sizes.newFrame()
	if got := shown(); got != 16 {
		t.Errorf("second frame shows %d portraits, want all 16", got)
	}
	if w, h, ok := sizes.PortraitSize(0, true); !ok || w != 120 || h != 140 {
		t.Errorf("size = %vx%v ok=%v, want 120x140", w, h, ok)
	}
}

// Ikemen GO draws a select portrait at 320 over its character's localcoord
// width (char.go:4261-4264): a 640-wide character's 120x140 portrait is laid
// out at 60x70.
func TestPortraitSizes_AreAtTheirCharactersLocalcoordRatio(t *testing.T) {
	c := loaded(t)
	withKFM(t, c)
	c.StartFlow(kfmFlowReq)
	sizes := c.flow.portraits
	sizes.newFrame()
	c.flow.flow.Chars[0].LocalcoordWidth = 640
	if w, h, ok := sizes.PortraitSize(0, true); !ok || w != 60 || h != 70 {
		t.Errorf("size = %vx%v ok=%v, want 60x70", w, h, ok)
	}
}

func TestFrame_SelectDrawsThePortraits(t *testing.T) {
	c := loaded(t)
	withKFM(t, c)
	c.StartFlow(kfmFlowReq)
	enterEntry(t, c, "versus")
	frame(t, c, `{}`)
	fixture(t, "frame-select.json", c.Frame(`{}`))
	f := frame(t, c, `{}`)
	portraits := 0
	for _, op := range f.Ops {
		if op[0] == 3.0 {
			portraits++
		}
	}
	if f.Screen != "characterSelect" || portraits == 0 {
		t.Errorf("screen %q with %d portrait ops, want the select with portraits", f.Screen, portraits)
	}
}

// TestFrame_AllocatesOnlyTheResultString pins that a steady menu frame costs
// the reply string and nothing else.
func TestFrame_AllocatesOnlyTheResultString(t *testing.T) {
	c := startedFlow(t)
	press(t, c, "confirm")
	c.Frame(`{"elapsedMs":16.7}`) // grows the buffers
	if got := testing.AllocsPerRun(50, func() { c.Frame(`{"elapsedMs":16.7}`) }); got != 1 {
		t.Errorf("a menu frame allocates %v times, want 1 (the reply)", got)
	}
}

func TestSameFrame_ToleratesTheLastDigitsOfFloatsOnly(t *testing.T) {
	base := `{"screen":"title","ops":[[1,87.416565,46.29,"images/a.png"]],"glyphs":[80,18.21875]}`
	if err := sameFrame(base, `{"screen":"title","ops":[[1,87.41657,46.290001,"images/a.png"]],"glyphs":[80,18.218752]}`); err != nil {
		t.Errorf("a last-digit float difference must pass: %v", err)
	}
	for name, other := range map[string]string{
		"a moved op":      `{"screen":"title","ops":[[1,88.416565,46.29,"images/a.png"]],"glyphs":[80,18.21875]}`,
		"another screen":  `{"screen":"menu","ops":[[1,87.416565,46.29,"images/a.png"]],"glyphs":[80,18.21875]}`,
		"another path":    `{"screen":"title","ops":[[1,87.416565,46.29,"images/b.png"]],"glyphs":[80,18.21875]}`,
		"a missing glyph": `{"screen":"title","ops":[[1,87.416565,46.29,"images/a.png"]],"glyphs":[80]}`,
		"an extra key":    `{"screen":"title","ops":[[1,87.416565,46.29,"images/a.png"]],"glyphs":[80,18.21875],"x":1}`,
		"not JSON":        `{"screen":`,
	} {
		if err := sameFrame(base, other); err == nil {
			t.Errorf("%s must differ", name)
		}
	}
}

func TestFrame_CarriesTheFilesTheGameWroteOnceThenTheHostMountsThemBack(t *testing.T) {
	c := startedFlow(t)
	if f := frame(t, c, `{}`); len(f.Saves) != 0 {
		t.Fatalf("saves = %q before any write, want none", f.Saves)
	}
	c.flow.flow.Records.OfferTime("timeattack", "kfm", 5940)
	c.flow.flow.Records.OfferTime("timeattack", "kfm", 5000) // the last content goes out, once
	f := frame(t, c, `{}`)
	if len(f.Saves) != 1 || f.Saves[0][0] != game.RecordsFile || !strings.Contains(f.Saves[0][1], `"kfm": 5000`) {
		t.Fatalf("saves = %q, want %s with the last best time", f.Saves, game.RecordsFile)
	}
	if again := frame(t, c, `{}`); len(again.Saves) != 0 {
		t.Errorf("saves = %q on the next frame, want none: each write goes out once", again.Saves)
	}
	// A new start in the same page reads what the game wrote.
	if got := decode(t, c.StartFlow(flowReq)); got["ok"] != true {
		t.Fatalf("startFlow again: %v", got)
	}
	if best, _ := c.flow.flow.Records.BestTime("timeattack", "kfm"); best != 5000 {
		t.Errorf("best after a new start = %d, want 5000", best)
	}
	// The host keeps the file and mounts it before the next StartFlow.
	next := loaded(t)
	if got := decode(t, next.Mount(f.Saves[0][0], []byte(f.Saves[0][1]))); got["ok"] != true {
		t.Fatalf("mount: %v", got)
	}
	if got := decode(t, next.StartFlow(flowReq)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	if best, ok := next.flow.flow.Records.BestTime("timeattack", "kfm"); !ok || best != 5000 {
		t.Errorf("best after the remount = %d, %v, want 5000", best, ok)
	}
}

// replayFile is a valid replay of the test content.
var replayFile = fmt.Sprintf(`{"formatVersion":%d,"mode":"","sides":[{"team":"single","characters":["chars/fighter/fighter.def"]},{"team":"single","characters":["chars/rival/rival.def"]}],"stage":"stages/close.def","setup":{"Rounds":1},"inputs":"1 - -\n"}`, game.ReplayFormat)

func TestFrame_CarriesTheReplaysTheGameSavedAndRemovedAndTheHostMountsThemBack(t *testing.T) {
	c := startedFlow(t)
	replays := c.flow.flow.Replays
	for i := range game.MaxReplays + 1 {
		replays.Save(fmt.Sprintf("2026-12-05_10-00-%02d_fighter_vs_rival", i), []byte(replayFile))
	}
	f := frame(t, c, `{}`)
	var kept, removed []string
	for _, save := range f.Saves {
		if save[1] == "" {
			removed = append(removed, save[0])
		} else {
			kept = append(kept, save[0])
		}
	}
	if len(kept) != game.MaxReplays || len(removed) != 1 || removed[0] != "save/replays/2026-12-05_10-00-00_fighter_vs_rival.replay" {
		t.Fatalf("kept %d, removed %q; want 10 kept and the oldest removed (an empty content)", len(kept), removed)
	}
	// The host mounts the kept files back before the next start, and the
	// replays menu lists them, newest first.
	next := loaded(t)
	for _, save := range f.Saves {
		if save[1] != "" {
			next.Mount(save[0], []byte(save[1]))
		}
	}
	if got := decode(t, next.StartFlow(flowReq)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	shown := enterEntry(t, next, "replays")
	texts := shown.texts()
	if !slices.Contains(texts, "2026-12-05_10-00-10_fighter_vs_rival") || slices.Contains(texts, "2026-12-05_10-00-00_fighter_vs_rival") {
		t.Errorf("replays menu shows %q, want the newest, not the removed one", texts)
	}
}

func TestFrame_APlayedReplayShowsTheMatchAndReturnsToTheReplaysMenuOnPause(t *testing.T) {
	c := startedFlow(t)
	c.flow.flow.Replays.Save("2026-12-05_10-00-00_fighter_vs_rival", []byte(replayFile))
	f := enterEntry(t, c, "replays", "confirm")
	if f.Screen != "match" || f.Match == nil {
		t.Fatalf("screen = %q, want the replayed match", f.Screen)
	}
	f = press(t, c, "pause")
	if slices.Contains(f.texts(), "Back") == false || f.Screen == "match" {
		t.Errorf("after pause: screen %q texts %q, want the replays menu", f.Screen, f.texts())
	}
}

// The frames of a demo match say so, for the web not to play its stage music
// (fight.playbgm = 0 of Ikemen GO's [Demo Mode]); the frames of the title
// before it have no match.
func TestFrame_ADemoMatchIsFlaggedDemo(t *testing.T) {
	c := mountedCore(t, sessionMounts(t), teamFlowReq)
	var last map[string]any
	for i := range 640 {
		if err := json.Unmarshal([]byte(c.Frame(idleFrame(i))), &last); err != nil {
			t.Fatal(err)
		}
	}
	match, ok := last["match"].(map[string]any)
	if !ok {
		t.Fatalf("screen %v shows no match, want the demo's", last["screen"])
	}
	if match["demo"] != true {
		t.Errorf("match.demo = %v, want true", match["demo"])
	}
	// The built-in screenpack's demo shows no lifebar: the web hides its own bars too.
	if match["barsHidden"] != true {
		t.Errorf("match.barsHidden = %v, want true", match["barsHidden"])
	}
}

func TestFrame_CarriesTheSettingsTheGameWroteAndTheNextStartReadsThemBack(t *testing.T) {
	c := startedFlow(t)
	frame(t, c, `{}`) // what the first launch wrote goes nowhere
	c.flow.settings.Gameplay.Rounds = 1
	c.flow.settings.Gameplay.TimeLimitSeconds = 30
	c.flow.settings.Save(game.ConcernGameplay)
	f := frame(t, c, `{}`)
	var kept string
	for _, file := range f.Saves {
		if file[0] == "config/gameplay.json" {
			kept = file[1]
		}
	}
	if !strings.Contains(kept, `"rounds": 1`) || !strings.Contains(kept, `"timeLimitSeconds": 30`) {
		t.Fatalf("saves = %q, want config/gameplay.json with the new values", f.Saves)
	}
	// The host keeps the file and mounts it on the next visit.
	d := loaded(t)
	d.Mount("config/gameplay.json", []byte(kept))
	if got := decode(t, d.StartFlow(flowReq)); got["ok"] != true {
		t.Fatalf("startFlow again: %v", got)
	}
	if got := d.flow.settings.Gameplay; got.Rounds != 1 || got.TimeLimitSeconds != 30 {
		t.Errorf("settings after a new visit = %+v, want the saved rounds 1 and time 30", got)
	}
}
