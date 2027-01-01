package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// A fighter shows the animation of the player its AnimSource names, whichever enemy stands nearer (v1.0.0, animPN,
// char.go:3333).
func TestDrawnAnim_OfAnEnemysAnimationIsThatEnemysNotTheNearestOnes(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, false)
	m := f.Match
	// Slot 1 is the enemy leader, the nearest; the fighter of slot 0 shows the animation of slot 3 (player 4).
	m.runtime(0).Context.AnimSource = evaluator.AnimSource{Anim: 4}
	m.runtime(0).Context.DrawAnim()
	m.syncAnim()
	if got := m.DrawnAnim(0).Owner; got != 3 {
		t.Errorf("drawn animation owner = %d, want 3", got)
	}
	if got := m.Anim[0].Owner; got != 3 {
		t.Errorf("animation owner = %d, want 3", got)
	}
}

// With spriteplayerno a fighter is drawn with another player's sprites, its animation still its own.
func TestDrawnAnim_WithAnotherPlayersSpritesNamesThatPlayer(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, false)
	m := f.Match
	m.runtime(0).Context.AnimSource = evaluator.AnimSource{Sprites: 3}
	m.runtime(0).Context.DrawAnim()
	m.syncAnim()
	for name, got := range map[string]Anim{"drawn": m.DrawnAnim(0), "synced": m.Anim[0]} {
		if got.Owner != 0 || got.SpriteOwner != 2 {
			t.Errorf("%s: animation of %d with the sprites of %d, want 0 and 2", name, got.Owner, got.SpriteOwner)
		}
	}
}

// Without a source the fighter's own animation and sprites are drawn, and so are a thrown fighter's: the thrower's
// animation (ChangeAnim2) with its own sprites.
func TestDrawnAnim_TwoPlayersKeepTheirOwnSpritesWhateverTheAnimation(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.runtimes[1].Context.AnimSource = evaluator.AnimSource{Anim: 1}
	m.runtimes[1].Context.DrawAnim()
	m.syncAnim()
	if got := m.DrawnAnim(0); got.Owner != 0 || got.SpriteOwner != 0 {
		t.Errorf("P1 = %+v, want its own", got)
	}
	if got := m.DrawnAnim(1); got.Owner != 0 || got.SpriteOwner != 1 {
		t.Errorf("P2 = %+v, want P1's animation with its own sprites", got)
	}
}
