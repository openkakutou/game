package differential

import "github.com/openkakutou/lifebar"

// recordedLifebar has the sounds of the levels of power of Ikemen GO v1.0.0's own lifebar, which the sounds of the
// matches were recorded with (data/fight.def, [Powerbar] level1.snd to levelMax.snd). The file they are in is not in
// this repository.
var recordedLifebar = lifebar.Lifebar{Power: [2]lifebar.PowerBar{recordedPowerBar(), recordedPowerBar()}}

func recordedPowerBar() lifebar.PowerBar {
	bar := lifebar.PowerBar{LevelMaxSnd: lifebar.SoundRef{Group: 21, Number: 1}}
	for i := range bar.LevelSnd {
		bar.LevelSnd[i] = lifebar.SoundRef{Group: 21}
	}
	return bar
}
