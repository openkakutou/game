#!/usr/bin/env node
// Copies the repo's `common/` folder into `public/common/` (gitignored) so the
// web build serves it: the core's loader looks for a character's `stcommon`
// there when the character folder has none (backlog item 054). Run by the
// npm `predev` and `prebuild` hooks.

import { cp, rm, stat } from "node:fs/promises";
import { fileURLToPath } from "node:url";

export const EXIT_CODES = Object.freeze({
  MISSING_SOURCE: 3,
});

export const DEFAULT_SOURCE_DIR = "common";
export const DEFAULT_TARGET_DIR = "public/common";

export class CopyCommonError extends Error {
  constructor(message, exitCode) {
    super(message);
    this.name = "CopyCommonError";
    this.exitCode = exitCode;
  }
}

/**
 * Replaces `targetDir` with a copy of `sourceDir`, clearing it first so a
 * file removed from `common/` never lingers in the deployed copy.
 */
export async function copyCommon({
  sourceDir = DEFAULT_SOURCE_DIR,
  targetDir = DEFAULT_TARGET_DIR,
  log = console,
} = {}) {
  try {
    await stat(sourceDir);
  } catch {
    throw new CopyCommonError(
      `Missing common folder: ${sourceDir} (it holds the stcommon files the web build deploys).`,
      EXIT_CODES.MISSING_SOURCE,
    );
  }
  await rm(targetDir, { recursive: true, force: true });
  await cp(sourceDir, targetDir, { recursive: true });
  log.log(`Copied ${sourceDir}/ to ${targetDir}/`);
}

/** CLI entry point: returns the exit code so tests can call it. */
export async function main(overrides = {}) {
  try {
    await copyCommon(overrides);
    return 0;
  } catch (error) {
    if (error instanceof CopyCommonError) {
      process.stderr.write(`${error.message}\n`);
      return error.exitCode;
    }
    process.stderr.write(`Unexpected error: ${error.message}\n`);
    return 1;
  }
}

const isMainModule =
  process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1];
if (isMainModule) {
  main().then((exitCode) => {
    process.exitCode = exitCode;
  });
}
