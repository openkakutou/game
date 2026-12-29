package gfx

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/gfx/gl"
)

// floatsPerVertex is one vertex of the batch: x, y, u, v, row width (see
// fragmentShader), r, g, b, a.
const floatsPerVertex = 9

// shade is how the fragment shader colours a batch.
type shade int32

const (
	// shadeColor is the vertex colour alone (no texture).
	shadeColor shade = iota
	// shadeTexture is the texture multiplied by the vertex colour.
	shadeTexture
	// shadeGlyph is the vertex colour, its alpha multiplied by the texture's
	// single channel (a glyph atlas page).
	shadeGlyph
	// shadeAddPass is the vertex colour, its alpha multiplied by the
	// texture's: a PalFX add colour, or a layer's black, painted through the
	// sprite's shape.
	shadeAddPass
	// shadeGrey is the mean of the texture's three channels times the vertex
	// colour, with the texture's alpha times the vertex colour's.
	shadeGrey
	// shadePalFX is the texture changed as the batch's palFX says (a PalFX):
	// the hue turned, the colours inverted, desaturated, added to, multiplied,
	// with the texture's alpha times the vertex colour's.
	shadePalFX
)

const vertexShader = gl.ShaderHeader + `layout(location = 0) in vec2 pos;
layout(location = 1) in vec3 uv;
layout(location = 2) in vec4 color;
uniform mat4 proj;
out vec3 vPlace;
out vec4 vColor;
void main() {
	gl_Position = proj * vec4(pos, 0.0, 1.0);
	vPlace = uv;
	vColor = color;
}
` + "\x00"

// A vertex of a trapezoid has a third texture number, the width of the shape at
// its row, and its first is the distance from the left edge: both change evenly
// over the shape, so their quotient is Ikemen GO's place in the row at every
// pixel (src/shaders/sprite.frag.glsl:81-89 @ v1.0.0). It is 0 for any other
// quad, whose first number is the texture's own.
const fragmentShader = gl.ShaderHeader + `in vec3 vPlace;
in vec4 vColor;
uniform sampler2D tex;
uniform int mode;
uniform int premultiplied;
uniform vec3 palAdd;
uniform vec3 palMul;
uniform float palGray;
uniform float palHue;
uniform int palInvert;
out vec4 frag;

// Ikemen GO's hue shift (sprite_lib.frag.glsl:19-39).
vec3 rgbToHsv(vec3 c) {
	vec4 K = vec4(0.0, -1.0 / 3.0, 2.0 / 3.0, -1.0);
	vec4 p = mix(vec4(c.bg, K.wz), vec4(c.gb, K.xy), step(c.b, c.g));
	vec4 q = mix(vec4(p.xyw, c.r), vec4(c.r, p.yzx), step(p.x, c.r));
	float d = q.x - min(q.w, q.y);
	float e = 1.0e-10;
	return vec3(abs(q.z + (q.w - q.y) / (6.0 * d + e)), d / (q.x + e), q.x);
}

vec3 hsvToRgb(vec3 c) {
	vec4 K = vec4(1.0, 2.0 / 3.0, 1.0 / 3.0, 3.0);
	vec3 p = abs(fract(c.xxx + K.xyz) * 6.0 - K.www);
	return c.z * mix(K.xxx, clamp(p - K.xxx, 0.0, 1.0), c.y);
}

vec3 hueShift(vec3 color, float dhue) {
	vec3 hsv = rgbToHsv(color);
	hsv.x = mod(hsv.x + dhue, 1.0);
	return hsvToRgb(hsv);
}

// A 3D body's picture has more texels than the window has pixels: a pixel is the average of four points of it, or the
// body's edges would be smooth or not by where they fall.
vec4 texelAt(vec2 at) {
	if (premultiplied == 0) {
		return texture(tex, at);
	}
	vec2 across = 0.25 * dFdx(at);
	vec2 down = 0.25 * dFdy(at);
	vec4 texel = 0.25 * (texture(tex, at - across - down) + texture(tex, at + across - down) + texture(tex, at - across + down) + texture(tex, at + across + down));
	if (texel.a > 0.0) {
		texel.rgb /= texel.a;
	}
	return texel;
}

void main() {
	vec2 vUV = vPlace.xy;
	if (vPlace.z != 0.0) {
		vUV.x = vPlace.x / vPlace.z;
	}
	if (mode == 0) {
		frag = vColor;
	} else if (mode == 1) {
		frag = texelAt(vUV) * vColor;
	} else if (mode == 2) {
		frag = vec4(vColor.rgb, vColor.a * texture(tex, vUV).r);
	} else if (mode == 3) {
		frag = vec4(vColor.rgb, vColor.a * texelAt(vUV).a);
	} else if (mode == 5) {
		// Ikemen GO's sprite shader, in its order (sprite_lib.frag.glsl:139-150).
		vec4 texel = texelAt(vUV);
		vec3 c = texel.rgb;
		if (palHue != 0.0) {
			c = hueShift(c, palHue);
		}
		if (palInvert != 0) {
			c = vec3(1.0) - c;
		}
		c = mix(vec3((c.r + c.g + c.b) / 3.0), c, 1.0 - palGray);
		c += palAdd;
		c *= palMul;
		frag = vec4(c, texel.a * vColor.a);
	} else {
		vec4 texel = texelAt(vUV);
		float grey = (texel.r + texel.g + texel.b) / 3.0;
		frag = vec4(vec3(grey) * vColor.rgb, texel.a * vColor.a);
	}
}
` + "\x00"

