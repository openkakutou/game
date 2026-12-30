package core

import (
	"strings"
	"testing"

	"github.com/openkakutou/character"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// shortMatch is a Versus match on the narrow stage where the fixture fighters
// reach each other, with a 1 second round timer (config/gameplay.json is what
// the setup screen preselects).
func shortMatch(t *testing.T) *Core {
	t.Helper()
	c := loaded(t)
	if got := decode(t, c.Mount("config/gameplay.json", []byte(`{"rounds":3,"timeLimitSeconds":1,"difficulty":4}`))); got["ok"] != true {
		t.Fatal(got)
	}
	matchOnMounted(t, c, "stages/close.def")
	return c
}

const (
	fiveTicks = `"elapsedMs":83.4` // 5 ticks, the most a frame runs
	oneTick   = `"elapsedMs":16.7` // the tick that ends a round is on one frame only
)

// playUntil sends frames with req until done reports true, at most max frames.
func playUntil(t *testing.T, c *Core, req string, max int, done func(frameOf) bool) frameOf {
	t.Helper()
	var f frameOf
	for i := 0; i < max; i++ {
		f = frame(t, c, req)
		if f.Match != nil && done(f) {
			return f
		}
	}
	t.Fatalf("not reached in %d frames; last match %v", max, f.Match)
	return f
}

// waitForFight plays the round's introduction with nothing held: the fixture's fighters have no
// state 5900, so they answer to nothing before the fight.
func waitForFight(t *testing.T, c *Core) {
	t.Helper()
	playUntil(t, c, `{`+oneTick+`}`, 400, func(frameOf) bool { return c.flow.flow.Match.RoundState() == 2 })
}

func roundEnded(f frameOf) bool { return f.Match["roundEnded"] == true }

func TestRounds_ATimeoutWithNoDamageIsADrawAndTheNextRoundRestartsTheLayers(t *testing.T) {
	c := shortMatch(t)
	f := playUntil(t, c, `{`+oneTick+`}`, 4000, roundEnded)
	// Pinned: 1 s of fight on the 60 Hz clock, nobody hurt.
	if f.Match["outcome"] != "draw" || f.Match["timer"] != 0.0 || f.Match["roundWinner"] != -1.0 ||
		f.Match["over"] != false || f.Match["winner"] != -1.0 {
		t.Fatalf("round end = %v", f.Match)
	}
	if w := f.Match["wins"].([]any); w[0] != 0.0 || w[1] != 0.0 {
		t.Errorf("wins = %v, want 0-0 for a draw", w)
	}
	// The torch (3 sprites: 10 ticks of image 0, 5 of image 1, looping) is fixed on the screen here (delta 0): tick 1 shows its first instant.
	if got, want := torchOf(t, f.Match), [2]int{2, (int(f.Match["tick"].(float64)) - 1) % 15 / 10}; got != want {
		t.Errorf("torch at the round end = %v, want %v", got, want)
	}

	f = playUntil(t, c, `{`+fiveTicks+`}`, 4000, func(f frameOf) bool { return f.Match["round"] == 2.0 })
	if f.Match["roundEnded"] != false || f.Match["timer"].(float64) <= 0 {
		t.Errorf("round 2 = %v, want a fresh round", f.Match)
	}
	tick := f.Match["tick"].(float64)
	if tick > 5 {
		t.Fatalf("tick = %v at the first frame of round 2, want it restarted", tick)
	}
	if got, want := torchOf(t, f.Match), [2]int{2, int(tick) % 15 / 10}; got != want {
		t.Errorf("torch at tick %v of round 2 = %v, want %v (restarted)", tick, got, want)
	}
}

func TestRounds_ATimeoutWithAHealthLeadIsWonByTheLeader(t *testing.T) {
	c := shortMatch(t)
	c.flow.flow.Match.State.Fighters[1].Health = 500
	f := playUntil(t, c, `{`+oneTick+`}`, 4000, roundEnded)
	if f.Match["outcome"] != "timeout" || f.Match["roundWinner"] != 0.0 || f.Match["over"] != false {
		t.Fatalf("round end = %v, want a timeout won by player 1", f.Match)
	}
	if w := f.Match["wins"].([]any); w[0] != 1.0 || w[1] != 0.0 {
		t.Errorf("wins = %v, want 1-0", w)
	}
}

// attack holds P1's a button on every other frame, so that the attack state starts.
func attack(t *testing.T, c *Core, until func(frameOf) bool) frameOf {
	t.Helper()
	var f frameOf
	for i := 0; i < 1500; i++ {
		req := `{"elapsedMs":16.7,"p1":{"buttons":{"a":true}}}`
		if i%2 == 1 {
			req = `{"elapsedMs":16.7}`
		}
		f = frame(t, c, req)
		if f.Match != nil && until(f) {
			return f
		}
	}
	t.Fatalf("not reached; last match %v", f.Match)
	return f
}

// winFirstRound has player 1 knock the other out and leaves the match at the start of round 2, one win from its end.
func winFirstRound(t *testing.T, c *Core) {
	t.Helper()
	c.flow.flow.Match.State.Fighters[1].Health = 1
	attack(t, c, roundEnded)
	playUntil(t, c, `{`+fiveTicks+`}`, 4000, func(f frameOf) bool { return f.Match["round"] == 2.0 })
}

func TestRounds_AKnockoutGivesTheRoundAndEndsTheMatchOnTheLastWin(t *testing.T) {
	c := shortMatch(t)
	c.flow.flow.Match.State.Fighters[1].Health = 1
	f := attack(t, c, roundEnded)
	if f.Match["outcome"] != "ko" || f.Match["roundWinner"] != 0.0 || f.Match["over"] != false {
		t.Fatalf("round end = %v, want a KO for player 1 and the match going on", f.Match)
	}
	if w := f.Match["wins"].([]any); w[0] != 1.0 || w[1] != 0.0 {
		t.Errorf("wins = %v, want 1-0", w)
	}
	if hp := fighterOf(t, f, 1)["health"]; hp != 0.0 {
		t.Errorf("loser health = %v, want 0", hp)
	}

	// The next round, with one win each side short of the two needed: player 1 wins it too.
	playUntil(t, c, `{`+fiveTicks+`}`, 4000, func(f frameOf) bool { return f.Match["round"] == 2.0 })
	c.flow.flow.Match.State.Fighters[1].Health = 1
	f = attack(t, c, roundEnded)
	if f.Match["over"] != true || f.Match["winner"] != 0.0 || f.Match["outcome"] != "ko" {
		t.Fatalf("match end = %v, want the match won by player 1", f.Match)
	}
	if w := f.Match["wins"].([]any); w[0] != 2.0 || w[1] != 0.0 {
		t.Errorf("wins = %v, want 2-0", w)
	}
}

func TestRounds_SoundCuesAppearOnceThenAreDrained(t *testing.T) {
	c := shortMatch(t)
	// The fixture's attack state (200) plays sound 5,0 on its first tick.
	f := attack(t, c, func(f frameOf) bool { return len(f.Match["cues"].([]any)) > 0 })
	cues := f.Match["cues"].([]any)
	cue := cues[0].(map[string]any)
	if len(cues) != 1 || cue["slot"] != 0.0 || cue["group"] != 5.0 || cue["sample"] != 0.0 {
		t.Fatalf("cues = %v, want player 1's sound 5,0 once", cues)
	}
	// A frame that runs no tick has none left to give.
	if again := frame(t, c, `{}`).Match["cues"].([]any); len(again) != 0 {
		t.Errorf("cues were not drained: %v", again)
	}
}

func TestRounds_AFrameNeverRunsMoreThanFiveTicks(t *testing.T) {
	c := shortMatch(t)
	before := frame(t, c, `{}`).Match["tick"].(float64)
	after := frame(t, c, `{"elapsedMs":10000}`).Match["tick"].(float64)
	if got := after - before; got != 5 {
		t.Errorf("a 10 s gap ran %v ticks, want the cap of 5", got)
	}
}

// stateOf is a fighter's state number in a frame's match.
func stateOf(t *testing.T, f frameOf, side int) float64 {
	t.Helper()
	return fighterOf(t, f, side)["stateNo"].(float64)
}

func TestHeldInputs_ReachTheFighters(t *testing.T) {
	for _, tc := range []struct {
		name, req   string
		side, other int
	}{
		{"player 1's attack button", `{"elapsedMs":16.7,"p1":{"buttons":{"a":true}}}`, 0, 1},
		{"player 2's attack button", `{"elapsedMs":16.7,"p2":{"buttons":{"a":true}}}`, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := shortMatch(t)
			waitForFight(t, c)
			f := playUntil(t, c, tc.req, 400, func(f frameOf) bool { return stateOf(t, f, tc.side) == 200 })
			// The fixture's attack is state 200: only the fighter whose button is held is in it.
			if stateOf(t, f, tc.other) == 200 {
				t.Errorf("the other fighter attacks too")
			}
		})
	}
}

