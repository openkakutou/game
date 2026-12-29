package gfx

import (
	"errors"
	"fmt"
	"image"
	"math"
	"unsafe"

	"github.com/openkakutou/game/native/internal/gfx/gl"
	"github.com/openkakutou/game/native/internal/matchview"
	"github.com/openkakutou/game/native/internal/model3d"
)

// A 3D body is drawn on a picture of its own by a second shader program, apart from the 2D batch and before the match's
// picture starts; the batch then draws that picture as it draws a sprite (matchview.SheetBody). Depth testing is on only
// there.

// bodyDetail is how many pixels of a body's picture make one of the window along each side: the picture is read
// smoothly, which smooths the body's edges.
const bodyDetail = 2

// sharpBodies is how many bodies of a frame have bodyDetail: a long trail has many more, which would fill the memory.
const sharpBodies = 16

// maxIdlePicture is how many frames a picture that shows nothing is kept.
const maxIdlePicture = 60

// maxBodyPicture is the longest side of a body's picture, in pixels.
const maxBodyPicture = 2048

// bodyProgram is the linked program with its uniform locations, found once, and what every body's picture is drawn with.
type bodyProgram struct {
	program                                  uint32
	picture, bones, baseColor, grow, cartoon int32
	framebuffer, depth                       uint32
	depthW, depthH                           int
	white                                    *Texture
	// pictures are the pictures of the frame's bodies, by their place in matchview.List.Bodies: nil for one that is not
	// drawn.
	pictures []*Texture
	pool     []*pooledPicture
}

// pooledPicture is a picture kept from one frame to the next, idle for so many frames.
type pooledPicture struct {
	*Texture
	idle int
}

// newBodyProgram links the skinned mesh program and makes the buffers the pictures are drawn with.
func newBodyProgram() (bodyProgram, error) {
	vs, err := compileShader(gl.ShaderHeader+model3d.BodyVertexShader+"\x00", gl.VERTEX_SHADER)
	if err != nil {
		return bodyProgram{}, fmt.Errorf("body vertex shader: %w", err)
	}
	fs, err := compileShader(gl.ShaderHeader+model3d.BodyFragmentShader+"\x00", gl.FRAGMENT_SHADER)
	if err != nil {
		return bodyProgram{}, fmt.Errorf("body fragment shader: %w", err)
	}
	program := gl.CreateProgram()
	gl.AttachShader(program, vs)
	gl.AttachShader(program, fs)
	gl.LinkProgram(program)
	gl.DeleteShader(vs)
	gl.DeleteShader(fs)
	var status int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		return bodyProgram{}, fmt.Errorf("linking the body shaders: %s", programLog(program))
	}
	location := func(name string) int32 { return gl.GetUniformLocation(program, gl.Str(name+"\x00")) }
	p := bodyProgram{
		program:   program,
		picture:   location("picture"),
		bones:     location("bones"),
		baseColor: location("baseColor"),
		grow:      location("grow"),
		cartoon:   location("cartoon"),
	}
	gl.UseProgram(program)
	gl.Uniform1i(location("tex"), 0)
	white := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	copy(white.Pix, []byte{255, 255, 255, 255})
	p.white = uploadImage(white)
	gl.GenFramebuffers(1, &p.framebuffer)
	gl.GenRenderbuffers(1, &p.depth)
	err = p.size(p.free(1, 1), 1, 1)
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	return p, err
}

// newBodyPicture makes an empty picture, read smoothly, its colours premultiplied.
func newBodyPicture(width, height int) *Texture {
	t := &Texture{W: width, H: height, premultiplied: true}
	gl.GenTextures(1, &t.id)
	gl.BindTexture(gl.TEXTURE_2D, t.id)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, int32(width), int32(height), 0, gl.RGBA, gl.UNSIGNED_BYTE, nil)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	return t
}

// size makes the framebuffer draw on t, width by height, with a depth buffer at least as large.
func (p *bodyProgram) size(t *Texture, width, height int) error {
	gl.BindFramebuffer(gl.FRAMEBUFFER, p.framebuffer)
	if width > p.depthW || height > p.depthH {
		p.depthW, p.depthH = max(width, p.depthW), max(height, p.depthH)
		gl.BindRenderbuffer(gl.RENDERBUFFER, p.depth)
		gl.RenderbufferStorage(gl.RENDERBUFFER, gl.DEPTH_COMPONENT24, int32(p.depthW), int32(p.depthH))
		gl.FramebufferRenderbuffer(gl.FRAMEBUFFER, gl.DEPTH_ATTACHMENT, gl.RENDERBUFFER, p.depth)
	}
	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, t.id, 0)
	if gl.CheckFramebufferStatus(gl.FRAMEBUFFER) != gl.FRAMEBUFFER_COMPLETE {
		return errors.New("the graphics driver cannot draw a 3D body on a picture")
	}
	return nil
}

