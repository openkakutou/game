// What a visitor's own folder holds, found the way the desktop game finds its
// content: characters in `chars/<name>/`, stages in `stages/`, lifebars in
// `lifebars/<name>/`. The folder is read in the browser and sent nowhere; its
// files are read only when the game asks for them. Whatever cannot be loaded
// is named, with its reason, and the rest plays.

import type { LifebarManifestEntry } from "../lifebar/manifest.ts";
import type { RosterManifestEntry } from "../roster/manifest.ts";
import type { StageManifestEntry } from "../stage/manifest.ts";
import { readStageFile } from "../wasm/core-bridge.ts";

/** A file the visitor chose, with its path from the folder they picked (the folder's own name first). */
export interface PickedFile {
  path: string;
  file: File;
}

export interface ContentProblem {
  /** What could not be loaded: a folder or a file of the game folder layout. */
  name: string;
  reason: string;
}

export interface UserContent {
  characters: RosterManifestEntry[];
  stages: StageManifestEntry[];
  lifebars: LifebarManifestEntry[];
  problems: ContentProblem[];
  /** The bytes of a file by its path in the game folder, whatever its letter case or separators; null when the folder has none. */
  read(path: string): Promise<Uint8Array | null>;
}

/** Same contract as `wasm/core-bridge.ts`'s `readStageFile`. */
export type StageFileReader = (
  name: string,
  bytes: Uint8Array,
) => ReturnType<typeof readStageFile>;

interface Entry {
  /** Path in the game folder layout, spelled as in the picked folder (but for its first segment). */
  name: string;
  file: File;
}

const CATEGORIES = ["chars", "stages", "lifebars"];

type Sections = Map<string, Map<string, string>>;

/** A file's bytes, read with `FileReader` (every browser has it, and so does the test environment's `File`). */
export function readFileBytes(file: File): Promise<Uint8Array> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(new Uint8Array(reader.result as ArrayBuffer));
    reader.onerror = () => reject(reader.error);
    reader.readAsArrayBuffer(file);
  });
}

async function defaultReadText(file: File): Promise<string> {
  return new TextDecoder("windows-1252").decode(await readFileBytes(file));
}

/** The path as slash-separated segments, without empty ones and `.`. */
function segmentsOf(path: string): string[] {
  return path
    .replaceAll("\\", "/")
    .split("/")
    .filter((segment) => segment !== "" && segment !== ".");
}

function parseSections(text: string): Sections {
  const sections: Sections = new Map();
  let current: Map<string, string> | null = null;
  for (const raw of text.split(/\r?\n/)) {
    const line = raw.split(";")[0]?.trim() ?? "";
    const header = /^\[(.+)\]$/.exec(line);
    if (header) {
      const name = (header[1] ?? "").trim().toLowerCase();
      current = sections.get(name) ?? new Map();
      sections.set(name, current);
      continue;
    }
    const pair = /^([^=]+)=(.*)$/.exec(line);
    if (current && pair) {
      const key = (pair[1] ?? "").trim().toLowerCase();
      if (!current.has(key)) {
        current.set(key, (pair[2] ?? "").trim().replace(/^"(.*)"$/, "$1"));
      }
    }
  }
  return sections;
}

function fileNameOf(name: string): string {
  return name.split("/").pop() ?? name;
}

