package game

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/stage"
)

// background is the stage's moving background given to the engine (evaluator.Background): the names of StageBGVar,
// ModifyStageBG and ModifyBGCtrl, on what the stage library runs.
// shortcut: the angles, xshear and focallength of an element are left alone, the stage library drawing none of them.
type background struct{ play *stage.BGPlay }

func (b background) Count(id int) int { return len(b.play.Select(id, -1)) }

func (b background) Read(id, index int, name string) (float64, bool) {
	selected := b.play.Select(id, index)
	if len(selected) == 0 {
		return 0, false
	}
	i := selected[0]
	e := &b.play.Elements()[i]
	switch name {
	case "actionno":
		return float64(b.play.Action(i)), true
	case "delta.x":
		return e.DeltaX, true
	case "delta.y":
		return e.DeltaY, true
	case "id":
		return float64(e.ID), true
	case "layerno":
		return float64(e.LayerNo), true
	case "pos.x":
		return b.play.Pos(i)[0], true
	case "pos.y":
		return b.play.Pos(i)[1], true
	case "start.x":
		return e.StartX, true
	case "start.y":
		return e.StartY, true
	case "tile.x":
		return float64(e.TileX), true
	case "tile.y":
		return float64(e.TileY), true
	case "velocity.x":
		return b.play.Vel(i)[0], true
	case "velocity.y":
		return b.play.Vel(i)[1], true
	}
	return 0, false
}

func (b background) Change(id, index int, change evaluator.BackgroundChange) {
	for _, i := range b.play.Select(id, index) {
		b.changeOne(i, change)
	}
}

func (b background) changeOne(i int, change evaluator.BackgroundChange) {
	v := change.Values
	switch change.Name {
	case "actionno":
		b.play.SetAction(i, int(v[0]))
	case "pos.x":
		b.play.SetPos(i, 0, v[0])
	case "pos.y":
		b.play.SetPos(i, 1, v[0])
	case "velocity.x":
		b.play.SetVel(i, 0, v[0])
	case "velocity.y":
		b.play.SetVel(i, 1, v[0])
	default:
		b.play.Change(i, func(e *stage.BGElement) { changeElement(e, change) })
	}
}

func changeElement(e *stage.BGElement, change evaluator.BackgroundChange) {
	v := change.Values
	switch change.Name {
	case "delta.x":
		e.DeltaX = v[0]
	case "delta.y":
		e.DeltaY = v[0]
	case "layerno":
		e.LayerNo = int(v[0])
	case "start.x":
		e.StartX = v[0]
	case "start.y":
		e.StartY = v[0]
	case "scalestart":
		e.ScaleStartX, e.ScaleStartY = v[0], v[1]
	case "spriteno":
		if e.Type == stage.BGElementNormal {
			e.Sprite = stage.SpriteRef{Group: int(v[0]), Image: int(v[1])}
			e.NoSprite = false
		}
	case "trans":
		e.GiveBlend(blendModeOf(change.Trans), int(v[0]), int(v[1]))
	}
}

func blendModeOf(trans string) stage.BGBlendMode {
	switch trans {
	case "add", "add1", "addalpha":
		return stage.BGBlendAdd
	case "sub":
		return stage.BGBlendSub
	case "subadd":
		return stage.BGBlendSubAdd
	}
	return stage.BGBlendNone
}

func (b background) ChangeControllers(id int, name string, values []*float64) {
	change := stage.BGCtrlChange{}
	switch name {
	case "time":
		for i, field := range []**int{&change.Start, &change.End, &change.Loop} {
			*field = wholeAt(values, i)
		}
	case "value":
		for i := range change.Value {
			change.Value[i] = wholeAt(values, i)
		}
	case "x":
		change.X = values[0]
	case "y":
		change.Y = values[0]
	}
	b.play.ChangeCtrls(id, change)
}

func wholeAt(values []*float64, i int) *int {
	if i >= len(values) || values[i] == nil {
		return nil
	}
	whole := int(*values[i])
	return &whole
}
