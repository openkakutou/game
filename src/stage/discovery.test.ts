import { describe, expect, it, vi } from "vitest";
import type { CoreFile } from "../wasm/core-bridge.ts";
import type { StageResult } from "../wasm/stage-types.ts";
import { discoverStages } from "./discovery.ts";
import type { StageManifestEntry } from "./manifest.ts";

const entry = (id: string): StageManifestEntry => ({
  id,
  files: { def: `./stages/${id}.def` },
  portrait: `stages/${id}.png`,
});

function stageNamed(name: string, spriteFile = ""): StageResult {
  return {
    ok: true,
    stage: {
      name,
      bgDef: {
        spriteFile,
        localCoordWidth: 320,
        localCoordHeight: 240,
        zOffset: 0,
        resolvedZOffset: 0,
        zoomOut: 0,
        zoomIn: 0,
        modelFile: "",
        xScale: 1,
        yScale: 1,
      },
      elements: [],
      animations: {},
      musicFile: "",
    },
  };
}

const mountOk = async () => ({ ok: true as const, data: {} });

describe("discoverStages", () => {
  it("mounts each stage's .def under its core name before loading it, and resolves to its loaded name", async () => {
    const entries = [entry("training-room"), entry("harbor")];
    const fetchBytes = async (filePath: string) =>
      new TextEncoder().encode(`bytes:${filePath}`);
    const mounted: CoreFile[] = [];
    const mountFiles = async (files: readonly CoreFile[]) => {
      mounted.push(...files);
      return { ok: true as const, data: {} };
    };
    const loadStage = async (def: string) => {
      const file = mounted.find((f) => f.name === def);
      if (!file) return { ok: false as const, error: `${def} not mounted` };
      return stageNamed(`Loaded ${new TextDecoder().decode(file.bytes)}`);
    };

    const discovered = await discoverStages(entries, {
      fetchBytes,
      mountFiles,
      loadStage,
    });

    expect(discovered).toEqual([
      {
        id: "training-room",
        portrait: "stages/training-room.png",
        status: "ok",
        name: "Loaded bytes:./stages/training-room.def",
      },
      {
        id: "harbor",
        portrait: "stages/harbor.png",
        status: "ok",
        name: "Loaded bytes:./stages/harbor.def",
      },
    ]);
    expect(mounted.map((f) => f.name)).toEqual([
      "stages/training-room.def",
      "stages/harbor.def",
    ]);
  });

  it("resolves an entry independently to an error result when its def fails to load", async () => {
    const discovered = await discoverStages([entry("corrupt-stage")], {
      fetchBytes: async () => new Uint8Array(),
      mountFiles: mountOk,
      loadStage: async () => ({
        ok: false as const,
        error: "malformed section header",
      }),
    });

    expect(discovered).toEqual([
      {
        id: "corrupt-stage",
        portrait: "stages/corrupt-stage.png",
        status: "error",
        message: "malformed section header",
      },
    ]);
  });

  it("resolves an entry to an error result with the core's reason when its def cannot be mounted, without loading it", async () => {
    const loadStage = vi.fn(async () => stageNamed("never"));

    const discovered = await discoverStages([entry("odd")], {
      fetchBytes: async () => new Uint8Array(),
      mountFiles: async () => ({
        ok: false as const,
        error: "invalid file name",
      }),
      loadStage,
    });

    expect(discovered[0]).toMatchObject({
      status: "error",
      message: "invalid file name",
    });
    expect(loadStage).not.toHaveBeenCalled();
  });

  it("resolves an entry independently to an error result when its file fails to fetch", async () => {
    const mountFiles = vi.fn(mountOk);

    const discovered = await discoverStages([entry("missing-file")], {
      fetchBytes: async () => {
        throw new Error("404 not found");
      },
      mountFiles,
      loadStage: async () => stageNamed("unused"),
    });

    expect(discovered).toEqual([
      {
        id: "missing-file",
        portrait: "stages/missing-file.png",
        status: "error",
        message: "could not fetch stage file: 404 not found",
      },
    ]);
    expect(mountFiles).not.toHaveBeenCalled();
  });

  it("resolves every entry independently — one failure never affects another", async () => {
    const discovered = await discoverStages([entry("good"), entry("bad")], {
      fetchBytes: async (filePath: string) => {
        if (filePath.includes("bad")) throw new Error("boom");
        return new Uint8Array();
      },
      mountFiles: mountOk,
      loadStage: async () => stageNamed("Good Stage"),
    });

    expect(discovered[0]).toEqual({
      id: "good",
      portrait: "stages/good.png",
      status: "ok",
      name: "Good Stage",
    });
    expect(discovered[1].status).toBe("error");
  });

  it("mounts the sprite sheet the .def names, found beside the .def, so the match can read it", async () => {
    const fetched: string[] = [];
    const mounted: CoreFile[] = [];

    const discovered = await discoverStages([entry("harbor")], {
      fetchBytes: async (filePath: string) => {
        fetched.push(filePath);
        return new TextEncoder().encode(filePath);
      },
      mountFiles: async (files: readonly CoreFile[]) => {
        mounted.push(...files);
        return { ok: true as const, data: {} };
      },
      loadStage: async () => stageNamed("Harbor", "art\\sheet.sff"),
    });

    expect(discovered[0].status).toBe("ok");
    expect(fetched).toEqual(["./stages/harbor.def", "./stages/sheet.sff"]);
    expect(mounted.map((f) => f.name)).toEqual([
      "stages/harbor.def",
      "stages/sheet.sff",
    ]);
    expect(new TextDecoder().decode(mounted[1].bytes)).toBe(
      "./stages/sheet.sff",
    );
  });

  it("resolves an entry to an error result when its sprite sheet fails to fetch", async () => {
    const discovered = await discoverStages([entry("harbor")], {
      fetchBytes: async (filePath: string) => {
        if (filePath.endsWith(".sff")) throw new Error("404 not found");
        return new Uint8Array();
      },
      mountFiles: mountOk,
      loadStage: async () => stageNamed("Harbor", "harbor.sff"),
    });

    expect(discovered[0]).toEqual({
      id: "harbor",
      portrait: "stages/harbor.png",
      status: "error",
      message: "could not fetch stage file: 404 not found",
    });
  });

  it("resolves an entry to an error result with the core's reason when its sprite sheet cannot be mounted", async () => {
    let mounts = 0;

    const discovered = await discoverStages([entry("harbor")], {
      fetchBytes: async () => new Uint8Array(),
      mountFiles: async () => {
        mounts++;
        if (mounts === 1) return { ok: true as const, data: {} };
        return { ok: false as const, error: "invalid file name" };
      },
      loadStage: async () => stageNamed("Harbor", "harbor.sff"),
    });

    expect(discovered[0]).toMatchObject({
      status: "error",
      message: "invalid file name",
    });
  });

  it("fetches no sprite sheet for a stage that names none", async () => {
    const fetchBytes = vi.fn(async () => new Uint8Array());

    await discoverStages([entry("bare")], {
      fetchBytes,
      mountFiles: mountOk,
      loadStage: async () => stageNamed("Bare"),
    });

    expect(fetchBytes).toHaveBeenCalledTimes(1);
  });

  it("resolves an empty entry list to an empty array", async () => {
    const discovered = await discoverStages([], {
      fetchBytes: async () => new Uint8Array(),
      mountFiles: mountOk,
      loadStage: async () => stageNamed("x"),
    });

    expect(discovered).toEqual([]);
  });
});
