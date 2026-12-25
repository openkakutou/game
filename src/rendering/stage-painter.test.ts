import { describe, expect, it } from "vitest";
import type { StageModel, StageModelFrame } from "../wasm/stage-model-types.ts";
import { createStagePainter } from "./stage-painter.ts";

/** A WebGL2 context that records the calls the painter makes, answering what it asks for. */
function recordingGl() {
  const calls: [string, ...unknown[]][] = [];
  let next = 1;
  const handler: ProxyHandler<object> = {
    get(_target, name: string) {
      if (name === "getShaderParameter" || name === "getProgramParameter")
        return () => true;
      if (/^create/.test(name)) return () => ({ id: next++ });
      if (name === "getUniformLocation")
        return (_p: unknown, uniform: string) => uniform;
      if (name === "getShaderInfoLog" || name === "getProgramInfoLog")
        return () => "";
      if (name === name.toUpperCase()) return name;
      return (...args: unknown[]) => {
        calls.push([name, ...args]);
      };
    },
  };
  return {
    gl: new Proxy({}, handler) as unknown as WebGL2RenderingContext,
    calls,
  };
}

const group = (
  first: number,
  count: number,
  texture: number,
  extra: { add?: number; mode?: number; double?: number } = {},
) => [
  first,
  count,
  texture,
  1,
  0.5,
  0.25,
  1,
  extra.mode ?? 0,
  0.5,
  extra.double ?? 0,
  extra.add ?? 0,
];

function model(overrides: Partial<StageModel> = {}): StageModel {
  return {
    vertices: new Float32Array(18 * 4),
    indices: new Uint32Array(12),
    groups: new Float32Array([
      ...group(0, 3, 0),
      ...group(3, 3, 0, { add: 1 }),
      ...group(6, 3, -1),
      ...group(9, 3, 1), // in front
    ]),
    backCount: 3,
    textures: [
      {
        offset: 0,
        length: 1,
        mag: 9729,
        min: 9987,
        wrapS: 10497,
        wrapT: 33071,
      },
      {
        offset: 1,
        length: 1,
        mag: 9728,
        min: 9728,
        wrapS: 33648,
        wrapT: 10497,
      },
    ],
    matrixRows: 2,
    vertexShader: "void main(){}",
    fragmentShader: "void main(){}",
    ...overrides,
  };
}

const bitmap = () => ({ close() {} }) as unknown as ImageBitmap;

const frame = (worlds: Float32Array | null = null): StageModelFrame => ({
  viewProj: new Float32Array(16),
  worlds,
  rows: worlds === null ? [] : [0, 2],
  morphs: [],
  mul: new Float32Array([1, 1, 1]),
  add: new Float32Array([0, 0, 0]),
});

const named = (calls: [string, ...unknown[]][], name: string) =>
  calls.filter((c) => c[0] === name);

