// The pixel arithmetic of the lifebar library's effects (its decision 007; the lifebar viewer's `pixel-effects.ts`),
// on RGBA bytes, so a canvas painter can apply what a 2D canvas has no
// operation for: a tint (hue, invert, grey, add, then multiply: the sprite
// shader of Ikemen GO). Colours go through floats
// from 0 to 1 and come back cut to a byte. Pure functions, no canvas.

/** The library's `lifebar.Tint`: hue a share of the wheel, add and mul in 0..1 units. */
export interface Tint {
  hue: number;
  invert: boolean;
  gray: number;
  add: [number, number, number];
  mul: [number, number, number];
}

function rgbToHsv(r: number, g: number, b: number): [number, number, number] {
  let px = b;
  let py = g;
  let pz = -1;
  let pw = 2 / 3;
  if (b <= g) {
    px = g;
    py = b;
    pz = 0;
    pw = -1 / 3;
  }
  let qx = px;
  const qy = py;
  let qz = pw;
  let qw = r;
  if (px <= r) {
    qx = r;
    qz = pz;
    qw = px;
  }
  const d = qx - Math.min(qw, qy);
  const e = 1e-10;
  return [Math.abs(qz + (qw - qy) / (6 * d + e)), d / (qx + e), qx];
}

function hsvToRgb(h: number, s: number, v: number): [number, number, number] {
  const out: [number, number, number] = [0, 0, 0];
  [1, 2 / 3, 1 / 3].forEach((k, i) => {
    const x = h + k;
    const p = Math.abs((x - Math.floor(x)) * 6 - 3);
    out[i] = v * (1 + s * (Math.min(Math.max(p - 1, 0), 1) - 1));
  });
  return out;
}

/** Applies `tint` in place to the colours of `rgba`; the alpha is left. */
export function tintPixels(rgba: Uint8ClampedArray, tint: Tint): void {
  for (let i = 0; i < rgba.length; i += 4) {
    let r = rgba[i] / 255;
    let g = rgba[i + 1] / 255;
    let b = rgba[i + 2] / 255;
    if (tint.hue !== 0) {
      const [h, s, v] = rgbToHsv(r, g, b);
      const turned = h + tint.hue;
      [r, g, b] = hsvToRgb(turned - Math.floor(turned), s, v);
    }
    if (tint.invert) {
      r = 1 - r;
      g = 1 - g;
      b = 1 - b;
    }
    const grey = (r + g + b) / 3;
    const keep = 1 - tint.gray;
    r = (grey + (r - grey) * keep + tint.add[0]) * tint.mul[0];
    g = (grey + (g - grey) * keep + tint.add[1]) * tint.mul[1];
    b = (grey + (b - grey) * keep + tint.add[2]) * tint.mul[2];
    rgba[i] = Math.min(Math.max(r, 0), 1) * 255;
    rgba[i + 1] = Math.min(Math.max(g, 0), 1) * 255;
    rgba[i + 2] = Math.min(Math.max(b, 0), 1) * 255;
  }
}

const mean = (v: [number, number, number]): number => (v[0] + v[1] + v[2]) / 3;

/** The tint of the grey pass of the "subtract then add" blend: grey colours, the mean add and multiply. */
export function greyOf(tint: Tint): Tint {
  const add = Math.round(mean(tint.add) * 1e6) / 1e6;
  const mul = Math.round(mean(tint.mul) * 1e6) / 1e6;
  return {
    hue: 0,
    invert: false,
    gray: 1,
    add: [add, add, add],
    mul: [mul, mul, mul],
  };
}

/** A copy of `image` (width x height pixels) with the tint applied, null when no canvas can be made. */
export function tintImage(
  image: CanvasImageSource,
  width: number,
  height: number,
  tint: Tint,
): CanvasImageSource | null {
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d", { willReadFrequently: true });
  if (ctx === null) return null;
  ctx.drawImage(image, 0, 0);
  const data = ctx.getImageData(0, 0, width, height);
  tintPixels(data.data, tint);
  ctx.putImageData(data, 0, 0);
  return canvas;
}
