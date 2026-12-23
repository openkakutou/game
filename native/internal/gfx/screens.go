package gfx

import (
	"bytes"
	"fmt"
	"github.com/openkakutou/engine/v2"
	"image/color"
	"io/fs"
	"log"
	"path"
	"time"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarview"
	"github.com/openkakutou/game/native/internal/model3d"
	"github.com/openkakutou/game/native/internal/ui"
	"github.com/openkakutou/sff"
	"github.com/openkakutou/stage"
)

var (
	white  = Rgb(240, 240, 240)
	grey   = Rgb(140, 140, 150)
	gold   = Rgb(255, 210, 60)
	red    = Rgb(220, 60, 60)
	blue   = Rgb(70, 130, 230)
	green  = Rgb(80, 200, 110)
	darkBg = Rgb(18, 20, 32)
	panel  = Rgb(34, 38, 60)
	skyBg  = Rgb(50, 70, 110)
	floor  = Rgb(70, 60, 50)
)

// defaultGroundY is the screen row of the stage floor when a stage declares none.
const defaultGroundY = game.DefaultGround

// stageSheet is the spriteKey.fighter value of the stage's own sprite sheet;
// a (group, image) pair is only unique within one sheet.
const stageSheet = -1

// stageUnmaskedSheet is the spriteKey.fighter value of the stage's sprites
// decoded opaque, for the layers drawn with mask -1.
const stageUnmaskedSheet = -4

type spriteKey struct{ fighter, group, image int }

// remapKey is a sprite drawn with the palette remap of its sheet.
type remapKey struct {
	sprite spriteKey
	remap  game.Remap
}

// Renderer draws a game.Flow. It caches sprite textures per match so
// nothing is decoded or uploaded while the match runs.
type Renderer struct {
	win     *Window
	sprites map[spriteKey]*Texture
	// bodies are the fighters' 3D models, uploaded once per match.
	bodies map[*model3d.Model]*bodyModel
	// stage is the match's 3D stage model, nil for a 2D stage or one whose
	// model could not be read; stageView is its camera's definition.
	stage     *stageModel
	stageView model3d.StageView
	loadedFor *game.Match
	// faces are the fighters' lifebar portraits.
	faces [lifebarview.Portraits]faceSprite
	// casts is the buffer of the shadows and reflections drawn.
	casts []game.Cast
	// order is the buffer of what the match draws, in order (Match.DrawOrder).
	order []game.Drawn
	// remapped are the sprites drawn with another palette of their sheet
	// (RemapPal), decoded on first use; sheets are the sprite files they are
	// decoded from, read on first use. Both are emptied with the sprites.
	remapped map[remapKey]*Texture
	sheets   map[int]*bytes.Reader
	// behind/front are the stage's layer indexes, split once per match.
	// layers places the stage's 2D layers, tick after tick: one simulation per match.
	layers *game.StageLayers
	// fxAxis is each common fightfx sprite's axis.
	fxAxis map[spriteKey][2]int
	// camX and camY are the match camera in view pixels; the view mapping is
	// set up once per match.
	camX, camY        float64
	stageScale, shift float64
	// lifebar draws the flow's lifebar, when it has one.
	lifebar *lifebarHUD
	// sample draws the candidate lifebar of the appearance screen.
	sample *lifebarHUD
	// storyboard paints the storyboard playing, while one does.
	storyboard *storyboardPainter
	// The screenpack screens: views holds the packs loaded by name (the one
	// in use, and the candidate while the appearance screen is open), load
	// loads another. layout and painter are those of the view being drawn,
	// list is the reused draw list.
	views   map[string]*packView
	active  string
	load    func(name string) *ui.Pack
	layout  *ui.Layout
	list    ui.DrawList
	painter *listPainter
	// portraits are the characters' portrait textures, loaded on first use.
	portraits *portraitCache
	// screens lays the flow's screenpack screens out; start is the zero of
	// its clock.
	screens ui.Screens
	start   time.Time
	// Clock, when set, replaces the wall clock of the screens (milliseconds),
	// so that a capture is the same on every run (-frames).
	Clock func() int
}

// NewRenderer builds a renderer for win drawing the screens of pack; load
// loads the screenpack of another name, to preview it or switch to it.
func NewRenderer(win *Window, pack *ui.Pack, load func(name string) *ui.Pack) *Renderer {
	portraits := newPortraitCache()
	r := &Renderer{
		win: win, sprites: map[spriteKey]*Texture{}, bodies: map[*model3d.Model]*bodyModel{},
		portraits: portraits, start: time.Now(), views: map[string]*packView{}, active: pack.Name(), load: load,
	}
	r.views[r.active] = newPackView(win, pack, portraits)
	return r
}

// Draw renders the current screen of f.
func (r *Renderer) Draw(f *game.Flow) {
	w := r.win
	r.portraits.bind(f)
	kind := r.screens.Track(f, r.nowMs())
	preview, sample := f.PreviewPack(), f.PreviewLifebar()
	if preview == "" {
		r.releaseCandidates()
	}
	if sample == nil {
		r.releaseSample()
	}
	if f.Screen != game.ScreenStoryboard {
		r.releaseStoryboard()
	}
	if kind != ui.PackNone && kind != ui.PackPause && kind != ui.PackMoveList {
		r.drawPack(f)
		if sample != nil {
			r.drawSample(f, sample)
		}
		return
	}
	if f.Screen == game.ScreenStoryboard {
		r.drawStoryboard(f)
		return
	}
	w.Rect(0, 0, VW, VH, darkBg)
	if f.Screen == game.ScreenMatch {
		r.drawMatch(f)
		if kind == ui.PackPause || kind == ui.PackMoveList {
			r.drawPack(f)
		}
	}
}

