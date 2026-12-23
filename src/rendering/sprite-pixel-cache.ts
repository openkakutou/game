// Per-sheet sprite pixel cache: decodes a given `(group, image)` sprite
// reference at most once for the life of a match session, never
// re-requesting (let alone re-decoding) it on a later tick — the
// realtime-rendering expert consultation's core requirement for this
// item (see `.vibe/decisions/004-match-rendering-architecture.md` point
// 6). One instance per sprite sheet (a fighter's own `.sff`, or the
// stage's) — never shared across sheets, so a mirror match's two
// identical characters each get their own cache rather than racing to
// populate a shared one keyed only by `(group, image)`. Sheets are named
// by their name in the core's file system and must be mounted before the
// first `resolveMissing`: a failed request is never retried.

/** A decoded sprite: straight-alpha RGBA, row-major (`width * height * 4` bytes). */
export interface ResolvedSpritePixels {
  pixels: Uint8Array;
  width: number;
  height: number;
}

/** The key of a `(group, image)` sprite in a sheet's cache. */
export function spriteKey(group: number, image: number): string {
  return `${group},${image}`;
}

/** Structural shape of `wasm/core-bridge.ts`'s `resolveSprites` — this module does not import the bridge, so a test can hand it any function of this shape. */
export type ResolveSpritesFn = (
  sheet: string,
  requests: readonly (readonly [number, number])[],
) => Promise<
  readonly (
    | { ok: true; pixels: Uint8Array; width: number; height: number }
    | { ok: false; error: string }
  )[]
>;

export interface SpritePixelCache {
  /** Every sprite successfully resolved so far, ready to hand straight to `scene-composition.ts`'s `pixelsByKey`. */
  readonly resolved: ReadonlyMap<string, ResolvedSpritePixels>;
  /**
   * Resolves every request in `requests` not already known (whether
   * previously resolved or previously failed) via `resolveFn`, storing
   * successful results in `resolved`. A request already known makes no
   * call at all; an empty net-new set after filtering also makes no call.
   * A request that fails is remembered as attempted (never retried) but
   * not added to `resolved` — the caller (`scene-composition.ts`) treats
   * "absent from `resolved`" as "draw a placeholder", regardless of
   * whether that is because resolution failed or hasn't happened yet.
   */
  resolveMissing(
    sheet: string,
    requests: readonly (readonly [number, number])[],
    resolveFn: ResolveSpritesFn,
  ): Promise<void>;
}

/** Creates a fresh, empty cache for one sprite sheet. */
export function createSpritePixelCache(): SpritePixelCache {
  const resolved = new Map<string, ResolvedSpritePixels>();
  const attempted = new Set<string>();

  return {
    resolved,
    async resolveMissing(sheet, requests, resolveFn) {
      const missing = requests.filter(
        ([group, image]) => !attempted.has(spriteKey(group, image)),
      );
      if (missing.length === 0) return;

      const results = await resolveFn(sheet, missing);
      missing.forEach(([group, image], i) => {
        const key = spriteKey(group, image);
        attempted.add(key);
        const result = results[i];
        if (result?.ok) {
          resolved.set(key, {
            pixels: result.pixels,
            width: result.width,
            height: result.height,
          });
        }
      });
    },
  };
}
