// Draws a 3D stage (item 136) with raw WebGL2 on the match's own context, as
// the native renderer does (`native/internal/gfx/stage3d.go`) and with the same
// shaders, which the core hands over (`model3d.StageVertexShader`). The core
// poses the model; this only uploads what it gives and draws the groups. The
// textures are decoded by the browser, off the page's main thread.

import {
  GROUP_FIELDS,
  MATRICES_PER_ROW,
  type StageModel,
  type StageModelFrame,
  VERTEX_FLOATS,
} from "../wasm/stage-model-types.ts";

export interface StagePainter {
  /** Takes what the model's frame changes (the matrices, the morphed vertices) to the GPU: once a paint. */
  beginFrame(frame: StageModelFrame): void;
  /** How many textures wait to be uploaded: a stage's can be a hundred megabytes of pixels, uploaded one a call so no frame holds them all. */
  pending(): number;
  /** Uploads the next texture; nothing when none waits. */
  uploadNext(): void;
  /** Draws the groups behind the fighters (`front` false) or in front of them. */
  draw(front: boolean): void;
  /** Frees the GPU memory. */
  dispose(): void;
}

const SHADER_HEADER = "#version 300 es\nprecision highp float;\n";

// glTF filters and wraps are OpenGL's own.
const NEAREST = 9728;
const LINEAR = 9729;

function samplerFilter(
  gl: WebGL2RenderingContext,
  value: number,
  minification: boolean,
): number {
  if (value === NEAREST || value === LINEAR) return value;
  if (minification && value >= 9984 && value <= 9987) return value;
  return gl.LINEAR;
}

function samplerWrap(gl: WebGL2RenderingContext, value: number): number {
  if (value === 33071) return gl.CLAMP_TO_EDGE;
  if (value === 33648) return gl.MIRRORED_REPEAT;
  return gl.REPEAT;
}

function compile(
  gl: WebGL2RenderingContext,
  type: number,
  source: string,
): WebGLShader {
  const shader = gl.createShader(type);
  if (shader === null) throw new Error("no shader");
  gl.shaderSource(shader, SHADER_HEADER + source);
  gl.compileShader(shader);
  if (gl.getShaderParameter(shader, gl.COMPILE_STATUS) !== true) {
    const log = gl.getShaderInfoLog(shader) ?? "";
    gl.deleteShader(shader);
    throw new Error(`stage shader: ${log}`);
  }
  return shader;
}

/** Whether the `count` numbers of `a` at `i` are the ones at `j`. */
function sameNumbers(
  a: Float32Array,
  i: number,
  j: number,
  count: number,
): boolean {
  for (let k = 0; k < count; k++) {
    if (a[i + k] !== a[j + k]) return false;
  }
  return true;
}

/**
 * Builds the painter of `model` with its decoded textures (`images`, one per
 * `model.textures`, `null` where one could not be decoded: its draws go
 * untextured). Throws when the shaders do not build.
 */
