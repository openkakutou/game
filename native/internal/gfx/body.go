package gfx

import (
	"fmt"
	"image"
	"strconv"
	"unsafe"

	"github.com/openkakutou/game/native/internal/gfx/gl"
	"github.com/openkakutou/game/native/internal/gfx/mesh"
	"github.com/openkakutou/game/native/internal/model3d"
)

// A 3D body is drawn by a second shader program, apart from the 2D batch: the
// batch is flushed first, depth testing is on only around the draw (no face
// culling, as the web painter, src/rendering/model-painter.ts), and the batch's program, vertex array and buffer are bound back
// after it.

// jointRows is the size of the joint uniform array: the 3 rows of the 3x4
// affine matrix of each joint (model3d.Pose.Skin).
const jointRows = 3 * model3d.MaxJoints

// bodyVertexSource skins the vertex with its 4 joints, places the result in
// the view space (placement, Y down) and projects it. The light is fixed in
// that space, so a body turned to face left is lit from the same side.
func bodyVertexSource() string {
	return gl.ShaderHeader + `layout(location = 0) in vec3 pos;
layout(location = 1) in vec3 normal;
layout(location = 2) in vec4 joints;
layout(location = 3) in vec4 weights;
layout(location = 4) in vec4 color;
layout(location = 5) in vec2 uv;
uniform mat4 proj;
uniform mat4 placement;
uniform vec4 bones[` + strconv.Itoa(jointRows) + `];
out vec2 vUV;
out vec4 vColor;
out vec3 vNormal;
void main() {
	vec4 p = vec4(pos, 1.0);
	vec3 skinnedPos = vec3(0.0);
	vec3 skinnedNormal = vec3(0.0);
	for (int i = 0; i < 4; i++) {
		int j = 3 * int(joints[i] + 0.5);
		vec4 r0 = bones[j];
		vec4 r1 = bones[j + 1];
		vec4 r2 = bones[j + 2];
		skinnedPos += weights[i] * vec3(dot(r0, p), dot(r1, p), dot(r2, p));
		skinnedNormal += weights[i] * vec3(dot(r0.xyz, normal), dot(r1.xyz, normal), dot(r2.xyz, normal));
	}
	vec4 placed = placement * vec4(skinnedPos, 1.0);
	gl_Position = proj * placed;
	vNormal = mat3(placement) * skinnedNormal;
	vUV = uv;
	vColor = color;
}
` + "\x00"
}

// bodyFragmentSource colours the fragment with the material's base colour
// times the vertex colour times the texture, under one directional light from
// the viewer's side (up and to the left, same values as the web painter) and an ambient term that keeps the
// far side readable.
const bodyFragmentSource = gl.ShaderHeader + `in vec2 vUV;
in vec4 vColor;
in vec3 vNormal;
uniform sampler2D tex;
uniform vec4 baseColor;
uniform int textured;
out vec4 frag;
void main() {
	vec3 toLight = normalize(vec3(-0.3, -0.5, 0.8));
	vec4 c = baseColor * vColor;
	if (textured != 0) {
		c *= texture(tex, vUV);
	}
	float diffuse = max(dot(normalize(vNormal), toLight), 0.0);
	frag = vec4(c.rgb * (0.45 + 0.55 * diffuse), 1.0);
}
` + "\x00"

// bodyProgram is the linked program with its uniform locations, found once.
type bodyProgram struct {
	program                               uint32
	placement, bones, baseColor, textured int32
}

// newBodyProgram links the skinned mesh program and sets its fixed uniforms:
// the projection of the view space and the texture unit.
func newBodyProgram() (bodyProgram, error) {
	vs, err := compileShader(bodyVertexSource(), gl.VERTEX_SHADER)
	if err != nil {
		return bodyProgram{}, fmt.Errorf("body vertex shader: %w", err)
	}
	fs, err := compileShader(bodyFragmentSource, gl.FRAGMENT_SHADER)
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
		placement: location("placement"),
		bones:     location("bones"),
		baseColor: location("baseColor"),
		textured:  location("textured"),
	}
	gl.UseProgram(program)
	proj := mesh.Projection(VW, VH)
	gl.UniformMatrix4fv(location("proj"), 1, false, &proj[0])
	gl.Uniform1i(location("tex"), 0)
	return p, nil
}

// bodyPrimitive is one uploaded triangle list of a model and what colours it.
type bodyPrimitive struct {
	vao, vbo, ibo uint32
	indices       int32
	color         [4]float32
	// tex multiplies the colour, nil for none.
	tex *Texture
}

// bodyModel is a model uploaded to the GPU, drawn with its palette slot's
// material colours.
type bodyModel struct {
	prims    []bodyPrimitive
	textures []*Texture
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
	b := &bodyModel{prims: make([]bodyPrimitive, len(m.Primitives))}
	for _, img := range m.Textures {
		b.textures = append(b.textures, uploadImage(img))
	}
	variants := m.VariantMaterials(slot)
	for i := range m.Primitives {
		material := m.Materials[variants[i]]
		prim := &b.prims[i]
		prim.color = material.BaseColor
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

// Body draws b posed by skin (model3d.Pose.Skin) at placement (see
// model3d.Model.Placement), over what is already drawn, under the current
// shift, its colours times light. Its depth is its own: each body is cleared of the previous one's, so
// bodies and sprites stack in draw order.
func (w *Window) Body(b *bodyModel, placement [16]float32, skin []float32, light float32) {
	w.Flush()
	w.placement = placement
	gl.Disable(gl.BLEND)
	gl.Enable(gl.DEPTH_TEST)
	gl.Clear(gl.DEPTH_BUFFER_BIT)
	gl.UseProgram(w.body.program)
	gl.UniformMatrix4fv(w.body.placement, 1, false, &w.placement[0])
	gl.Uniform4fv(w.body.bones, int32(len(skin)/4), &skin[0])
	for i := range b.prims {
		prim := &b.prims[i]
		c := &prim.color
		gl.Uniform4f(w.body.baseColor, c[0]*light, c[1]*light, c[2]*light, c[3])
		if prim.tex != nil {
			gl.Uniform1i(w.body.textured, 1)
			gl.BindTexture(gl.TEXTURE_2D, prim.tex.id)
		} else {
			gl.Uniform1i(w.body.textured, 0)
		}
		gl.BindVertexArray(prim.vao)
		gl.DrawElementsWithOffset(gl.TRIANGLES, prim.indices, gl.UNSIGNED_INT, 0)
	}
	gl.Disable(gl.DEPTH_TEST)
	gl.Enable(gl.BLEND)
	w.bindBatch()
}