func TestHeldInputs_AreNotKeptFromOneFrameToTheNext(t *testing.T) {
	c := shortMatch(t)
	waitForFight(t, c)
	playUntil(t, c, `{"elapsedMs":16.7,"p1":{"buttons":{"a":true}}}`, 400, func(f frameOf) bool { return stateOf(t, f, 0) == 200 })
	// Back to standing with nothing held: the attack plays out, and no new one starts.
	f := playUntil(t, c, `{"elapsedMs":16.7}`, 1000, func(f frameOf) bool { return stateOf(t, f, 0) == 0 })
	for i := 0; i < 30; i++ {
		if f = frame(t, c, `{"elapsedMs":16.7}`); stateOf(t, f, 0) != 0 {
			t.Fatalf("player 1 attacks again with nothing held (state %v)", stateOf(t, f, 0))
		}
	}
}

func TestHeldInputs_DirectionsStartTheCommonStates(t *testing.T) {
	// The common states of the MUGEN/Ikemen GO state files: 10 crouch, 20 walk, 40 jump start.
	for dir, want := range map[string]float64{"down": 10, "left": 20, "right": 20, "up": 40} {
		t.Run(dir, func(t *testing.T) {
			c := shortMatch(t)
			playUntil(t, c, `{"elapsedMs":16.7,"p1":{"`+dir+`":true}}`, 300, func(f frameOf) bool { return stateOf(t, f, 0) == want })
		})
	}
}

