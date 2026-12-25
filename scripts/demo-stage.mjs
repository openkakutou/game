// A stage of our own for the content the web game ships with: a dojo at dusk,
// drawn here, pixel by pixel, so that it is ours to give (no art taken from
// anywhere). It makes the sprite sheet (SFF version 1, PCX pictures) and the
// definition `prepare-demo-content.mjs` writes into `public/stages/`.

export const STAGE_FILES = { def: "stages/dojo.def", sheet: "stages/dojo.sff" };

const WIDTH = 1100;
const SKY_HEIGHT = 420;
const HILLS_HEIGHT = 110;
const FLOOR_HEIGHT = 200;

/** An 8-bit picture: `pixels[y * width + x]` indexes `palette` (256 entries of [r, g, b]); index 0 is transparent. */
function picture(width, height, palette, pixelAt) {
  const pixels = new Uint8Array(width * height);
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) pixels[y * width + x] = pixelAt(x, y);
  }
  return { width, height, palette, pixels };
}

function mix(a, b, t) {
  return a.map((value, i) => Math.round(value + (b[i] - value) * t));
}

function paletteOf(colours) {
  const palette = Array.from({ length: 256 }, () => [0, 0, 0]);
  colours.forEach((colour, i) => {
    palette[i + 1] = colour;
  });
  return palette;
}

/** Dusk: a deep blue at the top, a warm orange at the horizon, in 64 steps. */
function sky() {
  const top = [24, 30, 74];
  const middle = [150, 70, 110];
  const horizon = [250, 170, 90];
  const steps = 64;
  const colours = Array.from({ length: steps }, (_, i) => {
    const t = i / (steps - 1);
    return t < 0.6
      ? mix(top, middle, t / 0.6)
      : mix(middle, horizon, (t - 0.6) / 0.4);
  });
  return picture(
    WIDTH,
    SKY_HEIGHT,
    paletteOf(colours),
    (_x, y) => 1 + Math.floor((y / (SKY_HEIGHT - 1)) * (steps - 1)),
  );
}

/** Far hills, two shades, over a transparent sky. */
function hills() {
  const palette = paletteOf([
    [70, 48, 84],
    [48, 34, 66],
  ]);
  const ridge = (x, scale, phase) =>
    HILLS_HEIGHT * 0.45 +
    Math.sin(x / (70 * scale) + phase) * 18 +
    Math.sin(x / (23 * scale) + phase * 2) * 7;
  return picture(WIDTH, HILLS_HEIGHT, palette, (x, y) => {
    if (y > ridge(x, 1, 0) + 14) return 2;
    if (y > ridge(x, 1.7, 2)) return 1;
    return 0;
  });
}

/** Wooden floor: planks with their joints, lighter at the front. */
function floor() {
  const planks = 16;
  const colours = [];
  for (let plank = 0; plank < planks; plank++) {
    const tone = 0.75 + (0.25 * ((plank * 7) % planks)) / planks;
    colours.push([
      Math.round(150 * tone),
      Math.round(96 * tone),
      Math.round(58 * tone),
    ]);
  }
  colours.push([40, 24, 14], [236, 190, 120]);
  const palette = paletteOf(colours);
  const joint = planks + 1;
  const edge = planks + 2;
  return picture(WIDTH, FLOOR_HEIGHT, palette, (x, y) => {
    if (y < 3) return edge;
    const row = Math.floor(y / 22);
    const offset = row % 2 === 0 ? 0 : 90;
    const plankWidth = 180;
    const along = (x + offset) % plankWidth;
    if (along < 2 || y % 22 === 0) return joint;
    return 1 + ((Math.floor((x + offset) / plankWidth) * 5 + row * 3) % planks);
  });
}

