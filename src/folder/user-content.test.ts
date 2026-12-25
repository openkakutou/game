import { describe, expect, it } from "vitest";
import {
  type PickedFile,
  type StageFileReader,
  gatherUserContent,
  readFileBytes,
} from "./user-content.ts";

const CHARACTER_DEF = `[Info]
name = "Kira"
[Files]
cmd = Kira.cmd
cns = kira.cns
st = kira.cns
stcommon = common1.cns
sprite = kira.sff
anim = kira.air
sound = kira.snd
`;

const STAGE_DEF = `[Info]
name = "Dojo"
[BGdef]
spr = dojo.sff
`;

function picked(path: string, text = ""): PickedFile {
  return { path, file: new File([text], path.split("/").pop() ?? path) };
}

const readText = async (file: File) =>
  new TextDecoder().decode(await readFileBytes(file));

/** Stands for the game core, which reads a stage's definition. */
const readStage: StageFileReader = async (_name, bytes) => {
  const text = new TextDecoder().decode(bytes);
  const spriteFile = /^spr = (.*)$/m.exec(text)?.[1] ?? "";
  return {
    ok: true,
    data: {
      isStage: /^\[BGdef\]/m.test(text),
      spriteFile,
      spriteFiles: spriteFile ? [`stages/${spriteFile}`, spriteFile] : [],
    },
  };
};

async function gather(files: PickedFile[], stageReader = readStage) {
  return gatherUserContent(files, readText, stageReader);
}

describe("a folder with the layout of a game folder", () => {
  const files = [
    picked("game/chars/kira/Kira.def", CHARACTER_DEF),
    picked("game/chars/kira/kira.air"),
    picked("game/chars/kira/kira.cns"),
    picked("game/chars/kira/Kira.cmd"),
    picked("game/chars/kira/kira.sff"),
    picked("game/chars/kira/kira.snd"),
    picked("game/stages/dojo.def", STAGE_DEF),
    picked("game/stages/dojo.sff"),
    picked("game/lifebars/fancy/fight.def", "[Lifebar]"),
    picked("game/lifebars/fancy/fight.sff"),
    picked("game/lifebars/fancy/font/num.fnt"),
    picked("game/data/other.txt"),
  ];

  it("lists its characters with the files their definition names, found whatever their letter case", async () => {
    const content = await gather(files);
    expect(content.characters).toEqual([
      {
        id: "kira",
        files: {
          def: "chars/kira/Kira.def",
          air: "chars/kira/kira.air",
          cns: "chars/kira/kira.cns",
          cmd: "chars/kira/Kira.cmd",
          sff: "chars/kira/kira.sff",
          snd: "chars/kira/kira.snd",
        },
      },
    ]);
  });

  it("lists its stages and its lifebars with every file of their folder", async () => {
    const content = await gather(files);
    expect(content.stages).toEqual([
      { id: "dojo", files: { def: "stages/dojo.def" } },
    ]);
    expect(content.lifebars).toEqual([
      {
        id: "fancy",
        files: ["fight.def", "fight.sff", "font/num.fnt"],
      },
    ]);
    expect(content.problems).toEqual([]);
  });

  it("hands the bytes of a file asked for by any spelling of its path", async () => {
    const content = await gather(files);
    for (const asked of [
      "chars/kira/kira.air",
      "./chars/Kira/KIRA.AIR",
      "chars\\kira\\kira.air",
      "/chars/kira/kira.air",
    ]) {
      expect(await content.read(asked), asked).toBeInstanceOf(Uint8Array);
    }
    expect(await content.read("chars/kira/missing.air")).toBeNull();
  });
});

