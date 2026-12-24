#!/usr/bin/env node
// Puts the content the game ships with into `public/` (gitignored), in the
// layout of a game folder (`chars/`, `stages/`, `lifebars/`), and writes the
// three manifests the web game reads: a visitor can play at once, with
// content that is ours to give (a CC0 character, a stage drawn by a script, a lifebar made
// for the tests). Run by the npm `predev` and `prebuild` hooks. The copies are
// made from `native/testdata/`, never committed twice.

import { copyFile, mkdir, rm, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { STAGE_FILES, buildDemoStage } from "./demo-stage.mjs";

const SOURCE = "native/testdata";
const MANNEQUIN = `${SOURCE}/model3d/mannequin`;

/** Where each file goes in the deployed folder, by what it is part of. */
export const DEMO_CONTENT = {
  character: [
    "mannequin.def",
    "mannequin.air",
    "mannequin.cns",
    "mannequin.cmd",
    "mannequin.glb",
    "movelist.dat",
    "CREDITS",
  ].map((name) => `chars/mannequin/${name}`),
  stage: [STAGE_FILES.def, STAGE_FILES.sheet],
  lifebar: ["lifebars/default/fight.def", "lifebars/default/fight.sff"],
};

/** The folder each deployed file is copied from. */
function sourceOf(file) {
  if (file.startsWith("chars/mannequin/")) {
    return `${MANNEQUIN}/${file.slice("chars/mannequin/".length)}`;
  }
  return `${SOURCE}/content/${file}`;
}

const ROSTER = [
  {
    id: "mannequin",
    files: {
      def: "chars/mannequin/mannequin.def",
      air: "chars/mannequin/mannequin.air",
      cns: "chars/mannequin/mannequin.cns",
      cmd: "chars/mannequin/mannequin.cmd",
      model: "chars/mannequin/mannequin.glb",
    },
  },
];
/** The modes the site adds to the built-in ones, in `scripts/demo-modes/`. */
const MODES = ["quickmatch.jsonc"];
const STAGES = [{ id: "dojo", files: { def: STAGE_FILES.def } }];
const LIFEBARS = [{ id: "default", files: ["fight.def", "fight.sff"] }];

export async function prepareDemoContent({
  targetDir = "public",
  log = console,
} = {}) {
  for (const folder of ["chars", "stages", "lifebars", "modes"]) {
    await rm(path.join(targetDir, folder), { recursive: true, force: true });
  }
  const stage = buildDemoStage();
  const written = {
    [STAGE_FILES.def]: stage.def,
    [STAGE_FILES.sheet]: stage.sheet,
  };
  for (const file of Object.values(DEMO_CONTENT).flat()) {
    const destination = path.join(targetDir, file);
    await mkdir(path.dirname(destination), { recursive: true });
    if (file in written) {
      await writeFile(destination, written[file]);
    } else {
      await copyFile(sourceOf(file), destination);
    }
  }
  await mkdir(path.join(targetDir, "modes"), { recursive: true });
  for (const mode of MODES) {
    await copyFile(
      `scripts/demo-modes/${mode}`,
      path.join(targetDir, "modes", mode),
    );
  }
  const manifests = {
    "mode-manifest.json": MODES,
    "roster-manifest.json": ROSTER,
    "stage-manifest.json": STAGES,
    "lifebar-manifest.json": LIFEBARS,
  };
  for (const [name, manifest] of Object.entries(manifests)) {
    await writeFile(
      path.join(targetDir, name),
      `${JSON.stringify(manifest, null, 2)}\n`,
    );
  }
  log.log(`Prepared the content the game ships with in ${targetDir}/`);
}

const isMainModule =
  process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1];
if (isMainModule) {
  await prepareDemoContent();
}
