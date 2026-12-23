package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

// stepToFirstMessage steps a match of the reference kung fu men, P1 walking
// in and punching, until side 0 has a message, and returns the tick it came at.
func stepToFirstMessage(t *testing.T, m *Match) int {
	t.Helper()
	for tick := range 1500 {
		in := input.TickInput{Right: true}
		if m.FighterState(0).Position.X > 20 && tick%12 < 6 {
			in = input.TickInput{Buttons: map[string]bool{"x": true}}
		} else if m.FighterState(0).Position.X > 20 {
			in = input.TickInput{}
		}
		if err := m.Step([2]input.TickInput{in, {}}); err != nil {
			t.Fatal(err)
		}
		if len(m.Messages(0)) > 0 {
			return m.Ticks()
		}
	}
	t.Fatal("no message after 1500 ticks")
	return 0
}

// The first hit of a round shows "First attack" on the side that landed it
// (action.zss:11-15, MsgFirstAttack 401): side 0, sprite 401,0, at the tick the
// controller ran in, with no offset.
func TestMatch_FirstAttackIsAMessageOfTheSideThatHitFirst(t *testing.T) {
	p1, p2 := kfmPairWithShippedCommon(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	tick := stepToFirstMessage(t, m)
	got := m.Messages(0)
	if len(got) != 1 || !got[0].HasSprite || got[0].Sprite != [2]int{401, 0} || got[0].Start != tick {
		t.Fatalf("side 0 messages = %+v at tick %d, want one sprite 401,0 starting at the tick", got, tick)
	}
	if len(m.Messages(1)) != 0 {
		t.Errorf("side 1 messages = %+v, want none", m.Messages(1))
	}
}

// A round's messages are not the next round's.
func TestMatch_AMessageIsDroppedWhenTheNextRoundStarts(t *testing.T) {
	p1, p2 := kfmPairWithShippedCommon(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	stepToFirstMessage(t, m)
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if len(m.Messages(0)) != 0 {
		t.Errorf("messages after the next round started = %+v, want none", m.Messages(0))
	}
}

// kfmPairWithShippedCommon is two reference kung fu men loaded with the game's
// own common/ folder, which holds action.zss and what it needs.
func kfmPairWithShippedCommon(t *testing.T) (*Fighter, *Fighter) {
	t.Helper()
	root := t.TempDir()
	for link, target := range map[string]string{"chars": filepath.Join(reference, "chars"), "common": "../../../common"} {
		abs, err := filepath.Abs(target)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(abs, filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}
	var out [2]*Fighter
	for i := range out {
		f, err := LoadFighter(os.DirFS(root), "chars/kfm/kfm.def", "common")
		if err != nil {
			t.Fatal(err)
		}
		out[i] = f
	}
	return out[0], out[1]
}
