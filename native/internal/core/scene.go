package core

import (
	"image/color"
	"strconv"
	"time"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/matchview"
)

// MatchSprite is a sprite of the match decoded for the page: the pixels of the
// sprite Key names, straight-alpha RGBA row-major (Width*Height*4 bytes), in
// the palette Remap names when it is on.
type MatchSprite struct {
	Key           matchview.Key
	Remap         game.Remap
	Width, Height int
	Pixels        []byte
}

// TakeMatchSprites hands over the sprites of the match the frames drew since
// the last call, each once: a frame's scene only names a sprite, and the page
// keeps its pixels until the match ends.
func (c *Core) TakeMatchSprites() []MatchSprite {
	s := c.flow
	if s == nil {
		return nil
	}
	taken := s.match.pending
	s.match.pending = nil
	return taken
}

// MatchLoad decodes the stage's pixels the last frame's scene names for budget
// at the most (at least one sprite a call) and returns how many still wait.
// The page calls it, and sends no frame, until it returns 0: the match then
// holds at the tick it was shown at, nothing of it changes.
func (c *Core) MatchLoad(budget time.Duration) int {
	s := c.flow
	if s == nil || s.match.view == nil {
		return 0
	}
	return s.match.view.DecodeStage(budget)
}

// TakeStageJobs hands over the stage sprites the last frame's scene names whose
// pixels are not decoded yet, with the bytes of the stage's sheet: the page
// decodes them in a worker and gives them back as sprites. MatchLoad does not
// see them any more. The sheet is nil when the match has none.
func (c *Core) TakeStageJobs() (jobs []matchview.Key, sheet []byte) {
	s := c.flow
	if s == nil || s.match.view == nil {
		return nil, nil
	}
	jobs = s.match.view.TakeStageJobs()
	if len(jobs) == 0 {
		return nil, nil
	}
	return jobs, s.match.view.StageSheet()
}

// RequeueStageJobs takes back jobs the worker could not do, for MatchLoad.
func (c *Core) RequeueStageJobs(jobs []matchview.Key) {
	if s := c.flow; s != nil && s.match.view != nil {
		s.match.view.RequeueStage(jobs)
	}
}

// SceneSkin is the joint matrices of the 3D bodies of the last frame's scene,
// each body's from its Skin offset on: 12 floats a joint.
func (c *Core) SceneSkin() []float32 {
	if c.flow == nil {
		return nil
	}
	return c.flow.match.list.Skin
}

func (s *session) upload(k matchview.Key, px []color.RGBA, w, h int) {
	s.pending = append(s.pending, MatchSprite{Key: k, Width: w, Height: h, Pixels: rgbaBytes(px)})
}

func (s *session) uploadRemap(k matchview.Key, remap game.Remap, px []color.RGBA, w, h int) {
	s.pending = append(s.pending, MatchSprite{Key: k, Remap: remap, Width: w, Height: h, Pixels: rgbaBytes(px)})
}

// The flags of a sprite op, and its blend and shade in one number: the shade
// plus 4 times the blend.
const (
	flagMirrorH = 1
	flagMirrorV = 2
	flagRemap   = 4
)

// appendScene writes the match's draw list (matchview.List) as {"ops":[...],
// "bodies":[...]}: each op is an array starting with its code
// (matchview.Kind), then only the fields that kind uses, in pixels of the
// 320x240 view, colours r,g,b,a in 0..1:
//
//	[0,x0,y0,x1,y1,x2,y2,x3,y3,r,g,b,a]                      a flat colour over the quad
//	[1,sheet,group,image,flags,mode,<quad 8>,r,g,b,a          a sprite over the quad, then,
//	   (,remapGroup,remapItem)(,mulR,mulG,mulB,addR,addG,addB,gray,hue,invert)]
//	[2,sheet,group,image,mode,x,y,stepX,stepY,bottomX,bottomStepX,firstX,countX,firstY,countY,
//	   width,bottomWidth,height,shift,r,g,b,a]   a run of copies of a layer's sprite (see matchview.TileRun)
//	[3,x,y,w,h]  a clip    [4]  no clip    [5,front]  the 3D stage    [6,layer]  the lifebar
//
// flags are 1 for a sprite read right to left, 2 bottom to top and 4 with a
// remap (whose two numbers then follow the colour); mode is the shade
// (matchview.Shade) plus 4 times the blend (game.Blend), and a sprite of shade
// 3 (PalFX) then ends with the nine numbers of its tint. A body is [sheet, the
// 16 of its matrix, width, height, skin, skinLength] (matchview.Body): the skin
// is SceneSkin from offset skin on. Its picture is the sprite of sheet
// matchview.SheetBody whose image is the body's place in the list.
func appendScene(b []byte, l *matchview.List) []byte {
	b = append(b, `{"ops":[`...)
	for i := range l.Ops {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendSceneOp(b, &l.Ops[i])
	}
	b = append(b, `],"bodies":[`...)
	for i := range l.Bodies {
		if i > 0 {
			b = append(b, ',')
		}
		body := &l.Bodies[i]
		b = append(b, '[')
		b = strconv.AppendInt(b, int64(body.Sheet), 10)
		for _, v := range body.Matrix {
			b = appendNum(b, v)
		}
		b = appendNum(b, body.Width)
		b = appendNum(b, body.Height)
		b = appendCount(b, body.Skin)
		b = appendCount(b, body.SkinLen)
		b = append(b, ']')
	}
	return append(b, `]}`...)
}