// batchState is what every vertex of one draw call shares.
type batchState struct {
	tex    *Texture // nil for shadeColor
	shade  shade
	blend  Blend
	repeat [2]bool // wrap each axis instead of clamping, for tiled images
	// fx is the palette effect of a shadePalFX batch; the zero value otherwise.
	fx game.Tint
}

// pipeline is the one shader program and vertex buffer every draw goes
// through.
type pipeline struct {
	program, vao, vbo         uint32
	proj, mode, premultiplied int32 // uniform locations
	// palAdd, palMul, palGray, palHue and palInvert are those of a palette
	// effect.
	palAdd, palMul, palGray, palHue, palInvert int32
}

// newPipeline compiles the shaders and sets up the vertex layout.
func newPipeline() (pipeline, error) {
	vs, err := compileShader(vertexShader, gl.VERTEX_SHADER)
	if err != nil {
		return pipeline{}, fmt.Errorf("vertex shader: %w", err)
	}
	fs, err := compileShader(fragmentShader, gl.FRAGMENT_SHADER)
	if err != nil {
		return pipeline{}, fmt.Errorf("fragment shader: %w", err)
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
		return pipeline{}, fmt.Errorf("linking the shaders: %s", programLog(program))
	}
	p := pipeline{program: program}
	gl.UseProgram(program)
	p.proj = gl.GetUniformLocation(program, gl.Str("proj\x00"))
	p.mode = gl.GetUniformLocation(program, gl.Str("mode\x00"))
	p.premultiplied = gl.GetUniformLocation(program, gl.Str("premultiplied\x00"))
	p.palAdd = gl.GetUniformLocation(program, gl.Str("palAdd\x00"))
	p.palMul = gl.GetUniformLocation(program, gl.Str("palMul\x00"))
	p.palGray = gl.GetUniformLocation(program, gl.Str("palGray\x00"))
	p.palHue = gl.GetUniformLocation(program, gl.Str("palHue\x00"))
	p.palInvert = gl.GetUniformLocation(program, gl.Str("palInvert\x00"))
	gl.Uniform1i(gl.GetUniformLocation(program, gl.Str("tex\x00")), 0)
	gl.GenVertexArrays(1, &p.vao)
	gl.BindVertexArray(p.vao)
	gl.GenBuffers(1, &p.vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, p.vbo)
	const stride = floatsPerVertex * 4
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, stride, 0)
	gl.EnableVertexAttribArray(1)
	gl.VertexAttribPointerWithOffset(1, 3, gl.FLOAT, false, stride, 2*4)
	gl.EnableVertexAttribArray(2)
	gl.VertexAttribPointerWithOffset(2, 4, gl.FLOAT, false, stride, 5*4)
	return p, nil
}

