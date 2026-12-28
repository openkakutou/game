package gfx

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"unsafe"

	"github.com/openkakutou/game/native/internal/gfx/gl"
	"github.com/openkakutou/game/native/internal/ui"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// atlasSize is the side of a glyph atlas page, in pixels.
const atlasSize = 1024

type atlasKey struct {
	font ui.FontRef
	px   int
}

// glyphEntry is where a glyph sits in its atlas page, and where its bitmap
// goes relative to the pen on the baseline.
type glyphEntry struct {
	page           int
	u0, v0, u1, v1 float32
	dx, dy, w, h   float32
}

// atlasPage is one single-channel texture of an atlas (the glyphs'
// coverage) and its free room.
type atlasPage struct {
	tex    *Texture
	packer shelfPacker
}

func newAtlasPage() *atlasPage {
	var id uint32
	gl.GenTextures(1, &id)
	gl.BindTexture(gl.TEXTURE_2D, id)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.R8, atlasSize, atlasSize, 0, gl.RED, gl.UNSIGNED_BYTE, nil)
	return &atlasPage{tex: &Texture{id: id, W: atlasSize, H: atlasSize, glyphs: true}, packer: shelfPacker{size: atlasSize}}
}

// glyphAtlas holds the rasterized glyphs of one font at one pixel size, on as
// many alpha pages as they need: a glyph is rasterized the first time it is
// drawn, and every one gets a place.
type glyphAtlas struct {
	face   font.Face
	pages  []*atlasPage
	glyphs map[rune]glyphEntry
}

func newGlyphAtlas(face font.Face) *glyphAtlas {
	return &glyphAtlas{face: face, glyphs: map[rune]glyphEntry{}}
}

// add rasterizes r onto the first page with room, or a new page. A glyph
// larger than a whole page (a font size of thousands of pixels) is reported
// once on stderr and left out.
func (a *glyphAtlas) add(r rune) glyphEntry {
	dr, mask, maskp, _, ok := a.face.Glyph(fixed.Point26_6{}, r)
	alpha, isAlpha := mask.(*image.Alpha)
	w, h := dr.Dx(), dr.Dy()
	if !ok || !isAlpha || w == 0 || h == 0 {
		a.glyphs[r] = glyphEntry{}
		return glyphEntry{}
	}
	if w > atlasSize || h > atlasSize {
		fmt.Fprintf(os.Stderr, "openkakutou: the glyph %q is %dx%d px, larger than a %d px atlas page: not drawn\n", r, w, h, atlasSize)
		a.glyphs[r] = glyphEntry{}
		return glyphEntry{}
	}
	page, x, y := a.room(w, h)
	bitmap := make([]byte, w*h)
	for row := 0; row < h; row++ {
		from := (row+maskp.Y-alpha.Rect.Min.Y)*alpha.Stride + maskp.X - alpha.Rect.Min.X
		copy(bitmap[row*w:(row+1)*w], alpha.Pix[from:from+w])
	}
	gl.BindTexture(gl.TEXTURE_2D, a.pages[page].tex.id)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
	gl.TexSubImage2D(gl.TEXTURE_2D, 0, int32(x), int32(y), int32(w), int32(h), gl.RED, gl.UNSIGNED_BYTE, unsafe.Pointer(&bitmap[0]))
	e := glyphEntry{
		page: page,
		u0:   float32(x) / atlasSize, v0: float32(y) / atlasSize,
		u1: float32(x+w) / atlasSize, v1: float32(y+h) / atlasSize,
		dx: float32(dr.Min.X), dy: float32(dr.Min.Y), w: float32(w), h: float32(h),
	}
	a.glyphs[r] = e
	return e
}

// room reserves a w x h place (no larger than a page) and returns its page
// and corner, adding a page when none has room.
func (a *glyphAtlas) room(w, h int) (page, x, y int) {
	for i, p := range a.pages {
		if x, y, ok := p.packer.place(w, h); ok {
			return i, x, y
		}
	}
	p := newAtlasPage()
	a.pages = append(a.pages, p)
	x, y, _ = p.packer.place(w, h) // an empty page holds any glyph that passed the size check
	return len(a.pages) - 1, x, y
}

func (a *glyphAtlas) glyph(r rune) glyphEntry {
	if e, ok := a.glyphs[r]; ok {
		return e
	}
	return a.add(r)
}