describe("other shapes of folder", () => {
  it("takes a folder named chars as the characters", async () => {
    const content = await gather([
      picked("chars/kira/Kira.def", CHARACTER_DEF),
      picked("chars/kira/kira.air"),
      picked("chars/kira/kira.cns"),
      picked("chars/kira/kira.sff"),
    ]);
    expect(content.characters.map((entry) => entry.id)).toEqual(["kira"]);
  });

  it("takes a folder named stages as the stages, and one named lifebars as the lifebars", async () => {
    const stages = await gather([
      picked("stages/dojo.def", STAGE_DEF),
      picked("stages/dojo.sff"),
    ]);
    expect(stages.stages.map((entry) => entry.files.def)).toEqual([
      "stages/dojo.def",
    ]);
    const lifebars = await gather([
      picked("lifebars/fancy/fight.def", "[Lifebar]"),
      picked("lifebars/fancy/fight.sff"),
    ]);
    expect(lifebars.lifebars.map((entry) => entry.id)).toEqual(["fancy"]);
  });

  it("takes a folder that holds a character's definition as one character, named by the folder", async () => {
    const content = await gather([
      picked("Kira Pack/Kira.def", CHARACTER_DEF),
      picked("Kira Pack/kira.air"),
      picked("Kira Pack/kira.cns"),
      picked("Kira Pack/kira.sff"),
    ]);
    expect(content.characters).toHaveLength(1);
    expect(content.characters[0]?.files.def).toBe("chars/Kira Pack/Kira.def");
  });

  it("takes a folder whose subfolders are characters as a folder of characters", async () => {
    const content = await gather([
      picked("my fighters/kira/Kira.def", CHARACTER_DEF),
      picked("my fighters/kira/kira.air"),
      picked("my fighters/kira/kira.cns"),
      picked("my fighters/kira/kira.sff"),
    ]);
    expect(content.characters.map((entry) => entry.id)).toEqual(["kira"]);
  });

  it("takes a folder that holds a stage's definition as one stage", async () => {
    const content = await gather([
      picked("dojo/dojo.def", STAGE_DEF),
      picked("dojo/dojo.sff"),
    ]);
    expect(content.stages.map((entry) => entry.files.def)).toEqual([
      "stages/dojo.def",
    ]);
    expect(await content.read("stages/dojo.sff")).toBeInstanceOf(Uint8Array);
  });
});

