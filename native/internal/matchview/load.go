package matchview

import (
	"bytes"
	"image/color"
	"io/fs"
	"log"
	"path"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/model3d"
	"github.com/openkakutou/sff"
	"github.com/openkakutou/stage"
)

// The sheets that are not a fighter's. A fighter's sheet is the index
// game.Match.SheetOf gives (2*member+side), which the sprites of its own
// sprite file and palette are decoded for; a (group, image) pair is only
// unique within one sheet.
const (
	// SheetStage is the stage's own sprite sheet, with palette index 0
	// transparent.
	SheetStage = -1
	// SheetCommon is the common fightfx sheet (hit sparks, guard sparks), in
	// its own palette.
	SheetCommon = -3
	// SheetStageOpaque is the stage's sprite sheet decoded opaque, for the
	// layers drawn with mask -1.
	SheetStageOpaque = -4
	// SheetGoFx is the sheet of the effects of the prefix GO (game.GoFx), in its
	// own palette.
	SheetGoFx = -5
)

// Key names a sprite: its sheet, then its group and image in that sheet.
type Key struct{ Sheet, Group, Image int }

// Size is what the view knows of a loaded sprite: its pixels' width and
// height, the width its sheet's header gives and the axis (the point its
// frame offset and its turn are taken from), which HasAxis says the sheet
// gave.
type Size struct {
	W, H         int
	HeaderW      int
	AxisX, AxisY int
	HasAxis      bool
}

// byHeader is the size to place it with, mirrored in its sheet header's width as a fighter is, and byWidth the one mirrored
// in its pixels' width.
func (s Size) byHeader() game.SpriteSize {
	return game.SpriteSize{W: s.W, H: s.H, MirrorW: s.HeaderW, AxisX: s.AxisX, AxisY: s.AxisY}
}

func (s Size) byWidth() game.SpriteSize {
	return game.SpriteSize{W: s.W, H: s.H, MirrorW: s.W, AxisX: s.AxisX, AxisY: s.AxisY}
}

// Upload receives a sprite of the match once, decoded, to keep as a texture.
type Upload func(k Key, pixels []color.RGBA, width, height int)

// Load reads every sprite the animations of the match's fighters name once, so the
// match loop seldom decodes: it hands each to upload and keeps its size and axis. It also reads
// the stage's 3D model, when it has one, and starts the stage's layers.
func (v *View) Load(f *game.Flow, upload Upload) {
	clear(v.sizes)
	v.loadedFor = f.Match
	v.layers = game.NewStageLayers(f.Stage)
	v.stageScale = game.StageScale(f.Stage, ViewWidth)
	v.shift = game.StageGroundShift(f.Stage, v.stageScale, ViewHeight)
	v.loadStageSprites(f, upload)
	v.loadStageModel(f)
	v.loadEffectsSprites(f, SheetCommon, upload)
	v.loadEffectsSprites(f, SheetGoFx, upload)
	v.loadFighterSprites(f, upload)
	// A sprite no animation of the fighter names (the frame of a thrower's
	// animation its own sheet has too) is decoded when it is first drawn.
	v.lazy = newLazyLoad(f, upload, nil)
}

// openSprites reads the sprite file name of fsys, to hand to the sff reader.
func openSprites(fsys fs.FS, name string) (*bytes.Reader, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(data), nil
}

// fighterSheet is what reading a fighter's sprites needs: its sprite file and
// the index of its sprites' sizes and axes, built once per fighter.
type fighterSheet struct {
	fighter  *game.Fighter
	file     *bytes.Reader
	resolver *air.SpriteResolver
}

// openFighterSheet opens the sprite file of the fighter of sheet, nil when it
// has none or it cannot be read.
func openFighterSheet(f *game.Flow, sheet int) *fighterSheet {
	fighter := f.Match.Member(sheet)
	if fighter == nil {
		return nil
	}
	file, err := openSprites(f.FS, fighter.SffPath)
	if err != nil {
		return nil
	}
	return &fighterSheet{fighter: fighter, file: file, resolver: air.NewSpriteResolver(fighter.Char.Sprites)}
}

// load decodes the sprite fr shows into key k, with the axis its sheet's header
// gives, and records its size; false when it cannot be decoded.
func (s *fighterSheet) load(v *View, k Key, upload Upload) bool {
	px, wd, ht, err := s.fighter.ResolveSprite(s.file, k.Group, k.Image)
	if err != nil || wd == 0 || ht == 0 {
		return false
	}
	upload(k, px, wd, ht)
	size := Size{W: wd, H: ht}
	meta, err := s.resolver.Resolve(air.Frame{Group: k.Group, Image: k.Image})
	if err == nil {
		size.HeaderW, size.AxisX, size.AxisY, size.HasAxis = meta.Width, meta.AxisX, meta.AxisY, true
	}
	v.sizes[k] = size
	return true
}