// sampleShift moves the sample lifebar below the appearance page's menu.
const sampleShift = VH / 2

// drawSample draws the candidate lifebar over the appearance screen, its
// sprites uploaded on first use.
func (r *Renderer) drawSample(f *game.Flow, hud *game.HUDLifebar) {
	if r.sample == nil || r.sample.hud != hud {
		r.releaseSample()
		r.sample = newLifebarHUD(hud, f.FS)
	}
	ticks := r.screens.ElapsedMs() * game.TickRateHz / 1000
	// The lifebar sits at the top in a match; on the page it would cover the
	// heading, so it is shown in the empty lower half.
	r.win.BeginShift(sampleShift)
	r.sample.drawSample(r.win, ticks)
	r.win.EndShift()
}

func (r *Renderer) releaseSample() {
	if r.sample != nil {
		r.sample.delete()
		r.sample = nil
	}
}

// loadSprites decodes and uploads every sprite the match's animations
// reference, once, so the match loop never decodes.
func (r *Renderer) loadSprites(f *game.Flow) {
	for _, t := range r.sprites {
		t.Delete()
	}
	clear(r.sprites)
	for _, t := range r.remapped {
		if t != nil {
			t.Delete()
		}
	}
	clear(r.remapped)
	clear(r.sheets)
	r.loadBodies(f)
	r.loadedFor = f.Match
	r.layers = game.NewStageLayers(f.Stage)
	r.stageScale = game.StageScale(f.Stage, VW)
	r.shift = game.StageGroundShift(f.Stage, r.stageScale, VH)
	if r.lifebar != nil {
		r.lifebar.view.Reset()
	}
	r.loadStageSprites(f)
	r.loadStageModel(f)
	r.loadSparkSprites(f)
	r.loadFaces(f)
	for sheet := range match.MaxPlayers {
		fighter := f.Match.Member(sheet)
		if fighter == nil {
			continue
		}
		file, err := openSprites(f.FS, fighter.SffPath)
		if err != nil {
			continue
		}
		for _, a := range fighter.Char.Animations {
			for _, fr := range a.Frames {
				k := spriteKey{sheet, fr.Group, fr.Image}
				if fr.IsBlank() || r.sprites[k] != nil {
					continue
				}
				px, wd, ht, err := fighter.ResolveSprite(file, fr.Group, fr.Image)
				if err != nil || wd == 0 || ht == 0 {
					continue
				}
				r.sprites[k] = NewTexture(px, wd, ht)
			}
		}
	}
}

// loadBodies uploads the model of every fighter of the match, once, and frees
// those of the previous match.
func (r *Renderer) loadBodies(f *game.Flow) {
	for _, b := range r.bodies {
		deleteBody(b)
	}
	clear(r.bodies)
	for sheet := range match.MaxPlayers {
		fighter := f.Match.Member(sheet)
		if fighter == nil || fighter.Model == nil || r.bodies[fighter.Model] != nil {
			continue
		}
		r.bodies[fighter.Model] = r.win.uploadBody(fighter.Model)
	}
}

// faceSprite is a fighter's lifebar portrait.
type faceSprite struct {
	tex  *Texture
	axis [2]int
	// scl is the ratio of its character's localcoord (lifebarview.Face.Scl).
	scl float64
}

// loadFaces uploads each portrait: the sprite the lifebar's face.spr (or
// teammate.face.spr) names in its character's sheet, in its palette.
func (r *Renderer) loadFaces(f *game.Flow) {
	for i := range r.faces {
		if r.faces[i].tex != nil {
			r.faces[i].tex.Delete()
		}
		r.faces[i] = faceSprite{}
	}
	if f.Lifebar == nil {
		return
	}
	for i := range r.faces {
		face, err := lifebarview.LoadFace(f, i)
		if err != nil {
			continue
		}
		r.faces[i] = faceSprite{tex: NewTexture(face.Pixels, face.Size[0], face.Size[1]), axis: face.Axis, scl: face.Scl}
	}
}

// commonFXSheet is the spriteKey.fighter value of the common fightfx sheet.
const commonFXSheet = -3

// loadSparkSprites uploads the sprites of the common fightfx animations, with
// their axes, for the hit sparks.
func (r *Renderer) loadSparkSprites(f *game.Flow) {
	anims := f.Match.CommonAnimations()
	if len(anims) == 0 {
		return
	}
	file, err := openSprites(f.FS, path.Join(game.CommonFolder(f.FS), "fightfx.sff"))
	if err != nil {
		return
	}
	groups, err := sff.Load(file)
	if err != nil {
		return
	}
	if r.fxAxis == nil {
		r.fxAxis = map[spriteKey][2]int{}
	}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			r.fxAxis[spriteKey{commonFXSheet, sp.Group, sp.Image}] = [2]int{sp.AxisX, sp.AxisY}
		}
	}
	for _, a := range anims {
		for _, fr := range a.Frames {
			k := spriteKey{commonFXSheet, fr.Group, fr.Image}
			if fr.IsBlank() || r.sprites[k] != nil {
				continue
			}
			px, wd, ht, err := sff.ResolveSpritePixels(file, fr.Group, fr.Image, nil)
			if err != nil || wd == 0 || ht == 0 {
				continue
			}
			r.sprites[k] = NewTexture(px, wd, ht)
		}
	}
}

