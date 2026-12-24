import { describe, expect, it } from "vitest";
import { fetchFirstFile, fetchStageManifest } from "./manifest.ts";

describe("fetchStageManifest", () => {
  it("fetches and parses a valid manifest", async () => {
    const entries = [
      {
        id: "training-room",
        files: { def: "stages/training-room.def" },
        portrait: "stages/training-room.png",
      },
    ];
    const fetchManifestSource = async () => JSON.stringify(entries);

    const result = await fetchStageManifest({ fetchManifestSource });

    expect(result).toEqual({ ok: true, entries });
  });

  it("accepts an empty manifest as valid (unconfigured deployment)", async () => {
    const fetchManifestSource = async () => "[]";

    const result = await fetchStageManifest({ fetchManifestSource });

    expect(result).toEqual({ ok: true, entries: [] });
  });

  it("returns a typed error when the fetch itself fails", async () => {
    const fetchManifestSource = async () => {
      throw new Error("network down");
    };

    const result = await fetchStageManifest({ fetchManifestSource });

    expect(result.ok).toBe(false);
    if (result.ok) throw new Error("expected an error result");
    expect(result.error).toContain("network down");
  });

  it("returns a typed error when the manifest is not valid JSON", async () => {
    const fetchManifestSource = async () => "{not json";

    const result = await fetchStageManifest({ fetchManifestSource });

    expect(result.ok).toBe(false);
    if (result.ok) throw new Error("expected an error result");
    expect(result.error).toContain("not valid JSON");
  });

  it("returns a typed error when an entry is missing a required field", async () => {
    const fetchManifestSource = async () =>
      JSON.stringify([{ id: "training-room", portrait: "x.png" }]);

    const result = await fetchStageManifest({ fetchManifestSource });

    expect(result.ok).toBe(false);
    if (result.ok) throw new Error("expected an error result");
    expect(result.error).toContain("index 0");
  });

  it("accepts an entry with no portrait", async () => {
    const entries = [{ id: "arena", files: { def: "stages/arena.def" } }];

    const result = await fetchStageManifest({
      fetchManifestSource: async () => JSON.stringify(entries),
    });

    expect(result).toEqual({ ok: true, entries });
  });

  it("returns a typed error when the manifest is not a JSON array", async () => {
    const fetchManifestSource = async () => JSON.stringify({ not: "an array" });

    const result = await fetchStageManifest({ fetchManifestSource });

    expect(result.ok).toBe(false);
    if (result.ok) throw new Error("expected an error result");
    expect(result.error).toContain("array");
  });
});

describe("fetchFirstFile", () => {
  it("returns the first name that can be fetched, trying the next one after a failure", async () => {
    const tried: string[] = [];
    const fetchBytes = async (name: string) => {
      tried.push(name);
      if (name === "a/x.mp3") throw new Error("404");
      return new Uint8Array([name.length]);
    };

    const bytes = await fetchFirstFile(
      ["a/x.mp3", "x.mp3", "never"],
      fetchBytes,
    );

    expect(bytes).toEqual(new Uint8Array([5]));
    expect(tried).toEqual(["a/x.mp3", "x.mp3"]);
  });

  it("fails with the last failure when no name can be fetched", async () => {
    const fetchBytes = async (name: string) => {
      throw new Error(`404 ${name}`);
    };

    await expect(fetchFirstFile(["a/x", "x"], fetchBytes)).rejects.toThrow(
      "404 x",
    );
  });

  it("fails when the core names no file", async () => {
    await expect(
      fetchFirstFile([], async () => new Uint8Array()),
    ).rejects.toThrow("names no file");
  });
});
