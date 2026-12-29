package model3d

import "strconv"

// The shader of a 3D character, written once for every build as the stage's is (see StageVertexShader): the body of a
// GLSL ES 3.00 / 3.30 program, which each renderer opens with its own version line. It draws the model on its picture
// (PictureMatrix), its colours premultiplied by their alpha, 1 wherever the model is.
//
// A model whose file asks for the cartoon look (docs/3d-character-extension.md of the character repository) is drawn
// twice: first its outline, the model grown by the width of the line, of which only the triangles that show their back
// are kept; then the model, in three flat tones.

// outlineBack is how far the outline stands behind the model, in widths of its line.
const outlineBack = 3

// BodyVertexShader skins a vertex with its 4 joints and puts it on the picture. A vertex is laid out as Interleave does.
var BodyVertexShader = `layout(location = 0) in vec3 pos;
layout(location = 1) in vec3 normal;
layout(location = 2) in vec4 joints;
layout(location = 3) in vec4 weights;
layout(location = 4) in vec4 color;
layout(location = 5) in vec2 uv;
uniform mat4 picture;
uniform float grow;
uniform vec4 bones[` + strconv.Itoa(3*MaxJoints) + `];
out vec2 vUV;
out vec4 vColor;
out vec3 vNormal;
void main() {
	vec4 p = vec4(pos, 1.0);
	vec3 skinned = vec3(0.0);
	vec3 turned = vec3(0.0);
	for (int i = 0; i < 4; i++) {
		int j = 3 * int(joints[i] + 0.5);
		vec4 r0 = bones[j];
		vec4 r1 = bones[j + 1];
		vec4 r2 = bones[j + 2];
		skinned += weights[i] * vec3(dot(r0, p), dot(r1, p), dot(r2, p));
		turned += weights[i] * vec3(dot(r0.xyz, normal), dot(r1.xyz, normal), dot(r2.xyz, normal));
	}
	if (dot(turned, turned) > 0.0) {
		turned = normalize(turned);
	}
	gl_Position = picture * vec4(skinned + grow * turned, 1.0);
	// The outline stands back, or it would show in front of the model where a triangle is folded.
	gl_Position.z += ` + strconv.Itoa(outlineBack) + `.0 * grow * abs(picture[2].z);
	// Toward the viewer whichever side of the model is seen: the depth of the picture grows away.
	vNormal = vec3(turned.xy, picture[2].z < 0.0 ? turned.z : -turned.z);
	vUV = uv;
	vColor = color;
}
`

// BodyFragmentShader colours a fragment: the material's colour times the vertex colour times the texture, under one
// light from above, in front of the character and on the viewer's side. The picture's first row is its top, so a triangle
// facing the viewer turns clockwise on it, seen from behind anticlockwise.
const BodyFragmentShader = `in vec2 vUV;
in vec4 vColor;
in vec3 vNormal;
uniform sampler2D tex;
uniform vec4 baseColor;
uniform mat4 picture;
uniform float grow;
uniform int cartoon;
out vec4 frag;
void main() {
	if (grow > 0.0) {
		if (gl_FrontFacing != (picture[2].z < 0.0)) {
			discard;
		}
		frag = vec4(0.11, 0.10, 0.19, 1.0);
		return;
	}
	vec3 c = (baseColor * vColor * texture(tex, vUV)).rgb;
	if (cartoon == 0) {
		float diffuse = max(dot(normalize(vNormal), normalize(vec3(0.3, 0.5, 0.8))), 0.0);
		frag = vec4(c * (0.45 + 0.55 * diffuse), 1.0);
		return;
	}
	float light = dot(normalize(vNormal), normalize(vec3(0.45, 0.7, 0.55)));
	if (light < -0.14) {
		c *= vec3(0.62, 0.64, 0.77);
	} else if (light < 0.34) {
		c *= vec3(0.83, 0.84, 0.92);
	}
	frag = vec4(c, 1.0);
}
`
