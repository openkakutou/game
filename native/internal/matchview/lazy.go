package matchview

import (
	"bytes"
	"image/color"
	"io/fs"
	"time"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/spritepx"
	"github.com/openkakutou/sff"
	"github.com/openkakutou/stage"
)

// UploadRemap receives a sprite of a fighter's sheet drawn in another palette
// of that sheet (a RemapPal), once, decoded.
type UploadRemap func(k Key, remap game.Remap, pixels []color.RGBA, width, height int)

type remapKey struct {
	sprite Key
	remap  game.Remap
}

// lazyLoad is what a view that decodes a fighter's or a common sprite when the
// match first draws it needs, where Load decodes every one up front.
type lazyLoad struct {
	flow        *game.Flow
	upload      Upload
	uploadRemap UploadRemap
	sheets      [match.MaxPlayers]*fighterSheet
	palettes    [match.MaxPlayers]*game.SheetPalettes
	opened      [match.MaxPlayers]bool
	// effects are the effects' sheets opened, by sheet; nil for one that cannot be.
	effects map[int]*effectsSheet
	// missing are the sprites that could not be decoded, tried once.
	missing map[Key]struct{}
	// decodesAtOnce is for a host that waits for a stage sprite's pixels, where another queues them.
	decodesAtOnce bool
	// stageFile and stageAxes are the stage's sprite sheet and the axis of each
	// of its sprites, when its pixels are decoded where they are first drawn.
	stageFile *bytes.Reader
	// stageData are the sheet's bytes, for a decoder elsewhere (StageSheet).
	stageData []byte
	stageAxes map[stage.SpriteRef][2]int
	// stageSizes are the sizes of the stage's sprites from the sheet's headers,
	// which the layers are composed with before the pixels are decoded.
	stageSizes map[stage.SpriteRef][2]int
	// stageQueue are the stage sprites a frame drew whose pixels wait to be
	// decoded (DecodeStage), in the order they were first drawn.
	stageQueue []Key
	// remaps says for each remapped sprite asked for whether its palette could
	// be had.
	remaps map[remapKey]bool
}

// LoadLazy is Load for a host that has no use for a fighter's sprite until the
// match draws it, and so pays the decoding then: the stage's sprites, which
// its layers are placed from, are decoded now; a fighter's and the common
// fightfx ones the first time an op names them, and a palette remap the first
// time an op asks for it, each handed to upload or uploadRemap then. The 3D
// model of a stage is not read: the stage is drawn from its 2D layers, or its
// flat backdrop.
func (v *View) LoadLazy(f *game.Flow, upload Upload, uploadRemap UploadRemap) {
	clear(v.sizes)
	v.loadedFor = f.Match
	v.model = nil
	v.layers = game.NewStageLayers(f.Stage)
	v.stageScale = game.StageScale(f.Stage, ViewWidth)
	v.shift = game.StageGroundShift(f.Stage, v.stageScale, ViewHeight)
	v.lazy = newLazyLoad(f, upload, uploadRemap)
	v.lazy.openStage(v, f)
}

// newLazyLoad is the loader of what a view did not decode up front; it decodes
// the remaps too when it has somewhere to hand them (uploadRemap), else the
// painter does.
func newLazyLoad(f *game.Flow, upload Upload, uploadRemap UploadRemap) *lazyLoad {
	return &lazyLoad{flow: f, upload: upload, uploadRemap: uploadRemap, effects: map[int]*effectsSheet{}, missing: map[Key]struct{}{}, remaps: map[remapKey]bool{}}
}

// size is the size of the sprite k: the one loaded, or, for a lazy view, the
// one decoded now.
func (v *View) size(k Key) (Size, bool) {
	size, found := v.sizes[k]
	if found || v.lazy == nil {
		return size, found
	}
	if !v.lazy.fetch(v, k) {
		return Size{}, false
	}
	return v.sizes[k], true
}

// fighterSheet is the sheet of a fighter, opened the first time it is asked for.
func (l *lazyLoad) fighterSheet(sheet int) *fighterSheet {
	if sheet < 0 || sheet >= match.MaxPlayers {
		return nil
	}
	if !l.opened[sheet] {
		l.sheets[sheet] = openFighterSheet(l.flow, sheet)
		l.opened[sheet] = true
	}
	return l.sheets[sheet]
}

