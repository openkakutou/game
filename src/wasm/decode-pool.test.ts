import { describe, expect, it } from "vitest";
import { type DecodeWorkerLike, createDecodePool } from "./decode-pool.ts";

/** A worker the test drives: what the pool posts is kept, and the test answers. */
function fakeWorker() {
  const posted: unknown[] = [];
  const worker: DecodeWorkerLike = {
    onmessage: null,
    onerror: null,
    postMessage: (message: unknown) => {
      posted.push(message);
    },
    terminate: () => {},
  };
  const say = (data: unknown) => worker.onmessage?.({ data } as MessageEvent);
  return { worker, posted, say };
}

const pixels = (n: number) => new Uint8Array(n);
const job = (group: number, image: number) => ({
  sheet: -1,
  group,
  image,
});

describe("createDecodePool", () => {
  it("is not ready until the worker says it loaded its module", () => {
    const w = fakeWorker();
    const pool = createDecodePool({
      createWorker: () => w.worker,
      execUrl: "e",
      wasmUrl: "w",
    });
    expect(pool.ready()).toBe(false);
    expect(w.posted[0]).toEqual({ type: "init", execUrl: "e", wasmUrl: "w" });

    w.say({ type: "ready" });

    expect(pool.ready()).toBe(true);
  });

  it("sends the sheet and the jobs, counts them outstanding, and hands each sprite back once", () => {
    const w = fakeWorker();
    const pool = createDecodePool({
      createWorker: () => w.worker,
      execUrl: "e",
      wasmUrl: "w",
    });
    w.say({ type: "ready" });

    pool.submit(new Uint8Array([1, 2]), [job(0, 0), job(5, 1)]);

    expect(pool.outstanding()).toBe(2);
    expect(w.posted.at(-1)).toMatchObject({
      type: "decode",
      jobs: [
        { sheet: -1, group: 0, image: 0 },
        { sheet: -1, group: 5, image: 1 },
      ],
    });
    w.say({
      type: "sprite",
      ...job(5, 1),
      width: 2,
      height: 1,
      pixels: pixels(8),
    });
    expect(pool.outstanding()).toBe(1);
    expect(pool.take()).toEqual([
      { sheet: -1, group: 5, image: 1, width: 2, height: 1, pixels: pixels(8) },
    ]);
    expect(pool.take()).toEqual([]);
  });

  it("counts a sprite the worker could not decode as done, without a sprite, as the core leaves it out", () => {
    const w = fakeWorker();
    const pool = createDecodePool({
      createWorker: () => w.worker,
      execUrl: "e",
      wasmUrl: "w",
    });
    w.say({ type: "ready" });
    pool.submit(new Uint8Array(1), [job(0, 0)]);

    w.say({ type: "spriteError", ...job(0, 0), error: "bad" });

    expect(pool.outstanding()).toBe(0);
    expect(pool.take()).toEqual([]);
  });

  it("gives the jobs back as failed when the worker dies, and stops being ready", () => {
    const w = fakeWorker();
    const pool = createDecodePool({
      createWorker: () => w.worker,
      execUrl: "e",
      wasmUrl: "w",
    });
    w.say({ type: "ready" });
    pool.submit(new Uint8Array(1), [job(0, 0), job(1, 0)]);
    w.say({
      type: "sprite",
      ...job(0, 0),
      width: 1,
      height: 1,
      pixels: pixels(4),
    });

    w.worker.onerror?.({ message: "boom" } as ErrorEvent);

    expect(pool.ready()).toBe(false);
    expect(pool.outstanding()).toBe(0);
    expect(pool.takeFailed()).toEqual([job(1, 0)]);
    expect(pool.takeFailed()).toEqual([]);
  });

  it("never becomes ready when the worker reports it failed to load", () => {
    const w = fakeWorker();
    const pool = createDecodePool({
      createWorker: () => w.worker,
      execUrl: "e",
      wasmUrl: "w",
    });

    w.say({ type: "failed", error: "404" });

    expect(pool.ready()).toBe(false);
  });

  it("waits for the next result, or the time given", async () => {
    const w = fakeWorker();
    const pool = createDecodePool({
      createWorker: () => w.worker,
      execUrl: "e",
      wasmUrl: "w",
    });
    w.say({ type: "ready" });
    pool.submit(new Uint8Array(1), [job(0, 0)]);

    const early = pool.progress(5000);
    w.say({
      type: "sprite",
      ...job(0, 0),
      width: 1,
      height: 1,
      pixels: pixels(4),
    });
    await early;

    const started = Date.now();
    await createDecodePool({
      createWorker: () => fakeWorker().worker,
      execUrl: "e",
      wasmUrl: "w",
    }).progress(20);
    expect(Date.now() - started).toBeGreaterThanOrEqual(15);
  });
});
