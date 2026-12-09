// The skinned 3D bodies of the match: one off-screen WebGL2 canvas, the size
// of the match canvas and created once, on which each model is drawn when its
// turn comes in the fighters' order; the caller then `drawImage`s it onto the
// match canvas. The poses are the core's (Go samples them for both builds):
// this only skins what the core sends, with the colour and lighting rule of
// the native renderer. The meshes are uploaded once per model.
import type { ModelMesh } from "../wasm/core-types.ts";
import { MESH_STRIDE, POSE_PLACEMENT_FLOATS } from "../wasm/core-types.ts";

/** The most joints a model may have (the asset budget): the shader holds 3 rows of 4 floats of each. */
export const MAX_JOINTS = 64;

/** The view the placements are in (the native renderer's), whose pixels are mapped to the canvas. */
const VIEW_WIDTH = 320;
const VIEW_HEIGHT = 240;

/** Depth, in view pixels, of the range the depth buffer covers around the fighter's ground point: a nearer point has a larger z. */
const DEPTH_RANGE = 1024;

const FLOAT_BYTES = 4;
const STRIDE_BYTES = MESH_STRIDE * FLOAT_BYTES;

// The lighting of the native renderer's model shader: the model's material
// colour times its vertex colour times its texture, lit by one directional
// light from the camera side (up, left and in front, in view space where Y
// points down and the camera looks along -Z) plus an ambient term.
const VERTEX_SHADER = `#version 300 es
layout(location = 0) in vec3 aPosition;
layout(location = 1) in vec3 aNormal;
layout(location = 2) in vec4 aJoints;
layout(location = 3) in vec4 aWeights;
layout(location = 4) in vec4 aColor;
layout(location = 5) in vec2 aUV;
uniform vec4 uSkin[${3 * MAX_JOINTS}];
uniform mat4 uPlacement;
uniform mat4 uClip;
out vec3 vNormal;
out vec4 vColor;
out vec2 vUV;
void main() {
  vec4 p = vec4(aPosition, 1.0);
  vec3 position = vec3(0.0);
  vec3 normal = vec3(0.0);
  for (int k = 0; k < 4; k++) {
    int j = 3 * int(aJoints[k]);
    float w = aWeights[k];
    position += w * vec3(dot(uSkin[j], p), dot(uSkin[j + 1], p), dot(uSkin[j + 2], p));
    normal += w * vec3(dot(uSkin[j].xyz, aNormal), dot(uSkin[j + 1].xyz, aNormal), dot(uSkin[j + 2].xyz, aNormal));
  }
  gl_Position = uClip * vec4(position, 1.0);
  vNormal = mat3(uPlacement) * normal;
  vColor = aColor;
  vUV = aUV;
}
`;

const FRAGMENT_SHADER = `#version 300 es
precision mediump float;
uniform vec4 uBaseColor;
uniform sampler2D uTexture;
in vec3 vNormal;
in vec4 vColor;
in vec2 vUV;
out vec4 outColor;
const vec3 TO_LIGHT = normalize(vec3(-0.3, -0.5, 0.8));
const float AMBIENT = 0.45;
void main() {
  vec4 base = uBaseColor * vColor * texture(uTexture, vUV);
  float diffuse = max(dot(normalize(vNormal), TO_LIGHT), 0.0);
  outColor = vec4(base.rgb * (AMBIENT + (1.0 - AMBIENT) * diffuse), 1.0);
}
`;

/** A WebGL2 context and the canvas it draws on. */
export interface ModelSurface {
  canvas: CanvasImageSource;
  gl: WebGL2RenderingContext;
}

export interface ModelPainterOptions {
  /** The size of the match canvas, which the off-screen canvas has too. */
  view: { width: number; height: number };
  /** Told when the painter cannot draw (no WebGL2, a shader that does not build): then no model is accepted. */
  onProblem: (message: string) => void;
  /** Creates the off-screen canvas and its WebGL2 context, or null without WebGL2. */
  createSurface?: (width: number, height: number) => ModelSurface | null;
}

