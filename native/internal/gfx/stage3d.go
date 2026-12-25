package gfx

import (
	"fmt"
	"image"
	"image/draw"
	"unsafe"

	"github.com/openkakutou/game/native/internal/gfx/gl"
	"github.com/openkakutou/game/native/internal/model3d"
)

// A 3D stage is drawn by its own program, behind the fighters, at the place of
// the stage's layer 0 and before its 2D layers: the sprite batch is flushed,
// the depth cleared, the model drawn with depth testing and no face culling
// (the side to cull is chosen in the fragment shader, see model3d.StageVertexShader),
// then the state the sprite batch draws with is restored.

// stageProgram is the linked program with its uniform locations, found once.
type stageProgram struct {
	program                                               uint32
	viewProj, factor, cutoff, textured, mode, doubleSided int32
	tintMul, tintAdd                                      int32
}

func newStageProgram() (stageProgram, error) {
	vs, err := compileShader(gl.ShaderHeader+model3d.StageVertexShader+"\x00", gl.VERTEX_SHADER)
	if err != nil {
		return stageProgram{}, fmt.Errorf("stage vertex shader: %w", err)
	}
	fs, err := compileShader(gl.ShaderHeader+model3d.StageFragmentShader+"\x00", gl.FRAGMENT_SHADER)
	if err != nil {
		return stageProgram{}, fmt.Errorf("stage fragment shader: %w", err)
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
		return stageProgram{}, fmt.Errorf("linking the stage shaders: %s", programLog(program))
	}
	location := func(name string) int32 { return gl.GetUniformLocation(program, gl.Str(name+"\x00")) }
	p := stageProgram{
		program:     program,
		viewProj:    location("viewProj"),
		factor:      location("factor"),
		cutoff:      location("cutoff"),
		textured:    location("textured"),
		mode:        location("mode"),
		doubleSided: location("doubleSided"),
		tintMul:     location("tintMul"),
		tintAdd:     location("tintAdd"),
	}
	gl.UseProgram(program)
	gl.Uniform1i(location("tex"), 0)
	gl.Uniform1i(location("matrices"), 1)
	return p, nil
}

// stageModel is a 3D stage uploaded to the GPU.
type stageModel struct {
	src           *model3d.Stage
	view          model3d.StageView
	vao, vbo, ibo uint32
	textures      []*Texture
	// matrixTex holds the frame's matrices; worlds is its reused source, padded
	// to whole rows.
	matrixTex  uint32
	matrixRows int32
	worlds     []float32
}

// stageTextureCap is the largest side a stage texture is uploaded at: the
// context's own limit, or the dialect's lower cap when that is lower.
func stageTextureCap() int {
	var max int32
	gl.GetIntegerv(gl.MAX_TEXTURE_SIZE, &max)
	return capSide(int(max), gl.StageTextureCap)
}

// capSide is the smaller of the context's limit and the dialect's cap, and
// never below 1.
func capSide(contextMax, dialectCap int) int {
	return max(1, min(contextMax, dialectCap))
}

// halvedSize is the size of a side after the halvings that bring a size of
// w by h within limit on both sides, and how many there were.
func halvedSize(w, h, limit int) (int, int, int) {
	halvings := 0
	for w > limit || h > limit {
		w, h = max(1, w/2), max(1, h/2)
		halvings++
	}
	return w, h, halvings
}

// halve is img with each 2x2 block of pixels averaged into one (an odd last
// row or column is averaged with itself), 4 channels of premultiplied colour.
func halve(img *image.RGBA) *image.RGBA {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	out := image.NewRGBA(image.Rect(0, 0, max(1, w/2), max(1, h/2)))
	for y := 0; y < out.Rect.Dy(); y++ {
		y1 := min(2*y+1, h-1)
		for x := 0; x < out.Rect.Dx(); x++ {
			x1 := min(2*x+1, w-1)
			for c := 0; c < 4; c++ {
				sum := int(img.Pix[img.PixOffset(2*x, 2*y)+c]) + int(img.Pix[img.PixOffset(x1, 2*y)+c]) +
					int(img.Pix[img.PixOffset(2*x, y1)+c]) + int(img.Pix[img.PixOffset(x1, y1)+c])
				out.Pix[out.PixOffset(x, y)+c] = uint8((sum + 2) / 4)
			}
		}
	}
	return out
}

