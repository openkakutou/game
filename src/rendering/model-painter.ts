// The pictures of the 3D bodies of the match, drawn on the match's own WebGL2
// context: each body goes to a texture of its own before the match's picture
// starts, and the match's painter then draws that texture as a sprite. The
// native renderer does the same (`native/internal/gfx/body.go`), with the same
// shaders, which the core hands over with the model. The poses and the matrices
// are the core's too: this only uploads and draws.
import type { ModelMesh, SceneBody } from "../wasm/core-types.ts";
import { MESH_STRIDE } from "../wasm/core-types.ts";

/** The most joints a model may have (the asset budget): the shader holds 3 rows of 4 floats of each. */
export const MAX_JOINTS = 64;

/** How many pixels of a body's picture make one of the canvas along each side: the picture is read smoothly, which smooths the body's edges. */
const DETAIL = 2;

/** How many bodies of a frame have `DETAIL`: a long trail has many more, which would fill the memory. */
const SHARP_BODIES = 16;

/** How many frames a picture that shows nothing is kept. */
const MAX_IDLE_FRAMES = 60;

/** The longest side of a body's picture, in pixels. */
const MAX_SIDE = 2048;

/** The height of the view the scene is laid out in. */
const VIEW_HEIGHT = 240;

const FLOAT_BYTES = 4;
const STRIDE_BYTES = MESH_STRIDE * FLOAT_BYTES;

const SHADER_HEADER = "#version 300 es\nprecision highp float;\n";

export interface ModelPainterOptions {
  /** The size of the match canvas. */
  view: { width: number; height: number };
  /** Told when the painter cannot draw (no WebGL2, a shader that does not build): then no model is accepted. */
  onProblem: (message: string) => void;
  /** The match's context; null without WebGL2 or while it is lost. */
  context: () => WebGL2RenderingContext | null;
}

export interface ModelPainter {
  /** Uploads the mesh of the model of `sheet` to the GPU. False when it cannot be (the reason is reported). */
  addModel(sheet: number, mesh: ModelMesh): boolean;
  hasModel(sheet: number): boolean;
  /** A new frame starts: every picture is free for its bodies. */
  startFrame(): void;
  /**
   * Draws `body`, the `slot`-th of the frame, posed by the skin matrices, on a
   * texture no other body of the frame has, and returns it: its colours are premultiplied by
   * their alpha and its first row is the top. Null when nothing could be drawn.
   * It changes the context's state: it is called before the match's picture starts.
   */
  draw(slot: number, body: SceneBody, skin: Float32Array): WebGLTexture | null;
  /** Frees every model: the match is over. */
  clear(): void;
}

type Rgba = readonly [number, number, number, number];

interface GpuPrimitive {
  vao: WebGLVertexArrayObject;
  buffers: WebGLBuffer[];
  texture: WebGLTexture;
  ownTexture: boolean;
  indexCount: number;
  baseColor: Float32Array;
}

interface GpuModel {
  /** What it was uploaded from, to do it again after a lost context. */
  mesh: ModelMesh;
  primitives: GpuPrimitive[];
}

interface Picture {
  texture: WebGLTexture;
  width: number;
  height: number;
  /** The frames since it last showed a body. */
  idle: number;
}

interface Gpu {
  gl: WebGL2RenderingContext;
  program: WebGLProgram;
  uniforms: {
    bones: WebGLUniformLocation | null;
    picture: WebGLUniformLocation | null;
    baseColor: WebGLUniformLocation | null;
    grow: WebGLUniformLocation | null;
    cartoon: WebGLUniformLocation | null;
  };
  white: WebGLTexture;
  framebuffer: WebGLFramebuffer;
  depth: { buffer: WebGLRenderbuffer; width: number; height: number };
  pictures: Picture[];
}

