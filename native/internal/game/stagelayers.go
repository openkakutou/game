package game

import (
	"github.com/openkakutou/stage"
)

// StageLayers is where the stage's BG elements are drawn, tick after tick: the
// stage library's placement (stage.PlaceBGElements, Ikemen GO's stage.go:570-760
// and anim.go), fed with the controllers' state of one simulation played from
// the match's first tick and the match's camera. It is cgo-free, so that both
// builds draw the same layers from it. Nothing is allocated per tick but what
// the simulation allocates.
type StageLayers struct {
	st  *stage.Stage
	sim *stage.BGCtrlSimulation
	// sprites are the size and axis of every sprite the sheet could be read
	// for; a sprite missing from it is not drawn (Ikemen GO draws nothing for
	// an element whose sprite cannot be read, stage.go:2205).
	sprites map[stage.SpriteRef]stage.BGSprite
	// Per element, for the tick: the sprite it shows, what it is drawn with
	// and where.
	refs   []stage.SpriteRef
	frames []stage.BGSprite
	states []stage.BGLayerState
	placed []stage.BGPlacement
	behind []int
	front  []int
}

// NewStageLayers starts the simulation of st's controllers. The match makes
// one, so a rematch starts again from tick 0.
func NewStageLayers(st *stage.Stage) *StageLayers {
	n := len(st.Elements)
	l := &StageLayers{
		st: st, sim: stage.NewBGCtrlSimulation(*st), sprites: map[stage.SpriteRef]stage.BGSprite{},
		refs: make([]stage.SpriteRef, n), frames: make([]stage.BGSprite, n), placed: make([]stage.BGPlacement, n),
	}
	l.behind, l.front = SplitLayers(st.Elements)
	return l
}

// AddSprite records the size and axis of a sprite of the stage's sheet.
func (l *StageLayers) AddSprite(ref stage.SpriteRef, width, height, axisX, axisY int) {
	l.sprites[ref] = stage.BGSprite{Width: width, Height: height, AxisX: axisX, AxisY: axisY}
}

// Behind and Front are the indexes of the elements drawn behind and in front of
// the fighters, each back to front.
func (l *StageLayers) Behind() []int { return l.behind }
func (l *StageLayers) Front() []int  { return l.front }

// Step places every element for the tick, with the match's camera: x and y in
// view pixels (the height already multiplied by the zoom) and the zoom.
func (l *StageLayers) Step(tick int, camX, camY, zoom float64) {
	l.states = l.sim.StateAt(tick)
	for i := range l.st.Elements {
		l.refs[i], l.frames[i] = l.spriteOf(i)
	}
	cam := stage.BGCamera{X: camX, Y: camY, Zoom: zoom}
	view := stage.BGView{Width: ViewW, Height: ViewH}
	l.placed = stage.PlaceBGElements(l.st, l.states, l.frames, cam, view, l.placed)
}

// spriteOf is the sprite element i shows at the tick, with its size, axis and
// the frame's offset and flips. A sprite that is blank, or not in the sheet,
// or an action that is missing, gives a sprite of no size: nothing is drawn.
func (l *StageLayers) spriteOf(i int) (stage.SpriteRef, stage.BGSprite) {
	e := l.st.Elements[i]
	ref := e.Sprite
	var frame stage.BGAnimFrame
	// An anim controller gives any element an action of the stage; one the
	// stage does not declare is ignored (Ikemen GO changeAnim, stage.go:536-550).
	action, anim, shows := e.ActionNumber, stage.BGAnimation{}, e.Type == stage.BGElementAnim
	if l.states[i].AnimAction >= 0 {
		if given, declared := l.st.Animations[l.states[i].AnimAction]; declared {
			action, anim, shows = l.states[i].AnimAction, given, true
		}
	}
	switch {
	case shows:
		if anim.Frames == nil {
			var found bool
			anim, found = l.st.Animations[action]
			if !found {
				return ref, stage.BGSprite{}
			}
		}
		frame = stage.ResolveBGAnimFrame(anim, l.states[i].AnimElapsed)
		ref = frame.Sprite
	case e.Type != stage.BGElementNormal && e.Type != stage.BGElementParallax:
		return ref, stage.BGSprite{}
	}
	sprite, ok := l.sprites[ref]
	if !ok || ref.IsBlank() {
		return ref, stage.BGSprite{}
	}
	sprite.OffsetX, sprite.OffsetY, sprite.FlipH, sprite.FlipV = frame.OffsetX, frame.OffsetY, frame.FlipH, frame.FlipV
	return ref, sprite
}

// Placement is where element i is drawn at the last Step, and the sprite it
// shows; ok is false when nothing of it is drawn.
func (l *StageLayers) Placement(i int) (ref stage.SpriteRef, p *stage.BGPlacement, ok bool) {
	return l.refs[i], &l.placed[i], l.placed[i].Drawn
}