// drawSpark draws the hit spark sp over the stage: a common one from the
// fightfx sheet, an own one from its attacker's, at the attacker's ratio times
// the HitDef's sparkscale.
func (r *Renderer) drawSpark(f *game.Flow, sp game.HitSpark, groundY, camX float32) {
	m := f.Match
	anims, sheet := m.CommonAnimations(), commonFXSheet
	if sp.Own {
		fighter := m.Fighter(sp.Slot)
		if fighter == nil {
			return
		}
		anims, sheet = fighter.Char.Animations, m.SheetOf(sp.Slot)
	}
	fr, ok := game.CurrentFrame(anims, sp.Anim, sp.Age)
	if !ok || fr.IsBlank() {
		return
	}
	k := spriteKey{sheet, fr.Group, fr.Image}
	t := r.sprites[k]
	if t == nil {
		return
	}
	axis, ok := r.fxAxis[k]
	if sp.Own {
		meta, found := spriteMeta(m.Fighter(sp.Slot), fr)
		axis, ok = [2]int{meta.AxisX, meta.AxisY}, found
	}
	if !ok {
		return
	}
	mirror := game.MirrorOf(sp.Facing, fr.Flip)
	at := game.CommonPosition(match.Position{X: sp.X, Y: sp.Y}, sp.Scl)
	sx := VW/2 + float32(at.X) - camX
	sy := fighterScreenY(groundY, float32(at.Y))
	kx, ky := float32(sp.DrawScl*sp.Scale[0]), float32(sp.DrawScl*sp.Scale[1])
	ox := game.SpriteOffsetX(fr.X, t.W, axis[0], sp.Facing, mirror)
	oy := game.SpriteOffsetY(fr.Y, t.H, axis[1], mirror)
	blend := BlendNormal
	if game.AdditiveBlend(string(fr.Blend)) {
		blend = BlendAdd
	}
	r.win.SpriteBlended(t, sx+ox*kx, sy+oy*ky, float32(t.W)*kx, float32(t.H)*ky, mirror, blend, 1)
}

// drawCasts draws the fighters' and helpers' reflections, then their
// shadows, each over what is behind it.
func (r *Renderer) drawCasts(f *game.Flow, groundY, camX float32) {
	r.casts = f.Match.Casts(r.casts)
	for _, c := range r.casts {
		t := r.sprites[spriteKey{f.Match.SheetOf(c.Owner), c.Group, c.Image}]
		if t == nil {
			continue
		}
		var corners [4][2]float32
		for i, p := range c.Corners {
			corners[i] = [2]float32{VW/2 + float32(p[0]) - camX, groundY + float32(p[1])}
		}
		colour := [3]float32{float32(c.Colour[0]), float32(c.Colour[1]), float32(c.Colour[2])}
		if c.Kind == game.CastShadow {
			r.win.SpriteShadow(t, corners, colour, float32(c.Weight), c.Subtracts)
			continue
		}
		r.win.SpriteReflection(t, corners, c.Additive, c.Mul, c.Add, float32(c.Weight))
	}
}

// drawGhost draws the ghost of an afterimage d stands for, tinted as its step
// asks.
func (r *Renderer) drawGhost(f *game.Flow, d game.Drawn, groundY, camX float32) {
	g := f.Match.GhostOf(d)
	// A ghost of a thrown fighter is drawn from the thrower's
	// animations and sprites, as the fighter is.
	fighter := f.Match.Fighter(g.Anim.Owner)
	if fighter == nil {
		return
	}
	fr, ok := f.Match.AnimFrame(g.Anim)
	if !ok || fr.IsBlank() {
		return
	}
	t := r.sprites[spriteKey{f.Match.SheetOf(g.Anim.Owner), fr.Group, fr.Image}]
	sp, found := spriteMeta(fighter, fr)
	if t == nil || !found {
		return
	}
	mirror := game.MirrorOf(g.Facing, fr.Flip)
	ox := game.SpriteOffsetX(fr.X, sp.Width, sp.AxisX, g.Facing, mirror)
	oy := game.SpriteOffsetY(fr.Y, t.H, sp.AxisY, mirror)
	sx := VW/2 + float32(g.Position.X) - camX
	sy := fighterScreenY(groundY, float32(g.Position.Y))
	kx, ky := float32(g.Scale[0]), float32(g.Scale[1])
	r.win.SpriteTintedSized(t, sx+ox*kx, sy+oy*ky, float32(t.W)*kx, float32(t.H)*ky, mirror, f.Match.AfterImages[d.Slot].Additive, g.Mul, g.Add)
}

// remappedSprite is the sprite fr of slot's sheet drawn with the palette remap
// names (RemapPal), t when the sheet has no such palette. It is decoded and
// uploaded the first time it is asked for.
func (r *Renderer) remappedSprite(f *game.Flow, slot int, fr air.Frame, remap game.Remap, t *Texture) *Texture {
	sheet := f.Match.SheetOf(slot)
	k := remapKey{spriteKey{sheet, fr.Group, fr.Image}, remap}
	if cached, ok := r.remapped[k]; ok {
		if cached == nil {
			return t
		}
		return cached
	}
	if r.remapped == nil {
		r.remapped = map[remapKey]*Texture{}
		r.sheets = map[int]*bytes.Reader{}
	}
	r.remapped[k] = nil
	fighter := f.Match.Member(sheet)
	if fighter == nil {
		return t
	}
	file := r.sheets[sheet]
	if file == nil {
		opened, err := openSprites(f.FS, fighter.SffPath)
		if err != nil {
			return t
		}
		file = opened
		r.sheets[sheet] = file
	}
	px, wd, ht, err := fighter.ResolveSpriteRemapped(file, fr.Group, fr.Image, remap)
	if err != nil || wd != t.W || ht != t.H {
		return t
	}
	remappedTexture := NewTexture(px, wd, ht)
	r.remapped[k] = remappedTexture
	return remappedTexture
}

