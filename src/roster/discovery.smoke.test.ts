import { readFileSync } from "node:fs";
import path from "node:path";
import { beforeEach, describe, expect, it } from "vitest";
import { discoverStages } from "../stage/discovery.ts";
import {
  characterName,
  loadStage,
  mountFiles,
  resetCoreBridgeForTests,
} from "../wasm/core-bridge.ts";
import type { CoreWasmBridgeOptions } from "../wasm/core-bridge.ts";
import { discoverRoster } from "./discovery.ts";
import type { RosterManifestEntry } from "./manifest.ts";

// End-to-end sanity check: roster and stage discovery wired to the *real*
// game core (not a mock) against the native build's own test content, for
// both a valid and a broken entry. The discovery tests already cover the
// aggregation logic itself in isolation with fakes; this file is the "does it
// actually work against the real module" runtime smoke check.
const publicWasmDir = path.resolve(
  import.meta.dirname,
  "..",
  "..",
  "public",
  "wasm",
);
const contentDir = path.resolve(
  import.meta.dirname,
  "..",
  "..",
  "native",
  "testdata",
  "content",
);
const realCore: CoreWasmBridgeOptions = {
  fetchWasmExecSource: async () =>
    readFileSync(path.join(publicWasmDir, "core-wasm_exec.js"), "utf-8"),
  fetchWasmBytes: async () =>
    new Uint8Array(readFileSync(path.join(publicWasmDir, "core.wasm"))),
};

const brokenCharacterDef =
  "[Files]\nsprite = nothing.sff\nanim = nothing.air\ncns = nothing.cns\n";
const brokenStageDef = "[Info\nname = Broken\n";

// What a fetch returns for each manifest path: the real fixture files, and two
// broken definitions beside them.
function fetchFixture(filePath: string): Promise<Uint8Array> {
  const fromContent = (name: string) =>
    new Uint8Array(readFileSync(path.join(contentDir, name)));
  // Copied into this realm's Uint8Array: the core only accepts that one.
  const text = (source: string) =>
    new Uint8Array(new TextEncoder().encode(source));
  if (filePath === "chars/broken/broken.def") {
    return Promise.resolve(text(brokenCharacterDef));
  }
  if (filePath === "stages/broken.def") {
    return Promise.resolve(text(brokenStageDef));
  }
  if (filePath.startsWith("chars/broken/")) {
    return Promise.resolve(new Uint8Array());
  }
  return Promise.resolve(fromContent(filePath));
}

function rosterEntry(id: string, def: string): RosterManifestEntry {
  const dir = path.posix.dirname(def);
  return {
    id,
    portrait: `${id}.png`,
    files: {
      def,
      air: `${dir}/${id}.air`,
      sff: `${dir}/${id}.sff`,
      cns: `${dir}/${id}.cns`,
      cmd: `${dir}/${id}.cmd`,
    },
  };
}

beforeEach(() => {
  resetCoreBridgeForTests();
});

describe("discoverRoster (real game core smoke check)", () => {
  it("discovers a valid character and reports a broken one as an error, in the same run", async () => {
    const result = await discoverRoster(
      [
        rosterEntry("fighter", "chars/fighter/fighter.def"),
        rosterEntry("broken", "chars/broken/broken.def"),
      ],
      {
        fetchBytes: fetchFixture,
        mountFiles: (files) => mountFiles(files, realCore),
        characterName: (def) => characterName(def, realCore),
      },
    );

    expect(result[0]).toEqual({
      id: "fighter",
      portrait: "fighter.png",
      status: "ok",
      name: "fighter",
    });
    expect(result[1]).toMatchObject({
      id: "broken",
      status: "error",
      message: expect.stringContaining("chars/broken/broken.def"),
    });
  });
});

describe("discoverStages (real game core smoke check)", () => {
  it("discovers a valid stage and reports a broken one as an error, in the same run", async () => {
    const result = await discoverStages(
      [
        {
          id: "arena",
          portrait: "arena.png",
          files: { def: "stages/arena.def" },
        },
        {
          id: "broken",
          portrait: "broken.png",
          files: { def: "stages/broken.def" },
        },
      ],
      {
        fetchBytes: fetchFixture,
        mountFiles: (files) => mountFiles(files, realCore),
        loadStage: (def) => loadStage(def, realCore),
      },
    );

    expect(result[0]).toEqual({
      id: "arena",
      portrait: "arena.png",
      status: "ok",
      name: "Training Room",
    });
    expect(result[1]).toMatchObject({ id: "broken", status: "error" });
  });
});
