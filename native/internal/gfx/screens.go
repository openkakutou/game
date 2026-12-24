package gfx

import (
	"bytes"
	"fmt"
	"io/fs"
	"time"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarhud"
	"github.com/openkakutou/game/native/internal/matchview"
	"github.com/openkakutou/game/native/internal/model3d"
	"github.com/openkakutou/game/native/internal/ui"
	"github.com/openkakutou/lifebar/view"
)

var (
	white  = Rgb(240, 240, 240)
	gold   = Rgb(255, 210, 60)
	red    = Rgb(220, 60, 60)
	blue   = Rgb(70, 130, 230)
	green  = Rgb(80, 200, 110)
	darkBg = Rgb(18, 20, 32)
	panel  = Rgb(34, 38, 60)
)

// spriteKey names a sprite of a sheet that is not the match's: the lifebar's
// or a storyboard's.
type spriteKey struct{ fighter, group, image int }

// remapKey is a sprite drawn with the palette remap of its sheet.
type remapKey struct {
	sprite matchview.Key
	remap  game.Remap
}

// Renderer draws a game.Flow. It caches sprite textures per match so
// nothing is decoded or uploaded while the match runs.
type Renderer struct {
	win     *Window
	sprites map[matchview.Key]*Texture
	// bodies are the fighters' 3D models, uploaded once per match; bodyOf is
	// each sheet's.
	bodies map[*model3d.Model]*bodyModel
	bodyOf [match.MaxPlayers]*bodyModel
	// stage is the match's 3D stage model, nil for a 2D stage or one whose
	// model could not be read.
	stage *stageModel
	// matchView composes the match into matchList, which the renderer paints.
	matchView *matchview.View
	matchList matchview.List
	// faces are the fighters' lifebar portraits.
	faces [view.Portraits]faceSprite
	// faceRemap is the palette each face was drawn with, palettes the sheets'.
	faceRemap [view.Portraits]game.Remap
	palettes  lifebarhud.PaletteCache
	// remapped are the sprites drawn with another palette of their sheet
	// (RemapPal), decoded on first use; sheets are the sprite files they are
	// decoded from, read on first use. Both are emptied with the sprites.
	remapped map[remapKey]*Texture
	sheets   map[int]*bytes.Reader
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
		win: win, sprites: map[matchview.Key]*Texture{}, bodies: map[*model3d.Model]*bodyModel{}, matchView: matchview.New(),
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

// faceSprite is a fighter's lifebar portrait.
type faceSprite struct {
	tex  *Texture
	axis [2]int
	// scl is the ratio of its character's localcoord (view.Face.Scl).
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
		remap := r.palettes.FaceRemap(f, i)
		r.faceRemap[i] = remap
		face, err := lifebarhud.LoadFace(f, i, remap)
		if err != nil {
			continue
		}
		r.faces[i] = faceSprite{tex: NewTexture(face.Pixels, face.Size[0], face.Size[1]), axis: face.Axis, scl: face.Scl}
	}
}

// openSprites reads the sprite file name of fsys, to hand to the sff reader.
func openSprites(fsys fs.FS, name string) (*bytes.Reader, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(data), nil
}

func (r *Renderer) drawHUD(f *game.Flow) {
	switch {
	case f.BarsHidden():
	case f.Lifebar == nil:
		r.drawBuiltInBars(f)
	default:
		// The lifebar's layers were painted among the match's ops
		// (prepareLifebar and the OpLifebar markers).
		if game.HasCalls(f.Lifebar.Lifebar) {
			return // the lifebar draws its own calls
		}
	}
	r.drawBanner(f.Match)
}

// prepareLifebar composes the flow's lifebar for the frame when one is shown,
// its sprites uploaded on first use; paintMatch paints its layers where the
// match's list marks them.
func (r *Renderer) prepareLifebar(f *game.Flow) {
	if f.Lifebar == nil || f.BarsHidden() {
		return
	}
	if r.lifebar == nil || r.lifebar.hud != f.Lifebar {
		if r.lifebar != nil {
			r.lifebar.delete()
		}
		r.lifebar = newLifebarHUD(f.Lifebar, f.FS)
	}
	r.refreshFaces(f)
	r.lifebar.build(f, &r.faces)
}

// refreshFaces draws a portrait again when its fighter's last remap of the
// palette changed (Ikemen GO's face step, fightscreen.go:1924-1927).
func (r *Renderer) refreshFaces(f *game.Flow) {
	for i := range r.faces {
		if r.faces[i].tex == nil {
			continue
		}
		remap := r.palettes.FaceRemap(f, i)
		if remap == r.faceRemap[i] {
			continue
		}
		r.faceRemap[i] = remap
		face, err := lifebarhud.LoadFace(f, i, remap)
		if err != nil {
			continue
		}
		r.faces[i].tex.Delete()
		r.faces[i].tex = NewTexture(face.Pixels, face.Size[0], face.Size[1])
	}
}

// drawBuiltInBars is the HUD used when no lifebar is installed.
func (r *Renderer) drawBuiltInBars(f *game.Flow) {
	w := r.win
	m := f.Match
	for i := 0; i < 2; i++ {
		slot := m.Shown(i)
		fs := m.FighterState(slot)
		frac := float32(view.LifeFraction(fs.Health, m.LifeMaxOf(slot)))
		pow := float32(view.PowerLevel{Value: float64(fs.Power), Max: float64(m.PowerMaxOf(slot))}.Fraction())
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
	w.Text(VW/2-12, 10, 2, white, lifebarhud.TimerText(f.Setup().TimeLimitSeconds, f.Match.State.RoundTimer))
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
