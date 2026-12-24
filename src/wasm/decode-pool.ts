// The page's own sprite decoder: a Web Worker running a small WebAssembly
// module (the sff library only) that decodes the stage's sprites, so a big
// one does not freeze the page. The core queues the sprites a match needs and
// hands them over with the sheet's bytes (`takeStageJobs`); the results come
// back as pixel buffers, transferred, not copied.

/** A sprite to decode: the core's key (`opaque` sheet is -4) of a stage sprite. */
export interface DecodeJob {
  sheet: number;
  group: number;
  image: number;
}

export interface DecodedSprite extends DecodeJob {
  width: number;
  height: number;
  pixels: Uint8Array;
}

/** The part of a `Worker` the pool uses. */
export interface DecodeWorkerLike {
  onmessage: ((event: MessageEvent) => void) | null;
  onerror: ((event: ErrorEvent) => void) | null;
  postMessage(message: unknown, transfer?: Transferable[]): void;
  terminate(): void;
}

export interface DecodePoolOptions {
  createWorker: () => DecodeWorkerLike;
  /** Where the worker fetches the Go runtime glue and its module from. */
  execUrl: string;
  wasmUrl: string;
}

export interface DecodePool {
  /** The worker has loaded its module and has not failed since. */
  ready(): boolean;
  /** Starts decoding `jobs` of `sheet`. */
  submit(sheet: Uint8Array, jobs: readonly DecodeJob[]): void;
  /** How many submitted jobs have no answer yet. */
  outstanding(): number;
  /** The sprites decoded since the last call. */
  take(): DecodedSprite[];
  /** The jobs lost to a failed worker, once: the caller decodes them itself. */
  takeFailed(): DecodeJob[];
  /** Resolves when a result arrives or after `ms`. */
  progress(ms: number): Promise<void>;
  dispose(): void;
}

const sameJob = (a: DecodeJob, b: DecodeJob): boolean =>
  a.sheet === b.sheet && a.group === b.group && a.image === b.image;

export function createDecodePool(options: DecodePoolOptions): DecodePool {
  const worker = options.createWorker();
  let loaded = false;
  let broken = false;
  let waiting: DecodeJob[] = [];
  let decoded: DecodedSprite[] = [];
  let failed: DecodeJob[] = [];
  let wake: (() => void) | null = null;

  function notify(): void {
    const resume = wake;
    wake = null;
    resume?.();
  }

  function answered(job: DecodeJob): void {
    waiting = waiting.filter((one) => !sameJob(one, job));
  }

  function breakDown(): void {
    broken = true;
    failed = failed.concat(waiting);
    waiting = [];
    notify();
  }

  worker.onmessage = (event) => {
    const data = event.data as {
      type: string;
    } & Partial<DecodedSprite>;
    if (data.type === "ready") {
      loaded = true;
    } else if (data.type === "failed") {
      breakDown();
    } else if (data.type === "sprite") {
      const sprite = data as DecodedSprite;
      answered(sprite);
      decoded.push({
        sheet: sprite.sheet,
        group: sprite.group,
        image: sprite.image,
        width: sprite.width,
        height: sprite.height,
        pixels: sprite.pixels,
      });
    } else if (data.type === "spriteError") {
      answered(data as DecodeJob);
    }
    notify();
  };
  worker.onerror = () => {
    breakDown();
  };
  worker.postMessage({
    type: "init",
    execUrl: options.execUrl,
    wasmUrl: options.wasmUrl,
  });

  return {
    ready: () => loaded && !broken,
    submit(sheet, jobs) {
      waiting = waiting.concat(jobs);
      // The core's own copy of the sheet is handed over, not copied again.
      const whole =
        sheet.byteOffset === 0 && sheet.byteLength === sheet.buffer.byteLength;
      const copy = whole ? sheet.buffer : sheet.slice().buffer;
      worker.postMessage({ type: "open", sheet: copy }, [copy as ArrayBuffer]);
      worker.postMessage({ type: "decode", jobs });
    },
    outstanding: () => waiting.length,
    take() {
      const out = decoded;
      decoded = [];
      return out;
    },
    takeFailed() {
      const out = failed;
      failed = [];
      return out;
    },
    progress(ms) {
      return new Promise((resolve) => {
        const timer = setTimeout(() => {
          wake = null;
          resolve();
        }, ms);
        wake = () => {
          clearTimeout(timer);
          resolve();
        };
      });
    },
    dispose() {
      worker.terminate();
    },
  };
}
