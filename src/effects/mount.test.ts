import { describe, expect, it, vi } from "vitest";
import type { CoreFile } from "../wasm/core-bridge.ts";
import { mountCommonEffects } from "./mount.ts";

const okMount = async (_files: readonly CoreFile[]) => ({
  ok: true as const,
  data: {},
});

describe("mountCommonEffects", () => {
  it("mounts the actions and the sprites of the common hit sparks under common/", async () => {
    const mountFiles = vi.fn(okMount);
    const notice = await mountCommonEffects({
      fetchBytes: async (path) => new TextEncoder().encode(path),
      mountFiles,
    });
    expect(notice).toBe("");
    expect(mountFiles).toHaveBeenCalledWith([
      {
        name: "common/fightfx.air",
        bytes: new TextEncoder().encode("./common/fightfx.air"),
      },
      {
        name: "common/fightfx.sff",
        bytes: new TextEncoder().encode("./common/fightfx.sff"),
      },
    ]);
  });

  it("mounts nothing and says so when a file cannot be had: an action with no sprite would draw nothing", async () => {
    const mountFiles = vi.fn(okMount);
    const notice = await mountCommonEffects({
      fetchBytes: async (path) => {
        if (path.endsWith(".sff")) throw new Error("404 Not Found");
        return new Uint8Array();
      },
      mountFiles,
    });
    expect(notice).toBe("common/fightfx.sff: 404 Not Found");
    expect(mountFiles).not.toHaveBeenCalled();
  });

  it("returns the core's reason when it refuses the files", async () => {
    const notice = await mountCommonEffects({
      fetchBytes: async () => new Uint8Array(),
      mountFiles: async () => ({ ok: false, error: "no core" }),
    });
    expect(notice).toBe("no core");
  });
});
