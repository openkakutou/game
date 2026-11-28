import { describe, expect, it, vi } from "vitest";
import type { CoreFile } from "../wasm/core-bridge.ts";
import { discoverRoster, fetchCharacterFiles } from "./discovery.ts";
import type { RosterManifestEntry } from "./manifest.ts";

function entry(
  id: string,
  extra: Partial<RosterManifestEntry["files"]> = {},
): RosterManifestEntry {
  return {
    id,
    portrait: `roster/${id}/portrait.png`,
    files: {
      def: `roster/${id}/character.def`,
      air: `roster/${id}/character.air`,
      sff: `roster/${id}/character.sff`,
      cns: `roster/${id}/character.cns`,
      cmd: `roster/${id}/character.cmd`,
      ...extra,
    },
  };
}

const emptyBytes = new Uint8Array();
const mountOk = async () => ({ ok: true as const, data: {} });
const nameIs = (name: string) => async () => ({ ok: true as const, name });

describe("discoverRoster", () => {
  it("mounts a character's files, then returns an ok entry with the name the core read from its .def", async () => {
    const mounted: CoreFile[] = [];
    const mountFiles = async (files: readonly CoreFile[]) => {
      mounted.push(...files);
      return { ok: true as const, data: {} };
    };
    const characterName = vi.fn(async (def: string) => {
      const isMounted = mounted.some((f) => f.name === def);
      return isMounted
        ? { ok: true as const, name: "Ryu" }
        : { ok: false as const, error: `${def} not mounted` };
    });

    const result = await discoverRoster([entry("ryu")], {
      fetchBytes: async () => emptyBytes,
      mountFiles,
      characterName,
    });

    expect(result).toEqual([
      {
        id: "ryu",
        portrait: "roster/ryu/portrait.png",
        status: "ok",
        name: "Ryu",
      },
    ]);
    expect(characterName).toHaveBeenCalledWith("roster/ryu/character.def");
  });

  it("returns an error entry, not a rejection, when a character fails to load", async () => {
    const result = await discoverRoster([entry("broken")], {
      fetchBytes: async () => emptyBytes,
      mountFiles: mountOk,
      characterName: async () => ({
        ok: false as const,
        error: "cns: line 3: malformed section header",
      }),
    });

    expect(result).toEqual([
      {
        id: "broken",
        portrait: "roster/broken/portrait.png",
        status: "error",
        message: "cns: line 3: malformed section header",
      },
    ]);
  });

  it("returns an error entry with the core's reason, without asking for a name, when the files cannot be mounted", async () => {
    const characterName = vi.fn(nameIs("never"));

    const result = await discoverRoster([entry("odd")], {
      fetchBytes: async () => emptyBytes,
      mountFiles: async () => ({
        ok: false as const,
        error: "invalid file name",
      }),
      characterName,
    });

    expect(result[0]).toMatchObject({
      status: "error",
      message: "invalid file name",
    });
    expect(characterName).not.toHaveBeenCalled();
  });

  it("returns an error entry, not a rejection, when fetching a character's files fails", async () => {
    const mountFiles = vi.fn(mountOk);
    const characterName = vi.fn(nameIs("Never reached"));

    const result = await discoverRoster([entry("missing")], {
      fetchBytes: async () => {
        throw new Error("HTTP 404");
      },
      mountFiles,
      characterName,
    });

    expect(result).toEqual([
      {
        id: "missing",
        portrait: "roster/missing/portrait.png",
        status: "error",
        message: "could not fetch character files: HTTP 404",
      },
    ]);
    expect(mountFiles).not.toHaveBeenCalled();
    expect(characterName).not.toHaveBeenCalled();
  });

  it("resolves an empty roster to an empty list", async () => {
    const fetchBytes = vi.fn(async () => emptyBytes);

    const result = await discoverRoster([], {
      fetchBytes,
      mountFiles: mountOk,
      characterName: nameIs("unused"),
    });

    expect(result).toEqual([]);
    expect(fetchBytes).not.toHaveBeenCalled();
  });

  it("resolves one failing entry independently of a sibling entry that succeeds", async () => {
    const fetchBytes = vi.fn(async (filePath: string) => {
      if (filePath.includes("broken")) throw new Error("HTTP 500");
      return emptyBytes;
    });

    const result = await discoverRoster([entry("kyo"), entry("broken")], {
      fetchBytes,
      mountFiles: mountOk,
      characterName: nameIs("Kyo"),
    });

    expect(result).toEqual([
      {
        id: "kyo",
        portrait: "roster/kyo/portrait.png",
        status: "ok",
        name: "Kyo",
      },
      {
        id: "broken",
        portrait: "roster/broken/portrait.png",
        status: "error",
        message: "could not fetch character files: HTTP 500",
      },
    ]);
  });
});

describe("fetchCharacterFiles", () => {
  const bytesOf = async (filePath: string) =>
    new TextEncoder().encode(filePath);

  it("returns the four required files and the listed .snd and .cmd under their core names, with the bytes fetched from the manifest paths", async () => {
    const files = await fetchCharacterFiles(
      entry("ryu", {
        def: "./roster/ryu/ryu.def",
        snd: "/roster/ryu/ryu.snd",
      }),
      bytesOf,
    );

    expect(files.map((f) => f.name)).toEqual([
      "roster/ryu/ryu.def",
      "roster/ryu/character.air",
      "roster/ryu/character.sff",
      "roster/ryu/character.cns",
      "roster/ryu/ryu.snd",
      "roster/ryu/character.cmd",
    ]);
    expect(new TextDecoder().decode(files[0].bytes)).toBe(
      "./roster/ryu/ryu.def",
    );
  });

  it("leaves out an optional file the manifest does not list or whose fetch fails", async () => {
    const files = await fetchCharacterFiles(
      entry("ryu", { snd: "roster/ryu/ryu.snd" }),
      async (filePath) => {
        if (filePath.endsWith(".snd") || filePath.endsWith(".cmd")) {
          throw new Error("HTTP 404");
        }
        return emptyBytes;
      },
    );

    expect(files.map((f) => f.name)).toEqual([
      "roster/ryu/character.def",
      "roster/ryu/character.air",
      "roster/ryu/character.sff",
      "roster/ryu/character.cns",
    ]);
  });

  it("rejects when a required file cannot be fetched", async () => {
    await expect(
      fetchCharacterFiles(entry("ryu"), async (filePath) => {
        if (filePath.endsWith(".sff")) throw new Error("HTTP 500");
        return emptyBytes;
      }),
    ).rejects.toThrow("HTTP 500");
  });
});
