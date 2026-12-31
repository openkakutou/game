import { rmSync } from "node:fs";
import { expect, test } from "@playwright/test";
import {
  type Counts,
  UPDATE_ENV,
  countProblems,
  countsOf,
  holdProblems,
  readCounts,
  writeCounts,
} from "./match-counts";
import {
  type Fault,
  MATCHES,
  type MatchFiles,
  type MatchName,
  type Probed,
  openMatch,
  playMatch,
  writeMatchFiles,
} from "./match-probe";

/**
 * What the page asks of WebGL and of core.wasm while it plays the two matches
 * of `native/internal/framecheck` (backlog item 207, docs/testing.md): draw
 * calls, bytes sent to buffers, whole and partial texture uploads, and what is
 * alive and held at the end of each round. The page plays the replay of each
 * match, driven by animation frames the probe gives one at a time.
 */

// The first round is the warm-up and the memory is compared from round 2 to the
// last: 3 rounds are the least that check; a software WebGL makes more too long.
const ROUNDS = 3;

test.describe.configure({ mode: "serial", timeout: 900_000 });

let files: MatchFiles;
test.afterAll(() => {
  rmSync(files.dir, { recursive: true, force: true });
});

test.beforeAll(() => {
  files = writeMatchFiles(ROUNDS);
});

async function probe(
  page: import("@playwright/test").Page,
  name: MatchName,
  fault?: Fault,
): Promise<Probed> {
  await openMatch(page, { files, name, rounds: ROUNDS, fault });
  return playMatch(page);
}

const measured: Record<string, Counts> = {};

for (const name of MATCHES) {
  test(`${name} stays within the recorded figures`, async ({ page }) => {
    const probed = await probe(page, name);
    measured[name] = countsOf(probed);
    expect(holdProblems(name, probed)).toEqual([]);
    if (process.env[UPDATE_ENV] !== undefined) return;
    expect(countProblems(name, readCounts()[name], measured[name])).toEqual([]);
  });
}

test.afterAll(() => {
  if (process.env[UPDATE_ENV] === undefined) return;
  // A match that did not complete failed above: what was measured says nothing, and is not written.
  if (Object.keys(measured).length < MATCHES.length) return;
  writeCounts(measured);
});

// The faults are put in the page's calls, not in the program: the check must see them.
// They cost a match each: run with FAULTS=1.
const faults =
  process.env.FAULTS === undefined ? test.describe.skip : test.describe;
faults("faults", () => {
  test("one more draw call a frame is found", async ({ page }) => {
    const found = countProblems(
      "brakk-brakk",
      readCounts()["brakk-brakk"],
      countsOf(await probe(page, "brakk-brakk", "draw")),
    );
    expect(found.join("\n")).toContain("draw calls a frame, mean");
  });
  test("a texture uploaded each frame is found", async ({ page }) => {
    const found = countProblems(
      "brakk-brakk",
      readCounts()["brakk-brakk"],
      countsOf(await probe(page, "brakk-brakk", "upload")),
    );
    expect(found.join("\n")).toContain("whole textures uploaded");
  });
  test("a texture made each frame and never deleted is found", async ({
    page,
  }) => {
    const found = countProblems(
      "brakk-brakk",
      readCounts()["brakk-brakk"],
      countsOf(await probe(page, "brakk-brakk", "texture")),
    );
    expect(found.join("\n")).toContain("textures alive at the end of round");
  });
  test("a file kept in the core each frame is found", async ({ page }) => {
    const found = holdProblems(
      "brakk-brakk",
      await probe(page, "brakk-brakk", "memory"),
    );
    expect(found.join("\n")).toContain("of core.wasm grew");
  });
});
