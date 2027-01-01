package matchview

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
)

// SheetBody is the sheet of the pictures of the 3D bodies: the image of its key is the body's index in List.Bodies. A
// renderer draws those pictures first, then uses each as the sprite of its key: a 3D body has the shadow, the palette
// effects, the trail and every other look of a sprite because it is one by then.
const SheetBody = -6

// Body is a character's 3D model in a pose, to draw on a picture. Sheet names the fighter whose model it is (the sheet
// of game.Match.SheetOf), Matrix puts a point of the model on the picture (model3d.Model.PictureMatrix), Skin and SkinLen
// are the joint matrices in List.Skin it is posed with. Width and Height are the picture's size in the view's pixels,
// before the camera's zoom.
type Body struct {
	Sheet         int
	Matrix        [16]float32
	Skin, SkinLen int
	Width, Height float32
	posed         game.Posed
}

// shown is the sprite the fighter of slot shows for the frame fr of the animation anim, facing facing: the sprite of that
// number of anim.SpriteOwner's sheet, or the picture of the animation owner's model in the frame's pose. It reports false
// when there is nothing to show.
func (v *View) shown(m *game.Match, slot int, anim game.Anim, fr game.ShownFrame, facing match.Facing) (Key, Size, bool) {
	if fr.Pose != nil {
		posed, found := m.Posed(anim.Owner, fr.Frame, facing)
		if !found {
			return Key{}, Size{}, false
		}
		k, size := v.body(m, slot, posed)
		return k, size, true
	}
	if fr.IsBlank() || m.Fighter(anim.SpriteOwner) == nil {
		return Key{}, Size{}, false
	}
	k := Key{m.SheetOf(anim.SpriteOwner), fr.Group, fr.Image}
	size, found := v.size(k)
	return k, size, found && size.HasAxis
}

// body is the picture of posed, shown by the fighter of slot; one picture serves all that show the same pose.
func (v *View) body(m *game.Match, slot int, posed game.Posed) (Key, Size) {
	picture := posed.Model.Picture()
	size := Size{W: picture.W, H: picture.H, HeaderW: picture.W, AxisX: picture.AxisX, AxisY: picture.AxisY, HasAxis: true}
	l := v.list
	for i := range l.Bodies {
		if l.Bodies[i].posed == posed {
			return Key{Sheet: SheetBody, Image: i}, size
		}
	}
	skin := m.Skin(posed)
	scale := m.ModelSize(m.FighterContext(slot), posed.Owner)
	l.Bodies = append(l.Bodies, Body{
		Sheet: m.SheetOf(posed.Owner), Matrix: posed.Model.PictureMatrix(posed.Behind),
		Skin: len(l.Skin), SkinLen: len(skin),
		Width: float32(float64(picture.W) * scale[0]), Height: float32(float64(picture.H) * scale[1]),
		posed: posed,
	})
	l.Skin = append(l.Skin, skin...)
	return Key{Sheet: SheetBody, Image: len(l.Bodies) - 1}, size
}
