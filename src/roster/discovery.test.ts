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
const noMissing = async () => ({
  ok: true as const,
  data: { files: [] as string[] },
});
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
      missingFiles: noMissing,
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
      missingFiles: noMissing,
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
      missingFiles: noMissing,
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
      missingFiles: noMissing,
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
      missingFiles: noMissing,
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
      missingFiles: noMissing,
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

  it("fetches no sprite file for a 3D character that lists none", async () => {
    const { sff: _sff, ...files } = entry("ryu").files;
    const fetched: string[] = [];

    const result = await fetchCharacterFiles(
      { ...entry("ryu"), files: { ...files, model: "roster/ryu/ryu.glb" } },
      async (filePath) => {
        fetched.push(filePath);
        return new Uint8Array([1]);
      },
    );

    expect(result.map((f) => f.name)).toEqual([
      "roster/ryu/character.def",
      "roster/ryu/character.air",
      "roster/ryu/character.cns",
      "roster/ryu/character.cmd",
    ]);
    expect(fetched).not.toContain("roster/ryu/character.sff");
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

describe("discoverRoster probed files", () => {
  const cnsDef = "chars/kfm/kfm.def";
  const cnsEntry: RosterManifestEntry = {
    id: "kfm",
    portrait: "chars/kfm/portrait.png",
    files: {
      def: cnsDef,
      air: "chars/kfm/kfm.air",
      sff: "chars/kfm/kfm.sff",
      cns: "chars/kfm/kfm.cns",
      cmd: "chars/kfm/kfm.cmd",
    },
  };

  function recordingMount() {
    const names: string[] = [];
    const mountFiles = vi.fn(async (files: readonly CoreFile[]) => {
      names.push(...files.map((f) => f.name));
      return { ok: true as const, data: {} };
    });
    return { names, mountFiles };
  }

  const missingReply = (...files: string[]) => ({
    ok: true as const,
    data: { files },
  });

  it("mounts only the probed files that exist, and asks again until the core lists nothing", async () => {
    const { names, mountFiles } = recordingMount();
    const replies = [
      missingReply("chars/kfm/common1.cns", "common/common1.cns.zss"),
      missingReply(),
    ];
    const missingFiles = vi.fn(async () => replies.shift() ?? missingReply());
    const fetchBytes = vi.fn(async (filePath: string) => {
      if (filePath === "common/common1.cns.zss") return emptyBytes;
      if (filePath.startsWith("chars/kfm/kfm.")) return emptyBytes;
      throw new Error("HTTP 404");
    });

    const result = await discoverRoster([cnsEntry], {
      fetchBytes,
      mountFiles,
      missingFiles,
      characterName: nameIs("Kung Fu Man"),
    });

    expect(result[0]).toMatchObject({ status: "ok", name: "Kung Fu Man" });
    expect(names).toContain("common/common1.cns.zss");
    expect(names).not.toContain("chars/kfm/common1.cns");
    expect(fetchBytes).toHaveBeenCalledWith("chars/kfm/common1.cns");
    expect(missingFiles).toHaveBeenCalledTimes(2);
    expect(missingFiles).toHaveBeenCalledWith(cnsDef);
  });

  it("fetches and mounts in one round the four state files a .zss character lacks", async () => {
    const { names, mountFiles } = recordingMount();
    const four = [
      "chars/kfmZ/kfmZ.zss",
      "chars/kfmZ/kfmZ1.zss",
      "chars/kfmZ/kfmZ2.zss",
      "chars/kfmZ/kfmZ3.zss",
    ];
    const replies = [missingReply(...four), missingReply()];
    const fetchBytes = vi.fn(async () => emptyBytes);

    const result = await discoverRoster([cnsEntry], {
      fetchBytes,
      mountFiles,
      missingFiles: async () => replies.shift() ?? missingReply(),
      characterName: nameIs("Kung Fu Man Z"),
    });

    expect(result[0]).toMatchObject({ status: "ok" });
    for (const path of four) {
      expect(fetchBytes).toHaveBeenCalledWith(path);
      expect(names).toContain(path);
    }
  });

  it("stops without fetching a path twice when every probe 404s and the core repeats itself", async () => {
    const { mountFiles } = recordingMount();
    const fetchBytes = vi.fn(async (filePath: string) => {
      if (filePath.includes("common1")) throw new Error("HTTP 404");
      return emptyBytes;
    });
    const missingFiles = vi.fn(async () =>
      missingReply("chars/kfm/common1.cns"),
    );

    const result = await discoverRoster([cnsEntry], {
      fetchBytes,
      mountFiles,
      missingFiles,
      characterName: nameIs("Kung Fu Man"),
    });

    const probes = fetchBytes.mock.calls.filter(
      ([p]) => p === "chars/kfm/common1.cns",
    );
    expect(probes).toHaveLength(1);
    expect(missingFiles).toHaveBeenCalledTimes(2);
    expect(result[0]).toMatchObject({ status: "ok" });
  });

  it("stops after 4 rounds when the core keeps naming new paths", async () => {
    const { mountFiles } = recordingMount();
    let round = 0;
    const missingFiles = vi.fn(async () => {
      round += 1;
      return missingReply(`chars/kfm/extra${round}.cns`);
    });

    const result = await discoverRoster([cnsEntry], {
      fetchBytes: async () => emptyBytes,
      mountFiles,
      missingFiles,
      characterName: nameIs("Kung Fu Man"),
    });

    expect(missingFiles).toHaveBeenCalledTimes(4);
    expect(result[0]).toMatchObject({ status: "ok" });
  });

  it("keeps the entry ok through characterName when missingFiles fails", async () => {
    const { mountFiles } = recordingMount();
    const characterName = vi.fn(nameIs("Kung Fu Man"));

    const result = await discoverRoster([cnsEntry], {
      fetchBytes: async () => emptyBytes,
      mountFiles,
      missingFiles: async () => ({ ok: false as const, error: "boom" }),
      characterName,
    });

    expect(result[0]).toMatchObject({ status: "ok", name: "Kung Fu Man" });
    expect(characterName).toHaveBeenCalledWith(cnsDef);
  });

  it("returns an error entry with the reason when mounting a probed file fails", async () => {
    const characterName = vi.fn(nameIs("never"));
    let calls = 0;
    const mountFiles = vi.fn(async () => {
      calls += 1;
      if (calls === 1) return { ok: true as const, data: {} };
      return { ok: false as const, error: "invalid file name" };
    });

    const result = await discoverRoster([cnsEntry], {
      fetchBytes: async () => emptyBytes,
      mountFiles,
      missingFiles: async () => missingReply("common/common1.cns.zss"),
      characterName,
    });

    expect(result[0]).toMatchObject({
      status: "error",
      message: "invalid file name",
    });
    expect(characterName).not.toHaveBeenCalled();
  });
});