// listPainter executes a ui.DrawList: image textures and glyph atlases are
// created the first time they are used and kept; the window batches
// consecutive quads of one texture into one draw call, in the list's order.
type listPainter struct {
	win       *Window
	pack      *ui.Pack
	portraits *portraitCache
	pictures  *pictureCache
	textures  map[ui.Asset]*Texture
	atlases   map[atlasKey]*glyphAtlas
}

func newListPainter(win *Window, pack *ui.Pack, portraits *portraitCache, pictures *pictureCache) *listPainter {
	return &listPainter{
		win: win, pack: pack, portraits: portraits, pictures: pictures,
		textures: map[ui.Asset]*Texture{},
		atlases:  map[atlasKey]*glyphAtlas{},
	}
}

// release deletes every texture and glyph atlas page the painter holds.
func (p *listPainter) release() {
	for _, tex := range p.textures {
		if tex != nil {
			tex.Delete()
		}
	}
	for _, atlas := range p.atlases {
		for _, page := range atlas.pages {
			page.tex.Delete()
		}
	}
	clear(p.textures)
	clear(p.atlases)
}

// draw paints the list over what is already queued.
func (p *listPainter) draw(list *ui.DrawList) {
	for i := range list.Ops {
		op := &list.Ops[i]
		switch op.Kind {
		case ui.OpRect:
			p.win.RoundRect(op.X, op.Y, op.W, op.H, op.Radius, Color(op.Color))
		case ui.OpImage:
			if tex := p.texture(op.Asset); tex != nil {
				repeat := [2]bool{op.U1 > 1, op.V1 > 1}
				p.quad(tex, repeat, op.X, op.Y, op.X+op.W, op.Y+op.H, op.U0, op.V0, op.U1, op.V1, op.Color)
			}
		case ui.OpPortrait:
			if tex := p.portraits.texture(op.Portrait); tex != nil {
				p.quad(tex, [2]bool{}, op.X, op.Y, op.X+op.W, op.Y+op.H, op.U0, op.V0, op.U1, op.V1, op.Color)
			}
		case ui.OpPicture:
			if tex := p.pictures.texture(op.Picture); tex != nil {
				p.quad(tex, [2]bool{}, op.X, op.Y, op.X+op.W, op.Y+op.H, op.U0, op.V0, op.U1, op.V1, op.Color)
			}
		case ui.OpText:
			p.text(list, op)
		}
	}
}

func (p *listPainter) text(list *ui.DrawList, op *ui.Op) {
	key := atlasKey{op.Font, op.Px}
	atlas := p.atlases[key]
	if atlas == nil {
		face := p.pack.Face(op.Font, op.Px)
		if face == nil {
			return
		}
		atlas = newGlyphAtlas(face)
		p.atlases[key] = atlas
	}
	baseline := float32(math.Round(float64(op.Y)))
	for _, g := range list.Glyphs[op.First : op.First+op.N] {
		e := atlas.glyph(g.R)
		if e.w == 0 {
			continue
		}
		x := float32(math.Round(float64(op.X+g.X))) + e.dx
		y := baseline + e.dy
		p.quad(atlas.pages[e.page].tex, [2]bool{}, x, y, x+e.w, y+e.h, e.u0, e.v0, e.u1, e.v1, op.Color)
	}
}

// quad queues a textured rectangle.
func (p *listPainter) quad(tex *Texture, repeat [2]bool, x0, y0, x1, y1, u0, v0, u1, v1 float32, c ui.Color) {
	p.win.TexturedQuad(tex, repeat, x0, y0, x1, y1, u0, v0, u1, v1, Color(c))
}

// texture returns an asset's texture, decoded and uploaded the first time.
// An asset that cannot be read is reported once and then skipped.
func (p *listPainter) texture(a ui.Asset) *Texture {
	if tex, seen := p.textures[a]; seen {
		return tex
	}
	tex, err := p.load(a)
	if err != nil {
		fmt.Fprintf(os.Stderr, "openkakutou: screenpack image %s: %v\n", a.Path, err)
	}
	p.textures[a] = tex
	return tex
}

func (p *listPainter) load(a ui.Asset) (*Texture, error) {
	file, err := p.pack.Open(a)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	straight := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(straight, straight.Bounds(), img, b.Min, draw.Src)
	px := make([]color.RGBA, b.Dx()*b.Dy())
	for i := range px {
		px[i] = color.RGBA{straight.Pix[4*i], straight.Pix[4*i+1], straight.Pix[4*i+2], straight.Pix[4*i+3]}
	}
	tex := NewTexture(px, b.Dx(), b.Dy())
	tex.smooth()
	return tex, nil
}
