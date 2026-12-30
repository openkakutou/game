// Package gfx is the native renderer: a raw go-gl (OpenGL 3.3 core) + SDL2
// window that draws colored quads, textured sprites and bitmap text through
// a sprite program and skinned 3D character meshes through a mesh program
// (decision 044). It draws what the game package describes and holds no
// game rules. See the project's "Native rendering performance constraints":
// the batch buffer (batch.go) is reused every frame (no per-frame
// allocation), and consecutive quads of one texture and blend go out in a
// single draw call.
package gfx

import (
	"fmt"
	"github.com/openkakutou/game/native/internal/pixfont"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"unsafe"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/gfx/gl"
	"github.com/openkakutou/game/native/internal/touch"
	"github.com/veandco/go-sdl2/sdl"
)

// Virtual screen size every screen is laid out in; scaled to the window.
const (
	VW = game.ViewW
	VH = game.ViewH
)

// Color is an RGBA color with 0..1 components.
type Color struct{ R, G, B, A float32 }

// Rgb builds an opaque color from 0..255 components.
func Rgb(r, g, b uint8) Color { return Color{float32(r) / 255, float32(g) / 255, float32(b) / 255, 1} }

// Texture is an uploaded sprite image, or a glyph atlas page.
type Texture struct {
	id   uint32
	W, H int
	// glyphs marks a glyph atlas page: one channel, the glyphs' coverage.
	glyphs bool
	// premultiplied marks a picture whose colours are multiplied by their alpha (a 3D body's).
	premultiplied bool
}

// Window owns the SDL window and its OpenGL context.
type Window struct {
	win  *sdl.Window
	ctx  sdl.GLContext
	W, H int32
	// view is the letterboxed VWxVH viewport in window pixels (x, y, w, h).
	view [4]int32
	// verts are the queued vertices (floatsPerVertex each) of state.
	verts []float32
	state batchState
	// blend is the blend the context is set to.
	blend Blend
	gl    pipeline
	// body is what the pictures of the 3D bodies are drawn with.
	body bodyProgram
	// stage is the program of a 3D stage's model.
	stage stageProgram
	// shiftY is the vertical offset BeginShift applies, which Clip follows.
	shiftY float32
	// round is RoundRect's reused triangle buffer.
	round       []float32
	touchShapes []touch.Shape // the touch layout's controls, reused every frame
}

// minDepthBits is the depth buffer a 3D stage needs; the context asks for more.
const minDepthBits = 16

// NewWindow opens a window with an OpenGL context of the build's dialect, 3.3
// core or ES 3.0 (Xvfb provides a display when headless); ApplyVideo sets
// vsync and fullscreen.
func NewWindow(title string, w, h int32) (*Window, error) {
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		return nil, fmt.Errorf("initializing SDL: %w", err)
	}
	gl.ConfigureContext()
	win, err := sdl.CreateWindow(title, sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED, w, h,
		sdl.WINDOW_OPENGL|sdl.WINDOW_RESIZABLE)
	if err != nil {
		sdl.Quit()
		return nil, fmt.Errorf("creating window: %w", err)
	}
	ctx, err := win.GLCreateContext()
	if err != nil {
		win.Destroy()
		sdl.Quit()
		return nil, fmt.Errorf("this game needs %s, which this machine's graphics driver does not provide: %w", gl.Dialect, err)
	}
	fail := func(err error) (*Window, error) {
		sdl.GLDeleteContext(ctx)
		win.Destroy()
		sdl.Quit()
		return nil, err
	}
	if err := gl.Init(); err != nil {
		return fail(fmt.Errorf("loading %s: %w", gl.Dialect, err))
	}
	p, err := newPipeline()
	if err != nil {
		return fail(fmt.Errorf("preparing %s: %w", gl.Dialect, err))
	}
	body, err := newBodyProgram()
	if err != nil {
		return fail(fmt.Errorf("preparing the 3D bodies on %s: %w", gl.Dialect, err))
	}
	stage, err := newStageProgram()
	if err != nil {
		return fail(fmt.Errorf("preparing the 3D stages on %s: %w", gl.Dialect, err))
	}
	bits, err := sdl.GLGetAttribute(sdl.GL_DEPTH_SIZE)
	if err != nil {
		return fail(fmt.Errorf("reading the depth buffer size: %w", err))
	}
	if bits < minDepthBits {
		return fail(fmt.Errorf("the window has a %d-bit depth buffer, %d are needed to draw 3D stages", bits, minDepthBits))
	}
	gl.UseProgram(p.program)
	gl.Enable(gl.BLEND)
	applyBlend(BlendNormal)
	gl.ActiveTexture(gl.TEXTURE0)
	open = &Window{win: win, ctx: ctx, W: w, H: h, gl: p, body: body, stage: stage, verts: make([]float32, 0, floatsPerVertex*6*4096)}
	return open, nil
}

