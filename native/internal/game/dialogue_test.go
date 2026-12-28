package game

import (
	"os"
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

// zssAgainstKfm is a match of Kung Fu Man ZSS, who speaks to a Kung Fu Man in front of it in three lines
// (kfm.zss:177-187), with their common states.
func zssAgainstKfm(t *testing.T) *Match {
	t.Helper()
	var fighters [2]*Fighter
	for i, def := range []string{"chars/kfm_zss/kfm_zss.def", "chars/kfm/kfm.def"} {
		f, err := LoadFighter(os.DirFS(reference), def, "common")
		if err != nil {
			t.Fatal(err)
		}
		fighters[i] = f
	}
	m, err := NewMatch(fighters[0], fighters[1], dojoStage(), Setup{Rounds: 1, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// stepUntil plays the match without a button until done, and fails after limit ticks.
func stepUntil(t *testing.T, m *Match, limit int, what string, done func() bool) {
	t.Helper()
	for range limit {
		if done() {
			return
		}
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatalf("no %s after %d ticks", what, limit)
}

func TestDialogue_ShowsTheLinesOfTheTwoSidesTheirNamesAndTheirPortraits(t *testing.T) {
	m := zssAgainstKfm(t)
	stepUntil(t, m, 600, "dialogue", func() bool { return m.Dialogue() != nil })
	if d := m.Dialogue(); d.Started || d.Side != -1 || !m.BarsHidden() {
		t.Errorf("on its first tick: started %v, side %d, bars hidden %v", d.Started, d.Side, m.BarsHidden())
	}
	stepUntil(t, m, 60, "typed letter", func() bool { return m.Dialogue().Sides[0].Typed > 3 })
	d := m.Dialogue()
	one, two := d.Sides[0], d.Sides[1]
	if one.Text != "Hey... You look just like me!" || d.Side != 0 || two.Text != "" {
		t.Errorf("side %d says %q and the other %q", d.Side, one.Text, two.Text)
	}
	if one.Name == "" || two.Name != "Kung Fu Man" {
		t.Errorf("names %q and %q", one.Name, two.Name)
	}
	// p1face = self, 9000, 1 and p1faceActive = self, 9003: the second while it talks.
	still, talking := DialogueFace{Shown: true, Group: 9000, Image: 1}, DialogueFace{Shown: true, Group: 9003, Image: -1}
	if one.Still != still || one.Face != talking || two.Face != still {
		t.Errorf("faces %+v (still %+v) and %+v", one.Face, one.Still, two.Face)
	}
	if one.FaceTicks == 0 {
		t.Error("the portrait that talks does not move")
	}
	stepUntil(t, m, 200, "whole line", func() bool { return m.Dialogue().Sides[0].Typed == len(one.Text) })
	if face := m.Dialogue().Sides[0].Face; face != still {
		t.Errorf("the portrait goes on talking: %+v", face)
	}
	stepUntil(t, m, 300, "line of the other side", func() bool { return m.Dialogue().Side == 1 })
	if got := m.Dialogue().Sides[0].Text; got != one.Text {
		t.Errorf("side 1 shows %q while side 2 talks, want its line to stay", got)
	}
	stepUntil(t, m, 1200, "end", func() bool { return m.Dialogue() == nil })
	if m.BarsHidden() {
		t.Error("the bars stay hidden after the end")
	}
}

func TestDialogue_AButtonEndsIt(t *testing.T) {
	m := zssAgainstKfm(t)
	stepUntil(t, m, 600, "dialogue", func() bool { return m.Dialogue() != nil })
	if err := m.Step([2]input.TickInput{1: {Buttons: map[string]bool{"b": true}}}); err != nil {
		t.Fatal(err)
	}
	if m.Dialogue() != nil || m.BarsHidden() {
		t.Error("b of player 2 does not end the dialogue")
	}
}

// A portrait the character has not leaves the one shown (applyToken, v1.0.0, motif.go:4548-4562).
func TestDialogue_APortraitThatIsMissingChangesNothing(t *testing.T) {
	m := zssAgainstKfm(t)
	for _, c := range []struct {
		face DialogueFace
		want bool
	}{
		{DialogueFace{Shown: true, Group: 9000, Image: 1}, true},
		{DialogueFace{Shown: true, Group: 9000, Image: 77}, false},
		{DialogueFace{Shown: true, Group: 9003, Image: -1}, true},
		{DialogueFace{Shown: true, Group: 987654, Image: -1}, false},
		{DialogueFace{}, false},
	} {
		if got := m.hasFace(c.face); got != c.want {
			t.Errorf("hasFace(%+v) = %v, want %v", c.face, got, c.want)
		}
	}
}

// Once the last line is over the portraits stand still (MotifDialogue.step returns first, v1.0.0, motif.go:4766-4785).
func TestDialogue_ThePortraitsStopWithTheLastLine(t *testing.T) {
	d := &Dialogue{Sides: [2]DialogueSide{{Still: DialogueFace{Shown: true, Group: 1, Image: -1}}}}
	d.moveFaces(0, true)
	d.moveFaces(0, true)
	d.moveFaces(0, false)
	if got := d.Sides[0].FaceTicks; got != 1 {
		t.Errorf("the portrait is %d ticks in, want 1", got)
	}
}

// The talking portrait given again starts over (setFaceActive, v1.0.0, motif.go:4597), the resting one does not.
func TestDialogue_ATalkingPortraitGivenAgainStartsOver(t *testing.T) {
	face := DialogueFace{Shown: true, Group: 2, Image: -1}
	d := &Dialogue{Sides: [2]DialogueSide{{talking: face}}}
	for range 4 {
		d.moveFaces(1, true)
	}
	d.Sides[0].restart = true
	d.moveFaces(1, true)
	if got := d.Sides[0].FaceTicks; got != 0 {
		t.Errorf("the portrait is %d ticks in, want 0", got)
	}
}

// The button that closes the pause menu is still down on the match's next tick: it skips no line until it is pressed again.
func TestDialogue_TheButtonThatClosesThePauseMenuSkipsNothing(t *testing.T) {
	m := zssAgainstKfm(t)
	stepUntil(t, m, 600, "dialogue", func() bool { return m.Dialogue() != nil })
	f := &Flow{Screen: ScreenMatch, Match: m, Paused: true}
	held := [2]input.TickInput{{Buttons: map[string]bool{"b": true}}}
	f.Tick(held)
	f.Paused = false
	for range 5 {
		f.Tick(held)
	}
	if m.Dialogue() == nil {
		t.Fatal("the button held since the menu ended the dialogue")
	}
	f.Tick([2]input.TickInput{})
	f.Tick(held)
	if m.Dialogue() != nil {
		t.Error("the button pressed again does not end it")
	}
}