// superDarkness is how dark the stage is drawn: half during a darkening
// SuperPause (Ikemen GO's superbrightness 0.5), else not at all.
func superDarkness(s match.MatchState) float32 {
	if s.SuperTime > 0 && s.SuperDarken {
		return 0.5
	}
	return 0
}

// drawExplod draws the explod e of slot: a common one from the fightfx sheet,
// the others with its side's sprites, over ground (camera at 0) moved by the
// camera's height camY as its space asks.
// shortcut: vfacing (upside down) is not drawn.
func (r *Renderer) drawExplod(f *game.Flow, slot int, e engine.Explod, ground, camY float64, camX float32, zoom zoomView) {
	camera := f.Match.EngineCamera()
	// A screen-space explod is placed on the screen, out of the zoom and
	// unmoved by the camera, in its order among the others.
	groundRow, cameraX, zoomed := game.ExplodFrame(e.Space, ground, float64(camX), camY)
	groundY, explodX := float32(groundRow), float32(cameraX)
	if !zoomed {
		r.win.EndZoom()
	}
	// A stage explod is placed with the camera after this tick's step, as
	// Ikemen GO places it; a screen one stays at its Position.
	pos := e.Position
	if zoomed {
		pos = e.PlacedAt(camera)
	}
	// Its place and its size are in its owner's space.
	scl := e.LocalScl()
	at := placed{pos: game.CommonPosition(pos, scl), facing: e.Facing, scale: [2]float64{e.Scale[0] * scl, e.Scale[1] * scl}, trans: e.Trans, alpha: e.Alpha}
	at.tint = f.Match.ExplodTint(slot, e)
	at.remap = f.Match.ExplodRemap(e)
	if e.Common {
		r.drawCommonAnim(f, e.Anim, e.AnimTime, at, groundY, explodX)
	} else {
		r.drawOwnAnim(f, slot, e.Anim, e.AnimTime, at, groundY, explodX)
	}
	if !zoomed {
		r.win.BeginZoom(float32(zoom.scale), VW/2, float32(zoom.ground))
	}
}

// drawPass draws the things of one pass of the match's drawing order
// (Match.DrawOrder), the bottom of the picture first.
func (r *Renderer) drawPass(f *game.Flow, pass game.DrawPass, screenGround float64, groundY, camX float32, zoom zoomView) {
	m := f.Match
	for _, d := range r.order {
		if d.Pass != pass {
			continue
		}
		switch d.Kind {
		case game.DrawFighter:
			r.drawFighter(f, d.Slot, groundY, camX, zoom)
		case game.DrawGhost:
			r.drawGhost(f, d, groundY, camX)
		case game.DrawHelper:
			c := &m.Helpers(d.Slot)[d.Index].Context
			at := angleDrawn(c.Position, c.Facing, c)
			at.tint = m.HelperTint(d.Slot, d.Index)
			at.remap = m.HelperRemap(d.Slot, d.Index)
			r.drawOwnAnim(f, d.Slot, c.Anim, c.AnimElapsed, at, groundY, camX)
		case game.DrawProjectile:
			at := unscaled(d.Pos, d.Facing, d.Scale)
			at.tint = m.ProjectileTint(d.Slot)
			r.drawOwnAnim(f, d.Slot, d.Anim, d.AnimTime, at, groundY, camX)
		case game.DrawExplod:
			r.drawExplod(f, d.Slot, m.Explods(d.Slot)[d.Index], screenGround, r.camY, camX, zoom)
		case game.DrawSpark:
			r.drawSpark(f, m.Sparks.Live[d.Index], groundY, camX)
		}
	}
}

// drawCommonAnim draws the common fightfx animation anim, animTime ticks
// in, at a world position and facing.
func (r *Renderer) drawCommonAnim(f *game.Flow, anim, animTime int, at placed, groundY, camX float32) {
	fr, ok := game.CurrentFrame(f.Match.CommonAnimations(), anim, animTime)
	if !ok || fr.IsBlank() {
		return
	}
	k := spriteKey{commonFXSheet, fr.Group, fr.Image}
	t := r.sprites[k]
	axis, found := r.fxAxis[k]
	if t == nil || !found {
		return
	}
	r.blit(t, fr, axis, at, groundY, camX)
}

// fighterWidth is the width of the fighters' space, 320 units: the match's
// camera and the fighters are in it.
const fighterWidth = game.FighterSpace

// placed is where an animation is drawn: a world position, a facing and a
// scale.
type placed struct {
	pos    match.Position
	facing match.Facing
	scale  [2]float64
	// trans and alpha are an explod's trans type ("" for the frame's own
	// blend) and alpha.
	trans string
	alpha [2]int
	// angle is the counter-clockwise turn in degrees (an AngleDraw).
	angle float64
	// tint is the palette effect it is drawn with, remap the palette of its
	// sheet it is drawn with instead of its own; both zero for none.
	tint  game.Tint
	remap game.Remap
}

// angleDrawn is how a fighter or helper context is drawn at pos, in the
// space it runs: in the common space, at its size (game.DrawScale), its
// AngleDraw's scale and angle on top while it runs one (negated facing left,
// char.go:13533-13540).
func angleDrawn(pos match.Position, facing match.Facing, c *evaluator.Context) placed {
	scale, angle := game.AngleDrawn(c, facing)
	at := unscaled(game.CommonPosition(pos, c.Scl()), facing, scale)
	at.angle = angle
	return at
}

// unscaled is a placement at pos (in the common space) and facing, drawn at
// size.
func unscaled(pos match.Position, facing match.Facing, size [2]float64) placed {
	return placed{pos: pos, facing: facing, scale: size}
}