// ApplyVideo applies the video settings: fullscreen (the desktop's own
// resolution), vsync, and, when windowed, the window size.
func (w *Window) ApplyVideo(fullscreen, vsync bool, width, height int32) error {
	var flags uint32
	if fullscreen {
		flags = sdl.WINDOW_FULLSCREEN_DESKTOP
	}
	// Only what differs is applied: a needless change re-maps the window.
	if w.win.GetFlags()&sdl.WINDOW_FULLSCREEN_DESKTOP != flags {
		if err := w.win.SetFullscreen(flags); err != nil {
			return fmt.Errorf("changing fullscreen: %w", err)
		}
	}
	if curW, curH := w.win.GetSize(); !fullscreen && (curW != width || curH != height) {
		w.win.SetSize(width, height)
	}
	interval := 0
	if vsync {
		interval = 1
	}
	if err := sdl.GLSetSwapInterval(interval); err != nil {
		return fmt.Errorf("changing vsync: %w", err)
	}
	return nil
}

// Close releases the window and SDL.
func (w *Window) Close() {
	open = nil
	sdl.GLDeleteContext(w.ctx)
	w.win.Destroy()
	sdl.Quit()
}

// Renderer returns the OpenGL renderer and version strings (useful to log).
func (w *Window) Renderer() string {
	return gl.GoStr(gl.GetString(gl.RENDERER)) + ", " + gl.VersionPrefix + gl.GoStr(gl.GetString(gl.VERSION))
}

// BeginFrame clears the screen and sets a VWxVH virtual coordinate space,
// letterboxed to keep the 4:3 aspect ratio.
func (w *Window) BeginFrame() {
	dw, dh := w.win.GLGetDrawableSize()
	w.W, w.H = dw, dh
	vw, vh := dw, dw*VH/VW
	if vh > dh {
		vh, vw = dh, dh*VW/VH
	}
	gl.Viewport(0, 0, dw, dh)
	gl.ClearColor(0, 0, 0, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	w.view = [4]int32{(dw - vw) / 2, (dh - vh) / 2, vw, vh}
	w.verts = w.verts[:0]
	w.useVirtualSpace()
}

// useVirtualSpace draws in the letterboxed VWxVH space.
func (w *Window) useVirtualSpace() {
	gl.Viewport(w.view[0], w.view[1], w.view[2], w.view[3])
	w.gl.setOrtho(VW, VH)
}

// BeginPixels switches to window pixels over the whole window, for screens
// laid out for any aspect ratio, and returns its size; EndPixels goes back
// to the virtual space. Queued geometry is flushed at each switch.
func (w *Window) BeginPixels() (width, height int) {
	w.Flush()
	gl.Viewport(0, 0, w.W, w.H)
	w.gl.setOrtho(float64(w.W), float64(w.H))
	return int(w.W), int(w.H)
}

// EndPixels leaves the window pixel space.
func (w *Window) EndPixels() {
	w.Flush()
	w.useVirtualSpace()
}

// EndFrame flushes pending geometry and presents the frame.
func (w *Window) EndFrame() {
	w.Flush()
	w.win.GLSwap()
}

// DiscardPixels makes the next frames go through the whole drawing but fill no pixel, which is most of the time a
// software renderer takes, or ends that.
func (w *Window) DiscardPixels(on bool) {
	if on {
		gl.Enable(gl.RASTERIZER_DISCARD)
		return
	}
	gl.Disable(gl.RASTERIZER_DISCARD)
}

// Finish waits until the GPU has drawn everything issued, so that a frame's
// time counts its GPU work.
func (w *Window) Finish() {
	gl.Finish()
}

// Rect queues a filled rectangle in virtual coordinates.
func (w *Window) Rect(x, y, wd, ht float32, c Color) {
	w.RectQuad(box(x, y, x+wd, y+ht), c)
}

// RectQuad queues a filled quad of four corners, as Rect's order.
func (w *Window) RectQuad(corners [4][2]float32, c Color) {
	w.use(batchState{shade: shadeColor})
	w.quad(corners, 0, 0, 0, 0, c)
}

// Text queues s at (x, y) in virtual coordinates; scale is the pixel size of one font pixel.
func (w *Window) Text(x, y, scale float32, c Color, s string) {
	cx := x
	for _, r := range s {
		if rows, ok := pixfont.Rows(r); ok {
			for ry, bits := range rows {
				for col := 0; col < 5; col++ {
					if bits&(1<<(4-col)) != 0 {
						w.Rect(cx+float32(col)*scale, y+float32(ry)*scale, scale, scale, c)
					}
				}
			}
		}
		cx += GlyphWidth * scale
	}
}

// TextCentered draws s horizontally centered on the virtual screen.
func (w *Window) TextCentered(y, scale float32, c Color, s string) {
	w.Text((VW-float32(TextWidth(s))*scale)/2, y, scale, c, s)
}

// NewTexture uploads RGBA pixels as a nearest-filtered texture.
func NewTexture(px []color.RGBA, width, height int) *Texture {
	var id uint32
	gl.GenTextures(1, &id)
	gl.BindTexture(gl.TEXTURE_2D, id)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, int32(width), int32(height), 0, gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&px[0]))
	return &Texture{id: id, W: width, H: height}
}