export function createModelPainter(options: ModelPainterOptions): ModelPainter {
  const models = new Map<number, GpuModel>();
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

  /** The program and buffers every model is drawn with; the shaders are the same in every mesh. */
  function startGpu(mesh: ModelMesh): Gpu | null {
    const gl = options.context();
    if (gl === null) return fail("WebGL2 is not available for 3D models");
    const program = buildProgram(gl, mesh);
    if (typeof program === "string") return fail(program);
    const white = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, white);
    uploadPixels(gl, new Uint8Array([255, 255, 255, 255]), 1, 1);
    return {
      gl,
      program,
      uniforms: {
        bones: gl.getUniformLocation(program, "bones"),
        picture: gl.getUniformLocation(program, "picture"),
        baseColor: gl.getUniformLocation(program, "baseColor"),
        grow: gl.getUniformLocation(program, "grow"),
        cartoon: gl.getUniformLocation(program, "cartoon"),
      },
      white,
      framebuffer: gl.createFramebuffer(),
      depth: { buffer: gl.createRenderbuffer(), width: 0, height: 0 },
      pictures: [],
    };
  }

  /** The context was lost and is back: everything on it is made again. */
  function restore(): void {
    const meshes = [...models].map(([sheet, model]) => ({
      sheet,
      mesh: model.mesh,
    }));
    models.clear();
    const first = meshes[0];
    if (first === undefined) {
      gpu = undefined;
      return;
    }
    gpu = startGpu(first.mesh);
    for (const { sheet, mesh } of meshes) addModel(sheet, mesh);
  }

  let listening = false;

  function ensureGpu(mesh: ModelMesh): Gpu | null {
    if (gpu !== undefined) return gpu;
    gpu = startGpu(mesh);
    if (gpu !== null && !listening) {
      listening = true;
      gpu.gl.canvas.addEventListener("webglcontextrestored", restore);
    }
    return gpu;
  }

  function addModel(sheet: number, mesh: ModelMesh): boolean {
    const started = ensureGpu(mesh);
    if (started === null) return false;
    if (mesh.jointCount > MAX_JOINTS) {
      fail(`a 3D model has ${mesh.jointCount} joints, over ${MAX_JOINTS}`);
      return false;
    }
    releaseModel(started.gl, models.get(sheet));
    models.set(sheet, {
      mesh,
      primitives: mesh.primitives.map((p) => uploadPrimitive(started, p)),
    });
    return true;
  }

  /** The size in pixels of the picture of `body`, the `slot`-th of the frame, as the native renderer's `bodyPixels`. */
  function sizeOf(slot: number, body: SceneBody): [number, number] {
    const sharp = slot < SHARP_BODIES ? DETAIL : 1;
    const longest = Math.max(body.width, body.height, 1);
    const detail = Math.min(
      (sharp * options.view.height) / VIEW_HEIGHT,
      MAX_SIDE / longest,
    );
    const side = (length: number) =>
      Math.min(Math.max(Math.ceil(length * detail), 1), MAX_SIDE);
    return [side(body.width), side(body.height)];
  }

  function startFrame(): void {
    if (gpu === undefined || gpu === null) return;
    const kept: Picture[] = [];
    for (const picture of gpu.pictures) {
      picture.idle++;
      if (picture.idle > MAX_IDLE_FRAMES) {
        gpu.gl.deleteTexture(picture.texture);
      } else {
        kept.push(picture);
      }
    }
    gpu.pictures = kept;
  }

  /** A picture of that size no body of the frame has taken, made when there is none. */
  function freePicture(started: Gpu, width: number, height: number): Picture {
    const { gl, pictures } = started;
    const free = pictures.find(
      (p) => p.idle > 0 && p.width === width && p.height === height,
    );
    if (free !== undefined) {
      free.idle = 0;
      return free;
    }
    const made = { texture: gl.createTexture(), width, height, idle: 0 };
    pictures.push(made);
    gl.bindTexture(gl.TEXTURE_2D, made.texture);
    uploadPixels(gl, null, width, height);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    return made;
  }

  /** Makes the framebuffer draw on a free picture, `width` by `height`. */
  function target(started: Gpu, width: number, height: number): Picture {
    const { gl, depth } = started;
    gl.activeTexture(gl.TEXTURE0);
    const picture = freePicture(started, width, height);
    gl.bindFramebuffer(gl.FRAMEBUFFER, started.framebuffer);
    if (width > depth.width || height > depth.height) {
      depth.width = Math.max(width, depth.width);
      depth.height = Math.max(height, depth.height);
      gl.bindRenderbuffer(gl.RENDERBUFFER, depth.buffer);
      gl.renderbufferStorage(
        gl.RENDERBUFFER,
        gl.DEPTH_COMPONENT24,
        depth.width,
        depth.height,
      );
      gl.framebufferRenderbuffer(
        gl.FRAMEBUFFER,
        gl.DEPTH_ATTACHMENT,
        gl.RENDERBUFFER,
        depth.buffer,
      );
    }
    gl.framebufferTexture2D(
      gl.FRAMEBUFFER,
      gl.COLOR_ATTACHMENT0,
      gl.TEXTURE_2D,
      picture.texture,
      0,
    );
    return picture;
  }

  function draw(
    slot: number,
    body: SceneBody,
    skin: Float32Array,
  ): WebGLTexture | null {
    const model = models.get(body.sheet);
    if (gpu === undefined || gpu === null || model === undefined) return null;
    const need = 12 * model.mesh.jointCount;
    if (skin.length !== need) {
      return fail(
        `a 3D pose has ${skin.length} skin floats, its model needs ${need}`,
      );
    }
    const { gl, uniforms } = gpu;
    const [width, height] = sizeOf(slot, body);
    const picture = target(gpu, width, height);
    gl.useProgram(gpu.program);
    gl.viewport(0, 0, width, height);
    gl.disable(gl.SCISSOR_TEST);
    gl.disable(gl.BLEND);
    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LESS);
    gl.depthMask(true);
    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
    gl.uniform4fv(uniforms.bones, skin);
    gl.uniformMatrix4fv(uniforms.picture, false, body.matrix);
    gl.uniform1i(uniforms.cartoon, model.mesh.cartoon ? 1 : 0);
    if (model.mesh.outline > 0) {
      gl.uniform1f(uniforms.grow, model.mesh.outline);
      drawPrimitives(gpu, model);
    }
    gl.uniform1f(uniforms.grow, 0);
    drawPrimitives(gpu, model);
    gl.bindVertexArray(null);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    return picture.texture;
  }

  function drawPrimitives({ gl, uniforms }: Gpu, model: GpuModel): void {
    for (const primitive of model.primitives) {
      const [r, g, b, a] = primitive.baseColor as unknown as Rgba;
      gl.uniform4f(uniforms.baseColor, r, g, b, a);
      gl.bindTexture(gl.TEXTURE_2D, primitive.texture);
      gl.bindVertexArray(primitive.vao);
      gl.drawElements(gl.TRIANGLES, primitive.indexCount, gl.UNSIGNED_INT, 0);
    }
  }

  function clearModels(): void {
    if (gpu === undefined || gpu === null) return;
    for (const model of models.values()) releaseModel(gpu.gl, model);
    models.clear();
    for (const { texture } of gpu.pictures) gpu.gl.deleteTexture(texture);
    gpu.pictures = [];
  }

  function uploadPrimitive(
    started: Gpu,
    p: ModelMesh["primitives"][number],
  ): GpuPrimitive {
    const { gl } = started;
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
    let texture = started.white;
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
    startFrame,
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
  pixels: Uint8Array | null,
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

/** The program of the skinned model shaders, or the reason it cannot be built. */
function buildProgram(
  gl: WebGL2RenderingContext,
  mesh: ModelMesh,
): WebGLProgram | string {
  const program = gl.createProgram();
  for (const [type, source] of [
    [gl.VERTEX_SHADER, mesh.vertexShader],
    [gl.FRAGMENT_SHADER, mesh.fragmentShader],
  ] as const) {
    const shader = gl.createShader(type);
    if (shader === null) return "the 3D model shader cannot be created";
    gl.shaderSource(shader, SHADER_HEADER + source);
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
