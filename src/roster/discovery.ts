// Turns a validated roster manifest into the actual displayable roster: for
// each entry, fetches its character files, mounts them into the game core and
// asks it for the character's name, so a corrupt/incomplete character
// surfaces as a clear per-entry error instead of crashing the whole screen or
// being silently dropped from the list. See backlog item 001. Mounting here
// means the match later reads the very files discovery validated.
import { coreName } from "../wasm/core-bridge.ts";
import type {
  CoreFile,
  characterName,
  missingFiles,
  mountFiles,
} from "../wasm/core-bridge.ts";
import type { RosterManifestEntry } from "./manifest.ts";

export type DiscoveredCharacter =
  | { id: string; portrait?: string; status: "ok"; name: string }
  | { id: string; portrait?: string; status: "error"; message: string };

export interface DiscoverRosterDeps {
  /** Fetches one file's raw bytes: a manifest path, or a game-root path the core's loader probed. */
  fetchBytes: (filePath: string) => Promise<Uint8Array>;
  /** Same contract as `wasm/core-bridge.ts`'s `mountFiles`. */
  mountFiles: typeof mountFiles;
  /** Same contract as `wasm/core-bridge.ts`'s `characterName`. */
  characterName: typeof characterName;
  /** Same contract as `wasm/core-bridge.ts`'s `missingFiles`. */
  missingFiles: typeof missingFiles;
}

// Files the core's loader may name in turn: a file it finds can name more.
const MAX_PROBE_ROUNDS = 4;

/**
 * Fetches a character's files as the core's files: its `.def`, `.air`, `.cns`
 * and `.sff` (a 3D character may have none) (a failed fetch rejects), and its `.snd` and `.cmd` when the
 * manifest lists them -- those two degrade rather than block, a character
 * with no sound file being legitimate (backlog item 013).
 */
export async function fetchCharacterFiles(
  entry: RosterManifestEntry,
  fetchBytes: (filePath: string) => Promise<Uint8Array>,
): Promise<CoreFile[]> {
  const requiredPaths = [entry.files.def, entry.files.air];
  if (entry.files.sff !== undefined) requiredPaths.push(entry.files.sff);
  requiredPaths.push(entry.files.cns);
  const required = await Promise.all(
    requiredPaths.map(async (filePath) => ({
      name: coreName(filePath),
      bytes: await fetchBytes(filePath),
    })),
  );
  const optional = await Promise.all(
    [entry.files.snd, entry.files.cmd].map((filePath) =>
      fetchOptionalFile(filePath, fetchBytes),
    ),
  );
  const present = optional.filter((file): file is CoreFile => file !== null);
  return [...required, ...present];
}

async function fetchOptionalFile(
  filePath: string | undefined,
  fetchBytes: (filePath: string) => Promise<Uint8Array>,
): Promise<CoreFile | null> {
  if (!filePath) return null;
  try {
    return { name: coreName(filePath), bytes: await fetchBytes(filePath) };
  } catch {
    // Absent on the server: the character plays without it, as on native.
    return null;
  }
}

/**
 * Discovers the roster: loads and validates every manifest entry in
 * parallel. Each entry resolves independently — one entry's fetch/load
 * failure never affects another's, and never rejects the overall call.
 */
export async function discoverRoster(
  entries: readonly RosterManifestEntry[],
  deps: DiscoverRosterDeps,
): Promise<DiscoveredCharacter[]> {
  return Promise.all(entries.map((entry) => discoverOne(entry, deps)));
}

async function discoverOne(
  entry: RosterManifestEntry,
  deps: DiscoverRosterDeps,
): Promise<DiscoveredCharacter> {
  let files: CoreFile[];
  try {
    files = await fetchCharacterFiles(entry, deps.fetchBytes);
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : String(err);
    return {
      id: entry.id,
      portrait: entry.portrait,
      status: "error",
      message: `could not fetch character files: ${message}`,
    };
  }

  const mounted = await deps.mountFiles(files);
  if (!mounted.ok) {
    return {
      id: entry.id,
      portrait: entry.portrait,
      status: "error",
      message: mounted.error,
    };
  }

  const probed = await mountProbedFiles(coreName(entry.files.def), deps);
  if (!probed.ok) {
    return {
      id: entry.id,
      portrait: entry.portrait,
      status: "error",
      message: probed.error,
    };
  }

  const result = await deps.characterName(coreName(entry.files.def));
  if (!result.ok) {
    return {
      id: entry.id,
      portrait: entry.portrait,
      status: "error",
      message: result.error,
    };
  }

  return {
    id: entry.id,
    portrait: entry.portrait,
    status: "ok",
    name: result.name,
  };
}

/**
 * Fetches and mounts the files the core's loader looked for in vain, at most
 * MAX_PROBE_ROUNDS times; a path that cannot be fetched counts as absent and
 * is not asked again.
 */
async function mountProbedFiles(
  def: string,
  deps: DiscoverRosterDeps,
): Promise<{ ok: true } | { ok: false; error: string }> {
  const tried = new Set<string>();
  for (let round = 0; round < MAX_PROBE_ROUNDS; round++) {
    const reply = await deps.missingFiles(def);
    // A failed probe is not an entry error: characterName reports a broken character.
    if (!reply.ok) return { ok: true };
    const paths = reply.data.files.filter((path) => !tried.has(path));
    if (paths.length === 0) return { ok: true };
    for (const path of paths) tried.add(path);

    const fetched = await Promise.all(
      paths.map((path) => fetchOptionalFile(path, deps.fetchBytes)),
    );
    const present = fetched.filter((file): file is CoreFile => file !== null);
    const mounted = await deps.mountFiles(present);
    if (!mounted.ok) return { ok: false, error: mounted.error };
  }
  return { ok: true };
}
