import type { MatchSprite, Scene } from "../wasm/core-types.ts";
import { BLEND } from "../wasm/core-types.ts";
import type { StageModelFrame } from "../wasm/stage-model-types.ts";
import {
  BODY_QUAD,
  type Batch,
  FLOATS_PER_VERTEX,
  MODE,
  createBatchBuilder,
} from "./match-batch.ts";
// The WebGL2 painter of the match's scene: the executor of the commands
// `match-batch.ts` builds, with the native renderer's shader, blends and
// scissor (`native/internal/gfx/batch.go`), on an off-screen canvas the size
// of the match canvas which the caller copies onto it. It keeps each sprite
// the core hands over as a texture (and its pixels, to upload them again when
// the browser takes the context away and gives it back), and lays the
// picture of a 3D body (`model-painter.ts`) where the scene puts it. See
// `.vibe/decisions/060`.
import type { BodyPicture } from "./model-painter.ts";
import type { StagePainter } from "./stage-painter.ts";

/** The view the scene is laid out in (the native renderer's). */
const VIEW_WIDTH = 320;
const VIEW_HEIGHT = 240;

/** What the match draws under everything: the native renderer's backdrop (`darkBg`). */
const BACKDROP: readonly [number, number, number, number] = [
  18 / 255,
  20 / 255,
  32 / 255,
  1,
];

const BYTES_PER_FLOAT = 4;

const VERTEX_SHADER = `#version 300 es
layout(location = 0) in vec2 pos;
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
`;

// Ikemen GO's sprite shader, in its order (sprite_lib.frag.glsl:139-150), as
// the native renderer's. The third number of `vPlace` is the width of a
// trapezoid at the pixel's row, the first being then the distance from its left
// edge: their quotient is the place in the row, as Ikemen GO works it at every
// pixel (src/shaders/sprite.frag.glsl:81-89 @ v1.0.0). It is 0 for any other quad.
const FRAGMENT_SHADER = `#version 300 es
precision highp float;
in vec3 vPlace;
in vec4 vColor;
uniform sampler2D tex;
uniform int mode;
uniform vec3 palAdd;
uniform vec3 palMul;
uniform float palGray;
uniform float palHue;
uniform int palInvert;
out vec4 frag;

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

void main() {
  vec2 vUV = vPlace.xy;
  if (vPlace.z != 0.0) {
    vUV.x = vPlace.x / vPlace.z;
  }
  if (mode == 0) {
    frag = vColor;
  } else if (mode == 1) {
    frag = texture(tex, vUV) * vColor;
  } else if (mode == 3) {
    frag = vec4(vColor.rgb, vColor.a * texture(tex, vUV).a);
  } else if (mode == 5) {
    vec4 texel = texture(tex, vUV);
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
    vec4 texel = texture(tex, vUV);
    float grey = (texel.r + texel.g + texel.b) / 3.0;
    frag = vec4(vec3(grey) * vColor.rgb, texel.a * vColor.a);
  }
}
`;

/** A WebGL2 context and the canvas it draws on. */
export interface MatchSurface {
  canvas: HTMLCanvasElement | OffscreenCanvas;
  gl: WebGL2RenderingContext;
}

export interface MatchGlOptions {
  /** The size of the canvas, the match canvas's. */
  view: { width: number; height: number };
  /** Told once when the painter cannot draw: no WebGL2, or a shader that does not build. */
  onProblem: (message: string) => void;
  /** Creates the canvas and its WebGL2 context, or null without WebGL2. */
  createSurface?: (width: number, height: number) => MatchSurface | null;
}

