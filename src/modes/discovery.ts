// The game modes a site adds to the built-in ones: the files `mode-manifest.json`
// lists, mounted under `modes/` before the flow starts (the core lists the
// mounted modes first, in file-name order, then the built-in ones it did not
// find). The manifest is optional: a site that lists none has the built-in modes.

import type { CoreFile, mountFiles } from "../wasm/core-bridge.ts";

const MANIFEST_URL = "./mode-manifest.json";

export interface MountModesDeps {
  /** The manifest's raw JSON. Defaults to `fetch(MANIFEST_URL)`; injectable for testing. */
  fetchManifestSource?: () => Promise<string>;
  fetchBytes: (filePath: string) => Promise<Uint8Array>;
  mountFiles: typeof mountFiles;
}

async function defaultManifestSource(): Promise<string> {
  const response = await fetch(MANIFEST_URL);
  if (!response.ok) throw new Error(`${response.status}`);
  return response.text();
}

function isModeFileName(value: unknown): value is string {
  return (
    typeof value === "string" &&
    /^[\w.-]+\.jsonc?$/i.test(value) &&
    !value.includes("..")
  );
}

/** Mounts the modes of the manifest; the notice to show when something could not be, else "". */
export async function mountModes(deps: MountModesDeps): Promise<string> {
  let source: string;
  try {
    source = await (deps.fetchManifestSource ?? defaultManifestSource)();
  } catch {
    return "";
  }
  let names: unknown;
  try {
    names = JSON.parse(source);
  } catch {
    names = null;
  }
  if (!Array.isArray(names) || !names.every(isModeFileName)) {
    return "The mode manifest is not a list of .json or .jsonc file names.";
  }
  const reports: string[] = [];
  for (const name of names) {
    const coreName = `modes/${name}`;
    let bytes: Uint8Array;
    try {
      bytes = await deps.fetchBytes(`./${coreName}`);
    } catch (err: unknown) {
      reports.push(
        `${coreName}: ${err instanceof Error ? err.message : String(err)}`,
      );
      continue;
    }
    const file: CoreFile = { name: coreName, bytes };
    const mounted = await deps.mountFiles([file]);
    if (!mounted.ok) reports.push(`${coreName}: ${mounted.error}`);
  }
  return reports.join("; ");
}