// bodyPrimitive is one uploaded triangle list of a model and what colours it.
type bodyPrimitive struct {
	vao, vbo, ibo uint32
	indices       int32
	color         [4]float32
	// tex multiplies the colour: white for a material without a texture.
	tex *Texture
}

// bodyModel is a model uploaded to the GPU, drawn with its palette slot's
// material colours.
type bodyModel struct {
	prims    []bodyPrimitive
	textures []*Texture
	cartoon  bool
	outline  float32
}

// bodyKey is what a body is uploaded for: a model in the material variant of
// a palette slot, so that two fighters of one model with two palettes (a
// mirror match) are two bodies.
type bodyKey struct {
	model *model3d.Model
	slot  int
}

// uploadBody uploads the primitives and textures of m, coloured as the
// palette slot says. It runs when a match is prepared, never in a frame.
func (w *Window) uploadBody(m *model3d.Model, slot int) *bodyModel {
	b := &bodyModel{prims: make([]bodyPrimitive, len(m.Primitives)), cartoon: m.Cartoon, outline: m.Outline}
	for _, img := range m.Textures {
		b.textures = append(b.textures, uploadImage(img))
	}
	variants := m.VariantMaterials(slot)
	for i := range m.Primitives {
		material := m.Materials[variants[i]]
		prim := &b.prims[i]
		prim.color = material.BaseColor
		prim.tex = w.body.white
		if material.Texture >= 0 {
			prim.tex = b.textures[material.Texture]
		}
		uploadPrimitive(prim, &m.Primitives[i])
	}
	w.bindBatch()
	return b
}

// uploadPrimitive fills the vertex array of prim from p.
func uploadPrimitive(prim *bodyPrimitive, p *model3d.Primitive) {
	vertices := model3d.Interleave(p)
	gl.GenVertexArrays(1, &prim.vao)
	gl.BindVertexArray(prim.vao)
	gl.GenBuffers(1, &prim.vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, prim.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, unsafe.Pointer(&vertices[0]), gl.STATIC_DRAW)
	const stride = model3d.VertexStride * 4
	for location, attr := range [...]struct{ offset, size int32 }{
		{model3d.VertexPosition, 3}, {model3d.VertexNormal, 3}, {model3d.VertexJoints, 4}, {model3d.VertexWeights, 4}, {model3d.VertexColor, 4}, {model3d.VertexUV, 2},
	} {
		gl.EnableVertexAttribArray(uint32(location))
		gl.VertexAttribPointerWithOffset(uint32(location), attr.size, gl.FLOAT, false, stride, uintptr(attr.offset)*4)
	}
	gl.GenBuffers(1, &prim.ibo)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, prim.ibo)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(p.Indices)*4, unsafe.Pointer(&p.Indices[0]), gl.STATIC_DRAW)
	prim.indices = int32(len(p.Indices))
}

// uploadImage uploads img as a linearly filtered, repeating texture.
func uploadImage(img image.Image) *Texture {
	rgba := model3d.NRGBA(img)
	var id uint32
	gl.GenTextures(1, &id)
	gl.BindTexture(gl.TEXTURE_2D, id)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
	size := rgba.Bounds().Size()
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, int32(size.X), int32(size.Y), 0, gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&rgba.Pix[0]))
	return &Texture{id: id, W: size.X, H: size.Y}
}

// deleteBody frees what uploadBody made.
func deleteBody(b *bodyModel) {
	for _, prim := range b.prims {
		gl.DeleteVertexArrays(1, &prim.vao)
		gl.DeleteBuffers(1, &prim.vbo)
		gl.DeleteBuffers(1, &prim.ibo)
	}
	for _, t := range b.textures {
		t.Delete()
	}
}

// bindBatch binds back what the 2D batch draws with.
func (w *Window) bindBatch() {
	gl.UseProgram(w.gl.program)
	gl.BindVertexArray(w.gl.vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, w.gl.vbo)
}