describe("what cannot be loaded is named, with its reason", () => {
  it("says a definition that names no animation file is not a character, and keeps the others", async () => {
    const content = await gather([
      picked(
        "g/chars/broken/broken.def",
        "[Info]\nname = x\n[Files]\ncns = a.cns\n",
      ),
      picked("g/chars/kira/Kira.def", CHARACTER_DEF),
      picked("g/chars/kira/kira.air"),
      picked("g/chars/kira/kira.cns"),
      picked("g/chars/kira/kira.sff"),
    ]);
    expect(content.characters.map((entry) => entry.id)).toEqual(["kira"]);
    expect(content.problems).toEqual([
      {
        name: "chars/broken",
        reason: "its definition (broken.def) names no animation file (anim)",
      },
    ]);
  });

  it("says a file the definition names is missing from the folder", async () => {
    const content = await gather([
      picked("g/chars/kira/Kira.def", CHARACTER_DEF),
      picked("g/chars/kira/kira.cns"),
      picked("g/chars/kira/kira.sff"),
    ]);
    expect(content.characters).toEqual([]);
    expect(content.problems).toEqual([
      {
        name: "chars/kira",
        reason:
          "the folder has no kira.air, which its definition (Kira.def) names as its animations",
      },
    ]);
  });

  it("takes the only definition of a character folder as the character, whatever its name", async () => {
    const content = await gather([
      picked("g/chars/kfm/Kung Fu Man.def", CHARACTER_DEF),
      picked("g/chars/kfm/kira.air"),
      picked("g/chars/kfm/kira.cns"),
      picked("g/chars/kfm/kira.sff"),
    ]);
    expect(content.problems).toEqual([]);
    expect(
      content.characters.map((entry) => [entry.id, entry.files.def]),
    ).toEqual([["kfm", "chars/kfm/Kung Fu Man.def"]]);
  });

  it("with several definitions takes the one named like the folder", async () => {
    const content = await gather([
      picked("g/chars/kira/Alt.def", CHARACTER_DEF),
      picked("g/chars/kira/Kira.def", CHARACTER_DEF),
      picked("g/chars/kira/kira.air"),
      picked("g/chars/kira/kira.cns"),
      picked("g/chars/kira/kira.sff"),
    ]);
    expect(content.characters.map((entry) => entry.files.def)).toEqual([
      "chars/kira/Kira.def",
    ]);
  });

  it("with several definitions and none named like the folder, says which to choose from", async () => {
    const content = await gather([
      picked("g/chars/kira/Alt.def", CHARACTER_DEF),
      picked("g/chars/kira/Other.def", CHARACTER_DEF),
      picked("g/chars/kira/kira.air"),
    ]);
    expect(content.characters).toEqual([]);
    expect(content.problems).toEqual([
      {
        name: "chars/kira",
        reason:
          "it holds several definitions (Alt.def, Other.def) and none is named kira.def: keep the one to play, or name it kira.def",
      },
    ]);
  });

  it("lists characters in the order of their folder names without regard to letter case", async () => {
    const files = ["beta", "Zed", "alpha"].flatMap((name) => [
      picked(`g/chars/${name}/${name}.def`, CHARACTER_DEF),
      picked(`g/chars/${name}/kira.air`),
      picked(`g/chars/${name}/kira.cns`),
      picked(`g/chars/${name}/kira.sff`),
    ]);
    const content = await gather(files);
    expect(content.characters.map((entry) => entry.id)).toEqual([
      "alpha",
      "beta",
      "Zed",
    ]);
  });

  it("says a character folder with no definition has none", async () => {
    const content = await gather([picked("g/chars/empty/readme.txt")]);
    expect(content.problems).toEqual([
      { name: "chars/empty", reason: "it holds no .def file" },
    ]);
  });

  it("says a folder with nothing the game uses has none of it", async () => {
    const content = await gather([picked("holiday/photo.png")]);
    expect(content.problems).toEqual([
      {
        name: "holiday",
        reason:
          "no character, stage or lifebar found: expected a game folder (chars, stages, lifebars), one of those folders, or one character's folder",
      },
    ]);
  });

  it("says a stage whose sprite sheet is missing is not loaded", async () => {
    const content = await gather([picked("g/stages/dojo.def", STAGE_DEF)]);
    expect(content.stages).toEqual([]);
    expect(content.problems).toEqual([
      {
        name: "stages/dojo.def",
        reason: "the folder has no dojo.sff, which it names as its sprites",
      },
    ]);
  });

  it("takes a stage whose definition names its sprites from the game's own folder", async () => {
    const content = await gather([
      picked(
        "g/stages/dojo.def",
        STAGE_DEF.replace("dojo.sff", "stages/dojo.sff"),
      ),
      picked("g/stages/dojo.sff"),
    ]);
    expect(content.problems).toEqual([]);
    expect(content.stages.map((entry) => entry.id)).toEqual(["dojo"]);
  });

  it("says a definition among the stages that is not one is not a stage", async () => {
    const content = await gather([picked("g/stages/notes.def", "[Info]\n")]);
    expect(content.stages).toEqual([]);
    expect(content.problems).toEqual([
      {
        name: "stages/notes.def",
        reason: "it is not a stage: its definition has no [BGdef] section",
      },
    ]);
  });

  it("gives the game core's reason for a stage it could not read, and keeps the rest", async () => {
    const content = await gather(
      [
        picked("g/stages/dojo.def", STAGE_DEF),
        picked("g/lifebars/fancy/fight.def", "[Lifebar]"),
      ],
      async () => ({ ok: false, error: "the game core did not load" }),
    );
    expect(content.stages).toEqual([]);
    expect(content.problems).toEqual([
      { name: "stages/dojo.def", reason: "the game core did not load" },
    ]);
    expect(content.lifebars.map((entry) => entry.id)).toEqual(["fancy"]);
  });

  it("says a lifebar folder with no fight.def has none", async () => {
    const content = await gather([picked("g/lifebars/x/other.sff")]);
    expect(content.problems).toEqual([
      { name: "lifebars/x", reason: "it holds no fight.def" },
    ]);
  });
});