/** The files of the picked folder in the layout of a game folder; null when the folder has none of the three shapes. */
async function layOut(
  picked: readonly PickedFile[],
  readText: (file: File) => Promise<string>,
  readStage: StageFileReader,
): Promise<Entry[] | null> {
  const rooted = picked.map(({ path, file }) => ({
    segments: segmentsOf(path),
    file,
  }));
  const root = rooted[0]?.segments[0] ?? "";
  const rest = rooted
    .map(({ segments, file }) => ({ segments: segments.slice(1), file }))
    .filter(({ segments }) => segments.length > 0);
  const topFolders = new Set(
    rest
      .filter(({ segments }) => segments.length > 1)
      .map(({ segments }) => (segments[0] ?? "").toLowerCase()),
  );

  const place = (
    prefix: string,
    list: typeof rest,
    skipOther: boolean,
  ): Entry[] =>
    list.flatMap(({ segments, file }) => {
      const first = (segments[0] ?? "").toLowerCase();
      if (skipOther && !CATEGORIES.includes(first)) return [];
      const inside = skipOther ? [first, ...segments.slice(1)] : segments;
      return [
        { name: [...(prefix ? [prefix] : []), ...inside].join("/"), file },
      ];
    });

  if (CATEGORIES.some((category) => topFolders.has(category))) {
    return place("", rest, true);
  }
  if (CATEGORIES.includes(root.toLowerCase())) {
    return place(root.toLowerCase(), rest, false);
  }
  const definition = rest.find(
    ({ segments }) =>
      segments.length === 1 &&
      (segments[0] ?? "").toLowerCase().endsWith(".def"),
  );
  if (definition) {
    const stage = await readStage(
      `stages/${definition.segments[0]}`,
      await readFileBytes(definition.file),
    );
    if (stage.ok && stage.data.isStage) return place("stages", rest, false);
    const sections = parseSections(await readText(definition.file));
    if (sections.has("lifebar")) return place(`lifebars/${root}`, rest, false);
    return place(`chars/${root}`, rest, false);
  }
  if (topFolders.size > 0) return place("chars", rest, false);
  return null;
}

/** The first of the entries whose name is `wanted`, compared without regard to letter case. */
function find(index: Map<string, Entry>, wanted: string): Entry | undefined {
  return index.get(wanted.toLowerCase());
}

function joinFolder(folder: string, value: string): string {
  return [...segmentsOf(folder), ...segmentsOf(value)].join("/");
}