// smooth makes the texture linearly filtered, as screenpack images are
// scaled to any size.
func (t *Texture) smooth() {
	gl.BindTexture(gl.TEXTURE_2D, t.id)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
}

// open is the window the textures draw into (a process opens one): Delete
// draws its pending quads first when they use the texture.
var open *Window

// Delete frees the texture, after drawing the queued quads that use it.
func (t *Texture) Delete() {
	if open != nil && open.state.tex == t {
		open.Flush()
	}
	gl.DeleteTextures(1, &t.id)
}

// Sprite draws tex with its top-left at (x, y), optionally mirrored.
func (w *Window) Sprite(t *Texture, x, y float32, mirror game.Mirror) {
	w.SpriteSized(t, x, y, float32(t.W), float32(t.H), mirror)
}

// SpriteSized draws t with its top-left at x,y stretched to wd x ht.
func (w *Window) SpriteSized(t *Texture, x, y, wd, ht float32, mirror game.Mirror) {
	w.SpriteBlended(t, x, y, wd, ht, mirror, BlendNormal, 1)
}

// sprite queues t over corners (top-left first, clockwise), mirrored as
// mirror says, with s's shade and blend.
func (w *Window) sprite(t *Texture, corners [4][2]float32, mirror game.Mirror, sh shade, blend Blend, c Color) {
	w.spriteIn(batchState{tex: t, shade: sh, blend: blend}, corners, mirror, c)
}

// spriteIn is sprite in the batch state s.
func (w *Window) spriteIn(s batchState, corners [4][2]float32, mirror game.Mirror, c Color) {
	w.use(s)
	u0, u1 := float32(0), float32(1)
	if mirror.H {
		u0, u1 = 1, 0
	}
	v0, v1 := float32(0), float32(1)
	if mirror.V {
		v0, v1 = 1, 0
	}
	w.quad(corners, u0, v0, u1, v1, c)
}

// Blend is how a sprite mixes with what is behind it.
type Blend = game.Blend

const (
	BlendNormal = game.BlendNormal
	BlendAdd    = game.BlendAdd
	BlendSub    = game.BlendSub
	BlendDarken = game.BlendDarken
)

// SpriteBlended is SpriteSized drawn with blend, its colours weighted by
// alpha (0..1).
func (w *Window) SpriteBlended(t *Texture, x, y, wd, ht float32, mirror game.Mirror, blend Blend, alpha float32) {
	w.sprite(t, box(x, y, x+wd, y+ht), mirror, shadeTexture, blend, Color{1, 1, 1, alpha})
}

// SpriteQuad is SpriteBlended over any four corners: the texture's top left,
// top right, bottom right and bottom left, in virtual coordinates. The
// texture is interpolated affinely between them.
func (w *Window) SpriteQuad(t *Texture, corners [4][2]float32, blend Blend, alpha float32) {
	w.sprite(t, corners, game.Mirror{}, shadeTexture, blend, Color{1, 1, 1, alpha})
}