// effectsSheet is a sheet of effects, opened the first time it is asked for.
func (l *lazyLoad) effectsSheet(sheet int) *effectsSheet {
	opened, tried := l.effects[sheet]
	if !tried {
		opened = openEffectsSheet(l.flow, sheet)
		l.effects[sheet] = opened
	}
	return opened
}

// paletteOf is the palette of its sheet the fighter sprite k is drawn with
// under remaps, the zero Remap for its usual one. The sheet's palettes are read
// once, a list's table once.
func (v *View) paletteOf(k Key, remaps evaluator.PalRemaps) game.Remap {
	if v.lazy == nil || k.Sheet < 0 {
		return game.Remap{}
	}
	palettes := v.lazy.palettesOf(k.Sheet)
	if palettes == nil {
		return game.Remap{}
	}
	return palettes.Drawn(remaps, k.Group, k.Image)
}

// palettesOf is the palettes of the sheet of a fighter, read when first asked.
func (l *lazyLoad) palettesOf(sheet int) *game.SheetPalettes {
	if sheet < 0 || sheet >= match.MaxPlayers {
		return nil
	}
	if l.palettes[sheet] == nil {
		opened := l.fighterSheet(sheet)
		if opened == nil {
			return nil
		}
		l.palettes[sheet] = opened.fighter.SheetPalettes(opened.file)
	}
	return l.palettes[sheet]
}

// openStage tells the stage's layers the size of every sprite of its sheet,
// from the sheet's headers, and keeps the sheet to decode the pixels of a sprite
// the first time a layer draws it: a stage's sheet holds many sprites that no
// frame shows.
func (l *lazyLoad) openStage(v *View, f *game.Flow) {
	path := game.StageSpritePath(f.FS, f.StageDefPath, f.Stage)
	if path == "" {
		return
	}
	data, err := fs.ReadFile(f.FS, path)
	if err != nil {
		return
	}
	file := bytes.NewReader(data)
	groups, err := sff.Load(file)
	if err != nil {
		return
	}
	l.stageFile = file
	l.stageData = data
	l.stageAxes = map[stage.SpriteRef][2]int{}
	l.stageSizes = map[stage.SpriteRef][2]int{}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			ref := stage.SpriteRef{Group: sp.Group, Image: sp.Image}
			l.stageAxes[ref] = [2]int{sp.AxisX, sp.AxisY}
			l.stageSizes[ref] = [2]int{sp.Width, sp.Height}
			v.layers.AddSprite(ref, sp.Width, sp.Height, sp.AxisX, sp.AxisY)
		}
	}
}

// loadStageSprite takes the stage's sprite k into the view with the size its
// header gives, and queues its pixels for DecodeStage; false when the sheet has
// no such sprite.
func (l *lazyLoad) loadStageSprite(v *View, k Key) bool {
	if l.stageFile == nil {
		return false
	}
	ref := stage.SpriteRef{Group: k.Group, Image: k.Image}
	size, found := l.stageSizes[ref]
	if !found || size[0] == 0 || size[1] == 0 {
		return false
	}
	if l.decodesAtOnce && !l.decodeStageSprite(k) {
		return false
	}
	axis := l.stageAxes[ref]
	v.sizes[k] = Size{W: size[0], H: size[1], HeaderW: size[0], AxisX: axis[0], AxisY: axis[1], HasAxis: true}
	if !l.decodesAtOnce {
		l.stageQueue = append(l.stageQueue, k)
	}
	return true
}

// StagePending is the number of stage sprites a frame drew whose pixels are
// not decoded yet.
func (v *View) StagePending() int {
	if v.lazy == nil {
		return 0
	}
	return len(v.lazy.stageQueue)
}

// TakeStageJobs hands over the queued stage sprites, whose pixels are then
// decoded elsewhere (the web's worker, from StageSheet): the view does not
// queue them again, as a sprite it has the size of is not fetched twice.
func (v *View) TakeStageJobs() []Key {
	l := v.lazy
	if l == nil {
		return nil
	}
	jobs := l.stageQueue
	l.stageQueue = nil
	return jobs
}