export interface MatchGl {
  /** Whether the painter can draw: it has a context that is not lost. */
  readonly ready: boolean;
  /** Keeps a sprite the core handed over, as a texture. */
  addSprite(sprite: MatchSprite): void;
  /** Gives the painter the 3D stage's model to draw where the scene names it (`frame` gives what each paint changes); null takes it away, freeing its GPU memory. The painter is built on this context: `context()` gives it. */
  setStage(
    painter: StagePainter | null,
    frame?: () => StageModelFrame | null,
  ): void;
  /** The WebGL2 context the match is drawn with, null when there is none. */
  context(): WebGL2RenderingContext | null;
  /** Forgets every sprite: the match is over. */
  clearSprites(): void;
  /** Whether the page has the sprite (a scene op that names another is skipped). */
  hasSprite(
    sheet: number,
    group: number,
    image: number,
    remap: { group: number; item: number } | null,
  ): boolean;
  /**
   * Draws the scene; `body` draws a 3D body of the scene on this context and gives its picture, and is asked for each of them (`slot` counts them) before anything of the scene is drawn. Returns the canvas it drew on, or null when it cannot draw.
   * At the marker of a lifebar layer it hands the canvas drawn so far to `lifebar` (which copies it where it paints the lifebar's runs of that layer, and says whether it did: a layer with no run costs nothing), then clears it to transparent and goes on: what follows is drawn over the lifebar when the canvas is copied again. A subtraction, which needs the backdrop, has none to work on in those later parts.
   */
  paint(
    scene: Scene,
    body: (index: number, slot: number) => BodyPicture | null,
    lifebar?: (layer: number, canvas: CanvasImageSource) => boolean,
  ): CanvasImageSource | null;
  /** Frees the GPU memory. */
  dispose(): void;
}

function defaultSurface(width: number, height: number): MatchSurface | null {
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const gl = canvas.getContext("webgl2", {
    alpha: true,
    antialias: false,
    depth: true,
    stencil: false,
    preserveDrawingBuffer: false,
  });
  if (gl === null) return null;
  return { canvas, gl };
}

function textureKey(
  sheet: number,
  group: number,
  image: number,
  remap: { group: number; item: number } | null,
): string {
  if (remap === null) return `${sheet},${group},${image}`;
  return `${sheet},${group},${image},${remap.group},${remap.item}`;
}

interface Stored {
  sprite: MatchSprite;
  texture: WebGLTexture | null;
}

interface Programs {
  program: WebGLProgram;
  proj: WebGLUniformLocation | null;
  mode: WebGLUniformLocation | null;
  palAdd: WebGLUniformLocation | null;
  palMul: WebGLUniformLocation | null;
  palGray: WebGLUniformLocation | null;
  palHue: WebGLUniformLocation | null;
  palInvert: WebGLUniformLocation | null;
  vao: WebGLVertexArrayObject | null;
  vbo: WebGLBuffer | null;
  bodyVao: WebGLVertexArrayObject | null;
  bodyVbo: WebGLBuffer | null;
}

/** The six vertices of the quad a 3D body's picture is drawn with, over the whole view (its first row is the bottom one). */
function bodyVertices(): Float32Array {
  const [x0, y0, x1, y1, x2, y2, x3, y3] = BODY_QUAD.quad as [
    number,
    number,
    number,
    number,
    number,
    number,
    number,
    number,
  ];
  const white = BODY_QUAD.colour;
  const corner = (x: number, y: number, u: number, v: number) => [
    x,
    y,
    u,
    v,
    0,
    ...white,
  ];
  return new Float32Array([
    ...corner(x0, y0, 0, 1),
    ...corner(x1, y1, 1, 1),
    ...corner(x2, y2, 1, 0),
    ...corner(x0, y0, 0, 1),
    ...corner(x2, y2, 1, 0),
    ...corner(x3, y3, 0, 0),
  ]);
}

/** The part two boxes (x, y, width, height) share, empty when none. */
function intersection(
  a: readonly [number, number, number, number],
  b: readonly [number, number, number, number],
): [number, number, number, number] {
  const x = Math.max(a[0], b[0]);
  const y = Math.max(a[1], b[1]);
  return [
    x,
    y,
    Math.max(0, Math.min(a[0] + a[2], b[0] + b[2]) - x),
    Math.max(0, Math.min(a[1] + a[3], b[1] + b[3]) - y),
  ];
}

