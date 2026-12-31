package game

import "github.com/openkakutou/lifebar"

// LifebarBlendPasses is how a lifebar sprite with blend b is drawn: the passes of BlendPasses.
func LifebarBlendPasses(b lifebar.Blend) LayerBlend {
	mode := TransNone
	switch b.Trans {
	case lifebar.TransAdd:
		mode = TransAdd
	case lifebar.TransSub:
		mode = TransSub
	case lifebar.TransSubAdd:
		mode = TransSubAdd
	}
	return BlendPasses(mode, int(b.Src), int(b.Dst))
}