// RequeueStage puts back jobs that were not decoded elsewhere, for DecodeStage.
func (v *View) RequeueStage(jobs []Key) {
	if v.lazy != nil {
		v.lazy.stageQueue = append(v.lazy.stageQueue, jobs...)
	}
}

// StageSheet is the bytes of the stage's sprite sheet, nil when it has none.
func (v *View) StageSheet() []byte {
	if v.lazy == nil {
		return nil
	}
	return v.lazy.stageData
}

// DecodeStage decodes the pixels of the queued stage sprites, in the order they
// were first drawn, handing each to the view's upload, until budget has gone: at
// least one sprite a call, so a call always makes progress. It returns how many
// are left. A sprite whose pixels cannot be decoded is left out: its ops draw
// nothing.
func (v *View) DecodeStage(budget time.Duration) int {
	l := v.lazy
	if l == nil {
		return 0
	}
	start := time.Now()
	done := 0
	for done < len(l.stageQueue) {
		l.decodeStageSprite(l.stageQueue[done])
		done++
		if time.Since(start) >= budget {
			break
		}
	}
	l.stageQueue = l.stageQueue[done:]
	return len(l.stageQueue)
}

// decodeStageSprite decodes the stage's sprite k, with palette index 0
// transparent or, for the sheet of the layers drawn with mask -1, opaque; false
// when it cannot be.
func (l *lazyLoad) decodeStageSprite(k Key) bool {
	var px []color.RGBA
	var wd, ht int
	var err error
	if k.Sheet == SheetStage {
		px, wd, ht, err = spritepx.Plain(l.stageFile, k.Group, k.Image)
	} else {
		px, wd, ht, err = spritepx.Unmasked(l.stageFile, k.Group, k.Image)
	}
	if err != nil || wd == 0 || ht == 0 {
		return false
	}
	l.upload(k, px, wd, ht)
	return true
}

// fetch decodes the sprite k into the view; false when it cannot be.
func (l *lazyLoad) fetch(v *View, k Key) bool {
	if _, tried := l.missing[k]; tried {
		return false
	}
	loaded := false
	switch {
	case k.Sheet == SheetStage || k.Sheet == SheetStageOpaque:
		loaded = l.loadStageSprite(v, k)
	case k.Sheet == SheetCommon || k.Sheet == SheetGoFx:
		sheet := l.effectsSheet(k.Sheet)
		loaded = sheet != nil && sheet.load(v, k, l.upload)
	default:
		sheet := l.fighterSheet(k.Sheet)
		loaded = sheet != nil && sheet.load(v, k, l.upload)
	}
	if !loaded {
		l.missing[k] = struct{}{}
	}
	return loaded
}

// usableRemap is remap, decoded for sprite k if a lazy view has not yet; it is
// none when the sheet has no such palette or one that changes the sprite's size,
// so the sprite is drawn in its own palette, as the native renderer does. A view
// that is not lazy leaves the decoding to its painter.
func (v *View) usableRemap(k Key, remap game.Remap) game.Remap {
	if !remap.On || v.lazy == nil || v.lazy.uploadRemap == nil {
		return remap
	}
	l := v.lazy
	rk := remapKey{k, remap}
	usable, known := l.remaps[rk]
	if !known {
		usable = l.decodeRemap(v, k, remap)
		l.remaps[rk] = usable
	}
	if !usable {
		return game.Remap{}
	}
	return remap
}

func (l *lazyLoad) decodeRemap(v *View, k Key, remap game.Remap) bool {
	base, found := v.sizes[k]
	sheet := l.fighterSheet(k.Sheet)
	if !found || sheet == nil {
		return false
	}
	px, wd, ht, err := sheet.fighter.ResolveSpriteRemapped(sheet.file, k.Group, k.Image, remap)
	if err != nil || wd != base.W || ht != base.H {
		return false
	}
	l.uploadRemap(k, remap, px, wd, ht)
	return true
}