// The match stays in the frames, as the owner of the music, wherever the native
// game keeps its music playing: over the pause menu, under Options opened from
// it, and under the result screen.
func TestMatchOwner_TheFramesKeepTheMatchWhereNativeKeepsItsMusic(t *testing.T) {
	c := shortMatch(t)
	f := press(t, c, "back")
	if f.Screen != "pause" || f.Match == nil || f.Match["paused"] != true {
		t.Fatalf("pause: screen %q, match %v; want the match, paused", f.Screen, f.Match != nil)
	}
	f = press(t, c, "down", "down", "down", "down", "confirm") // Options, the fifth entry
	if f.Screen != "options" || f.Match == nil || f.Defs == nil || f.Match["paused"] != true {
		t.Fatalf("options over the pause: screen %q, match %v, defs %v; want the paused match and its files", f.Screen, f.Match != nil, f.Defs)
	}
	press(t, c, "back", "back") // back to the pause menu, then the match
	f = frame(t, c, `{}`)
	if f.Screen != "match" || f.Match == nil || f.Match["paused"] != false {
		t.Fatalf("after continuing: screen %q, paused %v; want the match running", f.Screen, f.Match["paused"])
	}
}

func TestMatchOwner_TheResultScreenIsDrawnOverTheMatch(t *testing.T) {
	c := shortMatch(t)
	winFirstRound(t, c)
	c.flow.flow.Match.State.Fighters[1].Health = 1
	f := attack(t, c, roundEnded)
	if f.Match["over"] != true {
		t.Fatalf("match = %v, want it over", f.Match)
	}
	for i := 0; i < 3000 && f.Screen != "results"; i++ {
		f = frame(t, c, `{`+fiveTicks+`}`)
	}
	if f.Screen != "results" || f.Match == nil || f.Defs == nil {
		t.Fatalf("screen %q, match %v, defs %v; want the results screen over the match", f.Screen, f.Match != nil, f.Defs)
	}
}

func TestMatchOwner_TheMatchLeavesTheFramesWithItsMusic(t *testing.T) {
	c := shortMatch(t)
	f := press(t, c, "back", "down", "down", "down", "down", "down", "confirm") // Exit
	if f.Match != nil || f.Defs != nil {
		t.Errorf("screen %q: match %v, defs %v; want none once the match is left", f.Screen, f.Match != nil, f.Defs)
	}
}

// The match's sprites, sheets and draw list are what a match costs in memory:
// kept after it, they stayed until the next match took their place, so two
// matches' worth were held at the next one's start.
func TestMatchOwner_TheMatchLeavesNothingHeldWhenItIsLeft(t *testing.T) {
	c := shortMatch(t)
	if c.flow.match.view == nil || c.flow.match.match == nil {
		t.Fatal("setup: the match on show holds no view")
	}

	press(t, c, "back", "down", "down", "down", "down", "down", "confirm") // Exit

	held := c.flow.match
	if held.view != nil || held.match != nil || held.pending != nil || len(held.list.Ops) != 0 {
		t.Errorf("after the match: view %v, match %v, pending %d, %d ops; want nothing held", held.view != nil, held.match != nil, len(held.pending), len(held.list.Ops))
	}
}

