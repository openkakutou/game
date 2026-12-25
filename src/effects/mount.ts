// The common hit sparks (`common/fightfx.air` and `.sff`), which the core draws
// a blow's spark from in a match of any character: it draws none without them.

import type { CoreFile, mountFiles } from "../wasm/core-bridge.ts";

const EFFECT_FILES = ["common/fightfx.air", "common/fightfx.sff"];

export interface MountCommonEffectsDeps {
  fetchBytes: (filePath: string) => Promise<Uint8Array>;
  mountFiles: typeof mountFiles;
}

/** Mounts the common hit sparks; the reason when they could not be, else "". */
export async function mountCommonEffects(
  deps: MountCommonEffectsDeps,
): Promise<string> {
  const files: CoreFile[] = [];
  for (const name of EFFECT_FILES) {
    try {
      files.push({ name, bytes: await deps.fetchBytes(`./${name}`) });
    } catch (err: unknown) {
      let reason = String(err);
      if (err instanceof Error) reason = err.message;
      return `${name}: ${reason}`;
    }
  }
  const mounted = await deps.mountFiles(files);
  if (!mounted.ok) return mounted.error;
  return "";
}
