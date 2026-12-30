// The common hit sparks (`common/fightfx.air` and `.sff`), which the core draws
// a blow's spark from in a match of any character, and the common sounds
// (`common/common.snd`), where it reads the sound of a hit written without the
// `S` prefix: a match shows and plays none without them. With them, the effects
// and sounds of the prefix GO (`common/gofx/`), those of a dizziness and of a
// broken guard.

import type { CoreFile, mountFiles } from "../wasm/core-bridge.ts";

const SPARK_FILES = ["common/fightfx.air", "common/fightfx.sff"];
const SOUND_FILES = ["common/common.snd"];
const GO_FILES = ["def", "air", "sff", "snd"].map(
  (extension) => `common/gofx/gofx.${extension}`,
);

export interface MountCommonEffectsDeps {
  fetchBytes: (filePath: string) => Promise<Uint8Array>;
  mountFiles: typeof mountFiles;
}

/** Why the sparks (those of the prefix GO included) and the sounds could not be mounted, "" when they are. */
export interface CommonEffectsErrors {
  sparks: string;
  sounds: string;
}

/** Mounts the common hit sparks, the common sounds and the effects of the prefix GO: none needs another. */
export async function mountCommonEffects(
  deps: MountCommonEffectsDeps,
): Promise<CommonEffectsErrors> {
  const sparks = await mountAll(SPARK_FILES, deps);
  const sounds = await mountAll(SOUND_FILES, deps);
  const goEffects = await mountAll(GO_FILES, deps);
  const effects = new Set([sparks, goEffects]);
  effects.delete("");
  return { sparks: [...effects].join("; "), sounds };
}

/** Mounts every file of `names`, or none: the reason, else "". */
async function mountAll(
  names: readonly string[],
  deps: MountCommonEffectsDeps,
): Promise<string> {
  const files: CoreFile[] = [];
  for (const name of names) {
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
