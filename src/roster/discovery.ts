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
  mountFiles,
} from "../wasm/core-bridge.ts";
import type { RosterManifestEntry } from "./manifest.ts";

export type DiscoveredCharacter =
  | { id: string; portrait: string; status: "ok"; name: string }
  | { id: string; portrait: string; status: "error"; message: string };

export interface DiscoverRosterDeps {
  /** Fetches one character file's raw bytes, given its manifest path. */
  fetchBytes: (filePath: string) => Promise<Uint8Array>;
  /** Same contract as `wasm/core-bridge.ts`'s `mountFiles`. */
  mountFiles: typeof mountFiles;
  /** Same contract as `wasm/core-bridge.ts`'s `characterName`. */
  characterName: typeof characterName;
}

/**
 * Fetches a character's files as the core's files: its `.def`, `.air`, `.sff`
 * and `.cns` (a failed fetch rejects), and its `.snd` and `.cmd` when the
 * manifest lists them -- those two degrade rather than block, a character
 * with no sound file being legitimate (backlog item 013).
 *
 * Shortcut: only the files the roster manifest lists are mounted, so a
 * character whose `.def` points at other files (extra `stN` state files, a
 * `stcommon`) loads without them; upgrade when content is mounted by folder
 * (backlog item 054).
 */
export async function fetchCharacterFiles(
  entry: RosterManifestEntry,
  fetchBytes: (filePath: string) => Promise<Uint8Array>,
): Promise<CoreFile[]> {
  const required = await Promise.all(
    [entry.files.def, entry.files.air, entry.files.sff, entry.files.cns].map(
      async (filePath) => ({
        name: coreName(filePath),
        bytes: await fetchBytes(filePath),
      }),
    ),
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
