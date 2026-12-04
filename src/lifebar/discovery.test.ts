import { describe, expect, it, vi } from "vitest";
import type { CoreFile } from "../wasm/core-bridge.ts";
import { discoverLifebars } from "./discovery.ts";

function deps(
  overrides: {
    fetchBytes?: (path: string) => Promise<Uint8Array>;
    mountFiles?: (
      files: readonly CoreFile[],
    ) => Promise<
      { ok: true; data: Record<string, never> } | { ok: false; error: string }
    >;
  } = {},
) {
  const fetchBytes = vi.fn(
    overrides.fetchBytes ??
      (async (path: string) => new TextEncoder().encode(path)),
  );
  const mountFiles = vi.fn(
    overrides.mountFiles ?? (async () => ({ ok: true as const, data: {} })),
  );
  return { fetchBytes, mountFiles };
}

function mountedNames(d: ReturnType<typeof deps>): string[] {
  return d.mountFiles.mock.calls.flatMap((call) =>
    (call[0] ?? []).map((file) => file.name),
  );
}

const entry = { id: "default", files: ["fight.def", "font/num1.fnt"] };

describe("discoverLifebars", () => {
  it("fetches each file of a folder and mounts it under lifebars/<id>/", async () => {
    const d = deps();

    const reports = await discoverLifebars([entry], d);

    expect(reports).toEqual([]);
    expect(d.fetchBytes.mock.calls.map((c) => c[0])).toEqual([
      "./lifebars/default/fight.def",
      "./lifebars/default/font/num1.fnt",
    ]);
    expect(mountedNames(d)).toEqual([
      "lifebars/default/fight.def",
      "lifebars/default/font/num1.fnt",
    ]);
    expect(
      new TextDecoder().decode(d.mountFiles.mock.calls[0]?.[0]?.[0]?.bytes),
    ).toBe("./lifebars/default/fight.def");
  });

  it("mounts nothing and reports nothing for an empty manifest", async () => {
    const d = deps();

    expect(await discoverLifebars([], d)).toEqual([]);
    expect(d.mountFiles).not.toHaveBeenCalled();
  });

  it("reports a file that cannot be fetched once, and mounts the others", async () => {
    const d = deps({
      fetchBytes: async (path) => {
        if (path.endsWith("fight.def")) throw new Error("404 Not Found");
        return new Uint8Array([1]);
      },
    });

    const reports = await discoverLifebars([entry], d);

    expect(reports).toHaveLength(1);
    expect(reports[0]).toContain("lifebars/default/fight.def");
    expect(reports[0]).toContain("404 Not Found");
    expect(mountedNames(d)).toEqual(["lifebars/default/font/num1.fnt"]);
  });

  it("reports a file the core refuses, and goes on with the next", async () => {
    const d = deps({
      mountFiles: async (files) => {
        if (files[0].name.endsWith("fight.def")) {
          return { ok: false, error: "bad file" };
        }
        return { ok: true, data: {} };
      },
    });

    const reports = await discoverLifebars([entry], d);

    expect(reports).toHaveLength(1);
    expect(reports[0]).toContain("lifebars/default/fight.def");
    expect(reports[0]).toContain("bad file");
    expect(d.mountFiles).toHaveBeenCalledTimes(2);
  });

  it("keeps the folders apart: one folder's failure leaves another's files mounted", async () => {
    const d = deps({
      fetchBytes: async (path) => {
        if (path.includes("/bad/")) throw new Error("gone");
        return new Uint8Array([1]);
      },
    });

    const reports = await discoverLifebars(
      [
        { id: "bad", files: ["fight.def"] },
        { id: "good", files: ["fight.def"] },
      ],
      d,
    );

    expect(reports).toHaveLength(1);
    expect(mountedNames(d)).toEqual(["lifebars/good/fight.def"]);
  });
});