// blit draws texture t of frame fr, whose sprite axis is axis, where at
// places it, scaled around the axis, additively when the frame asks.
func (r *Renderer) blit(t *Texture, fr air.Frame, axis [2]int, at placed, groundY, camX float32) {
	mirror := game.MirrorOf(at.facing, fr.Flip)
	kx, ky := float32(at.scale[0]), float32(at.scale[1])
	sx := VW/2 + float32(at.pos.X) - camX
	sy := fighterScreenY(groundY, float32(at.pos.Y))
	ox := game.SpriteOffsetX(fr.X, t.W, axis[0], at.facing, mirror)
	oy := game.SpriteOffsetY(fr.Y, t.H, axis[1], mirror)
	x, y := sx+ox*kx, sy+oy*ky
	w, h := float32(t.W)*kx, float32(t.H)*ky
	r.win.drawLooked(t, x, y, w, h, mirror, lookOf(at.trans, at.alpha, string(fr.Blend), at.tint), sx, sy, float32(at.angle))
}

// look is how a sprite is mixed with what is behind it and changed: its blend
// and opacity, the palette effect it is drawn with, and, for an addalpha whose
// destination weight is not the complement of its source's, the weight of the
// backdrop kept under it.
type look struct {
	blend    Blend
	alpha    float32
	tint     game.Tint
	darkens  bool
	backdrop float32
}

// lookOf is the look of a sprite with the trans type and alphas given (an
// explod's, or a fighter's Trans), over a frame with frameBlend.
func lookOf(trans string, alpha [2]int, frameBlend string, tint game.Tint) look {
	blend, opacity := game.SpriteBlend(trans, alpha, frameBlend)
	l := look{blend: blend, alpha: opacity, tint: tint}
	weight, ok := game.AddAlphaBackdrop(trans, alpha)
	if ok {
		l.blend, l.alpha = BlendAdd, min(opacity, 1)
		l.darkens, l.backdrop = true, weight
	}
	return l
}

// drawLooked draws t at x, y, wd by ht as l says, turned deg degrees around
// px, py.
func (w *Window) drawLooked(t *Texture, x, y, wd, ht float32, mirror game.Mirror, l look, px, py, deg float32) {
	if l.darkens {
		w.SpriteBackdrop(t, x, y, wd, ht, mirror, l.backdrop, px, py, deg)
	}
	if l.tint.On {
		w.SpriteFX(t, x, y, wd, ht, mirror, l.blend, l.alpha, px, py, deg, l.tint)
		return
	}
	w.SpriteRotated(t, x, y, wd, ht, mirror, l.blend, l.alpha, px, py, deg)
}

// drawOwnAnim draws side's animation anim, animTime ticks in, at a world
// position and facing, with side's sprites.
func (r *Renderer) drawOwnAnim(f *game.Flow, slot, anim, animTime int, at placed, groundY, camX float32) {
	fighter := f.Match.Fighter(slot)
	fr, ok := game.CurrentFrame(fighter.Char.Animations, anim, animTime)
	if !ok || fr.IsBlank() {
		return
	}
	t := r.sprites[spriteKey{f.Match.SheetOf(slot), fr.Group, fr.Image}]
	if t == nil {
		return
	}
	if at.remap.On {
		t = r.remappedSprite(f, slot, fr, at.remap, t)
	}
	sp, ok := spriteMeta(fighter, fr)
	if !ok {
		return
	}
	r.blit(t, fr, [2]int{sp.AxisX, sp.AxisY}, at, groundY, camX)
}

// openSprites reads the sprite file name of fsys, to hand to the sff reader.
func openSprites(fsys fs.FS, name string) (*bytes.Reader, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(data), nil
}

// drawStageModel draws the stage's 3D model behind the fighters, or in front
// of them (its layer 1), if it has one.
func (r *Renderer) drawStageModel(f *game.Flow, front bool) {
	if r.stage == nil {
		return
	}
	m := f.Match
	mul, add := [3]float32{1, 1, 1}, [3]float32{}
	if m.StagePalFX.Active() {
		mul, add = m.StagePalFX.Tint()
	}
	// Ikemen GO draws the model with its camera's position as it stands, the height not divided by the zoom the 2D layers take it with.
	cam := model3d.StageCamera{X: float32(r.camX), Y: float32(m.CameraY() * game.ViewW / game.FighterSpace), Zoom: float32(m.CameraZoom()), Shake: float32(-m.Shake.Offset())}
	r.win.StageModel(r.stage, cam, mul, add, front, m.StageTicks())
}

// loadStageModel reads and uploads the stage's 3D model, when it has one. A
// model that cannot be read leaves the stage without it, logged: the match
// goes on over the flat backdrop.
func (r *Renderer) loadStageModel(f *game.Flow) {
	if r.stage != nil {
		deleteStage(r.stage)
		r.stage = nil
	}
	name := game.StageModelPath(f.FS, f.StageDefPath, f.Stage)
	if name == "" {
		return
	}
	raw, err := fs.ReadFile(f.FS, name)
	if err != nil {
		log.Printf("%s: stage model not loaded: %v", f.StageDefPath, err)
		return
	}
	parsed, err := model3d.ParseStage(raw)
	if err != nil {
		log.Printf("%s: stage model not loaded: %v", f.StageDefPath, err)
		return
	}
	for _, note := range parsed.Notes {
		log.Printf("%s: stage model: %s", f.StageDefPath, note)
	}
	r.stageView = game.StageView3D(f.Stage)
	r.stage = r.win.uploadStage(parsed, r.stageView)
}

