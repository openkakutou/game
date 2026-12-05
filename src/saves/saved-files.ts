import type { CoreFile } from "../wasm/core-bridge.ts";
import type { SavedFile } from "../wasm/core-types.ts";

/**
 * Every OpenKakutou web app shares the `openkakutou.github.io` origin, so
 * its `localStorage`: the keys carry this app's prefix (see
 * `i18n.ts`'s `STORAGE_KEY`).
 */
export const SAVE_KEY_PREFIX = "game-save:";

/**
 * The files the game core writes (the best run times, the replays), kept in
 * browser storage between visits: the frames hand them over, the next start
 * mounts them back into the core before its flow starts.
 */
export interface SavedFileStore {
  /** Every kept file, as the core reads it. */
  load(): CoreFile[];
  /**
   * Keeps each file, replacing the one of the same name; a file with an empty
   * text is a removed one and is forgotten, first, so a full storage can still
   * make room. Returns the error of the first file that could not be kept, or
   * `null`.
   */
  save(files: readonly SavedFile[]): string | null;
}

/** Browser storage, or `null` when the browser refuses it (a privacy mode). */
function browserStorage(): Storage | null {
  try {
    return globalThis.localStorage ?? null;
  } catch {
    return null;
  }
}

/**
 * A store over `storage` (defaults to `localStorage`). Without storage the
 * store keeps nothing: the game plays, the best times last the visit.
 */
export function createSavedFileStore(
  storage: Storage | null = browserStorage(),
): SavedFileStore {
  const encoder = new TextEncoder();
  return {
    load() {
      if (storage === null) return [];
      const files: CoreFile[] = [];
      for (let i = 0; i < storage.length; i++) {
        const key = storage.key(i);
        if (key === null || !key.startsWith(SAVE_KEY_PREFIX)) continue;
        const text = storage.getItem(key);
        if (text === null) continue;
        files.push({
          name: key.slice(SAVE_KEY_PREFIX.length),
          bytes: encoder.encode(text),
        });
      }
      return files;
    },
    save(files) {
      if (storage === null || files.length === 0) return null;
      for (const file of files) {
        if (file.text === "") storage.removeItem(SAVE_KEY_PREFIX + file.name);
      }
      for (const file of files) {
        if (file.text === "") continue;
        try {
          storage.setItem(SAVE_KEY_PREFIX + file.name, file.text);
        } catch (err: unknown) {
          const reason = err instanceof Error ? err.message : String(err);
          return `${file.name}: ${reason}`;
        }
      }
      return null;
    },
  };
}
