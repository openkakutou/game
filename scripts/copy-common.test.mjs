import { readFileSync } from "node:fs";
import {
  mkdir,
  mkdtemp,
  readFile,
  readdir,
  rm,
  writeFile,
} from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import {
  CopyCommonError,
  DEFAULT_SOURCE_DIR,
  DEFAULT_TARGET_DIR,
  EXIT_CODES,
  copyCommon,
  main,
} from "./copy-common.mjs";

let sourceDir;
let targetDir;

beforeEach(async () => {
  const root = await mkdtemp(path.join(tmpdir(), "copy-common-"));
  sourceDir = path.join(root, "common");
  targetDir = path.join(root, "public", "common");
  await mkdir(sourceDir, { recursive: true });
});

afterEach(async () => {
  await rm(path.dirname(sourceDir), { recursive: true, force: true });
});

const silent = { log: { log() {} } };

describe("copyCommon", () => {
  it("copies every file of the source folder into the target folder", async () => {
    await writeFile(path.join(sourceDir, "common1.cns.zss"), "zss");
    await writeFile(path.join(sourceDir, "fightfx.air"), "air");

    await copyCommon({ sourceDir, targetDir, ...silent });

    expect((await readdir(targetDir)).sort()).toEqual([
      "common1.cns.zss",
      "fightfx.air",
    ]);
    expect(
      await readFile(path.join(targetDir, "common1.cns.zss"), "utf8"),
    ).toBe("zss");
  });

  it("clears the target first so a removed file does not linger", async () => {
    await mkdir(targetDir, { recursive: true });
    await writeFile(path.join(targetDir, "old.cns"), "old");
    await writeFile(path.join(sourceDir, "new.cns"), "new");

    await copyCommon({ sourceDir, targetDir, ...silent });

    expect(await readdir(targetDir)).toEqual(["new.cns"]);
  });

  it("fails with a named error when the source folder is missing", async () => {
    await rm(sourceDir, { recursive: true });

    const error = await copyCommon({ sourceDir, targetDir, ...silent }).catch(
      (e) => e,
    );

    expect(error).toBeInstanceOf(CopyCommonError);
    expect(error.exitCode).toBe(EXIT_CODES.MISSING_SOURCE);
    expect(error.message).toContain(sourceDir);
  });
});

describe("main", () => {
  it("returns the missing-source exit code instead of throwing", async () => {
    await rm(sourceDir, { recursive: true });

    expect(await main({ sourceDir, targetDir, ...silent })).toBe(
      EXIT_CODES.MISSING_SOURCE,
    );
  });
});

describe("deploy wiring", () => {
  const scripts = JSON.parse(
    readFileSync(
      path.resolve(import.meta.dirname, "..", "package.json"),
      "utf8",
    ),
  ).scripts;

  it("runs the copy before dev and before build", () => {
    for (const hook of [scripts.predev, scripts.prebuild]) {
      expect(hook.split(" && ")[0]).toBe("node scripts/copy-common.mjs");
    }
  });

  it("then prepares the content the game ships with", () => {
    for (const hook of [scripts.predev, scripts.prebuild]) {
      expect(hook).toContain("node scripts/prepare-demo-content.mjs");
    }
  });

  it("copies the repo's common folder into the served public/common", () => {
    expect(DEFAULT_SOURCE_DIR).toBe("common");
    expect(DEFAULT_TARGET_DIR).toBe("public/common");
  });
});
