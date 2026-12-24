// Turns a validated stage manifest into the actual displayable stage list:
// for each entry, fetches its `.def` file, mounts it into the game core and
// validates it by loading it there, so a corrupt/incomplete stage surfaces as
// a clear per-entry error instead of crashing the whole screen or being
// silently dropped from the list. Mirrors `roster/discovery.ts`'s character
// equivalent — see backlog item 002 and .vibe/decisions/002. The stage's
// sprite sheet is mounted too: the core's match reads it from there.
import { coreName } from "../wasm/core-bridge.ts";
import type { loadStage, mountFiles } from "../wasm/core-bridge.ts";
import { type StageManifestEntry, fetchFirstFile } from "./manifest.ts";

export type DiscoveredStage =
  | { id: string; portrait?: string; status: "ok"; name: string }
  | { id: string; portrait?: string; status: "error"; message: string };

export interface DiscoverStagesDeps {
  /** Fetches one stage file's raw bytes, given its manifest path. */
  fetchBytes: (filePath: string) => Promise<Uint8Array>;
  /** Same contract as `wasm/core-bridge.ts`'s `mountFiles`. */
  mountFiles: typeof mountFiles;
  /** Same contract as `wasm/core-bridge.ts`'s `loadStage`. */
  loadStage: typeof loadStage;
}

/**
 * Discovers the stage list: loads and validates every manifest entry in
 * parallel. Each entry resolves independently — one entry's fetch/load
 * failure never affects another's, and never rejects the overall call.
 */
export async function discoverStages(
  entries: readonly StageManifestEntry[],
  deps: DiscoverStagesDeps,
): Promise<DiscoveredStage[]> {
  return Promise.all(entries.map((entry) => discoverOne(entry, deps)));
}

async function discoverOne(
  entry: StageManifestEntry,
  deps: DiscoverStagesDeps,
): Promise<DiscoveredStage> {
  let defBytes: Uint8Array;
  try {
    defBytes = await deps.fetchBytes(entry.files.def);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      id: entry.id,
      portrait: entry.portrait,
      status: "error",
      message: `could not fetch stage file: ${message}`,
    };
  }

  const defName = coreName(entry.files.def);
  const mounted = await deps.mountFiles([{ name: defName, bytes: defBytes }]);
  if (!mounted.ok) {
    return {
      id: entry.id,
      portrait: entry.portrait,
      status: "error",
      message: mounted.error,
    };
  }

  const result = await deps.loadStage(defName);

  if (!result.ok) {
    return {
      id: entry.id,
      portrait: entry.portrait,
      status: "error",
      message: result.error,
    };
  }

  const sheetFailure = await mountSheet(
    result.stage.bgDef.spriteFile,
    result.stage.spriteFiles,
    deps,
  );
  if (sheetFailure !== null) {
    return {
      id: entry.id,
      portrait: entry.portrait,
      status: "error",
      message: sheetFailure,
    };
  }

  return {
    id: entry.id,
    portrait: entry.portrait,
    status: "ok",
    name: result.stage.name,
  };
}

/** Mounts the sprite sheet the stage's `.def` names, if it names one; the reason when it cannot. */
async function mountSheet(
  spriteFile: string,
  spriteFiles: readonly string[],
  deps: DiscoverStagesDeps,
): Promise<string | null> {
  if (spriteFile === "") return null;
  let bytes: Uint8Array;
  let sheetPath = "";
  try {
    bytes = await fetchFirstFile(spriteFiles, async (name) => {
      const fetched = await deps.fetchBytes(name);
      sheetPath = name;
      return fetched;
    });
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return `could not fetch stage file: ${message}`;
  }
  const mounted = await deps.mountFiles([{ name: coreName(sheetPath), bytes }]);
  if (!mounted.ok) return mounted.error;
  return null;
}
