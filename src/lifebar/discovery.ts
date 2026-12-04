// Fetches the files of every lifebar folder the manifest lists and mounts them
// into the game core under `lifebars/<id>/`, before the flow starts: the core
// reads the lifebar from there, and falls back to the web's own bars (the
// built-in ones) when it finds none usable. A file that cannot be fetched or
// mounted is skipped and reported, never retried.
import type { CoreFile, mountFiles } from "../wasm/core-bridge.ts";
import type { LifebarManifestEntry } from "./manifest.ts";

export interface DiscoverLifebarsDeps {
  /** Fetches one file's raw bytes, given its URL path. */
  fetchBytes: (filePath: string) => Promise<Uint8Array>;
  /** Same contract as `wasm/core-bridge.ts`'s `mountFiles`. */
  mountFiles: typeof mountFiles;
}

/** Mounts every lifebar file it can; returns one message per file it could not. */
export async function discoverLifebars(
  entries: readonly LifebarManifestEntry[],
  deps: DiscoverLifebarsDeps,
): Promise<string[]> {
  const reports: string[] = [];
  for (const entry of entries) {
    for (const file of entry.files) {
      const name = `lifebars/${entry.id}/${file}`;
      const failure = await mountOne(name, deps);
      if (failure !== null) reports.push(`${name}: ${failure}`);
    }
  }
  return reports;
}

/** The reason the file could not be fetched or mounted, or null. */
async function mountOne(
  name: string,
  deps: DiscoverLifebarsDeps,
): Promise<string | null> {
  let bytes: Uint8Array;
  try {
    bytes = await deps.fetchBytes(`./${name}`);
  } catch (err: unknown) {
    return err instanceof Error ? err.message : String(err);
  }
  const file: CoreFile = { name, bytes };
  const mounted = await deps.mountFiles([file]);
  if (!mounted.ok) return mounted.error;
  return null;
}