export interface ModelPainter {
  /** Uploads the mesh of the model of `sheet` to the GPU. False when it cannot be (the reason is reported). */
  addModel(sheet: number, mesh: ModelMesh): boolean;
  hasModel(sheet: number): boolean;
  /** Draws the model of `sheet` posed by the skin matrices and placed by the placement matrix, as the core sends them, on a cleared canvas and returns it; null when nothing could be drawn. */
  draw(
    sheet: number,
    placement: Float32Array,
    skin: Float32Array,
  ): CanvasImageSource | null;
  /** Frees every model: the match is over. */
  clear(): void;
}

interface GpuPrimitive {
  vao: WebGLVertexArrayObject;
  buffers: WebGLBuffer[];
  texture: WebGLTexture;
  ownTexture: boolean;
  indexCount: number;
  baseColor: Float32Array;
}

interface GpuModel {
  jointCount: number;
  primitives: GpuPrimitive[];
}

interface Gpu {
  surface: ModelSurface;
  program: WebGLProgram;
  uniforms: {
    skin: WebGLUniformLocation | null;
    placement: WebGLUniformLocation | null;
    clip: WebGLUniformLocation | null;
    baseColor: WebGLUniformLocation | null;
  };
  whiteTexture: WebGLTexture;
}

function defaultCreateSurface(
  width: number,
  height: number,
): ModelSurface | null {
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const gl = canvas.getContext("webgl2", { alpha: true, antialias: true });
  if (gl === null) return null;
  return { canvas, gl };
}

export function createModelPainter(options: ModelPainterOptions): ModelPainter {
  const createSurface = options.createSurface ?? defaultCreateSurface;
  const models = new Map<number, GpuModel>();
  const clip = new Float32Array(16);
  const reported = new Set<string>();
  // undefined: not tried yet; null: it failed, and was reported.
  let gpu: Gpu | null | undefined;

  function fail(message: string): null {
    if (!reported.has(message)) {
      reported.add(message);
      options.onProblem(message);
    }
    return null;
  }

  function startGpu(): Gpu | null {
    const surface = createSurface(options.view.width, options.view.height);
    if (surface === null) return fail("WebGL2 is not available for 3D models");
    const { gl } = surface;
    const program = buildProgram(gl);
    if (typeof program === "string") return fail(program);
    const white = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, white);
    uploadPixels(gl, new Uint8Array([255, 255, 255, 255]), 1, 1);
    return {
      surface,
      program,
      uniforms: {
        skin: gl.getUniformLocation(program, "uSkin"),
        placement: gl.getUniformLocation(program, "uPlacement"),
        clip: gl.getUniformLocation(program, "uClip"),
        baseColor: gl.getUniformLocation(program, "uBaseColor"),
      },
      whiteTexture: white,
    };
  }

  function ensureGpu(): Gpu | null {
    if (gpu === undefined) gpu = startGpu();
    return gpu;
  }

  function addModel(sheet: number, mesh: ModelMesh): boolean {
    const started = ensureGpu();
    if (started === null) return false;
    if (mesh.jointCount > MAX_JOINTS) {
      fail(`a 3D model has ${mesh.jointCount} joints, over ${MAX_JOINTS}`);
      return false;
    }
    releaseModel(started.surface.gl, models.get(sheet));
    models.set(sheet, {
      jointCount: mesh.jointCount,
      primitives: mesh.primitives.map((p) => uploadPrimitive(started, p)),
    });
    return true;
  }

  function draw(
    sheet: number,
    placement: Float32Array,
    skin: Float32Array,
  ): CanvasImageSource | null {
    const model = models.get(sheet);
    if (gpu === undefined || gpu === null || model === undefined) return null;
    const need = 12 * model.jointCount;
    if (skin.length !== need || placement.length !== POSE_PLACEMENT_FLOATS) {
      return fail(
        `a 3D pose has ${skin.length} skin floats, its model needs ${need}`,
      );
    }
    projectPlacement(placement, clip);
    const { gl } = gpu.surface;
    gl.useProgram(gpu.program);
    gl.viewport(0, 0, options.view.width, options.view.height);
    gl.enable(gl.DEPTH_TEST);
    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
    gl.uniform4fv(gpu.uniforms.skin, skin);
    gl.uniformMatrix4fv(gpu.uniforms.placement, false, placement);
    gl.uniformMatrix4fv(gpu.uniforms.clip, false, clip);
    gl.activeTexture(gl.TEXTURE0);
    for (const primitive of model.primitives) {
      gl.uniform4fv(gpu.uniforms.baseColor, primitive.baseColor);
      gl.bindTexture(gl.TEXTURE_2D, primitive.texture);
      gl.bindVertexArray(primitive.vao);
      gl.drawElements(gl.TRIANGLES, primitive.indexCount, gl.UNSIGNED_INT, 0);
    }
    gl.bindVertexArray(null);
    return gpu.surface.canvas;
  }

  function clearModels(): void {
    if (gpu === undefined || gpu === null) return;
    for (const model of models.values()) releaseModel(gpu.surface.gl, model);
    models.clear();
  }

  function uploadPrimitive(
    started: Gpu,
    p: ModelMesh["primitives"][number],
  ): GpuPrimitive {
    const { gl } = started.surface;
    const vao = gl.createVertexArray();
    gl.bindVertexArray(vao);
    const vertexBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, vertexBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, p.vertices, gl.STATIC_DRAW);
    // position, normal, joints, weights, colour, UV: the floats of a vertex, see MESH_STRIDE.
    const sizes = [3, 3, 4, 4, 4, 2];
    let offset = 0;
    sizes.forEach((size, location) => {
      gl.enableVertexAttribArray(location);
      gl.vertexAttribPointer(
        location,
        size,
        gl.FLOAT,
        false,
        STRIDE_BYTES,
        offset * FLOAT_BYTES,
      );
      offset += size;
    });
    const indexBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, indexBuffer);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, p.indices, gl.STATIC_DRAW);
    gl.bindVertexArray(null);
    let texture = started.whiteTexture;
    if (p.texture !== null) {
      texture = gl.createTexture();
      gl.bindTexture(gl.TEXTURE_2D, texture);
      uploadPixels(gl, p.texture, p.texWidth, p.texHeight);
    }
    return {
      vao,
      buffers: [vertexBuffer, indexBuffer],
      texture,
      ownTexture: p.texture !== null,
      indexCount: p.indices.length,
      baseColor: p.baseColor,
    };
  }

  return {
    addModel,
    hasModel: (sheet) => models.has(sheet),
    draw,
    clear: clearModels,
  };
}