func compileShader(source string, kind uint32) (uint32, error) {
	shader := gl.CreateShader(kind)
	src, free := gl.Strs(source)
	gl.ShaderSource(shader, 1, src, nil)
	free()
	gl.CompileShader(shader)
	var status int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		var n int32
		gl.GetShaderiv(shader, gl.INFO_LOG_LENGTH, &n)
		log := strings.Repeat("\x00", int(n+1))
		gl.GetShaderInfoLog(shader, n, nil, gl.Str(log))
		gl.DeleteShader(shader)
		return 0, fmt.Errorf("%s", strings.TrimRight(log, "\x00"))
	}
	return shader, nil
}

func programLog(program uint32) string {
	var n int32
	gl.GetProgramiv(program, gl.INFO_LOG_LENGTH, &n)
	log := strings.Repeat("\x00", int(n+1))
	gl.GetProgramInfoLog(program, n, nil, gl.Str(log))
	return strings.TrimRight(log, "\x00")
}

// setOrtho maps x 0..width and y 0..height (down) to the viewport, as
// gl.Ortho(0, width, height, 0, -1, 1) did.
func (p *pipeline) setOrtho(width, height float64) {
	m := [16]float32{ // column-major
		float32(2 / width), 0, 0, 0,
		0, float32(-2 / height), 0, 0,
		0, 0, -1, 0,
		-1, 1, 0, 1,
	}
	gl.UniformMatrix4fv(p.proj, 1, false, &m[0])
}

// use switches the batch to s, drawing what was queued under the previous
// state first so the draw order is kept.
func (w *Window) use(s batchState) {
	if s != w.state {
		w.Flush()
		w.state = s
	}
}

// vertex queues one vertex, moved down by the current shift.
func (w *Window) vertex(x, y, u, v float32, c Color) {
	w.rowVertex(x, y, u, v, 0, c)
}

// rowVertex queues one vertex of a trapezoid: along is its distance from the
// left edge and width the shape's width at its row.
func (w *Window) rowVertex(x, y, along, v, width float32, c Color) {
	w.verts = append(w.verts, x, y+w.shiftY, along, v, width, c.R, c.G, c.B, c.A)
}

// quad queues a rectangle with its four corners (top-left, top-right,
// bottom-right, bottom-left) and their texture coordinates, as two
// triangles.
func (w *Window) quad(corners [4][2]float32, u0, v0, u1, v1 float32, c Color) {
	w.vertex(corners[0][0], corners[0][1], u0, v0, c)
	w.vertex(corners[1][0], corners[1][1], u1, v0, c)
	w.vertex(corners[2][0], corners[2][1], u1, v1, c)
	w.vertex(corners[0][0], corners[0][1], u0, v0, c)
	w.vertex(corners[2][0], corners[2][1], u1, v1, c)
	w.vertex(corners[3][0], corners[3][1], u0, v1, c)
}

// trapezoid queues t over the quad shape gives (see SpriteLayerTrapezoid) as
// Ikemen GO's sprite shader draws it: each row of the quad shows the texture's
// whole width between the quad's edges, the way a floor in perspective is
// drawn (see fragmentShader).
func (w *Window) trapezoid(t *Texture, shape [6]float32, sh shade, blend Blend, c Color) {
	x, width, bottomX, bottomWidth, y, height := shape[0], shape[1], shape[2], shape[3], shape[4], shape[5]
	w.use(batchState{tex: t, shade: sh, blend: blend})
	bottom, lastRow := y+height, float32(1-texelTieBias)
	if x == bottomX && width == bottomWidth {
		w.quad([4][2]float32{{x, y}, {x + width, y}, {x + width, bottom}, {x, bottom}}, texelTieBias, 0, 1, lastRow, c)
		return
	}
	w.rowVertex(x, y, 0, 0, width, c)
	w.rowVertex(x+width, y, width, 0, width, c)
	w.rowVertex(bottomX+bottomWidth, bottom, bottomWidth, lastRow, bottomWidth, c)
	w.rowVertex(x, y, 0, 0, width, c)
	w.rowVertex(bottomX+bottomWidth, bottom, bottomWidth, lastRow, bottomWidth, c)
	w.rowVertex(bottomX, bottom, 0, lastRow, bottomWidth, c)
}

