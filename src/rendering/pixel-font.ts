// The built-in bitmap font the native build draws the game's own texts with
// (`native/internal/pixfont`): a lifebar's name and timer when it has no font of
// its own, and the call over a match whose lifebar draws none. The core hands
// the table over once; the page draws each lit pixel of a glyph as a rectangle,
// as the native painter does.

export interface PixelFont {
  /** The advance of a character, in font pixels (5 columns and 1 spacing). */
  width: number;
  height: number;
  /** A glyph is 7 row bitmasks, bit 4 the leftmost of 5 columns. */
  glyphs: Record<string, number[]>;
}

let current: PixelFont | null = null;

/** Keeps the font the page draws with; null when it has none yet. */
export function setPixelFont(font: PixelFont | null): void {
  current = font;
}

export function pixelFont(): PixelFont | null {
  return current;
}

/** The width of `text` in font pixels at scale 1. */
export function pixelTextWidth(font: PixelFont, text: string): number {
  return [...text].length * font.width;
}

/** Draws `text` with its top left at (x, y), each font pixel `scale` units square, in `colour`. A character the font has not leaves its place empty. */
export function drawPixelText(
  ctx: CanvasRenderingContext2D,
  font: PixelFont,
  text: string,
  x: number,
  y: number,
  scale: number,
  colour: string,
): void {
  ctx.fillStyle = colour;
  let cursor = x;
  for (const character of text) {
    const rows = font.glyphs[character.toUpperCase()];
    if (rows !== undefined) {
      rows.forEach((bits, row) => {
        for (let column = 0; column < 5; column++) {
          if ((bits & (1 << (4 - column))) !== 0) {
            ctx.fillRect(
              cursor + column * scale,
              y + row * scale,
              scale,
              scale,
            );
          }
        }
      });
    }
    cursor += font.width * scale;
  }
}

/** The colour of the game's own call, as the native build's. */
export const BANNER_COLOUR = "rgb(255, 210, 60)";
