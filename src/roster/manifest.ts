// The character roster is a deploy-time-configured JSON manifest fetched at
// runtime (`public/roster-manifest.json`), not compiled into the JS bundle —
// so a deployment can swap the roster without a rebuild. See
// .vibe/decisions/001-roster-selection-screen-design.md.

const DEFAULT_MANIFEST_URL = "./roster-manifest.json";

/** One character's file paths and static portrait image, as listed in the manifest. */
export interface RosterManifestEntry {
  id: string;
  files: {
    def: string;
    air: string;
    /** The sprite file. Optional for a 3D character (one with `model`), as in its `.def` the `sprite` key is. */
    sff?: string;
    cns: string;
    /** Marks a 3D character: its glTF model, which the core's loader asks for (probed) and is mounted like the other files it names. */
    model?: string;
    /** The character's `.cmd` (input command) file path, parsed at match start so routed input (backlog item 006) can resolve to recognized commands. */
    cmd: string;
    /** The character's `.snd` sound file path, decoded at match start so its hit/voice/taunt sound effects (backlog item 013) can play. Optional and legitimately absent for a character with no sound file — unlike `def`/`air`/`cns`/`cmd`, which every entry must have (and `sff`, which every entry without a `model` must have). */
    snd?: string;
  };
  /** Unused by the game, which draws portraits from the sprite files; kept for manifests written for it. */
  portrait?: string;
}

export type RosterManifestResult =
  | { ok: true; entries: RosterManifestEntry[] }
  | { ok: false; error: string };

export interface FetchRosterManifestOptions {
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

function isValidEntry(value: unknown): value is RosterManifestEntry {
  if (typeof value !== "object" || value === null) return false;
  const entry = value as Record<string, unknown>;
  if (typeof entry.id !== "string" || entry.id.length === 0) return false;
  if (entry.portrait !== undefined && typeof entry.portrait !== "string") {
    return false;
  }
  const files = entry.files;
  if (typeof files !== "object" || files === null) return false;
  const f = files as Record<string, unknown>;
  const hasModel = typeof f.model === "string" && f.model.length > 0;
  if (f.model !== undefined && !hasModel) return false;
  if (f.sff === undefined && !hasModel) return false;
  if (f.sff !== undefined && typeof f.sff !== "string") return false;
  return (
    typeof f.def === "string" &&
    typeof f.air === "string" &&
    typeof f.cns === "string" &&
    typeof f.cmd === "string" &&
    (f.snd === undefined || typeof f.snd === "string")
  );
}

/**
 * Fetches and validates the roster manifest, returning a typed result
 * instead of throwing on a network failure or malformed JSON. An empty
 * array (`[]`) is a valid manifest — the committed default ships empty; a
 * real deployment overwrites the file with its actual roster.
 */
export async function fetchRosterManifest(
  options: FetchRosterManifestOptions = {},
): Promise<RosterManifestResult> {
  const fetchManifestSource =
    options.fetchManifestSource ?? defaultFetchManifestSource;

  let source: string;
  try {
    source = await fetchManifestSource();
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return { ok: false, error: `failed to fetch roster manifest: ${message}` };
  }

  let parsed: unknown;
  try {
    parsed = JSON.parse(source);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      ok: false,
      error: `roster manifest is not valid JSON: ${message}`,
    };
  }

  if (!Array.isArray(parsed)) {
    return { ok: false, error: "roster manifest must be a JSON array" };
  }

  const entries: RosterManifestEntry[] = [];
  for (const [index, item] of parsed.entries()) {
    if (!isValidEntry(item)) {
      return {
        ok: false,
        error: `roster manifest entry at index ${index} is missing required fields (id, files.def/air/cns and files.sff or files.model)`,
      };
    }
    entries.push(item);
  }

  return { ok: true, entries };
}
