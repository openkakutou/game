import { describe, expect, it } from "vitest";
import { fetchLifebarManifest } from "./manifest.ts";

const entry = {
  id: "default",
  files: ["fight.def", "fight.sff", "font/num1.fnt"],
};

describe("fetchLifebarManifest", () => {
  it("returns the lifebar folders with their files", async () => {
    const result = await fetchLifebarManifest({
      fetchManifestSource: async () => JSON.stringify([entry]),
    });

    expect(result).toEqual({ ok: true, entries: [entry] });
  });

  it("accepts the empty list the repository ships", async () => {
    const result = await fetchLifebarManifest({
      fetchManifestSource: async () => "[]",
    });

    expect(result).toEqual({ ok: true, entries: [] });
  });

  it("reports a manifest that cannot be fetched", async () => {
    const result = await fetchLifebarManifest({
      fetchManifestSource: async () => {
        throw new Error("404 Not Found");
      },
    });

    expect(result.ok).toBe(false);
    if (result.ok) return;
    expect(result.error).toContain("failed to fetch lifebar manifest");
    expect(result.error).toContain("404 Not Found");
  });

  it("reports a manifest that is not JSON", async () => {
    const result = await fetchLifebarManifest({
      fetchManifestSource: async () => "<html>",
    });

    expect(result.ok).toBe(false);
    if (result.ok) return;
    expect(result.error).toContain("not valid JSON");
  });

  it("reports a manifest that is not an array", async () => {
    const result = await fetchLifebarManifest({
      fetchManifestSource: async () => "{}",
    });

    expect(result).toEqual({
      ok: false,
      error: "lifebar manifest must be a JSON array",
    });
  });

  it.each([
    ["an entry is not an object", "default"],
    ["an id is missing", { files: ["fight.def"] }],
    ["an id is empty", { id: "", files: ["fight.def"] }],
    ["an id holds a slash", { id: "a/b", files: ["fight.def"] }],
    ["the files are not a list", { id: "x", files: "fight.def" }],
    ["the files are empty", { id: "x", files: [] }],
    ["a file name is not a string", { id: "x", files: [3] }],
    ["a file name is empty", { id: "x", files: [""] }],
    ["a file name climbs out of the folder", { id: "x", files: ["../a.def"] }],
    ["a file name is absolute", { id: "x", files: ["/a.def"] }],
  ])("reports the entry's index when %s", async (_name, bad) => {
    const result = await fetchLifebarManifest({
      fetchManifestSource: async () => JSON.stringify([entry, bad]),
    });

    expect(result.ok).toBe(false);
    if (result.ok) return;
    expect(result.error).toContain("index 1");
  });
});
