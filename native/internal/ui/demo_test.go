package ui_test

import (
	"testing"
	"testing/fstest"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/ui"
)

// The built-in pack's demo is Ikemen GO's: title.waittime = 600 and
// fight.endtime = 1500 frames (defaultMotif.ini [Demo Mode] @ 54d4148a), that
// is 10 and 25 seconds at 60 ticks a second.
func TestPack_DemoIsTheTitlesInTicksOrTheBuiltInOnes(t *testing.T) {
	builtIn, _ := ui.LoadPack(fstest.MapFS{}, "default")
	if got, want := builtIn.Demo(), (game.Demo{Enabled: true, IdleTicks: 600, FightTicks: 1500}); got != want {
		t.Errorf("built-in demo = %+v, want %+v", got, want)
	}
	pack, notices := ui.LoadPack(screenGame(t, "title", `"demo": { "enabled": false, "idleMs": 2000, "fightMs": 500, "lifebar": true }`, nil), "default")
	if len(notices) > 0 {
		t.Fatal(notices)
	}
	if got, want := pack.Demo(), (game.Demo{IdleTicks: 120, FightTicks: 30, Lifebar: true}); got != want {
		t.Errorf("demo = %+v, want %+v", got, want)
	}
	f := game.NewFlow(nil, nil, nil, game.Loader{}, nil)
	pack.Arrange(f)
	if f.Demo != pack.Demo() {
		t.Errorf("Arrange left the flow's demo at %+v, want the pack's", f.Demo)
	}
}