// loadStageSprites uploads every sprite the stage's layers can show, from the
// stage's own sheet, and tells the layers its size and axis. A missing sheet or
// a sprite that cannot be read leaves its layer undrawn, as in Ikemen GO.
func (r *Renderer) loadStageSprites(f *game.Flow) {
	path := game.StageSpritePath(f.FS, f.StageDefPath, f.Stage)
	if path == "" {
		return
	}
	file, err := openSprites(f.FS, path)
	if err != nil {
		return
	}
	groups, err := sff.Load(file)
	if err != nil {
		return
	}
	axes := map[stage.SpriteRef][2]int{}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			axes[stage.SpriteRef{Group: sp.Group, Image: sp.Image}] = [2]int{sp.AxisX, sp.AxisY}
		}
	}
	load := func(ref stage.SpriteRef, masked bool) {
		sheet := stageSheet
		if !masked {
			sheet = stageUnmaskedSheet
		}
		k := spriteKey{sheet, ref.Group, ref.Image}
		if ref.IsBlank() || r.sprites[k] != nil {
			return
		}
		var px []color.RGBA
		var wd, ht int
		var err error
		if masked {
			px, wd, ht, err = sff.ResolveSpritePixels(file, ref.Group, ref.Image, nil)
		} else {
			px, wd, ht, err = game.UnmaskedSpritePixels(file, ref.Group, ref.Image)
		}
		if err != nil || wd == 0 || ht == 0 {
			return
		}
		r.sprites[k] = NewTexture(px, wd, ht)
		axis := axes[ref]
		r.layers.AddSprite(ref, wd, ht, axis[0], axis[1])
	}
	for _, e := range f.Stage.Elements {
		// shortcut: the sheet an element's sprites are loaded in is the one its own
		// action asks for; an anim controller giving it an action with another mask
		// draws nothing for it. Upgrade by loading the other kind on demand.
		var own stage.BGAnimation
		if e.Type == stage.BGElementAnim {
			own = f.Stage.Animations[e.ActionNumber]
		}
		masked := game.LayerBlendOf(e, own, 0).Masked
		load(e.Sprite, masked)
		if e.Type == stage.BGElementAnim {
			for _, fr := range f.Stage.Animations[e.ActionNumber].Frames {
				load(fr.Sprite, masked)
			}
		}
	}
}

// drawLayers draws the stage elements at idx (back-to-front) where the stage
// library's placement of this tick puts them (game.StageLayers.Step): tiled and
// cut to the element's window, each with the blend StageLayers.Blend gives it (the
// action it plays, one an anim controller gave it included).
// A pass draws every tile before the next pass starts, so a layer's tiles stay
// in one batch.
func (r *Renderer) drawLayers(f *game.Flow, idx []int) {
	mul, add := [3]float32{1, 1, 1}, [3]float32{}
	if f.Match.StagePalFX.Active() {
		mul, add = f.Match.StagePalFX.Tint()
	}
	for _, i := range idx {
		ref, p, ok := r.layers.Placement(i)
		if !ok {
			continue
		}
		blend := r.layers.Blend(i)
		sheet := stageSheet
		if !blend.Masked {
			sheet = stageUnmaskedSheet
		}
		t := r.sprites[spriteKey{sheet, ref.Group, ref.Image}]
		if t == nil {
			continue
		}
		clipped := p.ClipX != 0 || p.ClipY != 0 || p.ClipW != VW || p.ClipH != VH
		if clipped {
			r.win.Clip(float32(p.ClipX), float32(p.ClipY), float32(p.ClipW), float32(p.ClipH))
		}
		for _, pass := range blend.Passes[:blend.Count] {
			r.drawTiles(t, p, pass, mul, false)
			if pass.Shade == game.PassSprite && add != [3]float32{} {
				r.drawTiles(t, p, pass, add, true)
			}
		}
		if clipped {
			r.win.NoClip()
		}
	}
}

// drawTiles draws every copy of the placed sprite as pass says, colour being
// the pass's PalFX multiplication, or its addition when addPass.
func (r *Renderer) drawTiles(t *Texture, p *stage.BGPlacement, pass game.LayerPass, colour [3]float32, addPass bool) {
	for ty := p.FirstY; ty < p.FirstY+p.CountY; ty++ {
		y := p.Y + float64(ty)*p.StepY
		for tx := p.FirstX; tx < p.FirstX+p.CountX; tx++ {
			x := p.X + float64(tx)*p.StepX
			bottomX := p.BottomX + float64(tx)*p.BottomStepX
			r.win.SpriteLayerTrapezoid(t, [6]float32{float32(x), float32(p.Width), float32(bottomX), float32(p.BottomWidth), float32(y), float32(p.Height)}, pass, colour, addPass)
		}
	}
}

// zoomView is the camera's zoom as the match is drawn: its scale and the view
// row of the ground line it scales about.
type zoomView struct{ scale, ground float64 }

