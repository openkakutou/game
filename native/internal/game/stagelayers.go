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
	// anims and plays are the action each element plays at the tick (its own,
	// or the one an anim controller gave it), which sets its blend.
	anims  []stage.BGAnimation
	plays  []bool
	states []stage.BGLayerState
	placed []stage.BGPlacement
	behind []int
	front  []int
	// below is how many of the first elements of behind are of a layer under 0.
	below int
	// layers are the layers behind and front were sorted by.
	layers []int
}

// NewStageLayers starts the simulation of st's controllers. The match makes
// one, so a rematch starts again from tick 0.
func NewStageLayers(st *stage.Stage) *StageLayers {
	n := len(st.Elements)
	l := &StageLayers{
		st: st, sim: stage.NewBGCtrlSimulation(*st), sprites: map[stage.SpriteRef]stage.BGSprite{},
		refs: make([]stage.SpriteRef, n), frames: make([]stage.BGSprite, n), placed: make([]stage.BGPlacement, n),
		anims: make([]stage.BGAnimation, n), plays: make([]bool, n),
	}
	l.order()
	return l
}

// order sorts the elements by layer, again only once one has changed.
func (l *StageLayers) order() {
	if l.isOrdered() {
		return
	}
	l.layers = l.layers[:0]
	for i := range l.st.Elements {
		l.layers = append(l.layers, l.st.Elements[i].LayerNo)
	}
	l.behind, l.front = SplitLayers(l.st.Elements)
	l.below = 0
	for _, i := range l.behind {
		if l.layers[i] < 0 {
			l.below++
		}
	}
}

func (l *StageLayers) isOrdered() bool {
	if len(l.layers) != len(l.st.Elements) {
		return false
	}
	for i := range l.st.Elements {
		if l.layers[i] != l.st.Elements[i].LayerNo {
			return false
		}
	}
	return true
}

// AddSprite records the size and axis of a sprite of the stage's sheet.
func (l *StageLayers) AddSprite(ref stage.SpriteRef, width, height, axisX, axisY int) {
	l.sprites[ref] = stage.BGSprite{Width: width, Height: height, AxisX: axisX, AxisY: axisY}
}

// Behind and Front are the indexes of the elements drawn behind and in front of
// the fighters, each back to front.
func (l *StageLayers) Behind() []int { return l.behind }
func (l *StageLayers) Front() []int  { return l.front }

// Below are the elements of behind of a layer under 0, which Ikemen GO draws
// before the sprites of layer -1; the rest of behind is drawn after them.
func (l *StageLayers) Below() []int { return l.behind[:l.below] }

// StepMatch places every element for the match's camera, as the match's own
// background shows them: a pause holds it, a character may have changed it.
func (l *StageLayers) StepMatch(m *Match) {
	camera := m.DrawnCamera()
	l.st = m.stage
	l.order()
	l.states = m.background.States()
	zoom := camera.Scale
	if Unzoomed(zoom) {
		zoom = 1
	}
	l.place(ViewCamX(m), camera.Y*ViewW/FighterSpace, zoom)
}

// Step places every element for the tick, with the match's camera: x and y in
// view pixels (the height already multiplied by the zoom) and the zoom.
func (l *StageLayers) Step(tick int, camX, camY, zoom float64) {
	l.states = l.sim.StateInto(l.states, tick)
	l.place(camX, camY, zoom)
}

func (l *StageLayers) place(camX, camY, zoom float64) {
	for i := range l.st.Elements {
		l.refs[i], l.frames[i] = l.spriteOf(i)
	}
	cam := stage.BGCamera{X: camX, Y: camY, Zoom: zoom}
	view := stage.BGView{Width: ViewW, Height: ViewH}
	l.placed = stage.PlaceBGElements(l.st, l.states, l.frames, cam, view, l.placed)
}

// spriteOf is the sprite element i shows at the tick, with its size, axis and
// what its frame gives. A sprite that is blank, or not in the sheet,
// or an action that is missing, gives a sprite of no size: nothing is drawn.
func (l *StageLayers) spriteOf(i int) (stage.SpriteRef, stage.BGSprite) {
	e := l.st.Elements[i]
	ref := e.Sprite
	frame := stage.BGFrame{ScaleX: 1, ScaleY: 1}
	// An anim controller gives any element an action of the stage; one the
	// stage does not declare is ignored (Ikemen GO changeAnim, stage.go:536-550).
	action, anim, shows := e.ActionNumber, stage.BGAnimation{}, e.Type == stage.BGElementAnim
	l.anims[i], l.plays[i] = anim, false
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
		l.anims[i], l.plays[i] = anim, true
		frame = stage.ResolveBGFrame(anim, l.states[i].AnimElapsed)
		ref = frame.Sprite
	case e.Type != stage.BGElementNormal && e.Type != stage.BGElementParallax:
		return ref, stage.BGSprite{}
	}
	sprite, ok := l.sprites[ref]
	if !ok || ref.IsBlank() {
		return ref, stage.BGSprite{}
	}
	return ref, sprite.InFrame(frame)
}

// GroundOffset is how far down the view the fighters are moved by the element
// zoffsetlink names, at the last Step, before the zoom
// (stage.Stage.GroundOffset).
func (l *StageLayers) GroundOffset() float64 {
	return l.st.GroundOffset(l.states) * StageScale(l.st, ViewW)
}

// Placement is where element i is drawn at the last Step, and the sprite it
// shows; ok is false when nothing of it is drawn.
func (l *StageLayers) Placement(i int) (ref stage.SpriteRef, p *stage.BGPlacement, ok bool) {
	return l.refs[i], &l.placed[i], l.placed[i].Drawn
}

// Blend is how element i is drawn at the last Step: the blend of the action it
// plays, the one an anim controller gave it included, at the tick that action
// has reached (Ikemen GO draws the element's current animation, anim.go:971-990).
func (l *StageLayers) Blend(i int) LayerBlend {
	e := l.st.Elements[i]
	if l.plays[i] {
		e.Type, e.NoAction = stage.BGElementAnim, false
	}
	return LayerBlendOf(e, l.anims[i], l.states[i].AnimElapsed)
}