function releaseModel(gl: WebGL2RenderingContext, model?: GpuModel): void {
  if (model === undefined) return;
  for (const primitive of model.primitives) {
    gl.deleteVertexArray(primitive.vao);
    for (const buffer of primitive.buffers) gl.deleteBuffer(buffer);
    if (primitive.ownTexture) gl.deleteTexture(primitive.texture);
  }
}

function uploadPixels(
  gl: WebGL2RenderingContext,
  pixels: Uint8Array,
  width: number,
  height: number,
): void {
  gl.texImage2D(
    gl.TEXTURE_2D,
    0,
    gl.RGBA,
    width,
    height,
    0,
    gl.RGBA,
    gl.UNSIGNED_BYTE,
    pixels,
  );
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT);
}

/** Writes into `out` the placement matrix then the orthographic projection of the view (pixels, Y down, nearer is a larger z). Column-major. */
function projectPlacement(placement: Float32Array, out: Float32Array): void {
  const scaleX = 2 / VIEW_WIDTH;
  const scaleY = -2 / VIEW_HEIGHT;
  const scaleZ = -1 / DEPTH_RANGE;
  for (let column = 0; column < 4; column++) {
    const at = 4 * column;
    const w = placement[at + 3] as number;
    out[at] = scaleX * (placement[at] as number) - w;
    out[at + 1] = scaleY * (placement[at + 1] as number) + w;
    out[at + 2] = scaleZ * (placement[at + 2] as number);
    out[at + 3] = w;
  }
}

/** The program of the skinned model shaders, or the reason it cannot be built. */
function buildProgram(gl: WebGL2RenderingContext): WebGLProgram | string {
  const program = gl.createProgram();
  for (const [type, source] of [
    [gl.VERTEX_SHADER, VERTEX_SHADER],
    [gl.FRAGMENT_SHADER, FRAGMENT_SHADER],
  ] as const) {
    const shader = gl.createShader(type);
    if (shader === null) return "the 3D model shader cannot be created";
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
      return `the 3D model shader does not compile: ${gl.getShaderInfoLog(shader)}`;
    }
    gl.attachShader(program, shader);
  }
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    return `the 3D model program does not link: ${gl.getProgramInfoLog(program)}`;
  }
  return program;
}
