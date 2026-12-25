import { existsSync, readFileSync } from "node:fs";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { fetchLifebarManifest } from "../src/lifebar/manifest.ts";
import { fetchRosterManifest } from "../src/roster/manifest.ts";
import { fetchStageManifest } from "../src/stage/manifest.ts";
import {
  DEMO_CONTENT,
  QUICK_MATCH,
  prepareDemoContent,
} from "./prepare-demo-content.mjs";

let target;
const quiet = { log() {} };

beforeEach(async () => {
  target = await mkdtemp(path.join(tmpdir(), "demo-content-"));
  await prepareDemoContent({ targetDir: target, log: quiet });
});
afterEach(() => rm(target, { recursive: true, force: true }));

const read = (name) => readFileSync(path.join(target, name), "utf8");
const source = (manifest) => async () => read(manifest);

describe("the content the deployed game ships with", () => {
  it("copies every file of the character, the stage and the lifebar, in the game folder layout", () => {
    for (const files of Object.values(DEMO_CONTENT)) {
      for (const file of files) {
        expect(existsSync(path.join(target, file)), file).toBe(true);
      }
    }
  });

  it("ships the move list the mannequin's .def names, for the pause menu", () => {
    const def = read("chars/mannequin/mannequin.def");
    const named = /^movelist\s*=\s*(\S+)/m.exec(def);
    expect(named?.[1]).toBe("movelist.dat");
    expect(existsSync(path.join(target, "chars/mannequin/movelist.dat"))).toBe(
      true,
    );
  });

  it("ships the credits of what it copies", () => {
    expect(existsSync(path.join(target, "chars/mannequin/CREDITS"))).toBe(true);
  });

  it("lists the mannequin in a roster manifest the game accepts", async () => {
    const result = await fetchRosterManifest({
      fetchManifestSource: source("roster-manifest.json"),
    });
    expect(result.ok).toBe(true);
    expect(result.entries.map((entry) => entry.id)).toEqual(["mannequin"]);
    expect(result.entries[0].files.model).toBe("chars/mannequin/mannequin.glb");
  });

  it("lists the stage and the lifebar in manifests the game accepts", async () => {
    const stages = await fetchStageManifest({
      fetchManifestSource: source("stage-manifest.json"),
    });
    expect(stages.ok && stages.entries.map((entry) => entry.files.def)).toEqual(
      ["stages/dojo.def"],
    );
    const lifebars = await fetchLifebarManifest({
      fetchManifestSource: source("lifebar-manifest.json"),
    });
    expect(lifebars.ok && lifebars.entries.map((entry) => entry.id)).toEqual([
      "default",
    ]);
  });

  it("lists a quick match mode, one round of a minute against the computer, and ships its file", () => {
    expect(JSON.parse(read("mode-manifest.json"))).toEqual([
      "quickmatch.jsonc",
    ]);
    const quickMatch = read("modes/quickmatch.jsonc");
    expect(quickMatch).toBe(
      readFileSync("scripts/demo-modes/quickmatch.jsonc", "utf8"),
    );
    expect(quickMatch).toContain('"rounds": 1');
    expect(quickMatch).toContain('"timeLimitSeconds": 60');
  });

  it("only lists files it has copied", () => {
    for (const manifest of ["roster-manifest.json", "stage-manifest.json"]) {
      for (const entry of JSON.parse(read(manifest))) {
        for (const file of [entry.files.def]) {
          expect(existsSync(path.join(target, file)), file).toBe(true);
        }
      }
    }
    for (const entry of JSON.parse(read("lifebar-manifest.json"))) {
      for (const file of entry.files) {
        expect(
          existsSync(path.join(target, "lifebars", entry.id, file)),
          file,
        ).toBe(true);
      }
    }
  });
});
