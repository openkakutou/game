// The cases are the native build's own (`TestRequestSlot`), so the two cannot
// drift apart.
import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { type SoundSlot, requestSlot } from "./sound-channels.ts";

interface Case {
  name: string;
  slots: SoundSlot[];
  owner: number;
  channel: number;
  lowPriority: boolean;
  priority: number;
  want: number;
}

const cases: Case[] = JSON.parse(
  readFileSync(
    path.resolve(
      import.meta.dirname,
      "../../native/internal/game/testdata/sound-channels.json",
    ),
    "utf-8",
  ),
);

describe("requestSlot", () => {
  it.each(cases)("$name", ({ slots, want, ...voice }) => {
    expect(requestSlot(slots, voice)).toBe(want);
  });
});