// The match has loaded its characters, sounds included; loading them again for
// the page doubled the match's start (item 157).
func TestLoadCharacter_TakesACharacterTheMatchLoadedWithoutLoadingItAgain(t *testing.T) {
	c := shortMatch(t)
	chars, _ := c.flow.flow.MatchDefs()
	// A reload would read this and fail.
	c.Mount(chars[0], []byte("not a def"))

	out := decode(t, c.LoadCharacter(chars[0]))

	if out["ok"] != true {
		t.Fatalf("LoadCharacter(%s) = %v, want the match's own character", chars[0], out)
	}
	if name := objectAt(t, out, "character")["name"]; name == "" {
		t.Errorf("name = %q", name)
	}
}

func TestRounds_SoundCuesCarryTheFlagsThatTellWhichSoundTheyPlay(t *testing.T) {
	c := shortMatch(t)
	beep := character.Sound{Group: 5, SampleRate: 22050, Channels: 1, PCM: []int16{1}}
	c.flow.flow.Match.Member(0).Char.Sounds = []character.SoundGroup{{Index: 5, Sounds: []character.Sound{beep}}}
	f := attack(t, c, func(f frameOf) bool { return len(f.Match["cues"].([]any)) > 0 })
	fighterCue := f.Match["cues"].([]any)[0].(map[string]any)
	for _, flag := range []string{"common", "goFx", "stop", "lowPriority", "lifebar"} {
		if fighterCue[flag] != false {
			t.Errorf("a fighter's own sound has %s = %v, want false", flag, fighterCue[flag])
		}
	}
	if _, ok := fighterCue["channel"].(float64); !ok {
		t.Errorf("fighter cue %v has no numeric channel", fighterCue)
	}
	gains := f.Match["soundGains"].([]any)
	last := gains[len(gains)-1].([]any)
	if last[0] != fighterCue["id"] || last[1] != fighterCue["left"] || last[2] != fighterCue["right"] || last[3] != fighterCue["freqMul"] || last[4] != fighterCue["priority"] {
		t.Errorf("gains %v, want those of the cue that just started: %v", gains, fighterCue)
	}

	c.flow.flow.Match.QueueLifebarSound(sharedlifebar.SoundRef{Group: 7, Number: 3})
	f = frame(t, c, `{}`)
	cues := f.Match["cues"].([]any)
	if len(cues) != 1 {
		t.Fatalf("cues = %v, want the announcer's one", cues)
	}
	announcer := cues[0].(map[string]any)
	if announcer["lifebar"] != true || announcer["group"] != 7.0 || announcer["sample"] != 3.0 || announcer["channel"] != -1.0 {
		t.Errorf("announcer cue = %v, want lifebar sound 7,3 on no channel", announcer)
	}
}

// matchGen is the identity of the match a frame shows.
func matchGen(t *testing.T, f frameOf) float64 {
	t.Helper()
	gen, ok := f.Match["matchGen"].(float64)
	if !ok {
		t.Fatalf("the match has no matchGen: %v", f.Match)
	}
	return gen
}

func TestMatchIdentity_PlainFramesKeepItAndARematchOrARestartChangeIt(t *testing.T) {
	c := shortMatch(t)
	first := matchGen(t, frame(t, c, `{}`))
	for i := 0; i < 5; i++ {
		if got := matchGen(t, frame(t, c, `{`+fiveTicks+`}`)); got != first {
			t.Fatalf("matchGen = %v after plain frames, want %v", got, first)
		}
	}

	// A pause Restart starts a new match over the same characters and stage.
	press(t, c, "back", "down", "confirm")
	restarted := matchGen(t, frame(t, c, `{}`))
	if restarted == first {
		t.Fatalf("matchGen = %v after Restart, want a new one", restarted)
	}
	if got := matchGen(t, frame(t, c, `{`+fiveTicks+`}`)); got != restarted {
		t.Errorf("matchGen = %v on the next frame, want %v", got, restarted)
	}

	// A rematch from the results screen too.
	winFirstRound(t, c)
	c.flow.flow.Match.State.Fighters[1].Health = 1
	attack(t, c, roundEnded)
	f := frame(t, c, `{}`)
	for i := 0; i < 3000 && f.Screen != "results"; i++ {
		f = frame(t, c, `{`+fiveTicks+`}`)
	}
	if f.Screen != "results" {
		t.Fatalf("screen %q, want the results", f.Screen)
	}
	if got := matchGen(t, f); got != restarted {
		t.Fatalf("matchGen = %v on the results screen, want the match's own %v", got, restarted)
	}
	f = press(t, c, "confirm") // Rematch, the first entry
	if got := matchGen(t, f); got == restarted {
		t.Errorf("matchGen = %v after the rematch, want a new one", got)
	}
}

