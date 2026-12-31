/**
 * The clock the page sees once the probe hands its animation frames to the
 * browser. Until then the probe gave the page a made-up clock (1000 ms plus a
 * step a frame); the browser's own stamps are those of the page's life, which
 * can be lower, and the core refuses a frame whose elapsed time is negative.
 * The clock goes on from the last time given, one step after it, at the pace of
 * the browser's stamps: a constant, fixed at the first frame, is added to them.
 *
 * Plain JavaScript inside: the probe sends this function's source to the page.
 */
export function followingClock(
  lastGiven: number,
  step: number,
): (stamp: number) => number {
  let shift: number | null = null;
  return (stamp) => {
    if (shift === null) shift = lastGiven + step - stamp;
    return stamp + shift;
  };
}