func (r *Renderer) drawMatch(f *game.Flow) {
	w := r.win
	m := f.Match
	if r.loadedFor != m {
		r.loadSprites(f)
	}
	screenGround := game.GroundLine(f.Stage, r.stageScale, r.shift, defaultGroundY)
	r.camX, r.camY = game.ViewCamX(m), game.ViewCamY(m) // the match's camera, in view pixels, its height not yet zoomed
	camX := float32(r.camX)
	// The layers are placed for this tick's camera: the height already times the zoom.
	r.layers.StepMatch(m)
	zoom := zoomView{scale: m.CameraZoom(), ground: screenGround}
	// The fighters' ground line, which the camera's height moves.
	groundY := float32(game.CameraGround(screenGround, r.camY))
	if len(f.Stage.Elements) == 0 && r.stage == nil { // a stage with no art keeps the flat backdrop
		// The floor is where the fighters' feet stand, zoomed with them.
		floorY := float32(game.FeetRow(screenGround, r.camY, zoom.scale))
		w.Rect(0, 0, VW, floorY, skyBg)
		w.Rect(0, floorY, VW, VH-floorY, floor)
	}
	// The screen shake moves the whole match view, not the HUD.
	w.BeginShift(float32(m.Shake.Offset() * VW / fighterWidth))
	// An EnvColor fills the screen instead of the stage, the fighters over it
	// only when under (system.go:3817-3830).
	env := m.Env.Active()
	if env {
		c := m.Env.Color
		w.Rect(0, 0, VW, VH, Color{float32(c[0]) / 255, float32(c[1]) / 255, float32(c[2]) / 255, 1})
	} else {
		r.drawStageModel(f, false)
		r.drawLayers(f, r.layers.Below())
	}
	if env && !m.Env.Under {
		w.EndShift()
		r.drawHUD(f)
		return
	}
	r.order = m.DrawOrder(r.order)
	// What stands on the stage is scaled by the camera's zoom, about the
	// view's middle and the ground line the camera's height does not move.
	w.BeginZoom(float32(zoom.scale), VW/2, float32(zoom.ground))
	if !env {
		// The sprites of layer -1 are over the stage's elements of a layer
		// under 0 and under the others (system.go:3731-3744).
		r.drawPass(f, game.PassBack, screenGround, groundY, camX, zoom)
		w.EndZoom()
		r.drawLayers(f, r.layers.Behind()[len(r.layers.Below()):])
		if a := superDarkness(m.State); a > 0 {
			w.Rect(0, 0, VW, VH, Color{0, 0, 0, a})
		}
		w.BeginZoom(float32(zoom.scale), VW/2, float32(zoom.ground))
	}
	// What Ikemen GO draws before the shadows is drawn under them
	// (system.go:3751).
	r.drawPass(f, game.PassUnder, screenGround, groundY, camX, zoom)
	// The shadows and reflections lie on the stage under every fighter
	// (system.go:3762-3769).
	r.drawCasts(f, groundY, camX)
	r.drawPass(f, game.PassMain, screenGround, groundY, camX, zoom)
	w.EndZoom()
	if !env {
		r.drawStageModel(f, true)
		r.drawLayers(f, r.layers.Front())
	}
	w.BeginZoom(float32(zoom.scale), VW/2, float32(zoom.ground))
	r.drawPass(f, game.PassTop, screenGround, groundY, camX, zoom)
	if f.ClsnDisplay {
		r.drawClsn(m, groundY, camX)
	}
	w.EndZoom()
	w.EndShift()
	r.drawHUD(f)
}

// drawFighter draws the fighter of slot i.
func (r *Renderer) drawFighter(f *game.Flow, i int, groundY, camX float32, zoom zoomView) {
	m := f.Match
	w := r.win
	fs := m.FighterState(i)
	sx, sy := fighterAt(m, i, groundY, camX)
	body := m.BodyOf(i)
	switch bodyDrawn(body.Kind, r.bodies[body.Model] != nil) {
	case drawModel:
		w.Body(r.bodies[body.Model], m.BodyPlacement(i, body, float64(groundY), float64(camX), zoom.ground), body.Skin)
		return
	case drawPlaceholder:
		r.drawPlaceholder(i, sx, sy)
		return
	}
	// A thrown fighter may show its thrower's animation, drawn with the
	// thrower's sprites.
	anim := m.Anim[i]
	owner := m.Fighter(anim.Owner)
	fr, hasFrame := m.AnimFrame(anim)
	var t *Texture
	var sp sff.Sprite
	hasSprite := false
	if hasFrame && !fr.IsBlank() && owner != nil {
		t = r.sprites[spriteKey{m.SheetOf(anim.Owner), fr.Group, fr.Image}]
		if t != nil {
			sp, hasSprite = spriteMeta(owner, fr)
		}
	}
	switch fighterDrawn(hasFrame && fr.IsBlank(), hasSprite) {
	case drawSprite:
		mirror := game.MirrorOf(fs.Facing, fr.Flip)
		ox := game.SpriteOffsetX(fr.X, sp.Width, sp.AxisX, fs.Facing, mirror)
		oy := game.SpriteOffsetY(fr.Y, t.H, sp.AxisY, mirror)
		trans, transAlpha := m.Trans(i)
		tint := m.FighterTint(i)
		at := angleDrawn(fs.Position, fs.Facing, m.FighterContext(i))
		kx, ky := float32(at.scale[0]), float32(at.scale[1])
		x, y := sx+ox*kx, sy+oy*ky
		wd, ht := float32(t.W)*kx, float32(t.H)*ky
		w.drawLooked(t, x, y, wd, ht, mirror, lookOf(trans, transAlpha, string(fr.Blend), tint), sx, sy, float32(at.angle))
	case drawPlaceholder: // no sprite available: a placeholder body keeps the fighter visible
		r.drawPlaceholder(i, sx, sy)
	}
}

// fighterAt is the view position of the feet of the fighter in slot: an
// Offset moves the drawing, x not mirrored (char.go:10441-10445).
func fighterAt(m *game.Match, slot int, groundY, camX float32) (x, y float32) {
	pos, off, _ := m.FighterSpot(slot)
	x = VW/2 + float32(pos.X+off[0]) - camX
	y = fighterScreenY(groundY, float32(pos.Y)) + float32(off[1])
	return x, y
}