func TestHeldInputs_Players3And4ReachTheFlowAndTheirDevicesAreKnown(t *testing.T) {
	c := shortMatch(t)
	frame(t, c, `{"elapsedMs":16.7,"p3":{"up":true,"buttons":{"a":true}},"p4":{"right":true}}`)
	f := c.flow.flow
	if !f.Held[2].Up || !f.Held[2].Buttons["a"] || f.Held[2].Right || !f.Held[3].Right || f.Held[3].Up {
		t.Errorf("held 3 = %+v, held 4 = %+v", f.Held[2], f.Held[3])
	}
	if !f.HasDevice(0) || !f.HasDevice(1) || !f.HasDevice(2) || !f.HasDevice(3) {
		t.Error("a player whose input came in has no device")
	}
	frame(t, c, `{"elapsedMs":16.7,"p3":{"left":true}}`)
	if f.Held[2].Up || !f.Held[2].Left || f.Held[2].Buttons["a"] || f.Held[3].Right {
		t.Errorf("held inputs kept from the last frame: %+v %+v", f.Held[2], f.Held[3])
	}
	if !f.HasDevice(2) || f.HasDevice(3) {
		t.Errorf("devices = %v %v, want P3 yes, P4 no", f.HasDevice(2), f.HasDevice(3))
	}
	frame(t, c, `{"elapsedMs":16.7}`)
	if f.HasDevice(2) || !f.HasDevice(0) || !f.HasDevice(1) {
		t.Error("P3 keeps a device with no input, or P1/P2 lost theirs")
	}
}

func TestFrame_MenuInputsOfPlayers3And4AreTaggedByPlayer(t *testing.T) {
	c := startedFlow(t)
	f := c.flow.flow
	frame(t, c, `{"menu":{"down":true}}`)
	if f.Actor() != 0 {
		t.Errorf("actor of a menu input = %d, want 0", f.Actor())
	}
	frame(t, c, `{"menu3":{"down":true}}`)
	if f.Actor() != 2 {
		t.Errorf("actor of a menu3 input = %d, want 2", f.Actor())
	}
	frame(t, c, `{"menu4":{"down":true}}`)
	if f.Actor() != 3 {
		t.Errorf("actor of a menu4 input = %d, want 3", f.Actor())
	}
}

func TestFrame_RefusesABadShapeForPlayers3And4(t *testing.T) {
	c := startedFlow(t)
	for _, req := range []string{
		`{"p3":{"jump":true}}`, `{"p4":{"buttons":{"q":true}}}`, `{"p3":true}`,
		`{"menu3":{"fly":true}}`, `{"menu4":{"up":1}}`, `{"p5":{}}`, `{"menu5":{}}`,
	} {
		if got := c.Frame(req); !strings.Contains(got, "invalid request") {
			t.Errorf("%s accepted: %.80s", req, got)
		}
	}
}

func TestFrame_AcceptsAWellFormedRequestForPlayers3And4(t *testing.T) {
	c := startedFlow(t)
	if got := c.Frame(`{"p3":{"up":true},"p4":{"buttons":{"a":true}},"menu3":{"up":true},"menu4":{}}`); !strings.Contains(got, `"ok":true`) {
		t.Errorf("refused: %.120s", got)
	}
}

// layersOf is the group and image of each stage tile the scene draws, in order.
func layersOf(t *testing.T, match map[string]any) [][2]int {
	t.Helper()
	var out [][2]int
	for _, op := range match["scene"].(map[string]any)["ops"].([]any) {
		fields := op.([]any)
		if fields[0] == 2.0 {
			out = append(out, [2]int{int(fields[2].(float64)), int(fields[3].(float64))})
		}
	}
	return out
}

// torchOf is the group and image of the torch (sprite group 2) among the stage's tiles; the cloud, whose copies the view does not show, is not sent.
func torchOf(t *testing.T, match map[string]any) [2]int {
	t.Helper()
	for _, l := range layersOf(t, match) {
		if l[0] == 2 {
			return l
		}
	}
	t.Fatalf("no torch among %v", layersOf(t, match))
	return [2]int{}
}