// loadFighterSprites uploads the sprites every fighter's animations
// reference, in the fighter's palette.
func (v *View) loadFighterSprites(f *game.Flow, upload Upload) {
	for sheet := range match.MaxPlayers {
		s := openFighterSheet(f, sheet)
		if s == nil {
			continue
		}
		for _, a := range s.fighter.Char.Animations {
			for _, fr := range a.Frames {
				k := Key{sheet, fr.Group, fr.Image}
				_, known := v.sizes[k]
				if fr.IsBlank() || known {
					continue
				}
				s.load(v, k, upload)
			}
		}
	}
}

// effectsSheet is a sheet of effects any fighter may show, SheetCommon or
// SheetGoFx: its file and the axes of its sprites.
type effectsSheet struct {
	file *bytes.Reader
	axes map[Key][2]int
}

// effectsOf are the animations of the effects of sheet and its sprite file; none
// when the match has no such effects.
func effectsOf(f *game.Flow, sheet int) (anims []air.Animation, sprites string) {
	if sheet == SheetGoFx {
		fx := f.Match.GoFx()
		if fx == nil {
			return nil, ""
		}
		return fx.Anims, fx.Sprites
	}
	return f.Match.CommonAnimations(), path.Join(game.CommonFolder(f.FS), "fightfx.sff")
}

// openEffectsSheet opens the effects of sheet, nil when the match has none or
// they cannot be read.
func openEffectsSheet(f *game.Flow, sheet int) *effectsSheet {
	anims, sprites := effectsOf(f, sheet)
	if len(anims) == 0 {
		return nil
	}
	file, err := openSprites(f.FS, sprites)
	if err != nil {
		return nil
	}
	groups, err := sff.Load(file)
	if err != nil {
		return nil
	}
	axes := map[Key][2]int{}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			axes[Key{sheet, sp.Group, sp.Image}] = [2]int{sp.AxisX, sp.AxisY}
		}
	}
	return &effectsSheet{file: file, axes: axes}
}

// load decodes the sprite k of the effects and records its size and axis; false
// when it cannot be decoded.
func (c *effectsSheet) load(v *View, k Key, upload Upload) bool {
	px, wd, ht, err := sff.ResolveSpritePixels(c.file, k.Group, k.Image, nil)
	if err != nil || wd == 0 || ht == 0 {
		return false
	}
	upload(k, px, wd, ht)
	axis, found := c.axes[k]
	v.sizes[k] = Size{W: wd, H: ht, HeaderW: wd, AxisX: axis[0], AxisY: axis[1], HasAxis: found}
	return true
}

// loadEffectsSprites uploads the sprites the effects of sheet show, with their
// axes.
func (v *View) loadEffectsSprites(f *game.Flow, sheet int, upload Upload) {
	c := openEffectsSheet(f, sheet)
	if c == nil {
		return
	}
	anims, _ := effectsOf(f, sheet)
	for _, a := range anims {
		for _, fr := range a.Frames {
			k := Key{sheet, fr.Group, fr.Image}
			_, known := v.sizes[k]
			if fr.IsBlank() || known {
				continue
			}
			c.load(v, k, upload)
		}
	}
}

// loadStageModel reads the stage's 3D model, when it has one. A model that
// cannot be read leaves the stage without it, logged: the match goes on over
// the flat backdrop.
func (v *View) loadStageModel(f *game.Flow) {
	v.model = nil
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
	v.model = parsed
	v.modelView = game.StageView3D(f.Stage)
}

// loadStageSprites uploads every sprite the stage's layers can show, from the
// stage's own sheet, and tells the layers its size and axis. A missing sheet or
// a sprite that cannot be read leaves its layer undrawn, as in Ikemen GO.
func (v *View) loadStageSprites(f *game.Flow, upload Upload) {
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
		sheet := SheetStage
		if !masked {
			sheet = SheetStageOpaque
		}
		k := Key{sheet, ref.Group, ref.Image}
		_, known := v.sizes[k]
		if ref.IsBlank() || known {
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
		upload(k, px, wd, ht)
		axis := axes[ref]
		v.sizes[k] = Size{W: wd, H: ht, HeaderW: wd, AxisX: axis[0], AxisY: axis[1], HasAxis: true}
		v.layers.AddSprite(ref, wd, ht, axis[0], axis[1])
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
