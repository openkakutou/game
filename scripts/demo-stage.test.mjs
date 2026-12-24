import { describe, expect, it } from "vitest";
import { buildDemoStage, encodePcx } from "./demo-stage.mjs";

describe("the stage of our own", () => {
  const { def, sheet } = buildDemoStage();
  const view = new DataView(sheet.buffer, sheet.byteOffset);

  it("is a version 1 sprite sheet of three pictures, one group each", () => {
    expect(new TextDecoder().decode(sheet.subarray(0, 11))).toBe("ElecbyteSpr");
    expect([...sheet.subarray(12, 16)]).toEqual([0, 1, 0, 1]);
    expect(view.getUint32(16, true)).toBe(3);
    expect(view.getUint32(20, true)).toBe(3);
    expect(view.getUint32(24, true)).toBe(512);
  });

  it("links its subfiles in a chain that ends exactly at the end of the file", () => {
    let offset = 512;
    const groups = [];
    for (let i = 0; i < 3; i++) {
      const next = view.getUint32(offset, true);
      const length = view.getUint32(offset + 4, true);
      groups.push(view.getInt16(offset + 12, true));
      expect(sheet[offset + 32]).toBe(10);
      const end = offset + 32 + length;
      if (i < 2) expect(next).toBe(end);
      else expect(end).toBe(sheet.length);
      offset = next;
    }
    expect(groups).toEqual([0, 1, 2]);
  });

  it("names its sprite sheet and draws the three layers it has", () => {
    expect(def).toContain("spr = dojo.sff");
    for (const sprite of ["0,0", "1,0", "2,0"])
      expect(def).toContain(`spriteno = ${sprite}`);
  });

  it("lets the sky show through the hills: palette index 0 is transparent only when the layer says mask = 1", () => {
    const hills = def.slice(
      def.indexOf("[BG hills]"),
      def.indexOf("[BG floor]"),
    );
    expect(hills).toMatch(/^mask = 1$/m);
  });

  it("covers the widest view the camera allows", () => {
    // boundleft/boundright (150 each side) + half a view at the widest zoom out (160 / 0.7)
    const width =
      new DataView(sheet.buffer, sheet.byteOffset + 512 + 32).getUint16(
        8,
        true,
      ) + 1;
    expect(width).toBeGreaterThanOrEqual(2 * (150 + 160 / 0.7));
  });
});

describe("encodePcx", () => {
  it("writes a header, run-length coded lines and the palette at the end", () => {
    const palette = Array.from({ length: 256 }, (_, i) => [i, i, i]);
    const pcx = encodePcx({
      width: 4,
      height: 2,
      palette,
      pixels: Uint8Array.from([1, 1, 1, 1, 2, 3, 3, 0xc5]),
    });
    expect([...pcx.subarray(0, 4)]).toEqual([10, 5, 1, 8]);
    expect(pcx[pcx.length - 769]).toBe(0x0c);
    // 4 equal pixels: one run of 4; the line 2 3 3 0xc5: a lone 2, a run of 2, and 0xc5 escaped as a run of 1.
    const body = [...pcx.subarray(128, pcx.length - 769)];
    expect(body).toEqual([0xc4, 1, 2, 0xc2, 3, 0xc1, 0xc5]);
  });
});