describe("createStagePainter", () => {
  it("draws the groups behind the fighters in order, with their own blend, factor and texture, over a cleared depth", () => {
    const { gl, calls } = recordingGl();
    const painter = createStagePainter(gl, model(), [bitmap(), bitmap()]);
    while (painter.pending() > 0) painter.uploadNext();
    painter.beginFrame(frame());
    calls.length = 0;

    painter.draw(false);

    const draws = named(calls, "drawElements");
    expect(draws.map((c) => [c[2], c[4]])).toEqual([
      [3, 0],
      [3, 12],
      [3, 24],
    ]);
    expect(named(calls, "clear")).toHaveLength(1);
    // The addition's own blend, then back to the normal one for the third group.
    const blends = named(calls, "blendFuncSeparate").map((c) => [c[1], c[2]]);
    expect(blends).toEqual([
      ["ONE", "ONE_MINUS_SRC_ALPHA"],
      ["ONE", "ONE"],
      ["ONE", "ONE_MINUS_SRC_ALPHA"],
    ]);
    // The third group has no texture: the shader is told so, once.
    const textured = named(calls, "uniform1i")
      .filter((c) => c[1] === "textured")
      .map((c) => c[2]);
    expect(textured).toEqual([1, 0]);
    expect(named(calls, "enable").some((c) => c[1] === "DEPTH_TEST")).toBe(
      true,
    );
    expect(calls.at(-2)?.slice(0, 2)).toEqual(["disable", "DEPTH_TEST"]);
  });

  it("draws the groups in front of the fighters apart, and nothing when a layer has none", () => {
    const { gl, calls } = recordingGl();
    const painter = createStagePainter(gl, model(), [bitmap(), bitmap()]);
    painter.beginFrame(frame());
    calls.length = 0;

    painter.draw(true);

    expect(named(calls, "drawElements").map((c) => c[4])).toEqual([36]);
    calls.length = 0;
    createStagePainter(gl, model({ backCount: 4 }), [bitmap(), bitmap()]).draw(
      true,
    );
    expect(named(calls, "drawElements")).toEqual([]);
  });

  it("binds a texture only when it changes, and draws a group without its image untextured", () => {
    const { gl, calls } = recordingGl();
    const painter = createStagePainter(gl, model(), [bitmap(), null]);
    while (painter.pending() > 0) painter.uploadNext();
    painter.beginFrame(frame());
    calls.length = 0;

    painter.draw(true); // texture 1, whose image could not be decoded

    const textured = named(calls, "uniform1i")
      .filter((c) => c[1] === "textured")
      .map((c) => c[2]);
    expect(textured).toEqual([0]);
  });

  it("sends the matrices only when they moved, and the morphed vertices at their place", () => {
    const { gl, calls } = recordingGl();
    const painter = createStagePainter(gl, model(), [bitmap(), bitmap()]);
    calls.length = 0;

    painter.beginFrame(frame(new Float32Array(16)));
    expect(named(calls, "texSubImage2D")).toHaveLength(1);
    painter.beginFrame(frame(null));
    expect(named(calls, "texSubImage2D")).toHaveLength(1);

    // Only the rows that changed, each run from its place in the matrices.
    const worlds = new Float32Array(16 * 256 * 4);
    calls.length = 0;
    painter.beginFrame({ ...frame(worlds), rows: [0, 1, 2, 2] });
    const uploads = named(calls, "texSubImage2D").map((c) => [
      c[4],
      c[6],
      c[9],
      c[10],
    ]);
    expect(uploads).toEqual([
      [0, 1, worlds, 0],
      [2, 2, worlds, 2 * 256 * 16],
    ]);

    const data = new Float32Array(18).fill(7);
    painter.beginFrame({ ...frame(), morphs: [{ first: 2, count: 1, data }] });
    const sub = named(calls, "bufferSubData");
    expect(sub).toHaveLength(1);
    expect(sub[0][2]).toBe(2 * 18 * 4);
    expect(sub[0][3]).toBe(data);
  });

  it("sets a uniform of the groups only when it changes", () => {
    const { gl, calls } = recordingGl();
    const alike = model({
      groups: new Float32Array([
        ...group(0, 3, 0),
        ...group(3, 3, 0),
        ...group(6, 3, 1),
        ...group(9, 3, 1, { double: 1, mode: 2 }),
      ]),
      backCount: 4,
    });
    const painter = createStagePainter(gl, alike, [bitmap(), bitmap()]);
    while (painter.pending() > 0) painter.uploadNext();
    painter.beginFrame(frame());
    calls.length = 0;

    painter.draw(false);

    const set = (uniform: string) =>
      calls.filter((c) => /^uniform/.test(c[0]) && c[1] === uniform).length;
    expect(
      ["factor", "cutoff", "textured", "mode", "doubleSided"].map(set),
    ).toEqual([1, 1, 1, 2, 2]);
    calls.length = 0;
    painter.draw(false); // the program keeps them, but another match may not
    expect(set("factor")).toBe(1);
  });

  it("uploads one texture a call, and has none before", () => {
    const { gl, calls } = recordingGl();
    const painter = createStagePainter(gl, model(), [bitmap(), bitmap()]);
    expect(painter.pending()).toBe(2);
    expect(named(calls, "texImage2D")).toHaveLength(1); // the matrices' own

    painter.uploadNext();

    expect(painter.pending()).toBe(1);
    expect(named(calls, "texImage2D")).toHaveLength(2);
    expect(named(calls, "generateMipmap")).toHaveLength(1);
  });

  it("closes the images it never uploaded when it is freed", () => {
    const { gl } = recordingGl();
    let closed = 0;
    const image = () => ({ close: () => closed++ }) as unknown as ImageBitmap;
    const painter = createStagePainter(gl, model(), [image(), image()]);
    painter.uploadNext(); // closes its image once uploaded

    painter.dispose();

    expect(closed).toBe(2);
  });

  it("frees what it made", () => {
    const { gl, calls } = recordingGl();
    const painter = createStagePainter(gl, model(), [bitmap(), bitmap()]);
    while (painter.pending() > 0) painter.uploadNext();
    calls.length = 0;

    painter.dispose();

    expect(named(calls, "deleteTexture")).toHaveLength(3); // two images and the matrices
    expect(named(calls, "deleteBuffer")).toHaveLength(2);
    expect(named(calls, "deleteProgram")).toHaveLength(1);
  });
});
