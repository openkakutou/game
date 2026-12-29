import { describe, expect, it, vi } from "vitest";
import type { ModelMesh, SceneBody } from "../wasm/core-types.ts";
import { MESH_STRIDE } from "../wasm/core-types.ts";
import { createModelPainter } from "./model-painter.ts";

interface Call {
  name: string;
  args: unknown[];
}

/** A WebGL2 stand-in: GL constants are distinct numbers, calls are recorded, objects are tagged. */
function fakeGl(options: { compiles?: boolean } = {}) {
  const calls: Call[] = [];
  const constants = new Map<string, number>();
  let objects = 0;
  const creators = new Set([
    "createShader",
    "createProgram",
    "createBuffer",
    "createTexture",
    "createVertexArray",
    "createFramebuffer",
    "createRenderbuffer",
  ]);
  const listeners = new Map<string, () => void>();
  const canvas = {
    addEventListener: (type: string, f: () => void) => listeners.set(type, f),
  };
  const gl = new Proxy({} as Record<string, unknown>, {
    get(_target, name: string) {
      if (/^[A-Z0-9_]+$/.test(name)) {
        if (!constants.has(name)) constants.set(name, 1000 + constants.size);
        return constants.get(name);
      }
      if (name === "canvas") return canvas;
      return (...args: unknown[]) => {
        calls.push({ name, args });
        if (creators.has(name)) return { kind: name, id: objects++ };
        if (name === "getShaderParameter") return options.compiles ?? true;
        if (name === "getProgramParameter") return true;
        if (name === "getUniformLocation") return { uniform: args[1] };
        if (name === "getShaderInfoLog") return "syntax error";
        return undefined;
      };
    },
  }) as unknown as WebGL2RenderingContext;
  const constant = (name: string) => constants.get(name);
  const named = (name: string) => calls.filter((c) => c.name === name);
  const restored = () => listeners.get("webglcontextrestored")?.();
  return { gl, calls, constant, named, restored };
}

function setup(glOptions: { compiles?: boolean } = {}) {
  const fake = fakeGl(glOptions);
  const onProblem = vi.fn();
  const painter = createModelPainter({
    view: { width: 640, height: 480 },
    onProblem,
    context: () => fake.gl,
  });
  return { fake, onProblem, painter };
}

/** A triangle (0,0,0) (1,0,0) (0,1,0) held by joint 0. */
function triangle(joint = 0): Float32Array {
  const vertices = new Float32Array(3 * MESH_STRIDE);
  vertices[MESH_STRIDE] = 1;
  vertices[2 * MESH_STRIDE + 1] = 1;
  for (let v = 0; v < 3; v++) {
    vertices[v * MESH_STRIDE + 6] = joint;
    vertices[v * MESH_STRIDE + 10] = 1;
  }
  return vertices;
}

const primitive = (extra: Partial<ModelMesh["primitives"][number]> = {}) => ({
  vertices: triangle(),
  indices: new Uint32Array([0, 1, 2]),
  baseColor: new Float32Array([1, 0.5, 0.25, 1]),
  texture: null,
  texWidth: 0,
  texHeight: 0,
  ...extra,
});

/** A mesh of the primitives, whose skin has `jointCount` joints. */
function meshOf(
  primitives: ModelMesh["primitives"],
  extra: Partial<ModelMesh> = {},
): ModelMesh {
  return {
    jointCount: 1,
    primitives,
    cartoon: false,
    outline: 0,
    vertexShader: "the vertex shader",
    fragmentShader: "the fragment shader",
    ...extra,
  };
}

/** A body of the model of `sheet` whose picture is 80 x 100 pixels of the 320 x 240 view. */
function bodyOf(sheet: number, extra: Partial<SceneBody> = {}): SceneBody {
  return {
    sheet,
    matrix: Array.from({ length: 16 }, (_, i) => i),
    width: 80,
    height: 100,
    skin: 0,
    skinLength: 12,
    ...extra,
  };
}

const skinOf = (joints: number) => new Float32Array(12 * joints);

