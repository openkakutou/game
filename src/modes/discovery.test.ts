import { describe, expect, it, vi } from "vitest";
import type { CoreFile } from "../wasm/core-bridge.ts";
import { mountModes } from "./discovery.ts";

const okMount = async (_files: readonly CoreFile[]) => ({
  ok: true as const,
  data: {},
});

describe("mountModes", () => {
  it("mounts each mode file the manifest lists under modes/, for the core to list before its built-in ones", async () => {
    const mountFiles = vi.fn(okMount);
    const bytes = new Uint8Array([1, 2]);

    const notice = await mountModes({
      fetchManifestSource: async () => JSON.stringify(["quickmatch.jsonc"]),
      fetchBytes: async (path) => {
        expect(path).toBe("./modes/quickmatch.jsonc");
        return bytes;
      },
      mountFiles,
    });

    expect(notice).toBe("");
    expect(mountFiles).toHaveBeenCalledWith([
      { name: "modes/quickmatch.jsonc", bytes },
    ]);
  });

  it("is silent when the site lists no modes", async () => {
    const mountFiles = vi.fn(okMount);
    const notice = await mountModes({
      fetchManifestSource: async () => {
        throw new Error("404");
      },
      fetchBytes: async () => new Uint8Array(),
      mountFiles,
    });
    expect(notice).toBe("");
    expect(mountFiles).not.toHaveBeenCalled();
  });

  it("names a manifest that is not a list of file names, and a file that cannot be had, and goes on", async () => {
    const mountFiles = vi.fn(okMount);
    expect(
      await mountModes({
        fetchManifestSource: async () => '{"a":1}',
        fetchBytes: async () => new Uint8Array(),
        mountFiles,
      }),
    ).toContain("mode manifest");
    const notice = await mountModes({
      fetchManifestSource: async () => JSON.stringify(["a.jsonc", "b.jsonc"]),
      fetchBytes: async (path) => {
        if (path.endsWith("a.jsonc")) throw new Error("gone");
        return new Uint8Array();
      },
      mountFiles,
    });
    expect(notice).toContain("modes/a.jsonc: gone");
    expect(mountFiles).toHaveBeenCalledTimes(1);
  });

  it("refuses a file name that leaves the modes folder", async () => {
    const notice = await mountModes({
      fetchManifestSource: async () => JSON.stringify(["../chars/x.def"]),
      fetchBytes: async () => new Uint8Array(),
      mountFiles: vi.fn(okMount),
    });
    expect(notice).toContain("mode manifest");
  });
});
