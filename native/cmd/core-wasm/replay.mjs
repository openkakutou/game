// Replays a scripted session through the game core's WebAssembly build, run
// under Node, and prints each frame reply on its own line. The equivalence test
// (internal/core/equivalence_test.go) builds core.wasm, writes the session and
// compares these lines with the replies of the same core run natively:
//   node cmd/core-wasm/replay.mjs /tmp/core.wasm "$(go env GOROOT)" session.json
// The session is {mounts: [[name, path]], start, requests}.
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";

const [wasmPath, goroot, sessionPath] = process.argv.slice(2);

try {
  createRequire(import.meta.url)(`${goroot}/lib/wasm/wasm_exec.js`);
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(
    readFileSync(wasmPath),
    go.importObject,
  );
  go.run(instance);
  const core = globalThis.OpenKakutouCore;
  const session = JSON.parse(readFileSync(sessionPath, "utf8"));

  for (const [name, path] of session.mounts) {
    const r = JSON.parse(core.mount(name, new Uint8Array(readFileSync(path))));
    if (!r.ok) throw new Error(`mount ${name}: ${JSON.stringify(r)}`);
  }
  const started = JSON.parse(core.startFlow(session.start));
  if (!started.ok) throw new Error(`startFlow: ${JSON.stringify(started)}`);

  for (const request of session.requests) {
    // The replies are large: wait for the pipe to drain before the next one.
    if (!process.stdout.write(`${core.frame(request)}\n`)) {
      await new Promise((resolve) => process.stdout.once("drain", resolve));
    }
  }
  // Piped stdout is asynchronous on some platforms: exit only once it is flushed.
  await new Promise((resolve) => process.stdout.end(resolve));
  process.exit(0);
} catch (error) {
  console.error(error);
  process.exit(1);
}
