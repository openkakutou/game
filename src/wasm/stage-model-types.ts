// Typed mirror of what the game core gives for a 3D stage
// (`native/cmd/core-wasm`, `stageModel` and `stageFrame`): the model's
// geometry once, then what each frame changes.

/** Where a texture's encoded image is in the `.glb` file, and its sampler (glTF enums). */
export interface StageModelTexture {
  offset: number;
  length: number;
  mag: number;
  min: number;
  wrapS: number;
  wrapT: number;
}

/** The loaded model: the geometry the painter uploads once. */
export interface StageModel {
  /** 18 floats a vertex (position, node, uv, colour, joints, weights). */
  vertices: Float32Array;
  indices: Uint32Array;
  /** 11 numbers a draw group: first index, index count, texture (-1: none), factor x4, alpha mode, cutoff, double sided, additive. */
  groups: Float32Array;
  /** How many of the groups come first, behind the fighters; the rest are in front. */
  backCount: number;
  textures: StageModelTexture[];
  /** The height of the matrix texture, 256 matrices a row. */
  matrixRows: number;
  vertexShader: string;
  fragmentShader: string;
}

/** What a frame of the model changes. The core gives the same object and arrays at each frame, written over: read it before the next one. */
export interface StageModelFrame {
  /** The camera's matrix, column-major. */
  viewProj: Float32Array;
  /** All the node and joint matrices when some moved; null when none did. */
  worlds: Float32Array | null;
  /** The rows of the matrix texture that changed: the first row and the number of rows of each run, one after the other. */
  rows: number[];
  /** Runs of vertices whose morphed values changed. */
  morphs: { first: number; count: number; data: Float32Array }[];
  /** The stage's PalFX: multiplied, then added. */
  mul: Float32Array;
  add: Float32Array;
}

export const GROUP_FIELDS = 11;
export const VERTEX_FLOATS = 18;
export const MATRICES_PER_ROW = 256;
