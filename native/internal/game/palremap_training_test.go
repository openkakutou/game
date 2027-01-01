package game

import "testing"

// system.go:2536-2554: v1.0.0 sends every fighter through the common state 5900 (RemapPal to PalNo), which a
// training session does not run, so it starts with that remap; a round that starts in 5900 has not made it yet.
func TestMatch_AV2FighterOfATrainingSessionStartsRemappedToItsPalette(t *testing.T) {
	for _, training := range []bool{true, false} {
		p1, p2 := kfmPair(t)
		p1.PaletteNo = 2
		m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, Training: training})
		if err != nil {
			t.Fatal(err)
		}
		palettes := p1.Program.Sheet.(*sheetReads).read()
		want := Remap{}
		if !training {
			want = Remap{On: true, Group: 1, Item: 1}
		}
		check := func(when string) {
			t.Helper()
			if got := palettes.Drawn(m.FighterRemaps(0), 0, 0); got != want {
				t.Errorf("training %v, %s: sprite (0,0) = %+v, want %+v", training, when, got, want)
			}
		}
		check("at the start")
		if err := m.Step(scriptedInput(1)); err != nil {
			t.Fatal(err)
		}
		if !training {
			continue
		}
		check("after a tick")
		if err := m.ResetPositions(); err != nil {
			t.Fatal(err)
		}
		check("after ResetPositions")
	}
}

// A 3D fighter has the palettes its model declares (material variants "palN"), not those of its sprite sheet: its
// PalNo, which the model is drawn with, is the selected one when the model has it.
func TestFighterPalNo_AModelFighterAsksItsModelWhichPalettesItHas(t *testing.T) {
	f := loadModelFighter(t, modelContent(t), "mannequin")
	if !f.Model.HasVariant(2) {
		t.Skip("the mannequin has no palette 2")
	}
	f.PaletteNo = 2
	if got := f.PalNo(); got != 2 {
		t.Errorf("PalNo = %d, want 2", got)
	}
	f.PaletteNo = 13
	if got := f.PalNo(); got != f.AvailablePalettes(nil)[0] {
		t.Errorf("PalNo of a palette the model lacks = %d, want its first %d", got, f.AvailablePalettes(nil)[0])
	}
}