// SpriteColored draws t stretched to wd x ht at x, y, its colors multiplied by
// c and its opacity c.A.
func (w *Window) SpriteColored(t *Texture, x, y, wd, ht float32, c Color) {
	w.SpriteColoredQuad(t, box(x, y, x+wd, y+ht), c)
}

// SpriteColoredQuad is SpriteColored over any four corners, as SpriteQuad's.
func (w *Window) SpriteColoredQuad(t *Texture, corners [4][2]float32, c Color) {
	w.sprite(t, corners, game.Mirror{}, shadeTexture, BlendNormal, c)
}

// RectBlended is Rect mixed with what is behind it as blend says.
func (w *Window) RectBlended(x, y, wd, ht float32, c Color, blend Blend) {
	w.use(batchState{shade: shadeColor, blend: blend})
	w.quad(box(x, y, x+wd, y+ht), 0, 0, 0, 0, c)
}

// SpriteAdd is Sprite drawn additively: the sprite's colours are added to
// what is behind it, as an .air frame's A blend asks.
func (w *Window) SpriteAdd(t *Texture, x, y float32, mirror game.Mirror) {
	w.SpriteBlended(t, x, y, float32(t.W), float32(t.H), mirror, BlendAdd, 1)
}

// TexturedQuad queues the u0, v0 to u1, v1 part of t over x0, y0 to x1, y1,
// tinted by c, each axis wrapping when repeat says so; a glyph atlas page
// colours c through its single channel.
func (w *Window) TexturedQuad(t *Texture, repeat [2]bool, x0, y0, x1, y1, u0, v0, u1, v1 float32, c Color) {
	sh := shadeTexture
	if t.glyphs {
		sh = shadeGlyph
	}
	w.use(batchState{tex: t, shade: sh, repeat: repeat})
	w.quad(box(x0, y0, x1, y1), u0, v0, u1, v1, c)
}

// Clip limits drawing to the virtual rectangle x, y, wd, ht until NoClip.
func (w *Window) Clip(x, y, wd, ht float32) {
	w.Flush()
	y += w.shiftY
	sx := float32(w.view[2]) / VW
	sy := float32(w.view[3]) / VH
	px := w.view[0] + wholePixels(x*sx)
	py := w.view[1] + w.view[3] - wholePixels((y+ht)*sy)
	gl.Enable(gl.SCISSOR_TEST)
	gl.Scissor(px, py, wholePixels(max(wd, 0)*sx), wholePixels(max(ht, 0)*sy))
}

// wholePixels is n cut to a whole number, as Ikemen GO cuts its rectangles. A number the rounding of the view's units
// left beside a whole one is that one: 95.33 of the view, a pixel of the window, times 3.
func wholePixels(n float32) int32 {
	// The errors measured stay under 0.0003 pixels, for windows up to 3840 wide.
	const rounding = 1.0 / 512
	nearest := math.Round(float64(n))
	if math.Abs(float64(n)-nearest) < rounding {
		return int32(nearest)
	}
	return int32(n)
}

// NoClip lifts Clip.
func (w *Window) NoClip() {
	w.Flush()
	gl.Disable(gl.SCISSOR_TEST)
}

// SavePNG writes the current framebuffer to path (used for verification).
func (w *Window) SavePNG(path string) error {
	w.Flush()
	pix := make([]byte, int(w.W)*int(w.H)*4)
	gl.PixelStorei(gl.PACK_ALIGNMENT, 1)
	gl.ReadPixels(0, 0, w.W, w.H, gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&pix[0]))
	img := image.NewRGBA(image.Rect(0, 0, int(w.W), int(w.H)))
	stride := int(w.W) * 4
	for y := 0; y < int(w.H); y++ {
		copy(img.Pix[y*stride:(y+1)*stride], pix[(int(w.H)-1-y)*stride:(int(w.H)-y)*stride])
	}
	return writePNG(path, img)
}

// writePNG writes img to path, which must end in .png; any other path is
// refused before the file is touched.
func writePNG(path string, img image.Image) error {
	if !strings.HasSuffix(path, ".png") {
		return fmt.Errorf("capture path must end in .png")
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// BeginShift moves everything drawn until EndShift down by dy virtual
// pixels, clips included.
func (w *Window) BeginShift(dy float32) {
	w.shiftY = dy
}

// EndShift ends BeginShift.
func (w *Window) EndShift() {
	w.shiftY = 0
}
