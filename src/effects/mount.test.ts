import { describe, expect, it, vi } from "vitest";
import type { CoreFile } from "../wasm/core-bridge.ts";
import { mountCommonEffects } from "./mount.ts";

const okMount = async (_files: readonly CoreFile[]) => ({
  ok: true as const,
  data: {},
});

const echo = async (path: string) => new TextEncoder().encode(path);

function failing(ending: string) {
  return async (path: string) => {
    if (path.endsWith(ending)) throw new Error("404 Not Found");
    return new Uint8Array();
  };
}

const goFiles = ["def", "air", "sff", "snd"].map(
  (extension) => `common/gofx/gofx.${extension}`,
);

describe("mountCommonEffects", () => {
  it("mounts the common hit sparks and the common sounds under common/", async () => {
    const mountFiles = vi.fn(okMount);
    const errors = await mountCommonEffects({ fetchBytes: echo, mountFiles });
    expect(errors).toEqual({ sparks: "", sounds: "" });
    const mounted = mountFiles.mock.calls.flatMap(([files]) => files);
    expect(mounted).toEqual(
      [
        "common/fightfx.air",
        "common/fightfx.sff",
        "common/common.snd",
        ...goFiles,
      ].map((name) => ({
        name,
        bytes: new TextEncoder().encode(`./${name}`),
      })),
    );
  });

  it("mounts no spark when one of their files cannot be had, for an action with no sprite would draw nothing, and mounts the sounds", async () => {
    const mountFiles = vi.fn(okMount);
    const errors = await mountCommonEffects({
      fetchBytes: failing("fightfx.sff"),
      mountFiles,
    });
    expect(errors).toEqual({
      sparks: "common/fightfx.sff: 404 Not Found",
      sounds: "",
    });
    const mounted = mountFiles.mock.calls.flatMap(([files]) => files);
    expect(mounted.map((file) => file.name)).toEqual([
      "common/common.snd",
      ...goFiles,
    ]);
  });

  it("mounts the sparks when the sounds cannot be had", async () => {
    const mountFiles = vi.fn(okMount);
    const errors = await mountCommonEffects({
      fetchBytes: failing("common.snd"),
      mountFiles,
    });
    expect(errors).toEqual({
      sparks: "",
      sounds: "common/common.snd: 404 Not Found",
    });
    expect(mountFiles).toHaveBeenCalledTimes(2);
  });

  it("mounts the sparks and the sounds when an effect of the prefix GO cannot be had", async () => {
    const mountFiles = vi.fn(okMount);
    const errors = await mountCommonEffects({
      fetchBytes: failing("gofx.air"),
      mountFiles,
    });
    expect(errors).toEqual({
      sparks: "common/gofx/gofx.air: 404 Not Found",
      sounds: "",
    });
    expect(mountFiles).toHaveBeenCalledTimes(2);
  });

  it("returns the core's reason when it refuses the files", async () => {
    const errors = await mountCommonEffects({
      fetchBytes: async () => new Uint8Array(),
      mountFiles: async () => ({ ok: false, error: "no core" }),
    });
    expect(errors).toEqual({ sparks: "no core", sounds: "no core" });
  });
});
