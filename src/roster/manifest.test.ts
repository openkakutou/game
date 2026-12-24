import { describe, expect, it } from "vitest";
import { fetchRosterManifest } from "./manifest.ts";

function entry(id: string) {
  return {
    id,
    portrait: `roster/${id}/portrait.png`,
    files: {
      def: `roster/${id}/character.def`,
      air: `roster/${id}/character.air`,
      sff: `roster/${id}/character.sff`,
      cns: `roster/${id}/character.cns`,
      cmd: `roster/${id}/character.cmd`,
    },
  };
}

describe("fetchRosterManifest", () => {
  it("parses a manifest listing one or more valid entries", async () => {
    const source = JSON.stringify([entry("ryu"), entry("kyo")]);

    const result = await fetchRosterManifest({
      fetchManifestSource: async () => source,
    });

    expect(result).toEqual({
      ok: true,
      entries: [entry("ryu"), entry("kyo")],
    });
  });

  it("accepts an entry with no portrait: the game draws portraits from the sprite files", async () => {
    const { portrait: _unused, ...withoutPortrait } = entry("ryu");

    const result = await fetchRosterManifest({
      fetchManifestSource: async () => JSON.stringify([withoutPortrait]),
    });

    expect(result).toEqual({ ok: true, entries: [withoutPortrait] });
  });

  it("accepts an entry that declares an optional .snd sound file path (backlog item 013)", async () => {
    const withSound = {
      ...entry("ryu"),
      files: { ...entry("ryu").files, snd: "roster/ryu/character.snd" },
    };
    const source = JSON.stringify([withSound]);

    const result = await fetchRosterManifest({
      fetchManifestSource: async () => source,
    });

    expect(result).toEqual({ ok: true, entries: [withSound] });
  });

  it("accepts an entry with no .snd file path -- a character with no sound file is valid", async () => {
    const source = JSON.stringify([entry("ryu")]);

    const result = await fetchRosterManifest({
      fetchManifestSource: async () => source,
    });

    expect(result.ok).toBe(true);
    if (!result.ok) throw new Error("expected an ok result");
    expect(result.entries[0].files.snd).toBeUndefined();
  });

  it("treats an empty array as a valid, empty roster", async () => {
    const result = await fetchRosterManifest({
      fetchManifestSource: async () => "[]",
    });

    expect(result).toEqual({ ok: true, entries: [] });
  });

  it("returns a typed error instead of throwing when the manifest is not valid JSON", async () => {
    const result = await fetchRosterManifest({
      fetchManifestSource: async () => "{ not json",
    });

    expect(result.ok).toBe(false);
    if (result.ok) throw new Error("expected an error result");
    expect(result.error).toContain("not valid JSON");
  });

  it("returns a typed error instead of throwing when an entry's .snd path is not a string", async () => {
    const invalid = {
      ...entry("ryu"),
      files: { ...entry("ryu").files, snd: 42 },
    };
    const source = JSON.stringify([invalid]);

    const result = await fetchRosterManifest({
      fetchManifestSource: async () => source,
    });

    expect(result.ok).toBe(false);
    if (result.ok) throw new Error("expected an error result");
    expect(result.error).toContain("index 0");
  });

  it("returns a typed error instead of throwing when an entry is missing required fields", async () => {
    const source = JSON.stringify([{ id: "ryu" }]);

    const result = await fetchRosterManifest({
      fetchManifestSource: async () => source,
    });

    expect(result.ok).toBe(false);
    if (result.ok) throw new Error("expected an error result");
    expect(result.error).toContain("index 0");
  });

  describe("a 3D character, whose model makes the sprite file optional", () => {
    function modelEntry(id: string) {
      const { sff: _sff, ...files } = entry(id).files;
      return {
        ...entry(id),
        files: { ...files, model: `roster/${id}/${id}.glb` },
      };
    }

    async function fetchOf(entries: unknown[]) {
      return fetchRosterManifest({
        fetchManifestSource: async () => JSON.stringify(entries),
      });
    }

    it("accepts an entry with a model and no sprite file", async () => {
      expect(await fetchOf([modelEntry("mannequin")])).toEqual({
        ok: true,
        entries: [modelEntry("mannequin")],
      });
    });

    it("accepts an entry with both a model and a sprite file", async () => {
      const both = {
        ...entry("mix"),
        files: { ...entry("mix").files, model: "roster/mix/mix.glb" },
      };

      expect((await fetchOf([both])).ok).toBe(true);
    });

    it("still refuses an entry with neither a sprite file nor a model", async () => {
      const { sff: _sff, ...files } = entry("ryu").files;

      const result = await fetchOf([{ ...entry("ryu"), files }]);

      expect(result.ok).toBe(false);
      if (result.ok) throw new Error("expected an error result");
      expect(result.error).toContain("index 0");
    });

    it("refuses an entry whose model path is not a non-empty string", async () => {
      const { sff: _sff, ...files } = entry("ryu").files;
      for (const model of [3, ""]) {
        const result = await fetchOf([
          { ...entry("ryu"), files: { ...files, model } },
        ]);
        expect(result.ok).toBe(false);
      }
    });

    it("refuses an entry whose sprite file is not a string, even with a model", async () => {
      const bad = {
        ...modelEntry("m"),
        files: { ...modelEntry("m").files, sff: 7 },
      };

      expect((await fetchOf([bad])).ok).toBe(false);
    });
  });

  it("returns a typed error instead of throwing when the manifest is not an array", async () => {
    const result = await fetchRosterManifest({
      fetchManifestSource: async () => JSON.stringify({ not: "an array" }),
    });

    expect(result.ok).toBe(false);
    if (result.ok) throw new Error("expected an error result");
    expect(result.error).toContain("must be a JSON array");
  });

  it("returns a typed error instead of throwing when fetching the manifest fails", async () => {
    const result = await fetchRosterManifest({
      fetchManifestSource: async () => {
        throw new Error("network down");
      },
    });

    expect(result.ok).toBe(false);
    if (result.ok) throw new Error("expected an error result");
    expect(result.error).toContain("network down");
  });
});
