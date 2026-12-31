import { describe, expect, it } from "vitest";
import { followingClock } from "./animation-clock.ts";

describe("followingClock", () => {
  it("goes on from the last time given, one step after it, whatever the browser's stamps", () => {
    // The page was given 4000.5 ms by the pump; the browser's own clock reads 3338 at its first frame.
    const clock = followingClock(4000.5, 16.5);
    expect(clock(3338)).toBe(4017);
  });

  it("keeps the gaps between the browser's stamps", () => {
    const clock = followingClock(4000, 16);
    const seen = [3338, 3354.75, 3388.25].map(clock);
    expect(seen[1] - seen[0]).toBeCloseTo(16.75, 9);
    expect(seen[2] - seen[1]).toBeCloseTo(33.5, 9);
  });

  it("never goes back in time, so the core is never given a negative elapsed time", () => {
    const clock = followingClock(4000, 16);
    const times = [3300, 3317, 3334, 9000, 9017].map(clock);
    for (let i = 1; i < times.length; i++) {
      expect(times[i]).toBeGreaterThanOrEqual(times[i - 1]);
    }
    expect(times[0]).toBeGreaterThan(4000);
  });
});
