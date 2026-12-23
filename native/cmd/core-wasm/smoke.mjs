import assert from "node:assert/strict";
// Smoke test of the game core's WebAssembly build, run under Node:
//   GOOS=js GOARCH=wasm go build -o /tmp/core.wasm ./cmd/core-wasm
//   node cmd/core-wasm/smoke.mjs /tmp/core.wasm "$(go env GOROOT)"
// It mounts the real test content, reads the drawing data (characters, stage,
// sprite pixels), then plays the screen flow from the title to a match.
import { readFileSync, readdirSync } from "node:fs";
import { createRequire } from "node:module";
import { join, relative } from "node:path";

const [wasmPath, goroot] = process.argv.slice(2);
createRequire(import.meta.url)(`${goroot}/lib/wasm/wasm_exec.js`);
const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(
  readFileSync(wasmPath),
  go.importObject,
);
go.run(instance);
const core = globalThis.OpenKakutouCore;

const contentRoot = new URL("../../testdata/content", import.meta.url).pathname;
function* files(dir) {
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    const p = join(dir, e.name);
    if (e.isDirectory()) yield* files(p);
    else yield p;
  }
}
for (const p of files(contentRoot)) {
  const name = relative(contentRoot, p).split("\\").join("/");
  const r = JSON.parse(core.mount(name, new Uint8Array(readFileSync(p))));
  assert.equal(r.ok, true, `mount ${name}`);
}
const character = JSON.parse(core.loadCharacter("chars/fighter/fighter.def"));
assert.equal(character.ok, true, JSON.stringify(character));
assert.equal(character.character.name, "fighter");
assert.equal(character.character.animations, undefined);
assert.equal(character.character.sprites, undefined, "matchSprites gives them");
assert.deepEqual(JSON.parse(core.characterName("chars/rival/rival.def")), {
  ok: true,
  name: "rival",
});
assert.equal(JSON.parse(core.characterName("chars/ghost/ghost.def")).ok, false);
const stage = JSON.parse(core.loadStage("stages/arena.def"));
assert.equal(stage.ok, true, JSON.stringify(stage));
assert.equal(stage.stage.name, "Training Room");
assert.equal(stage.stage.elements, undefined, "the scene's list draws them");
assert.equal(stage.stage.musicFile, "arena.wav");

const sprites = core.resolveSprites("stages/stage0.sff", [
  [2, 0],
  [2, 0],
  [9, 9],
]);
assert.equal(sprites.length, 3);
assert.ok(sprites[0].pixels instanceof Uint8Array);
assert.equal(sprites[0].width, 12);
assert.equal(sprites[0].height, 20);
assert.equal(sprites[0].pixels.length, 12 * 20 * 4);
assert.notEqual(sprites[0].pixels, sprites[1].pixels, "one array per sprite");
assert.equal(sprites[2].pixels, null);
assert.match(sprites[2].error, /group 9, image 9/);
const noSheet = core.resolveSprites("stages/ghost.sff", [[0, 0]]);
assert.equal(noSheet[0].error, "no file stages/ghost.sff mounted");
assert.equal(core.resolveSprites(1, [])[0].pixels, null);
assert.equal(core.resolveSprites("stages/stage0.sff", [[0]])[0].pixels, null);
assert.equal(JSON.parse(core.loadCharacter()).ok, false);

// The screen flow: the title, then the main menu without Quit.
const flow = JSON.parse(
  core.startFlow(
    JSON.stringify({
      characters: [
        { id: "fighter", files: { def: "chars/fighter/fighter.def" } },
      ],
      stages: [{ id: "arena", files: { def: "stages/arena.def" } }],
      viewWidth: 640,
      viewHeight: 480,
    }),
  ),
);
assert.equal(flow.ok, true, JSON.stringify(flow));
const title = JSON.parse(core.frame("{}"));
assert.equal(title.ok, true, JSON.stringify(title));
assert.equal(title.screen, "title");
assert.ok(title.ops.length > 0, "the title draws ops");
assert.equal(title.match, null);
const logo = core.packFile(0, "images/logo.png");
assert.equal(logo.error, null);
assert.ok(logo.data instanceof Uint8Array);
assert.equal(logo.data[1], 0x50, "a PNG");
assert.match(core.packFile(0, "images/none.png").error, /none\.png/);
assert.match(core.portrait(0, true).error, /sprite/);
const menu = JSON.parse(core.frame('{"menu":{"confirm":true}}'));
assert.equal(menu.screen, "title");
assert.deepEqual(menu.cues, [["confirm", "title"]]);
const confirmSound = core.packSound("title", "confirm");
assert.equal(confirmSound.error, null);
assert.ok(confirmSound.data instanceof Uint8Array);
assert.match(
  new TextDecoder().decode(confirmSound.data.slice(0, 4)),
  /^(RIFF|OggS)$/,
);
assert.deepEqual(core.packSound("title", "nosuchsound"), {
  data: null,
  error: null,
});
assert.equal(core.packSound(1, 2).data, null);

// Versus: two fighters, a stage, the setup, then the VS screen and the match.
// The main menu lists the modes in file-name order, so Versus is as many
// entries down as there are mode files before versus.jsonc.
const confirm = '{"menu":{"confirm":true}}';
const down = '{"menu":{"down":true}}';
// Bonus Games is hidden while no bonus character is installed.
const modeFiles = readdirSync(join(contentRoot, "modes"))
  .filter((name) => name !== "bonusgames.jsonc")
  .sort();
const versusDowns = modeFiles.indexOf("versus.jsonc");
assert.ok(versusDowns >= 0, "the test content has a Versus mode");
for (const request of [
  ...Array(versusDowns).fill(down),
  confirm,
  confirm,
  confirm,
  confirm,
  confirm,
]) {
  core.frame(request);
}
let versus = JSON.parse(core.frame("{}"));
for (let i = 0; versus.screen === "versus" && i < 600; i++) {
  versus = JSON.parse(core.frame('{"elapsedMs":16.7}'));
}
assert.equal(versus.screen, "match");
assert.equal(versus.match.round, 1);
assert.equal(versus.match.fighters[1].health, 1000);
assert.deepEqual(versus.defs, [
  "chars/fighter/fighter.def",
  "chars/fighter/fighter.def",
  "stages/arena.def",
]);

// The match's scene: a list of ops, the sprites it names given once, and the
// stage's pixels decoded by matchLoad while the page holds the match.
assert.ok(versus.match.scene.ops.length > 0, "the match draws ops");
let waiting = versus.match.loading;
for (let i = 0; waiting > 0 && i < 600; i++) waiting = core.matchLoad(1000);
assert.equal(waiting, 0, "every stage sprite is decoded");
const matchSprites = core.matchSprites();
assert.ok(matchSprites.length > 0, "the match names sprites");
for (const sprite of matchSprites) {
  assert.ok(sprite.pixels instanceof Uint8Array);
  assert.equal(sprite.pixels.length, sprite.width * sprite.height * 4);
}
assert.equal(core.matchSprites().length, 0, "each sprite is given once");

const played = JSON.parse(
  core.frame('{"elapsedMs":34,"p1":{"buttons":{"a":true}}}'),
);
assert.equal(played.match.tick - versus.match.tick, 2, "34 ms is two ticks");
assert.equal(JSON.parse(core.frame("{")).ok, false);
assert.equal(JSON.parse(core.startFlow("x")).ok, false);

console.log("core-wasm smoke: ok");
process.exit(0);