// drawPlaceholder is the body of a fighter that has nothing to show.
func (r *Renderer) drawPlaceholder(slot int, x, y float32) {
	col := blue
	if slot&1 == 1 {
		col = red
	}
	r.win.Rect(x-8, y-60, 16, 60, col)
}

// fighterScreenY is the view row of a fighter at height y (the engine's Y
// points up) over the ground line.
func fighterScreenY(groundY, y float32) float32 { return groundY - y }

// fighterDrawing is what a fighter's body is drawn as.
type fighterDrawing int

const (
	drawSprite fighterDrawing = iota
	drawPlaceholder
	drawNothing
	drawModel
)

// bodyDrawn decides how a fighter's body is drawn from the kind of body its
// frame has: a 3D body is drawn from its uploaded model, or as a placeholder
// when the model never reached the GPU; any other frame is a sprite's.
func bodyDrawn(kind game.BodyKind, uploaded bool) fighterDrawing {
	switch kind {
	case game.BodyModel:
		if uploaded {
			return drawModel
		}
		return drawPlaceholder
	case game.BodyPlaceholder:
		return drawPlaceholder
	}
	return drawSprite
}

// fighterDrawn decides the body drawn: a blank frame shows nothing, a frame
// without a sprite (or no frame) a placeholder.
func fighterDrawn(blank, hasSprite bool) fighterDrawing {
	if blank {
		return drawNothing
	}
	if !hasSprite {
		return drawPlaceholder
	}
	return drawSprite
}

func spriteMeta(fighter *game.Fighter, fr air.Frame) (sff.Sprite, bool) {
	sp, err := fighter.Char.ResolveSprite(fr)
	return sp, err == nil
}

func (r *Renderer) drawHUD(f *game.Flow) {
	switch {
	case f.BarsHidden():
	case f.Lifebar == nil:
		r.drawBuiltInBars(f)
	default:
		r.drawLifebar(f)
		if game.HasCalls(f.Lifebar.Lifebar) {
			return // the lifebar draws its own calls
		}
	}
	r.drawBanner(f.Match)
}

// drawLifebar draws the flow's lifebar, its sprites uploaded on first use.
func (r *Renderer) drawLifebar(f *game.Flow) {
	if r.lifebar == nil || r.lifebar.hud != f.Lifebar {
		if r.lifebar != nil {
			r.lifebar.delete()
		}
		r.lifebar = newLifebarHUD(f.Lifebar, f.FS)
	}
	r.lifebar.draw(r.win, f, &r.faces)
}

// drawBuiltInBars is the HUD used when no lifebar is installed.
func (r *Renderer) drawBuiltInBars(f *game.Flow) {
	w := r.win
	m := f.Match
	for i := 0; i < 2; i++ {
		slot := m.Shown(i)
		fs := m.FighterState(slot)
		frac := float32(lifebarview.LifeFraction(fs.Health, m.LifeMaxOf(slot)))
		pow := float32(lifebarview.PowerLevel{Value: float64(fs.Power), Max: float64(m.PowerMaxOf(slot))}.Fraction())
		col := blue
		if i == 1 {
			col = red
		}
		const bw = 125
		x := float32(10)
		if i == 1 {
			x = VW - 10 - bw
		}
		w.Rect(x-1, 9, bw+2, 12, Rgb(0, 0, 0))
		bx, fw := x, bw*frac
		if i == 1 {
			bx = x + bw - fw // P2's bar drains toward the center
		}
		w.Rect(bx, 10, fw, 10, green)
		w.Rect(x, 24, bw*min(pow, 1), 4, gold)
		name := m.Fighter(slot).Char.Name
		if i == 0 {
			w.Text(x, 31, 1, col, name)
		} else {
			w.Text(x+bw-float32(TextWidth(name)), 31, 1, col, name)
		}
		for k := 0; k < m.WinsNeeded(i); k++ {
			c := panel
			if k < m.Progress.Wins[i] {
				c = gold
			}
			px := x + float32(k)*10
			if i == 1 {
				px = x + bw - 8 - float32(k)*10
			}
			w.Rect(px, 40, 8, 8, c)
		}
	}
	w.Text(VW/2-12, 10, 2, white, lifebarview.TimerText(f.Setup().TimeLimitSeconds, f.Match.State.RoundTimer))
}

// drawBanner shows the round number during the intros, "Fight!" as the
// fight starts and the outcome once the round is decided.
func (r *Renderer) drawBanner(m *game.Match) {
	if text := bannerText(m); text != "" {
		r.win.TextCentered(90, 3, gold, text)
	}
}

// bannerText is drawBanner's text, "" for none.
func bannerText(m *game.Match) string {
	return banner(m.LastRound.Outcome, m.Setup.Training, m.RoundState(), m.State.Round, m.State.RoundTimer, m.Setup.RoundTimerTicks())
}

// banner is the text for a round decided with outcome (OutcomeNone while
// fought) at RoundState state, round number roundNo, timer ticks left of
// total.
func banner(outcome round.Outcome, training bool, state, roundNo, timer, total int) string {
	switch {
	case outcome != round.OutcomeNone:
		return outcomeBanner(outcome)
	case training:
		return ""
	case state < 2:
		return fmt.Sprintf("Round %d", roundNo)
	case total > 0 && timer > total-game.TickRateHz:
		return "Fight!"
	}
	return ""
}

func outcomeBanner(outcome round.Outcome) string {
	switch outcome {
	case round.OutcomeKO:
		return "KO"
	case round.OutcomeDoubleKO:
		return "Double KO"
	case round.OutcomeTimeout:
		return "Time over"
	default:
		return "Draw"
	}
}