export function createMatchGl(options: MatchGlOptions): MatchGl {
  const createSurface = options.createSurface ?? defaultSurface;
  const builder = createBatchBuilder<WebGLTexture>();
  const sprites = new Map<string, Stored>();
  let surface: MatchSurface | null = null;
  let programs: Programs | null = null;
  // The pictures of the frame's 3D bodies, in the scene's order.
  const bodies: (BodyPicture | null)[] = [];
  let lost = false;
  let reported = false;
  let stage: {
    painter: StagePainter;
    frame: () => StageModelFrame | null;
  } | null = null;

  function problem(message: string): void {
    if (reported) return;
    reported = true;
    options.onProblem(message);
  }

  function compile(
    gl: WebGL2RenderingContext,
    type: number,
    source: string,
  ): WebGLShader | null {
    const shader = gl.createShader(type);
    if (shader === null) return null;
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    if (gl.getShaderParameter(shader, gl.COMPILE_STATUS) !== true) {
      problem(
        `The match painter's shader does not build: ${gl.getShaderInfoLog(shader) ?? ""}`,
      );
      return null;
    }
    return shader;
  }

  function vertexArray(
    gl: WebGL2RenderingContext,
    buffer: WebGLBuffer | null,
  ): WebGLVertexArrayObject | null {
    const vao = gl.createVertexArray();
    gl.bindVertexArray(vao);
    gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
    const stride = FLOATS_PER_VERTEX * BYTES_PER_FLOAT;
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 2, gl.FLOAT, false, stride, 0);
    gl.enableVertexAttribArray(1);
    gl.vertexAttribPointer(1, 3, gl.FLOAT, false, stride, 2 * BYTES_PER_FLOAT);
    gl.enableVertexAttribArray(2);
    gl.vertexAttribPointer(2, 4, gl.FLOAT, false, stride, 5 * BYTES_PER_FLOAT);
    return vao;
  }

  function buildPrograms(gl: WebGL2RenderingContext): Programs | null {
    const vertex = compile(gl, gl.VERTEX_SHADER, VERTEX_SHADER);
    const fragment = compile(gl, gl.FRAGMENT_SHADER, FRAGMENT_SHADER);
    const program = gl.createProgram();
    if (vertex === null || fragment === null || program === null) return null;
    gl.attachShader(program, vertex);
    gl.attachShader(program, fragment);
    gl.linkProgram(program);
    if (gl.getProgramParameter(program, gl.LINK_STATUS) !== true) {
      problem(
        `The match painter's shader does not link: ${gl.getProgramInfoLog(program) ?? ""}`,
      );
      return null;
    }
    gl.useProgram(program);
    gl.uniform1i(gl.getUniformLocation(program, "tex"), 0);
    const vbo = gl.createBuffer();
    const vao = vertexArray(gl, vbo);
    const bodyVbo = gl.createBuffer();
    const bodyVao = vertexArray(gl, bodyVbo);
    gl.bufferData(gl.ARRAY_BUFFER, bodyVertices(), gl.STATIC_DRAW);
    return {
      program,
      proj: gl.getUniformLocation(program, "proj"),
      mode: gl.getUniformLocation(program, "mode"),
      palAdd: gl.getUniformLocation(program, "palAdd"),
      palMul: gl.getUniformLocation(program, "palMul"),
      palGray: gl.getUniformLocation(program, "palGray"),
      palHue: gl.getUniformLocation(program, "palHue"),
      palInvert: gl.getUniformLocation(program, "palInvert"),
      vao,
      vbo,
      bodyVao,
      bodyVbo,
    };
  }

  function configureTexture(
    gl: WebGL2RenderingContext,
    texture: WebGLTexture | null,
  ): void {
    gl.bindTexture(gl.TEXTURE_2D, texture);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
  }

  function upload(
    gl: WebGL2RenderingContext,
    sprite: MatchSprite,
  ): WebGLTexture | null {
    const texture = gl.createTexture();
    configureTexture(gl, texture);
    gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1);
    gl.texImage2D(
      gl.TEXTURE_2D,
      0,
      gl.RGBA,
      sprite.width,
      sprite.height,
      0,
      gl.RGBA,
      gl.UNSIGNED_BYTE,
      sprite.pixels,
    );
    return texture;
  }

  function open(): void {
    surface = createSurface(options.view.width, options.view.height);
    if (surface === null) {
      problem("This browser has no WebGL2, which the match is drawn with.");
      return;
    }
    programs = buildPrograms(surface.gl);
    const { canvas } = surface;
    canvas.addEventListener("webglcontextlost", (event) => {
      event.preventDefault();
      lost = true;
    });
    canvas.addEventListener("webglcontextrestored", () => {
      if (surface === null) return;
      programs = buildPrograms(surface.gl);
      for (const stored of sprites.values())
        stored.texture = upload(surface.gl, stored.sprite);
      lost = false;
    });
  }

  open();

  function ready(): boolean {
    return surface !== null && programs !== null && !lost;
  }

  /** Set while the canvas is drawn over a transparent backdrop (after a lifebar layer): the alpha then accumulates what is drawn, as a canvas of premultiplied alpha reads it. */
  let transparent = false;

  function applyBlend(gl: WebGL2RenderingContext, blend: number): void {
    if (transparent) {
      applyTransparentBlend(gl, blend);
      return;
    }
    switch (blend) {
      case BLEND.ADD:
        gl.blendEquation(gl.FUNC_ADD);
        gl.blendFuncSeparate(gl.SRC_ALPHA, gl.ONE, gl.ZERO, gl.ONE);
        break;
      case BLEND.SUB:
        gl.blendEquation(gl.FUNC_REVERSE_SUBTRACT);
        gl.blendFuncSeparate(gl.SRC_ALPHA, gl.ONE, gl.ZERO, gl.ONE);
        break;
      case BLEND.DARKEN:
        gl.blendEquation(gl.FUNC_ADD);
        gl.blendFuncSeparate(gl.ZERO, gl.ONE_MINUS_SRC_ALPHA, gl.ZERO, gl.ONE);
        break;
      default:
        gl.blendEquation(gl.FUNC_ADD);
        gl.blendFuncSeparate(
          gl.SRC_ALPHA,
          gl.ONE_MINUS_SRC_ALPHA,
          gl.ZERO,
          gl.ONE,
        );
        break;
    }
  }

  /** The blends over a transparent canvas, of premultiplied alpha: a normal draw and a darkening hide what the canvas is put over by their opacity, an addition hides nothing of it; a subtraction has nothing to take from. */
  function applyTransparentBlend(
    gl: WebGL2RenderingContext,
    blend: number,
  ): void {
    switch (blend) {
      case BLEND.ADD:
        gl.blendEquation(gl.FUNC_ADD);
        gl.blendFuncSeparate(gl.SRC_ALPHA, gl.ONE, gl.ZERO, gl.ONE);
        break;
      case BLEND.SUB:
        gl.blendEquation(gl.FUNC_ADD);
        gl.blendFuncSeparate(gl.ZERO, gl.ONE, gl.ZERO, gl.ONE);
        break;
      case BLEND.DARKEN:
        gl.blendEquation(gl.FUNC_ADD);
        gl.blendFuncSeparate(
          gl.ZERO,
          gl.ONE_MINUS_SRC_ALPHA,
          gl.ONE,
          gl.ONE_MINUS_SRC_ALPHA,
        );
        break;
      default:
        gl.blendEquation(gl.FUNC_ADD);
        gl.blendFuncSeparate(
          gl.SRC_ALPHA,
          gl.ONE_MINUS_SRC_ALPHA,
          gl.ONE,
          gl.ONE_MINUS_SRC_ALPHA,
        );
        break;
    }
  }

  function drawBatch(
    gl: WebGL2RenderingContext,
    p: Programs,
    batch: Batch<WebGLTexture>,
    state: { blend: number },
  ): void {
    if (batch.blend !== state.blend) {
      applyBlend(gl, batch.blend);
      state.blend = batch.blend;
    }
    gl.uniform1i(p.mode, batch.mode);
    if (batch.mode === MODE.PAL_FX && batch.tint !== null) {
      const t = batch.tint;
      gl.uniform3f(p.palAdd, t.add[0], t.add[1], t.add[2]);
      gl.uniform3f(p.palMul, t.mul[0], t.mul[1], t.mul[2]);
      gl.uniform1f(p.palGray, t.gray);
      gl.uniform1f(p.palHue, t.hue);
      gl.uniform1i(p.palInvert, t.invert ? 1 : 0);
    }
    if (batch.texture !== null) gl.bindTexture(gl.TEXTURE_2D, batch.texture);
    gl.drawArrays(gl.TRIANGLES, batch.first, batch.count);
  }

  /** The canvas pixels a clip window cuts to, from the bottom left. */
  function scissorBox(
    rect: readonly [number, number, number, number],
  ): [number, number, number, number] {
    const sx = Math.fround(options.view.width / VIEW_WIDTH);
    const sy = Math.fround(options.view.height / VIEW_HEIGHT);
    const [x, y, width, height] = rect;
    return [
      Math.trunc(Math.fround(x * sx)),
      options.view.height - Math.trunc(Math.fround((y + height) * sy)),
      Math.trunc(Math.fround(Math.max(width, 0) * sx)),
      Math.trunc(Math.fround(Math.max(height, 0) * sy)),
    ];
  }

  function scissor(
    gl: WebGL2RenderingContext,
    rect: readonly [number, number, number, number] | null,
  ): void {
    if (rect === null) {
      gl.disable(gl.SCISSOR_TEST);
      return;
    }
    gl.enable(gl.SCISSOR_TEST);
    gl.scissor(...scissorBox(rect));
  }

  /** Lays a 3D body's picture where it is, within the clip window. */
  function drawBody(
    gl: WebGL2RenderingContext,
    p: Programs,
    picture: BodyPicture | null,
    clip: readonly [number, number, number, number] | null,
    state: { blend: number },
  ): void {
    if (picture === null) return;
    const [x, y, width, height] = picture.rect;
    let box: [number, number, number, number] = [x, y, width, height];
    if (clip !== null) box = intersection(box, scissorBox(clip));
    // The picture's colour is premultiplied, unlike a sprite's.
    gl.blendEquation(gl.FUNC_ADD);
    if (transparent) gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
    else gl.blendFuncSeparate(gl.ONE, gl.ONE_MINUS_SRC_ALPHA, gl.ZERO, gl.ONE);
    state.blend = -1;
    gl.bindVertexArray(p.bodyVao);
    gl.uniform1i(p.mode, MODE.TEXTURE);
    gl.bindTexture(gl.TEXTURE_2D, picture.texture);
    gl.enable(gl.SCISSOR_TEST);
    gl.scissor(...box);
    gl.drawArrays(gl.TRIANGLES, 0, 6);
    scissor(gl, clip);
    gl.bindVertexArray(p.vao);
  }

  return {
    get ready() {
      return ready();
    },
    addSprite(sprite) {
      const key = textureKey(
        sprite.sheet,
        sprite.group,
        sprite.image,
        sprite.remapGroup < 0
          ? null
          : { group: sprite.remapGroup, item: sprite.remapItem },
      );
      const texture =
        surface !== null && ready() ? upload(surface.gl, sprite) : null;
      sprites.set(key, { sprite, texture });
    },
    setStage(painter, frame) {
      stage?.painter.dispose();
      stage =
        painter === null ? null : { painter, frame: frame ?? (() => null) };
    },
    context() {
      return surface === null || lost ? null : surface.gl;
    },
    clearSprites() {
      stage?.painter.dispose();
      stage = null;
      if (surface !== null && !lost) {
        for (const stored of sprites.values()) {
          if (stored.texture !== null) surface.gl.deleteTexture(stored.texture);
        }
      }
      sprites.clear();
    },
    hasSprite(sheet, group, image, remap) {
      return sprites.has(textureKey(sheet, group, image, remap));
    },
    paint(scene, body, lifebar) {
      if (surface === null || programs === null || lost) return null;
      const gl = surface.gl;
      const p = programs;
      const built = builder.build(
        scene,
        (sheet, group, image, remap) =>
          sprites.get(textureKey(sheet, group, image, remap))?.texture ??
          undefined,
      );
      bodies.length = 0;
      for (const command of built.commands) {
        if (command.kind === "body")
          bodies.push(body(command.body, bodies.length));
      }
      gl.viewport(0, 0, options.view.width, options.view.height);
      gl.disable(gl.SCISSOR_TEST);
      gl.clearColor(BACKDROP[0], BACKDROP[1], BACKDROP[2], BACKDROP[3]);
      gl.clear(gl.COLOR_BUFFER_BIT);
      gl.disable(gl.DEPTH_TEST);
      gl.enable(gl.BLEND);
      gl.useProgram(p.program);
      gl.activeTexture(gl.TEXTURE0);
      // Maps x 0..320 and y 0..240 (down) to the canvas.
      gl.uniformMatrix4fv(p.proj, false, [
        2 / VIEW_WIDTH,
        0,
        0,
        0,
        0,
        -2 / VIEW_HEIGHT,
        0,
        0,
        0,
        0,
        -1,
        0,
        -1,
        1,
        0,
        1,
      ]);
      gl.bindVertexArray(p.vao);
      gl.bindBuffer(gl.ARRAY_BUFFER, p.vbo);
      gl.bufferData(
        gl.ARRAY_BUFFER,
        built.vertices.subarray(0, built.vertexCount * FLOATS_PER_VERTEX),
        gl.STREAM_DRAW,
      );
      if (stage !== null && built.commands.some((c) => c.kind === "stage")) {
        const changes = stage.frame();
        if (changes !== null) stage.painter.beginFrame(changes);
      }
      const state = { blend: -1 };
      transparent = false;
      applyBlend(gl, BLEND.NORMAL);
      state.blend = BLEND.NORMAL;
      let clip: readonly [number, number, number, number] | null = null;
      let laid = 0;
      for (const command of built.commands) {
        if (command.kind === "draw") drawBatch(gl, p, command, state);
        else if (command.kind === "clip") {
          clip = command.rect;
          scissor(gl, clip);
        } else if (command.kind === "stage") {
          if (stage !== null) {
            stage.painter.draw(command.front);
            // The sprite batch's state, which the model's draw changed.
            gl.useProgram(p.program);
            gl.bindVertexArray(p.vao);
            gl.bindBuffer(gl.ARRAY_BUFFER, p.vbo);
            gl.activeTexture(gl.TEXTURE0);
            gl.enable(gl.BLEND);
            state.blend = -1;
            applyBlend(gl, BLEND.NORMAL);
            state.blend = BLEND.NORMAL;
            scissor(gl, clip);
          }
        } else if (command.kind === "body")
          drawBody(gl, p, bodies[laid++] ?? null, clip, state);
        else if (lifebar !== undefined) {
          // The lifebar's layer goes over what is drawn so far; the canvas
          // goes on transparent, to be put over the lifebar by the caller.
          gl.disable(gl.SCISSOR_TEST);
          if (lifebar(command.layer, surface.canvas)) {
            gl.clearColor(0, 0, 0, 0);
            gl.clear(gl.COLOR_BUFFER_BIT);
            transparent = true;
            applyBlend(gl, BLEND.NORMAL);
            state.blend = BLEND.NORMAL;
          }
          scissor(gl, clip);
        }
      }
      transparent = false;
      gl.disable(gl.SCISSOR_TEST);
      return surface.canvas;
    },
    dispose() {
      this.clearSprites();
      surface = null;
      programs = null;
    },
  };
}
