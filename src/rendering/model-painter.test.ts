import { describe, expect, it, vi } from "vitest";
import type { ModelMesh } from "../wasm/core-types.ts";
import { MESH_STRIDE } from "../wasm/core-types.ts";
import { createModelPainter } from "./model-painter.ts";

interface Call {
  name: string;
  args: unknown[];
}

/** A WebGL2 stand-in: GL constants are distinct numbers, calls are recorded, objects are tagged. */
function fakeGl(options: { compiles?: boolean; samples?: number } = {}) {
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
        if (name === "getParameter") return options.samples ?? 8;
        return undefined;
      };
    },
  }) as unknown as WebGL2RenderingContext;
  const constant = (name: string) => constants.get(name);
  const named = (name: string) => calls.filter((c) => c.name === name);
  const restored = () => listeners.get("webglcontextrestored")?.();
  return { gl, calls, constant, named, restored };
}

function setup(glOptions: { compiles?: boolean; samples?: number } = {}) {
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

/** Placement of a model at (160, 200) in a 320x240 view, scaled by 2 (what `Placement` gives facing right). */
const PLACEMENT = [2, 0, 0, 0, 0, -2, 0, 0, 0, 0, 2, 0, 160, 200, 0, 1];

function poseOf(joints: number): [Float32Array, Float32Array] {
  const { placement, skin } = pose(joints);
  return [placement, skin];
}

function pose(joints: number): { placement: Float32Array; skin: Float32Array } {
  // Each joint at rest, 0.25 to the right.
  const skin = new Float32Array(12 * joints).map((_, i) =>
    i % 12 === 3 ? 0.25 : i % 12 === 0 || i % 12 === 5 || i % 12 === 10 ? 1 : 0,
  );
  return { placement: new Float32Array(PLACEMENT), skin };
}

describe("createModelPainter", () => {
  it("uploads each primitive's buffers once however many frames are drawn", () => {
    const { fake, painter } = setup();
    painter.addModel(1, {
      jointCount: 2,
      primitives: [primitive(), primitive()],
    });

    for (let frame = 0; frame < 3; frame++) painter.draw(0, 1, ...poseOf(2), 1);

    expect(fake.named("bufferData")).toHaveLength(4); // vertices + indices of 2 primitives
    expect(fake.named("texImage2D")).toHaveLength(1); // the white texture only
  });

  it("draws one indexed triangle list per primitive with 32-bit indices", () => {
    const { fake, painter } = setup();
    const six = primitive({ indices: new Uint32Array([0, 1, 2, 2, 1, 0]) });
    painter.addModel(1, { jointCount: 1, primitives: [primitive(), six] });

    painter.draw(0, 1, ...poseOf(1), 1);

    const draws = fake.named("drawElements");
    expect(draws.map((d) => d.args[1])).toEqual([3, 6]);
    expect(draws[0]?.args[0]).toBe(fake.constant("TRIANGLES"));
    expect(draws[0]?.args[2]).toBe(fake.constant("UNSIGNED_INT"));
  });

  it("clears colour and depth once per model drawn, before its first triangle", () => {
    const { fake, painter } = setup();
    painter.addModel(1, { jointCount: 1, primitives: [primitive()] });
    painter.addModel(2, { jointCount: 1, primitives: [primitive()] });

    painter.draw(0, 1, ...poseOf(1), 1);
    painter.draw(1, 2, ...poseOf(1), 1);

    const order = fake.calls
      .map((c) => c.name)
      .filter((n) => n === "clear" || n === "drawElements");
    expect(order).toEqual(["clear", "drawElements", "clear", "drawElements"]);
    expect(fake.named("clear")[0]?.args[0]).toBe(
      (fake.constant("COLOR_BUFFER_BIT") as number) |
        (fake.constant("DEPTH_BUFFER_BIT") as number),
    );
  });

  it("passes the skin matrices to the shader as they are, in one call", () => {
    const { fake, painter } = setup();
    painter.addModel(1, { jointCount: 2, primitives: [primitive()] });
    const data = pose(2);

    painter.draw(0, 1, data.placement, data.skin, 1);

    const skin = fake
      .named("uniform4fv")
      .find((c) => (c.args[0] as { uniform: string }).uniform === "uSkin");
    const sent = skin?.args[1] as Float32Array;
    expect(sent).toHaveLength(24);
    expect(sent).toBe(data.skin);
    expect(fake.named("uniform4fv").filter((c) => c === skin)).toHaveLength(1);
  });

  it("multiplies the colours of the body by its light, not its opacity", () => {
    const { fake, painter } = setup();
    painter.addModel(1, { jointCount: 1, primitives: [primitive()] });

    painter.draw(0, 1, ...poseOf(1), 0.5);

    const colour = fake
      .named("uniform4f")
      .find((c) => (c.args[0] as { uniform: string }).uniform === "uBaseColor");
    expect(colour?.args.slice(1)).toEqual([0.5, 0.25, 0.125, 1]);
  });

  it("projects the placement into a 320x240 view with Y down and nearer fighters in front", () => {
    const { fake, painter } = setup();
    painter.addModel(1, { jointCount: 1, primitives: [primitive()] });

    painter.draw(0, 1, ...poseOf(1), 1);

    const matrix = fake
      .named("uniformMatrix4fv")
      .find((c) => (c.args[0] as { uniform: string }).uniform === "uClip");
    const clip = Array.from(matrix?.args[2] as Float32Array);
    // x: 2*2/320 per model unit, 2*160/320-1 = 0 at the origin.
    // y: -2*-2/240 per unit, 1-2*200/240 = -2/3 at the origin.
    // z: -2/1024 per unit: a larger z is nearer (smaller clip z).
    const expected = [
      0.0125,
      0,
      0,
      0,
      0,
      1 / 60,
      0,
      0,
      0,
      0,
      -2 / 1024,
      0,
      0,
      -2 / 3,
      0,
      1,
    ];
    expected.forEach((value, i) => expect(clip[i]).toBeCloseTo(value, 6));
  });

  it("uploads a primitive's texture with its own size and binds it for that primitive only", () => {
    const { fake, painter } = setup();
    const pixels = new Uint8Array(4 * 2 * 4);
    painter.addModel(1, {
      jointCount: 1,
      primitives: [
        primitive({ texture: pixels, texWidth: 4, texHeight: 2 }),
        primitive(),
      ],
    });

    const uploads = fake.named("texImage2D");
    const own = uploads.find((c) => c.args[8] === pixels);
    expect(own?.args.slice(3, 5)).toEqual([4, 2]);
    painter.draw(0, 1, ...poseOf(1), 1);
    const bound = fake.named("bindTexture").map((c) => c.args[1]);
    // texture of primitive 0 then the white one of primitive 1 (two draws).
    expect(bound.slice(-2)[0]).not.toBe(bound.slice(-2)[1]);
  });

  it("smooths each body on buffers made once, then copies it to the texture of its slot", () => {
    const { fake, painter } = setup();
    painter.addModel(1, { jointCount: 1, primitives: [primitive()] });
    painter.addModel(2, { jointCount: 1, primitives: [primitive()] });

    const first = painter.draw(0, 1, ...poseOf(1), 1);
    const second = painter.draw(1, 2, ...poseOf(1), 1);
    const again = painter.draw(0, 1, ...poseOf(1), 1);

    expect(first?.texture).toBeDefined();
    expect(second?.texture).not.toBe(first?.texture);
    expect(again?.texture).toBe(first?.texture);
    const buffers = fake.named("renderbufferStorageMultisample");
    expect(buffers.map((c) => [c.args[1], c.args[3], c.args[4]])).toEqual([
      [4, 640, 480],
      [4, 640, 480],
    ]);
    expect(fake.named("blitFramebuffer")).toHaveLength(3);
    // The match's own picture comes next.
    expect(fake.named("bindFramebuffer").at(-1)?.args[1]).toBeNull();
  });

  it("asks for no more samples than the GPU has", () => {
    const { fake, painter } = setup({ samples: 2 });
    painter.addModel(1, { jointCount: 1, primitives: [primitive()] });

    painter.draw(0, 1, ...poseOf(1), 1);

    expect(fake.named("renderbufferStorageMultisample")[0]?.args[1]).toBe(2);
  });

  it("clears, draws and copies the part of the view the body is in, and gives it", () => {
    const { fake, painter } = setup();
    painter.addModel(1, { jointCount: 1, primitives: [primitive()] });

    const picture = painter.draw(0, 1, ...poseOf(1), 1);

    // x from 160 + 2*0.25 to 160 + 2*1.25, y from 198 to 200, at 2 canvas pixels each, and 2 around; from the bottom.
    expect(picture?.rect).toEqual([319, 78, 8, 8]);
    expect(fake.named("scissor").at(-1)?.args).toEqual([319, 78, 8, 8]);
  });

  it("draws nothing for a body out of the view", () => {
    const { fake, painter } = setup();
    painter.addModel(1, { jointCount: 1, primitives: [primitive()] });
    const [placement, skin] = poseOf(1);
    placement[12] = -500;

    expect(painter.draw(0, 1, placement, skin, 1)).toBeNull();
    expect(fake.named("drawElements")).toHaveLength(0);
  });

  it("uploads the models again when the context comes back", () => {
    const { fake, painter } = setup();
    painter.addModel(1, { jointCount: 1, primitives: [primitive()] });
    painter.draw(0, 1, ...poseOf(1), 1);
    fake.calls.length = 0;

    fake.restored();

    expect(fake.named("bufferData")).toHaveLength(2);
    expect(painter.draw(0, 1, ...poseOf(1), 1)).not.toBeNull();
    expect(fake.named("renderbufferStorageMultisample")).toHaveLength(2);
  });

  it("frees the GPU objects of a model when the painter is cleared", () => {
    const { fake, painter } = setup();
    painter.addModel(1, { jointCount: 1, primitives: [primitive()] });

    painter.clear();

    expect(painter.hasModel(1)).toBe(false);
    expect(fake.named("deleteVertexArray")).toHaveLength(1);
    expect(fake.named("deleteBuffer")).toHaveLength(2);
    expect(painter.draw(0, 1, ...poseOf(1), 1)).toBeNull();
  });

  it("reports once and accepts no model when WebGL2 is missing", () => {
    const onProblem = vi.fn();
    const painter = createModelPainter({
      view: { width: 640, height: 480 },
      onProblem,
      context: () => null,
    });

    expect(
      painter.addModel(1, { jointCount: 1, primitives: [primitive()] }),
    ).toBe(false);
    expect(
      painter.addModel(2, { jointCount: 1, primitives: [primitive()] }),
    ).toBe(false);

    expect(painter.hasModel(1)).toBe(false);
    expect(onProblem).toHaveBeenCalledTimes(1);
    expect(onProblem.mock.calls[0]?.[0]).toContain("WebGL2");
  });

  it("reports a shader that does not compile with the driver's message", () => {
    const { painter, onProblem } = setup({ compiles: false });

    expect(
      painter.addModel(1, { jointCount: 1, primitives: [primitive()] }),
    ).toBe(false);

    expect(onProblem.mock.calls[0]?.[0]).toContain("syntax error");
  });

  it("refuses a model with more joints than the shader holds", () => {
    const { painter, onProblem } = setup();

    expect(
      painter.addModel(1, { jointCount: 65, primitives: [primitive()] }),
    ).toBe(false);

    expect(onProblem.mock.calls[0]?.[0]).toContain("65 joints");
  });

  it("draws nothing for a pose that does not fit the model, and says so once", () => {
    const { painter, onProblem } = setup();
    painter.addModel(1, { jointCount: 2, primitives: [primitive()] });

    expect(painter.draw(0, 1, ...poseOf(1), 1)).toBeNull();
    expect(painter.draw(0, 1, ...poseOf(1), 1)).toBeNull();

    expect(onProblem).toHaveBeenCalledTimes(1);
  });
});