// uploadStage uploads the vertices, the indices and the textures of s, which
// it releases the decoded images of. It runs when a match is prepared, never
// in a frame.
func (w *Window) uploadStage(s *model3d.Stage, view model3d.StageView) *stageModel {
	m := &stageModel{src: s, view: view}
	gl.GenVertexArrays(1, &m.vao)
	gl.BindVertexArray(m.vao)
	gl.GenBuffers(1, &m.vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, m.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(s.Vertices)*4, unsafe.Pointer(&s.Vertices[0]), gl.STATIC_DRAW)
	const stride = model3d.StageVertexStride * 4
	for location, attr := range [...]struct{ offset, size int32 }{
		{model3d.StageVertexPosition, 3}, {model3d.StageVertexNode, 1}, {model3d.StageVertexUV, 2},
		{model3d.StageVertexColor, 4}, {model3d.StageVertexJoints, 4}, {model3d.StageVertexWeights, 4},
	} {
		gl.EnableVertexAttribArray(uint32(location))
		gl.VertexAttribPointerWithOffset(uint32(location), attr.size, gl.FLOAT, false, stride, uintptr(attr.offset)*4)
	}
	gl.GenBuffers(1, &m.ibo)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, m.ibo)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(s.Indices)*4, unsafe.Pointer(&s.Indices[0]), gl.STATIC_DRAW)
	limit := stageTextureCap()
	for i := range s.Textures {
		m.textures = append(m.textures, uploadStageTexture(s.Textures[i], limit))
		s.Textures[i].Image = nil
	}
	m.matrixRows = int32((s.MatrixCount() + model3d.StageMatricesPerRow - 1) / model3d.StageMatricesPerRow)
	m.worlds = make([]float32, 16*model3d.StageMatricesPerRow*int(m.matrixRows))
	gl.GenTextures(1, &m.matrixTex)
	gl.BindTexture(gl.TEXTURE_2D, m.matrixTex)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA32F, 4*model3d.StageMatricesPerRow, m.matrixRows, 0, gl.RGBA, gl.FLOAT, nil)
	w.bindBatch()
	return m
}

// uploadStageTexture uploads a stage texture as Ikemen GO does: the image as
// Go's premultiplied RGBA, with a full mipmap chain, and the filters and wraps
// of its sampler (unknown values: linear and repeat). A side over limit is
// halved until it fits.
func uploadStageTexture(t model3d.StageTexture, limit int) *Texture {
	rgba := image.NewRGBA(t.Image.Bounds())
	draw.Draw(rgba, rgba.Rect, t.Image, t.Image.Bounds().Min, draw.Src)
	_, _, halvings := halvedSize(rgba.Rect.Dx(), rgba.Rect.Dy(), limit)
	for range halvings {
		rgba = halve(rgba)
	}
	var id uint32
	gl.GenTextures(1, &id)
	gl.BindTexture(gl.TEXTURE_2D, id)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
	size := rgba.Rect.Size()
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, int32(size.X), int32(size.Y), 0, gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&rgba.Pix[0]))
	gl.GenerateMipmap(gl.TEXTURE_2D)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, samplerFilter(t.MagFilter, false))
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, samplerFilter(t.MinFilter, true))
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, samplerWrap(t.WrapS))
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, samplerWrap(t.WrapT))
	return &Texture{id: id, W: size.X, H: size.Y}
}

// glTF filter and wrap values are OpenGL's own.
const (
	filterNearest = 9728
	filterLinear  = 9729
)

// samplerFilter is the OpenGL filter for a glTF one: the nine values glTF
// names, linear for any other (and for an undefined one, 0).
func samplerFilter(value int, minification bool) int32 {
	switch value {
	case filterNearest, filterLinear:
		return int32(value)
	case 9984, 9985, 9986, 9987:
		if minification {
			return int32(value)
		}
	}
	return gl.LINEAR
}

func samplerWrap(value int) int32 {
	switch value {
	case 33071:
		return gl.CLAMP_TO_EDGE
	case 33648:
		return gl.MIRRORED_REPEAT
	}
	return gl.REPEAT
}

// deleteStage frees what uploadStage made.
func deleteStage(m *stageModel) {
	gl.DeleteVertexArrays(1, &m.vao)
	gl.DeleteBuffers(1, &m.vbo)
	gl.DeleteBuffers(1, &m.ibo)
	gl.DeleteTextures(1, &m.matrixTex)
	for _, t := range m.textures {
		t.Delete()
	}
}

