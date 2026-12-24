// The worker the decode pool runs (`decode-pool.ts`): it loads `decode.wasm`
// (native/cmd/decode-wasm, the sff library only), opens a stage's sheet and
// decodes the sprites it is asked for, one answer each, the pixels
// transferred.

interface DecodeGlobal {
  open(sheet: Uint8Array): void;
  decode(
    opaque: boolean,
    group: number,
    image: number,
  ): { error: string } | { width: number; height: number; pixels: Uint8Array };
}

interface Job {
  sheet: number;
  group: number;
  image: number;
}

// The key of the stage's sheet decoded opaque (matchview.SheetStageOpaque).
const SHEET_STAGE_OPAQUE = -4;

const scope = self as unknown as {
  onmessage: ((event: MessageEvent) => void) | null;
  postMessage(message: unknown, transfer?: Transferable[]): void;
};

function decoder(): DecodeGlobal {
  return (globalThis as unknown as { OpenKakutouDecode: DecodeGlobal })
    .OpenKakutouDecode;
}

async function init(execUrl: string, wasmUrl: string): Promise<void> {
  const exec = await fetch(execUrl);
  if (!exec.ok) throw new Error(`failed to fetch ${execUrl}: ${exec.status}`);
  new Function(await exec.text())();
  const go = new (
    globalThis as unknown as {
      Go: new () => {
        importObject: WebAssembly.Imports;
        run(i: WebAssembly.Instance): void;
      };
    }
  ).Go();
  const response = await fetch(wasmUrl);
  if (!response.ok) {
    throw new Error(`failed to fetch ${wasmUrl}: ${response.status}`);
  }
  const { instance } = await WebAssembly.instantiate(
    await response.arrayBuffer(),
    go.importObject,
  );
  go.run(instance);
}

scope.onmessage = (event) => {
  const message = event.data as
    | { type: "init"; execUrl: string; wasmUrl: string }
    | { type: "open"; sheet: ArrayBuffer }
    | { type: "decode"; jobs: Job[] };
  if (message.type === "init") {
    init(message.execUrl, message.wasmUrl).then(
      () => scope.postMessage({ type: "ready" }),
      (err: unknown) =>
        scope.postMessage({
          type: "failed",
          error: err instanceof Error ? err.message : String(err),
        }),
    );
  } else if (message.type === "open") {
    decoder().open(new Uint8Array(message.sheet));
  } else {
    for (const job of message.jobs) {
      const result = decoder().decode(
        job.sheet === SHEET_STAGE_OPAQUE,
        job.group,
        job.image,
      );
      if ("error" in result) {
        scope.postMessage({ type: "spriteError", ...job, error: result.error });
      } else {
        scope.postMessage({ type: "sprite", ...job, ...result }, [
          result.pixels.buffer as ArrayBuffer,
        ]);
      }
    }
  }
};
