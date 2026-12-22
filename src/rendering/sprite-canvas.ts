// A decoded sprite as an off-screen canvas, baked once per pixel buffer: a
// sprite is drawn every frame, and `putImageData` on the main canvas would
// redo its decoding each time. The sprite cache always returns the same array
// for a sprite it already resolved, so the array's identity is the key.
const baked = new WeakMap<Uint8Array, HTMLCanvasElement>();

/** The sprite's RGBA pixels as a canvas, or null when the browser gives no 2D context. */
export function spriteCanvas(
  pixels: Uint8Array,
  width: number,
  height: number,
): HTMLCanvasElement | null {
  const cached = baked.get(pixels);
  if (cached !== undefined) return cached;
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext("2d");
  if (context === null) return null;
  const clamped = new Uint8ClampedArray(pixels);
  context.putImageData(new ImageData(clamped, width, height), 0, 0);
  baked.set(pixels, canvas);
  return canvas;
}
