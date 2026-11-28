import assert from "node:assert/strict";
// Smoke test of the game core's WebAssembly build, run under Node:
//   GOOS=js GOARCH=wasm go build -o /tmp/core.wasm ./cmd/core-wasm
//   node cmd/core-wasm/smoke.mjs /tmp/core.wasm "$(go env GOROOT)"
// It mounts the real test content, reads the drawing data (characters, stage,
// sprite pixels), plays a match and reads the state.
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
// The fixture characters cannot walk: a narrow stage starts them in reach.
const arena = readFileSync(`${contentRoot}/stages/arena.def`, "utf8")
  .replace("leftbound = -160", "leftbound = -6")
  .replace("rightbound = 160", "rightbound = 6");
core.mount("stages/close.def", new TextEncoder().encode(arena));

const character = JSON.parse(core.loadCharacter("chars/fighter/fighter.def"));
assert.equal(character.ok, true, JSON.stringify(character));
assert.equal(character.character.name, "fighter");
assert.equal(character.character.animations.length, 2);
assert.equal(character.character.sprites[0].sprites[0].width, 57);
assert.deepEqual(JSON.parse(core.characterName("chars/rival/rival.def")), {
  ok: true,
  name: "rival",
});
assert.equal(JSON.parse(core.characterName("chars/ghost/ghost.def")).ok, false);
const stage = JSON.parse(core.loadStage("stages/arena.def"));
assert.equal(stage.ok, true, JSON.stringify(stage));
assert.equal(stage.stage.name, "Training Room");
assert.equal(stage.stage.elements.length, 3);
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

const started = JSON.parse(
  core.startMatch(
    JSON.stringify({
      p1: "chars/fighter/fighter.def",
      p2: "chars/rival/rival.def",
      stage: "stages/close.def",
      setup: { rounds: 3, timeLimitSeconds: 60 },
      viewWidth: 320,
    }),
  ),
);
assert.equal(started.ok, true, JSON.stringify(started));
assert.equal(started.roundsToWin, 2);
assert.equal(started.fighters[1].health, 1000);
// The close stage is the arena: sky, cloud, then the torch animation.
assert.deepEqual(started.layers, [
  [0, 0],
  [1, 0],
  [2, 0],
]);

const press = JSON.stringify({ p1: { buttons: { a: true } }, p2: {} });
const release = JSON.stringify({ p1: {}, p2: {} });
let state;
let cues = 0;
for (let i = 0; i < 200; i++) {
  state = JSON.parse(core.tick(started.id, i % 2 === 0 ? press : release));
  assert.equal(state.ok, true, JSON.stringify(state));
  cues += state.cues.length;
}
assert.equal(state.tick, 200);
// 200 % 15 = 5: the torch (10 ticks of image 0, 5 of image 1) is on image 0.
assert.deepEqual(state.layers[2], [2, 0]);
assert.ok(state.fighters[1].health < 1000, "P2 was hit");
assert.equal(state.fighters[0].health, 1000);
assert.equal(state.fighters[0].x, -6);
for (const f of state.fighters) {
  for (const k of [
    "x",
    "y",
    "facing",
    "anim",
    "animTime",
    "stateNo",
    "health",
    "power",
  ]) {
    assert.equal(typeof f[k], "number", k);
  }
}
assert.ok(cues > 0, "the attack played a sound");
assert.equal(state.round, 1);
assert.equal(typeof state.camX, "number");

assert.equal(JSON.parse(core.closeMatch(started.id)).ok, true);
assert.equal(JSON.parse(core.tick(started.id, release)).ok, false);
assert.equal(JSON.parse(core.mount(1)).ok, false);
assert.equal(JSON.parse(core.tick("x")).ok, false);
console.log("core-wasm smoke: ok");
process.exit(0);