// StageModel draws m for the camera cam, over what is drawn: the stage's
// PalFX is tint (multiplication and addition), applied after the gamma. The
// layers -1 and 0 are drawn behind the fighters, layer 1 in front of them
// (front). The depth is its own: it is cleared first. The state the sprite
// batch draws with is restored. ticks is the stage's own clock (Match.StageTicks):
// the model's animations are played to it, and the matrices and the morphed
// vertices go to the GPU only when something moved.
func (w *Window) StageModel(m *stageModel, cam model3d.StageCamera, mul, add [3]float32, front bool, ticks int) {
	groups := m.src.Between(model3d.StageLayerFirst, 0)
	if front {
		groups = m.src.Between(model3d.StageLayerLast, model3d.StageLayerLast)
	}
	if len(groups) == 0 {
		return
	}
	w.Flush()
	m.src.Update(ticks, m.worlds)
	viewProj := m.view.Matrix(cam)
	gl.UseProgram(w.stage.program)
	gl.UniformMatrix4fv(w.stage.viewProj, 1, false, &viewProj[0])
	gl.Uniform4f(w.stage.tintMul, mul[0], mul[1], mul[2], 1)
	gl.Uniform4f(w.stage.tintAdd, add[0], add[1], add[2], 0)
	gl.ActiveTexture(gl.TEXTURE1)
	gl.BindTexture(gl.TEXTURE_2D, m.matrixTex)
	for _, run := range m.src.Rows() {
		first := unsafe.Pointer(&m.worlds[16*model3d.StageMatricesPerRow*run.First])
		gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, int32(run.First), 4*model3d.StageMatricesPerRow, int32(run.Count), gl.RGBA, gl.FLOAT, first)
	}
	gl.BindBuffer(gl.ARRAY_BUFFER, m.vbo)
	for _, r := range m.src.Morphed() {
		offset := r.First * model3d.StageVertexStride
		size := r.Count * model3d.StageVertexStride
		gl.BufferSubData(gl.ARRAY_BUFFER, offset*4, size*4, unsafe.Pointer(&m.src.Vertices[offset]))
	}
	gl.ActiveTexture(gl.TEXTURE0)
	gl.Enable(gl.BLEND)
	gl.BlendEquation(gl.FUNC_ADD)
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthFunc(gl.LESS)
	gl.DepthMask(true)
	gl.Clear(gl.DEPTH_BUFFER_BIT)
	gl.BindVertexArray(m.vao)
	var bound int32 = -2
	add1 := false
	gl.BlendFuncSeparate(gl.ONE, gl.ONE_MINUS_SRC_ALPHA, gl.ZERO, gl.ONE)
	for i := range groups {
		g := &groups[i]
		if g.Add != add1 {
			add1 = g.Add
			if add1 {
				gl.BlendFuncSeparate(gl.ONE, gl.ONE, gl.ZERO, gl.ONE)
			} else {
				gl.BlendFuncSeparate(gl.ONE, gl.ONE_MINUS_SRC_ALPHA, gl.ZERO, gl.ONE)
			}
		}
		if int32(g.Texture) != bound {
			bound = int32(g.Texture)
			if g.Texture >= 0 {
				gl.BindTexture(gl.TEXTURE_2D, m.textures[g.Texture].id)
			}
		}
		gl.Uniform4f(w.stage.factor, g.Factor[0], g.Factor[1], g.Factor[2], g.Factor[3])
		gl.Uniform4f(w.stage.cutoff, g.Cutoff, 0, 0, 0)
		gl.Uniform1i(w.stage.mode, int32(g.Mode))
		gl.Uniform1i(w.stage.textured, boolInt(g.Texture >= 0))
		gl.Uniform1i(w.stage.doubleSided, boolInt(g.DoubleSided))
		gl.DrawElementsWithOffset(gl.TRIANGLES, int32(g.Count), gl.UNSIGNED_INT, uintptr(g.First)*4)
	}
	gl.Disable(gl.DEPTH_TEST)
	applyBlend(w.blend)
	w.bindBatch()
}

func boolInt(b bool) int32 {
	if b {
		return 1
	}
	return 0
}