export function createStagePainter(
  gl: WebGL2RenderingContext,
  model: StageModel,
  images: readonly (ImageBitmap | null)[],
): StagePainter {
  const vs = compile(gl, gl.VERTEX_SHADER, model.vertexShader);
  const fs = compile(gl, gl.FRAGMENT_SHADER, model.fragmentShader);
  const program = gl.createProgram();
  gl.attachShader(program, vs);
  gl.attachShader(program, fs);
  gl.linkProgram(program);
  gl.deleteShader(vs);
  gl.deleteShader(fs);
  if (gl.getProgramParameter(program, gl.LINK_STATUS) !== true) {
    const log = gl.getProgramInfoLog(program) ?? "";
    gl.deleteProgram(program);
    throw new Error(`stage program: ${log}`);
  }
  const at = (name: string) => gl.getUniformLocation(program, name);
  const uniforms = {
    viewProj: at("viewProj"),
    factor: at("factor"),
    cutoff: at("cutoff"),
    textured: at("textured"),
    mode: at("mode"),
    doubleSided: at("doubleSided"),
    tintMul: at("tintMul"),
    tintAdd: at("tintAdd"),
  };
  gl.useProgram(program);
  gl.uniform1i(at("tex"), 0);
  gl.uniform1i(at("matrices"), 1);

  const vao = gl.createVertexArray();
  gl.bindVertexArray(vao);
  const vbo = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, vbo);
  gl.bufferData(gl.ARRAY_BUFFER, model.vertices, gl.DYNAMIC_DRAW);
  const stride = VERTEX_FLOATS * 4;
  const attributes: [number, number][] = [
    [0, 3], // position
    [3, 1], // node
    [4, 2], // uv
    [6, 4], // colour
    [10, 4], // joints
    [14, 4], // weights
  ];
  attributes.forEach(([offset, size], location) => {
    gl.enableVertexAttribArray(location);
    gl.vertexAttribPointer(location, size, gl.FLOAT, false, stride, offset * 4);
  });
  const ibo = gl.createBuffer();
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, ibo);
  gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, model.indices, gl.STATIC_DRAW);
  gl.bindVertexArray(null);

  const textures: (WebGLTexture | null)[] = model.textures.map(() => null);
  let next = 0;

  /** Uploads texture i from its decoded image, with its mipmaps and sampler. */
  function upload(i: number): void {
    const spec = model.textures[i];
    const image = images[i];
    if (image === null || image === undefined) return;
    const texture = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, texture);
    gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, false);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, image);
    gl.generateMipmap(gl.TEXTURE_2D);
    gl.texParameteri(
      gl.TEXTURE_2D,
      gl.TEXTURE_MAG_FILTER,
      samplerFilter(gl, spec.mag, false),
    );
    gl.texParameteri(
      gl.TEXTURE_2D,
      gl.TEXTURE_MIN_FILTER,
      samplerFilter(gl, spec.min, true),
    );
    gl.texParameteri(
      gl.TEXTURE_2D,
      gl.TEXTURE_WRAP_S,
      samplerWrap(gl, spec.wrapS),
    );
    gl.texParameteri(
      gl.TEXTURE_2D,
      gl.TEXTURE_WRAP_T,
      samplerWrap(gl, spec.wrapT),
    );
    image.close();
    textures[i] = texture;
  }

  const matrices = gl.createTexture();
  gl.bindTexture(gl.TEXTURE_2D, matrices);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
  gl.texImage2D(
    gl.TEXTURE_2D,
    0,
    gl.RGBA32F,
    4 * MATRICES_PER_ROW,
    model.matrixRows,
    0,
    gl.RGBA,
    gl.FLOAT,
    null,
  );

  let frame: StageModelFrame | null = null;
  const groupCount = model.groups.length / GROUP_FIELDS;

  return {
    pending: () => model.textures.length - next,
    uploadNext() {
      if (next < model.textures.length) upload(next++);
    },
    beginFrame(changes) {
      frame = changes;
      if (changes.worlds !== null) {
        gl.bindTexture(gl.TEXTURE_2D, matrices);
        const { rows } = changes;
        for (let i = 0; i < rows.length; i += 2) {
          gl.texSubImage2D(
            gl.TEXTURE_2D,
            0,
            0,
            rows[i],
            4 * MATRICES_PER_ROW,
            rows[i + 1],
            gl.RGBA,
            gl.FLOAT,
            changes.worlds,
            rows[i] * 16 * MATRICES_PER_ROW,
          );
        }
      }
      if (changes.morphs.length > 0) {
        gl.bindBuffer(gl.ARRAY_BUFFER, vbo);
        for (const run of changes.morphs) {
          gl.bufferSubData(gl.ARRAY_BUFFER, run.first * stride, run.data);
          // The model's own copy follows, for a lost context.
          model.vertices.set(run.data, run.first * VERTEX_FLOATS);
        }
      }
    },
    draw(front) {
      if (frame === null) return;
      const from = front ? model.backCount : 0;
      const to = front ? groupCount : model.backCount;
      if (from >= to) return;
      gl.disable(gl.SCISSOR_TEST);
      gl.useProgram(program);
      gl.uniformMatrix4fv(uniforms.viewProj, false, frame.viewProj);
      gl.uniform4f(
        uniforms.tintMul,
        frame.mul[0],
        frame.mul[1],
        frame.mul[2],
        1,
      );
      gl.uniform4f(
        uniforms.tintAdd,
        frame.add[0],
        frame.add[1],
        frame.add[2],
        0,
      );
      gl.activeTexture(gl.TEXTURE1);
      gl.bindTexture(gl.TEXTURE_2D, matrices);
      gl.activeTexture(gl.TEXTURE0);
      gl.enable(gl.BLEND);
      gl.blendEquation(gl.FUNC_ADD);
      gl.blendFuncSeparate(gl.ONE, gl.ONE_MINUS_SRC_ALPHA, gl.ZERO, gl.ONE);
      gl.enable(gl.DEPTH_TEST);
      gl.depthFunc(gl.LESS);
      gl.depthMask(true);
      gl.clear(gl.DEPTH_BUFFER_BIT);
      gl.bindVertexArray(vao);
      let additive = false;
      let bound: WebGLTexture | null | undefined;
      let wasTextured: boolean | undefined;
      const g = model.groups;
      for (let i = from; i < to; i++) {
        const o = i * GROUP_FIELDS;
        // The group before, whose uniforms the program still has.
        const before = i === from ? -1 : o - GROUP_FIELDS;
        const add = g[o + 10] !== 0;
        if (add !== additive) {
          additive = add;
          if (add) gl.blendFuncSeparate(gl.ONE, gl.ONE, gl.ZERO, gl.ONE);
          else
            gl.blendFuncSeparate(
              gl.ONE,
              gl.ONE_MINUS_SRC_ALPHA,
              gl.ZERO,
              gl.ONE,
            );
        }
        const textureIndex = g[o + 2];
        const texture =
          textureIndex >= 0 ? (textures[textureIndex] ?? null) : null;
        if (texture !== bound && texture !== null) {
          bound = texture;
          gl.bindTexture(gl.TEXTURE_2D, texture);
        }
        if (before < 0 || !sameNumbers(g, before + 3, o + 3, 4)) {
          gl.uniform4f(uniforms.factor, g[o + 3], g[o + 4], g[o + 5], g[o + 6]);
        }
        if (before < 0 || g[before + 8] !== g[o + 8]) {
          gl.uniform4f(uniforms.cutoff, g[o + 8], 0, 0, 0);
        }
        if (before < 0 || g[before + 7] !== g[o + 7]) {
          gl.uniform1i(uniforms.mode, g[o + 7]);
        }
        const textured = texture !== null;
        if (textured !== wasTextured) {
          wasTextured = textured;
          gl.uniform1i(uniforms.textured, textured ? 1 : 0);
        }
        if (before < 0 || g[before + 9] !== g[o + 9]) {
          gl.uniform1i(uniforms.doubleSided, g[o + 9] !== 0 ? 1 : 0);
        }
        gl.drawElements(gl.TRIANGLES, g[o + 1], gl.UNSIGNED_INT, g[o] * 4);
      }
      gl.disable(gl.DEPTH_TEST);
      gl.bindVertexArray(null);
    },
    dispose() {
      for (let i = next; i < images.length; i++) images[i]?.close();
      gl.deleteVertexArray(vao);
      gl.deleteBuffer(vbo);
      gl.deleteBuffer(ibo);
      gl.deleteTexture(matrices);
      for (const t of textures) gl.deleteTexture(t);
      gl.deleteProgram(program);
    },
  };
}