describe("createModelPainter", () => {
  it("builds the shaders the core hands over with the mesh", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()]));

    const sources = fake.named("shaderSource").map((c) => c.args[1] as string);
    expect(sources).toHaveLength(2);
    expect(sources[0]?.startsWith("#version 300 es\n")).toBe(true);
    expect(sources[0]).toContain("the vertex shader");
    expect(sources[1]?.startsWith("#version 300 es\n")).toBe(true);
    expect(sources[1]).toContain("the fragment shader");
  });

  it("uploads each primitive's buffers once however many frames are drawn", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive(), primitive()]));

    for (let frame = 0; frame < 3; frame++) {
      painter.startFrame();
      painter.draw(0, bodyOf(1), skinOf(1));
    }

    expect(fake.named("bufferData")).toHaveLength(4); // vertices + indices of 2 primitives
    expect(fake.named("texImage2D")).toHaveLength(2); // the white texture and the picture
  });

  it("draws one indexed triangle list per primitive with 32-bit indices", () => {
    const { fake, painter } = setup();
    const six = primitive({ indices: new Uint32Array([0, 1, 2, 2, 1, 0]) });
    painter.addModel(1, meshOf([primitive(), six]));

    painter.draw(0, bodyOf(1), skinOf(1));

    const draws = fake.named("drawElements");
    expect(draws.map((d) => d.args[1])).toEqual([3, 6]);
    expect(draws[0]?.args[0]).toBe(fake.constant("TRIANGLES"));
    expect(draws[0]?.args[2]).toBe(fake.constant("UNSIGNED_INT"));
  });

  it("clears colour and depth once per body drawn, before its first triangle", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()]));
    painter.addModel(2, meshOf([primitive()]));

    painter.draw(0, bodyOf(1), skinOf(1));
    painter.draw(1, bodyOf(2), skinOf(1));

    const order = fake.calls
      .map((c) => c.name)
      .filter((n) => n === "clear" || n === "drawElements");
    expect(order).toEqual(["clear", "drawElements", "clear", "drawElements"]);
    expect(fake.named("clear")[0]?.args[0]).toBe(
      (fake.constant("COLOR_BUFFER_BIT") as number) |
        (fake.constant("DEPTH_BUFFER_BIT") as number),
    );
  });

  it("passes the core's matrix and the skin to the shader as they are", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()], { jointCount: 2 }));
    const body = bodyOf(1);
    const skin = skinOf(2);

    painter.draw(0, body, skin);

    const sent = fake.named("uniform4fv");
    expect(sent.map((c) => c.args)).toEqual([[{ uniform: "bones" }, skin]]);
    expect(fake.named("uniformMatrix4fv").map((c) => c.args)).toEqual([
      [{ uniform: "picture" }, false, body.matrix],
    ]);
  });

  it("draws the outline of a cartoon model, then the model over it", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()], { cartoon: true, outline: 0.5 }));

    painter.draw(0, bodyOf(1), skinOf(1));

    const steps = fake.calls
      .filter((c) => c.name === "uniform1f" || c.name === "drawElements")
      .map((c) => (c.name === "uniform1f" ? c.args : c.name));
    expect(steps).toEqual([
      [{ uniform: "grow" }, 0.5],
      "drawElements",
      [{ uniform: "grow" }, 0],
      "drawElements",
    ]);
    const cartoon = fake
      .named("uniform1i")
      .find((c) => (c.args[0] as { uniform: string }).uniform === "cartoon");
    expect(cartoon?.args[1]).toBe(1);
  });

  it("uploads a primitive's texture with its own size and binds it for that primitive only", () => {
    const { fake, painter } = setup();
    const pixels = new Uint8Array(4 * 2 * 4);
    painter.addModel(
      1,
      meshOf([
        primitive({ texture: pixels, texWidth: 4, texHeight: 2 }),
        primitive(),
      ]),
    );

    const uploads = fake.named("texImage2D");
    const own = uploads.find((c) => c.args[8] === pixels);
    expect(own?.args.slice(3, 5)).toEqual([4, 2]);
    painter.draw(0, bodyOf(1), skinOf(1));
    const bound = fake.named("bindTexture").map((c) => c.args[1]);
    // texture of primitive 0 then the white one of primitive 1 (two draws).
    expect(bound.slice(-2)[0]).not.toBe(bound.slice(-2)[1]);
  });

  it("draws each body of a frame on a texture of its own, two pixels for one of the canvas", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()]));

    painter.startFrame();
    const first = painter.draw(0, bodyOf(1), skinOf(1));
    const second = painter.draw(1, bodyOf(1), skinOf(1));
    painter.startFrame();
    const again = painter.draw(0, bodyOf(1), skinOf(1));

    expect(first).not.toBeNull();
    expect(second).not.toBe(first);
    expect(again).toBe(first);
    // 80 x 100 in the view, twice that on a 640 x 480 canvas, twice again for the detail.
    expect(fake.named("viewport").map((c) => c.args)).toEqual(
      Array.from({ length: 3 }, () => [0, 0, 320, 400]),
    );
    expect(fake.named("renderbufferStorage")).toHaveLength(1);
    // The match's own picture comes next.
    expect(fake.named("bindFramebuffer").at(-1)?.args[1]).toBeNull();
  });

  it("keeps the textures of two bodies of different sizes when they change places", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()]));
    const small = bodyOf(1);
    const large = bodyOf(1, { width: 160 });
    painter.startFrame();
    const ofSmall = painter.draw(0, small, skinOf(1));
    const ofLarge = painter.draw(1, large, skinOf(1));
    const made = fake.named("texImage2D").length;

    painter.startFrame();

    expect(painter.draw(0, large, skinOf(1))).toBe(ofLarge);
    expect(painter.draw(1, small, skinOf(1))).toBe(ofSmall);
    expect(fake.named("texImage2D")).toHaveLength(made);
  });

  it("frees a texture that has shown nothing for 60 frames", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()]));
    painter.startFrame();
    painter.draw(0, bodyOf(1), skinOf(1));
    const second = painter.draw(1, bodyOf(1), skinOf(1));
    for (let frame = 0; frame < 60; frame++) {
      painter.startFrame();
      painter.draw(0, bodyOf(1), skinOf(1));
    }
    expect(fake.named("deleteTexture")).toHaveLength(0);

    painter.startFrame();

    expect(fake.named("deleteTexture").map((c) => c.args[0])).toEqual([second]);
  });

  it("draws the bodies after the sixteenth with half the detail", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()]));

    painter.draw(15, bodyOf(1), skinOf(1));
    painter.draw(16, bodyOf(1), skinOf(1));

    expect(fake.named("viewport").map((c) => c.args)).toEqual([
      [0, 0, 320, 400],
      [0, 0, 160, 200],
    ]);
  });

  it("makes no picture longer than 2048 pixels, whatever the body's size", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()]));

    painter.draw(0, bodyOf(1, { width: 1000, height: 4000 }), skinOf(1));

    expect(fake.named("viewport")[0]?.args).toEqual([0, 0, 512, 2048]);
  });

  it("uploads the models again when the context comes back", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()]));
    painter.draw(0, bodyOf(1), skinOf(1));
    fake.calls.length = 0;

    fake.restored();

    expect(fake.named("bufferData")).toHaveLength(2);
    expect(painter.draw(0, bodyOf(1), skinOf(1))).not.toBeNull();
    expect(fake.named("renderbufferStorage")).toHaveLength(1);
  });

  it("frees the GPU objects of a model when the painter is cleared", () => {
    const { fake, painter } = setup();
    painter.addModel(1, meshOf([primitive()]));

    painter.clear();

    expect(painter.hasModel(1)).toBe(false);
    expect(fake.named("deleteVertexArray")).toHaveLength(1);
    expect(fake.named("deleteBuffer")).toHaveLength(2);
    expect(painter.draw(0, bodyOf(1), skinOf(1))).toBeNull();
  });

  it("reports once and accepts no model when WebGL2 is missing", () => {
    const onProblem = vi.fn();
    const painter = createModelPainter({
      view: { width: 640, height: 480 },
      onProblem,
      context: () => null,
    });

    expect(painter.addModel(1, meshOf([primitive()]))).toBe(false);
    expect(painter.addModel(2, meshOf([primitive()]))).toBe(false);

    expect(painter.hasModel(1)).toBe(false);
    expect(onProblem).toHaveBeenCalledTimes(1);
    expect(onProblem.mock.calls[0]?.[0]).toContain("WebGL2");
  });

  it("reports a shader that does not compile with the driver's message", () => {
    const { painter, onProblem } = setup({ compiles: false });

    expect(painter.addModel(1, meshOf([primitive()]))).toBe(false);

    expect(onProblem.mock.calls[0]?.[0]).toContain("syntax error");
  });

  it("refuses a model with more joints than the shader holds", () => {
    const { painter, onProblem } = setup();

    expect(painter.addModel(1, meshOf([primitive()], { jointCount: 65 }))).toBe(
      false,
    );

    expect(onProblem.mock.calls[0]?.[0]).toContain("65 joints");
  });

  it("draws nothing for a pose that does not fit the model, and says so once", () => {
    const { painter, onProblem } = setup();
    painter.addModel(1, meshOf([primitive()], { jointCount: 2 }));

    expect(painter.draw(0, bodyOf(1), skinOf(1))).toBeNull();
    expect(painter.draw(0, bodyOf(1), skinOf(1))).toBeNull();

    expect(onProblem).toHaveBeenCalledTimes(1);
  });
});
