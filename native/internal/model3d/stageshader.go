package model3d

// The shader of a 3D stage, written once for every build: the body of a GLSL
// ES 3.00 / 3.30 program, which each renderer opens with its own version line
// (and, for ES, the float precision). It draws the model as Ikemen GO does
// (model.vert.glsl and model.frag.glsl @ 54d4148a, without light nor
// environment: the model is unlit).
//
// The matrices of the frame (Stage.Worlds) are read from a float texture of 4
// texels per matrix, StageMatricesPerRow matrices to a row; the side of a
// triangle that faces the viewer is decided in the fragment shader, because a
// group of draws merges nodes whose matrices are mirrored or not.

// StageMatricesPerRow is the number of matrices on a row of the matrix texture.
const StageMatricesPerRow = 256

// StageVertexShader places a vertex: by the skin's joint matrices when it has
// weights, by its node's matrix otherwise, then by the camera.
const StageVertexShader = `precision highp sampler2D;
layout(location = 0) in vec3 pos;
layout(location = 1) in float node;
layout(location = 2) in vec2 uv;
layout(location = 3) in vec4 color;
layout(location = 4) in vec4 joints;
layout(location = 5) in vec4 weights;
uniform mat4 viewProj;
uniform sampler2D matrices;
out vec2 vUV;
out vec4 vColor;
flat out float vMirrored;
mat4 matrixAt(float index) {
	int i = int(index + 0.5);
	ivec2 at = ivec2((i % 256) * 4, i / 256);
	return mat4(texelFetch(matrices, at, 0), texelFetch(matrices, at + ivec2(1, 0), 0),
		texelFetch(matrices, at + ivec2(2, 0), 0), texelFetch(matrices, at + ivec2(3, 0), 0));
}
void main() {
	vec4 p = vec4(pos, 1.0);
	mat4 own = matrixAt(node);
	vec4 world = own * p;
	if (weights.x + weights.y + weights.z + weights.w > 0.0) {
		world = vec4(0.0);
		for (int i = 0; i < 4; i++) {
			if (weights[i] != 0.0) {
				world += weights[i] * (matrixAt(joints[i]) * p);
			}
		}
	}
	float det = dot(own[0].xyz, cross(own[1].xyz, own[2].xyz));
	vMirrored = det < 0.0 ? 1.0 : 0.0;
	gl_Position = viewProj * world;
	vUV = uv;
	vColor = color;
}
`

// StageFragmentShader colours a fragment as Ikemen GO does: the texture's
// premultiplied colour to linear (power 2.2), times the material's factor and
// the vertex colour, premultiplied by the alpha, back to gamma and straight again, then the
// PalFX of the stage (added, multiplied, clamped), premultiplied last. The alpha mode decides what is discarded.
const StageFragmentShader = `precision highp sampler2D;
in vec2 vUV;
in vec4 vColor;
flat in float vMirrored;
uniform sampler2D tex;
uniform vec4 factor;
uniform vec4 cutoff;
uniform int textured;
uniform int mode;
uniform int doubleSided;
uniform vec4 tintMul;
uniform vec4 tintAdd;
out vec4 frag;
void main() {
	if (doubleSided == 0) {
		bool front = gl_FrontFacing != (vMirrored > 0.5);
		if (!front) {
			discard;
		}
	}
	vec4 c = vec4(1.0);
	if (textured != 0) {
		c = texture(tex, vUV);
		c.rgb = pow(c.rgb, vec3(2.2));
	}
	c *= factor * vColor;
	float a = c.a;
	c.rgb *= a;
	if (mode == 2) {
		if (a <= 0.0) {
			discard;
		}
	} else {
		if (a < cutoff.x) {
			discard;
		}
		a = 1.0;
	}
	vec3 straight = clamp(pow(c.rgb, vec3(1.0 / 2.2)) / a, 0.0, 1.0);
	straight = clamp((straight + tintAdd.rgb) * tintMul.rgb, 0.0, 1.0);
	frag = vec4(straight * a, a);
}
`