// drawBodies draws the picture of every 3D body of l, model giving the uploaded model of a sheet. It is called before
// anything of the match is drawn.
func (w *Window) drawBodies(l *matchview.List, model func(sheet int) *bodyModel) {
	if len(l.Bodies) == 0 {
		return
	}
	w.Flush()
	gl.Disable(gl.BLEND)
	gl.Disable(gl.SCISSOR_TEST)
	gl.Enable(gl.DEPTH_TEST)
	gl.ClearColor(0, 0, 0, 0)
	gl.UseProgram(w.body.program)
	w.body.startFrame()
	for i := range l.Bodies {
		b := &l.Bodies[i]
		var t *Texture
		if m := model(b.Sheet); m != nil {
			t = w.drawBody(i, b, m, l.Skin[b.Skin:b.Skin+b.SkinLen])
		}
		w.body.pictures = append(w.body.pictures, t)
	}
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	gl.Viewport(w.view[0], w.view[1], w.view[2], w.view[3])
	gl.ClearColor(0, 0, 0, 1)
	gl.Disable(gl.DEPTH_TEST)
	gl.Enable(gl.BLEND)
	w.bindBatch()
}

// startFrame makes every picture free for the bodies of a new frame, and frees those that serve no more.
func (p *bodyProgram) startFrame() {
	p.pictures = p.pictures[:0]
	kept := p.pool[:0]
	for _, pooled := range p.pool {
		pooled.idle++
		if pooled.idle > maxIdlePicture {
			pooled.Delete()
			continue
		}
		kept = append(kept, pooled)
	}
	clear(p.pool[len(kept):])
	p.pool = kept
}

// free is a picture of that size no body of the frame has taken, made when there is none.
func (p *bodyProgram) free(width, height int) *Texture {
	for _, pooled := range p.pool {
		if pooled.idle > 0 && pooled.W == width && pooled.H == height {
			pooled.idle = 0
			return pooled.Texture
		}
	}
	t := newBodyPicture(width, height)
	p.pool = append(p.pool, &pooledPicture{Texture: t})
	return t
}

// deletePictures frees every picture: the match is over.
func (p *bodyProgram) deletePictures() {
	for _, pooled := range p.pool {
		pooled.Delete()
	}
	clear(p.pool)
	p.pool, p.pictures = p.pool[:0], p.pictures[:0]
}

// bodyPixels is the size, in pixels, of the picture of the slot-th body of a frame, width by height in the view's
// pixels, in a window that shows a pixel of the view as pixelsPerUnit of its own. The web's sizeOf is the same.
func bodyPixels(slot int, width, height, pixelsPerUnit float32) (int, int) {
	detail := pixelsPerUnit
	if slot < sharpBodies {
		detail *= bodyDetail
	}
	detail = min(detail, maxBodyPicture/max(width, height, 1))
	side := func(v float32) int { return max(int(math.Ceil(float64(v*detail))), 1) }
	return min(side(width), maxBodyPicture), min(side(height), maxBodyPicture)
}

// drawBody draws the slot-th body of the frame and is its picture, nil when it cannot be drawn.
func (w *Window) drawBody(slot int, b *matchview.Body, m *bodyModel, skin []float32) *Texture {
	width, height := bodyPixels(slot, b.Width, b.Height, float32(w.view[3])/VH)
	t := w.body.free(width, height)
	err := w.body.size(t, width, height)
	if err != nil {
		return nil // checked when the window was opened: a driver that lost its memory shows no body
	}
	gl.Viewport(0, 0, int32(width), int32(height))
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
	gl.UniformMatrix4fv(w.body.picture, 1, false, &b.Matrix[0])
	gl.Uniform4fv(w.body.bones, int32(len(skin)/4), &skin[0])
	gl.Uniform1i(w.body.cartoon, boolInt(m.cartoon))
	if m.outline > 0 {
		gl.Uniform1f(w.body.grow, m.outline)
		m.draw(w.body.baseColor)
	}
	gl.Uniform1f(w.body.grow, 0)
	m.draw(w.body.baseColor)
	return t
}

// draw draws the triangles of b with the program in use.
func (b *bodyModel) draw(baseColor int32) {
	for i := range b.prims {
		prim := &b.prims[i]
		c := &prim.color
		gl.Uniform4f(baseColor, c[0], c[1], c[2], c[3])
		gl.BindTexture(gl.TEXTURE_2D, prim.tex.id)
		gl.BindVertexArray(prim.vao)
		gl.DrawElementsWithOffset(gl.TRIANGLES, prim.indices, gl.UNSIGNED_INT, 0)
	}
}