export async function gatherUserContent(
  picked: readonly PickedFile[],
  readText: (file: File) => Promise<string> = defaultReadText,
  readStage: StageFileReader = readStageFile,
): Promise<UserContent> {
  const characters: RosterManifestEntry[] = [];
  const stages: StageManifestEntry[] = [];
  const lifebars: LifebarManifestEntry[] = [];
  const problems: ContentProblem[] = [];

  const entries = await layOut(picked, readText, readStage);
  const index = new Map<string, Entry>();
  for (const entry of entries ?? []) index.set(entry.name.toLowerCase(), entry);

  const read = async (path: string): Promise<Uint8Array | null> => {
    const entry = find(index, segmentsOf(path).join("/"));
    if (!entry) return null;
    return readFileBytes(entry.file);
  };
  const content = { characters, stages, lifebars, problems, read };

  if (entries === null || entries.length === 0) {
    const root = segmentsOf(picked[0]?.path ?? "")[0] ?? "";
    problems.push({
      name: root,
      reason:
        "no character, stage or lifebar found: expected a game folder (chars, stages, lifebars), one of those folders, or one character's folder",
    });
    return content;
  }

  const inFolder = (folder: string): Entry[] =>
    entries.filter(({ name }) =>
      name.toLowerCase().startsWith(`${folder.toLowerCase()}/`),
    );

  const folders = (category: string): string[] => {
    const names = new Set<string>();
    for (const { name } of entries) {
      const parts = name.split("/");
      if (parts[0] === category && parts.length > 2) names.add(parts[1] ?? "");
    }
    return [...names].sort((a, b) =>
      a.toLowerCase().localeCompare(b.toLowerCase()),
    );
  };

  for (const dir of folders("chars")) {
    await addCharacter(dir);
  }
  for (const entry of entries) {
    const parts = entry.name.split("/");
    if (
      parts[0] === "stages" &&
      parts.length === 2 &&
      /\.def$/i.test(entry.name)
    ) {
      await addStage(entry);
    }
  }
  for (const dir of folders("lifebars")) {
    addLifebar(dir);
  }
  return content;

  async function addCharacter(dir: string): Promise<void> {
    const folder = `chars/${dir}`;
    const definitions = inFolder(folder).filter(
      ({ name }) => name.split("/").length === 3 && /\.def$/i.test(name),
    );
    if (definitions.length === 0) {
      problems.push({ name: folder, reason: "it holds no .def file" });
      return;
    }
    // The only definition is the character, whatever its name; with several, the
    // one named like the folder; else the visitor is told which to choose from.
    const likeTheFolder = definitions.find(
      ({ name }) =>
        fileNameOf(name).toLowerCase() === `${dir.toLowerCase()}.def`,
    );
    const definition =
      likeTheFolder ?? (definitions.length === 1 ? definitions[0] : undefined);
    if (definition === undefined) {
      const held = definitions
        .map(({ name }) => fileNameOf(name))
        .sort()
        .join(", ");
      problems.push({
        name: folder,
        reason: `it holds several definitions (${held}) and none is named ${dir}.def: keep the one to play, or name it ${dir}.def`,
      });
      return;
    }
    const defName = fileNameOf(definition.name);
    const files =
      parseSections(await readText(definition.file)).get("files") ?? new Map();

    const named = (key: string): string => files.get(key) ?? "";
    const missing = (key: string, role: string): string | null => {
      const value = named(key);
      if (value === "") return null;
      if (find(index, joinFolder(folder, value))) return null;
      return `the folder has no ${value}, which its definition (${defName}) names as ${role}`;
    };

    const hasModel = named("model") !== "";
    const failure =
      (named("anim") === ""
        ? `its definition (${defName}) names no animation file (anim)`
        : null) ??
      (named("cns") === ""
        ? `its definition (${defName}) names no constants file (cns)`
        : null) ??
      (named("sprite") === "" && !hasModel
        ? `its definition (${defName}) names no sprite file (sprite) or model`
        : null) ??
      missing("anim", "its animations") ??
      missing("cns", "its constants") ??
      missing("sprite", "its sprites") ??
      missing("model", "its model");
    if (failure !== null) {
      problems.push({ name: folder, reason: failure });
      return;
    }

    const actual = (key: string): string | undefined => {
      const value = named(key);
      if (value === "") return undefined;
      return find(index, joinFolder(folder, value))?.name;
    };
    characters.push({
      id: dir,
      files: {
        def: definition.name,
        air: actual("anim") as string,
        cns: actual("cns") as string,
        cmd: actual("cmd") ?? "",
        sff: actual("sprite"),
        model: actual("model"),
        snd: actual("sound"),
      },
    });
  }

  async function addStage(definition: Entry): Promise<void> {
    const defName = fileNameOf(definition.name);
    const stage = await readStage(
      definition.name,
      await readFileBytes(definition.file),
    );
    if (!stage.ok) {
      problems.push({ name: definition.name, reason: stage.error });
      return;
    }
    const { isStage, spriteFile, spriteFiles } = stage.data;
    if (!isStage) {
      problems.push({
        name: definition.name,
        reason: "it is not a stage: its definition has no [BGdef] section",
      });
      return;
    }
    if (spriteFile !== "" && !spriteFiles.some((name) => find(index, name))) {
      problems.push({
        name: definition.name,
        reason: `the folder has no ${spriteFile}, which it names as its sprites`,
      });
      return;
    }
    stages.push({
      id: defName.replace(/\.def$/i, ""),
      files: { def: definition.name },
    });
  }

  function addLifebar(dir: string): void {
    const folder = `lifebars/${dir}`;
    const inside = inFolder(folder);
    if (
      !inside.some(
        ({ name }) =>
          fileNameOf(name).toLowerCase() === "fight.def" &&
          name.split("/").length === 3,
      )
    ) {
      problems.push({ name: folder, reason: "it holds no fight.def" });
      return;
    }
    lifebars.push({
      id: dir,
      files: inside.map(({ name }) => name.slice(folder.length + 1)),
    });
  }
}
