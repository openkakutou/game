import { describe, expect, it } from "vitest";
import { SAVE_KEY_PREFIX, createSavedFileStore } from "./saved-files.ts";

/** A `Storage` over a map, whose `setItem` can be made to throw. */
function memoryStorage(initial: Record<string, string> = {}): Storage & {
  failWith: Error | null;
} {
  const items = new Map(Object.entries(initial));
  return {
    failWith: null,
    get length() {
      return items.size;
    },
    key: (i) => [...items.keys()][i] ?? null,
    getItem: (key) => items.get(key) ?? null,
    setItem(key, value) {
      if (this.failWith !== null) throw this.failWith;
      items.set(key, value);
    },
    removeItem: (key) => {
      items.delete(key);
    },
    clear: () => items.clear(),
  };
}

const text = (bytes: Uint8Array): string => new TextDecoder().decode(bytes);

describe("createSavedFileStore", () => {
  it("gives back a kept file by its name, as bytes", () => {
    const store = createSavedFileStore(memoryStorage());

    expect(
      store.save([{ name: "save/records.json", text: '{"a":1}' }]),
    ).toBeNull();

    const files = store.load();
    expect(files.map((f) => f.name)).toEqual(["save/records.json"]);
    expect(text(files[0].bytes)).toBe('{"a":1}');
  });

  it("replaces a file saved again under the same name", () => {
    const store = createSavedFileStore(memoryStorage());
    store.save([{ name: "save/records.json", text: "old" }]);
    store.save([{ name: "save/records.json", text: "new" }]);

    const files = store.load();
    expect(files).toHaveLength(1);
    expect(text(files[0].bytes)).toBe("new");
  });

  it("forgets a file saved with an empty text, and does so before keeping the others", () => {
    const storage = memoryStorage();
    const store = createSavedFileStore(storage);
    store.save([{ name: "save/replays/old.replay", text: "{}" }]);
    storage.failWith = new Error("quota exceeded");

    // The new replay does not fit: the removal still goes through first.
    const error = store.save([
      { name: "save/replays/new.replay", text: "{}" },
      { name: "save/replays/old.replay", text: "" },
    ]);

    expect(error).toBe("save/replays/new.replay: quota exceeded");
    expect(store.load()).toEqual([]);
  });

  it("reads only this app's keys, not another app's on the same origin", () => {
    const store = createSavedFileStore(
      memoryStorage({
        "game-locale": "fr",
        "other-app:save/records.json": "{}",
        [`${SAVE_KEY_PREFIX}save/records.json`]: "{}",
      }),
    );

    expect(store.load().map((f) => f.name)).toEqual(["save/records.json"]);
  });

  it("reports the file the browser refused to keep", () => {
    const storage = memoryStorage();
    storage.failWith = new Error("quota exceeded");
    const store = createSavedFileStore(storage);

    expect(store.save([{ name: "save/records.json", text: "{}" }])).toBe(
      "save/records.json: quota exceeded",
    );
  });

  it("keeps nothing and reports nothing without browser storage", () => {
    const store = createSavedFileStore(null);

    expect(store.save([{ name: "save/records.json", text: "{}" }])).toBeNull();
    expect(store.load()).toEqual([]);
  });
});