/** PCX, 8 bits, run-length coded, with its palette at the end. */
export function encodePcx({ width, height, palette, pixels }) {
  const bytesPerLine = width % 2 === 0 ? width : width + 1;
  const header = new Uint8Array(128);
  const view = new DataView(header.buffer);
  header[0] = 10;
  header[1] = 5;
  header[2] = 1;
  header[3] = 8;
  view.setUint16(8, width - 1, true);
  view.setUint16(10, height - 1, true);
  view.setUint16(12, 72, true);
  view.setUint16(14, 72, true);
  header[65] = 1;
  view.setUint16(66, bytesPerLine, true);
  view.setUint16(68, 1, true);
  const body = [];
  for (let y = 0; y < height; y++) {
    const line = Array.from(pixels.subarray(y * width, (y + 1) * width));
    if (bytesPerLine > width) line.push(0);
    let x = 0;
    while (x < line.length) {
      let run = 1;
      while (x + run < line.length && run < 63 && line[x + run] === line[x])
        run++;
      if (run > 1 || line[x] >= 0xc0) body.push(0xc0 | run);
      body.push(line[x]);
      x += run;
    }
  }
  const tail = [0x0c, ...palette.flat()];
  return Uint8Array.from([...header, ...body, ...tail]);
}

/** SFF version 1 with the pictures as subfiles, each with its own palette. */
export function encodeSff(sprites) {
  const parts = [];
  const header = new Uint8Array(512);
  header.set(new TextEncoder().encode("ElecbyteSpr\0"));
  header.set([0, 1, 0, 1], 12);
  const view = new DataView(header.buffer);
  view.setUint32(16, new Set(sprites.map((s) => s.group)).size, true);
  view.setUint32(20, sprites.length, true);
  view.setUint32(24, 512, true);
  view.setUint32(28, 32, true);
  header[32] = 1;
  parts.push(header);
  let offset = 512;
  sprites.forEach((sprite, index) => {
    const data = encodePcx(sprite.picture);
    const sub = new Uint8Array(32);
    const subView = new DataView(sub.buffer);
    offset += 32 + data.length;
    subView.setUint32(0, index === sprites.length - 1 ? 0 : offset, true);
    subView.setUint32(4, data.length, true);
    subView.setInt16(8, sprite.axis[0], true);
    subView.setInt16(10, sprite.axis[1], true);
    subView.setInt16(12, sprite.group, true);
    subView.setInt16(14, sprite.image, true);
    subView.setUint16(16, 0, true);
    sub[18] = 0;
    parts.push(sub, data);
  });
  const out = new Uint8Array(parts.reduce((sum, part) => sum + part.length, 0));
  let at = 0;
  for (const part of parts) {
    out.set(part, at);
    at += part.length;
  }
  return out;
}

export const STAGE_DEF = `; A dojo at dusk, drawn by scripts/demo-stage.mjs for this game: ours to give.
[Info]
name = Dojo at dusk
author = OpenKakutou
displayname = Dojo at dusk

[BGdef]
spr = dojo.sff

[StageInfo]
localcoord = 320,240
zoffset = 190

[Camera]
boundleft = -150
boundright = 150
boundhigh = -40
boundlow = 0
verticalfollow = 0.6
zoomout = 0.7
zoomin = 0.85

[PlayerInfo]
leftbound = -230
rightbound = 230

[BG sky]
type = normal
spriteno = 0,0
layerno = 0
start = 0,-190

[BG hills]
type = parallax
spriteno = 1,0
layerno = 0
delta = 0.4,0.9
mask = 1
start = 0,68

[BG floor]
type = normal
spriteno = 2,0
layerno = 0
start = 0,178
`;

export function buildDemoStage() {
  const sprites = [
    { group: 0, image: 0, axis: [WIDTH / 2, 0], picture: sky() },
    { group: 1, image: 0, axis: [WIDTH / 2, 0], picture: hills() },
    { group: 2, image: 0, axis: [WIDTH / 2, 0], picture: floor() },
  ];
  return { def: STAGE_DEF, sheet: encodeSff(sprites) };
}