// texelTieBias moves the texture's left edge right and its bottom edge up by a
// hair, as Ikemen GO does (render.go:388-398, issue 3583): a pixel whose centre
// falls exactly between two texels takes the one to the right and above it,
// where an unbiased rasterisation picks either at random, which shows as noise
// on art drawn at a whole multiple of its size.
const texelTieBias = 0.000002

// box is the corners of the axis-aligned rectangle x0, y0 to x1, y1.
func box(x0, y0, x1, y1 float32) [4][2]float32 {
	return [4][2]float32{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
}

// Flush draws every queued vertex in one call.
func (w *Window) Flush() {
	if len(w.verts) == 0 {
		return
	}
	s := w.state
	if s.blend != w.blend {
		applyBlend(s.blend)
		w.blend = s.blend
	}
	gl.Uniform1i(w.gl.mode, int32(s.shade))
	if s.shade == shadePalFX {
		gl.Uniform3f(w.gl.palAdd, s.fx.Add[0], s.fx.Add[1], s.fx.Add[2])
		gl.Uniform3f(w.gl.palMul, s.fx.Mul[0], s.fx.Mul[1], s.fx.Mul[2])
		gl.Uniform1f(w.gl.palGray, s.fx.Gray)
		gl.Uniform1f(w.gl.palHue, s.fx.Hue)
		gl.Uniform1i(w.gl.palInvert, boolInt(s.fx.Invert))
	}
	if s.tex != nil {
		gl.Uniform1i(w.gl.premultiplied, boolInt(s.tex.premultiplied))
		gl.BindTexture(gl.TEXTURE_2D, s.tex.id)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, wrapMode(s.repeat[0]))
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, wrapMode(s.repeat[1]))
	}
	gl.BufferData(gl.ARRAY_BUFFER, len(w.verts)*4, unsafe.Pointer(&w.verts[0]), gl.STREAM_DRAW)
	gl.DrawArrays(gl.TRIANGLES, 0, int32(len(w.verts)/floatsPerVertex))
	w.verts = w.verts[:0]
}

// applyBlend sets how the next draws mix with what is behind them. The window's
// own alpha is left at 1 whatever is drawn: a subtraction would lower it, and
// a capture or a compositor would show holes there.
func applyBlend(b Blend) {
	switch b {
	case BlendAdd:
		gl.BlendEquation(gl.FUNC_ADD)
		gl.BlendFuncSeparate(gl.SRC_ALPHA, gl.ONE, gl.ZERO, gl.ONE)
	case BlendSub:
		gl.BlendEquation(gl.FUNC_REVERSE_SUBTRACT)
		gl.BlendFuncSeparate(gl.SRC_ALPHA, gl.ONE, gl.ZERO, gl.ONE)
	case BlendDarken:
		gl.BlendEquation(gl.FUNC_ADD)
		gl.BlendFuncSeparate(gl.ZERO, gl.ONE_MINUS_SRC_ALPHA, gl.ZERO, gl.ONE)
	default:
		gl.BlendEquation(gl.FUNC_ADD)
		gl.BlendFuncSeparate(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA, gl.ZERO, gl.ONE)
	}
}

// wrapMode is how a texture axis wraps: repeating for a tiled image, else
// clamped so a scaled image or sprite frame never bleeds across its edges.
func wrapMode(repeat bool) int32 {
	if repeat {
		return gl.REPEAT
	}
	return gl.CLAMP_TO_EDGE
}
