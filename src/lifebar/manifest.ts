// The lifebar manifest is a deploy-time-configured JSON manifest fetched at
// runtime (`public/lifebar-manifest.json`), not compiled into the JS bundle --
// the same design as `roster/manifest.ts` and `stage/manifest.ts`. It lists the
// lifebar folders and the files of each; they are mounted into the game core
// under `lifebars/<id>/`, where the core's game finds the lifebar the settings
// name (`lifebars/default` when none is named), as the native game does.

const DEFAULT_MANIFEST_URL = "./lifebar-manifest.json";

/** One lifebar folder: its name, and its files as paths relative to it (the `.def`, the `.sff`, the `.snd`, the fonts it names). */
export interface LifebarManifestEntry {
  id: string;
  files: string[];
}

export type LifebarManifestResult =
  | { ok: true; entries: LifebarManifestEntry[] }
  | { ok: false; error: string };

export interface FetchLifebarManifestOptions {
  /** Fetches the manifest's raw JSON text. Defaults to `fetch(DEFAULT_MANIFEST_URL)`. */
  fetchManifestSource?: () => Promise<string>;
}

async function defaultFetchManifestSource(): Promise<string> {
  const response = await fetch(DEFAULT_MANIFEST_URL);
  if (!response.ok) {
    throw new Error(
      `failed to fetch ${DEFAULT_MANIFEST_URL}: ${response.status} ${response.statusText}`,
    );
  }
  return response.text();
}

/** A path that stays inside its folder: relative, no `..` segment. */
function isInnerPath(value: unknown): value is string {
  if (typeof value !== "string" || value.length === 0) return false;
  if (value.startsWith("/")) return false;
  return !value.split("/").includes("..");
}

function isValidEntry(value: unknown): value is LifebarManifestEntry {
  if (typeof value !== "object" || value === null) return false;
  const entry = value as Record<string, unknown>;
  if (typeof entry.id !== "string" || entry.id.length === 0) return false;
  if (entry.id.includes("/")) return false;
  if (entry.id === "..") return false;
  if (!Array.isArray(entry.files) || entry.files.length === 0) return false;
  return entry.files.every(isInnerPath);
}

/**
 * Fetches and validates the lifebar manifest, returning a typed result instead
 * of throwing. An empty array is valid: the committed default ships empty, and
 * a game with no lifebar draws the web's own bars.
 */
export async function fetchLifebarManifest(
  options: FetchLifebarManifestOptions = {},
): Promise<LifebarManifestResult> {
  const fetchManifestSource =
    options.fetchManifestSource ?? defaultFetchManifestSource;

  let source: string;
  try {
    source = await fetchManifestSource();
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `failed to fetch lifebar manifest: ${message}` };
  }

  let parsed: unknown;
  try {
    parsed = JSON.parse(source);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      ok: false,
      error: `lifebar manifest is not valid JSON: ${message}`,
    };
  }

  if (!Array.isArray(parsed)) {
    return { ok: false, error: "lifebar manifest must be a JSON array" };
  }

  const entries: LifebarManifestEntry[] = [];
  for (const [index, item] of parsed.entries()) {
    if (!isValidEntry(item)) {
      return {
        ok: false,
        error: `lifebar manifest entry at index ${index} needs an id without a slash and a list of files inside its folder (id, files)`,
      };
    }
    entries.push(item);
  }
  return { ok: true, entries };
}
