package game

import (
	"os"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// The effects and the sounds of a dizziness and of a broken guard are in the game's own common/ (the numbers the common
// states ask for: common.const, dizzy.zss, guardbreak.zss).
func TestGoFx_TheGameShipsThoseOfItsCommonStates(t *testing.T) {
	fx := LoadGoFx(os.DirFS("../../.."), nil)
	if fx == nil {
		t.Fatal("common/gofx/gofx.def gives no effects")
	}
	actions := map[int]bool{}
	for _, a := range fx.Anims {
		actions[a.Number] = true
	}
	for _, number := range []int{5300, 5308, 5400, 5402, 5410} {
		if !actions[number] {
			t.Errorf("no action %d", number)
		}
	}
	for _, group := range []int{5300, 5400} {
		if _, found := fx.FindSound(group, 0); !found {
			t.Errorf("no sound %d,0: %v", group, fx.Sounds.Err())
		}
	}
	if _, found := fx.FindSound(5300, 99); found {
		t.Error("found the sound 5300,99, which is not there")
	}
}

func TestVoices_ASoundOfThePrefixGOComesFromItsEffects(t *testing.T) {
	m := heardFrom(0, 0)
	birds := evaluator.SoundEvent{Group: 5300, Channel: 2, GoFx: true, Mix: full(evaluator.SoundMix{})}
	playing(m, 0, birds)
	if len(m.VoiceGains()) != 0 {
		t.Error("a sound that no file has is followed")
	}
	m.effects.GoFx = LoadGoFx(os.DirFS("../../.."), nil)
	cue := playing(m, 0, birds)
	if !cue.GoFx || len(m.VoiceGains()) != 1 {
		t.Errorf("cue %+v, %d sounds followed: want one of the prefix GO", cue, len(m.VoiceGains()))
	}
	f := &Flow{Match: m}
	if _, err := f.FindCueSound(cue); err != nil {
		t.Errorf("the cue's sound: %v", err)
	}
	m.effects.GoFx = nil
	if _, err := f.FindCueSound(cue); err == nil {
		t.Error("the sound of effects that are not there: no error")
	}
}