func appendSceneOp(b []byte, op *matchview.Op) []byte {
	switch op.Kind {
	case matchview.OpRect:
		b = append(b, "[0"...)
		b = appendQuad(b, &op.Quad)
		b = appendRGBA(b, &op.Colour)
	case matchview.OpSprite:
		flags := 0
		if op.Mirror.H {
			flags |= flagMirrorH
		}
		if op.Mirror.V {
			flags |= flagMirrorV
		}
		if op.Remap.On {
			flags |= flagRemap
		}
		b = append(b, "[1"...)
		b = appendCount(b, op.Sprite.Sheet)
		b = appendCount(b, op.Sprite.Group)
		b = appendCount(b, op.Sprite.Image)
		b = appendCount(b, flags)
		b = appendCount(b, int(op.Shade)+4*int(op.Blend))
		b = appendQuad(b, &op.Quad)
		b = appendRGBA(b, &op.Colour)
		if op.Remap.On {
			b = appendCount(b, op.Remap.Group)
			b = appendCount(b, op.Remap.Item)
		}
		if op.Shade == matchview.ShadePalFX {
			b = appendTint(b, &op.Tint)
		}
	case matchview.OpLayerTiles:
		r := &op.Run
		b = append(b, "[2"...)
		b = appendCount(b, op.Sprite.Sheet)
		b = appendCount(b, op.Sprite.Group)
		b = appendCount(b, op.Sprite.Image)
		b = appendCount(b, int(op.Shade)+4*int(op.Blend))
		for _, v := range [...]float64{r.X, r.Y, r.StepX, r.StepY, r.BottomX, r.BottomStepX} {
			b = appendFloat64(b, v)
		}
		b = appendCount(b, r.FirstX)
		b = appendCount(b, r.CountX)
		b = appendCount(b, r.FirstY)
		b = appendCount(b, r.CountY)
		for _, v := range [...]float32{r.Width, r.BottomWidth, r.Height, r.Shift} {
			b = appendNum(b, v)
		}
		b = appendRGBA(b, &op.Colour)
		if op.Shade == matchview.ShadePalFX {
			b = appendTint(b, &op.Tint)
		}
	case matchview.OpClip:
		b = append(b, "[3"...)
		for _, v := range op.Clip {
			b = appendNum(b, v)
		}
	case matchview.OpNoClip:
		b = append(b, "[4"...)
	case matchview.OpStageModel:
		b = append(b, "[5"...)
		front := 0
		if op.Front {
			front = 1
		}
		b = appendCount(b, front)
	case matchview.OpLifebar:
		b = append(b, "[6"...)
		b = appendCount(b, op.Layer)
	}
	return append(b, ']')
}

func appendQuad(b []byte, q *[4][2]float32) []byte {
	for _, p := range q {
		b = appendNum(b, p[0])
		b = appendNum(b, p[1])
	}
	return b
}

func appendRGBA(b []byte, c *[4]float32) []byte {
	for _, v := range c {
		b = appendNum(b, v)
	}
	return b
}

func appendTint(b []byte, t *game.Tint) []byte {
	for _, v := range t.Mul {
		b = appendNum(b, v)
	}
	for _, v := range t.Add {
		b = appendNum(b, v)
	}
	b = appendNum(b, t.Gray)
	b = appendNum(b, t.Hue)
	invert := 0
	if t.Invert {
		invert = 1
	}
	return appendCount(b, invert)
}

// appendFloat64 writes `,v` with the digits a float64 has.
func appendFloat64(b []byte, v float64) []byte {
	b = append(b, ',')
	return appendFloat(b, v)
}
