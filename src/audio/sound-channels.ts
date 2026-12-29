// Which of a match's sound slots a fighter's sound plays on: the rule of the
// native build (`RequestSlot`, `native/internal/game/channels.go`, Ikemen GO's
// v1.0.0, sound.go:1142-1250). It is written again here because only the
// page knows which sounds still play; both tests read the same cases.

/** Sounds playing at once at most, and the bound of a channel number (Ikemen GO's default). */
export const SOUND_SLOTS = 32;

/** Who plays a sound, and how it uses the fighter's channels. */
export interface Voice {
  /** Who the channel is of: a fighter or one of its helpers. */
  owner: number;
  /** The channel its owner gives it, -1 for none. */
  channel: number;
  /** A busy channel keeps its sound instead of being cut. */
  lowPriority: boolean;
  /** One under that of a playing sound does not cut it. */
  priority: number;
}

export interface SoundSlot {
  owner: number;
  channel: number;
  priority: number;
  playing: boolean;
  /** Orders the sounds by start, the oldest lowest. */
  started: number;
}

/** The slot that started first among those `matches` keeps, -1 for none. */
function oldest(
  slots: readonly SoundSlot[],
  matches: (slot: SoundSlot) => boolean,
): number {
  let found = -1;
  for (const [index, slot] of slots.entries()) {
    if (!matches(slot)) continue;
    if (found < 0 || slot.started < slots[found].started) found = index;
  }
  return found;
}

/**
 * The slot a sound plays on, -1 when it is dropped: the owner's own slot on
 * that channel, cutting its sound unless this one is low priority or of a lower
 * priority; else a free slot; else, unless low priority, the oldest sound with
 * no channel is cut, then the oldest with one, those of a higher priority left
 * out.
 */
export function requestSlot(
  slots: readonly SoundSlot[],
  { owner, channel, lowPriority, priority }: Voice,
): number {
  if (channel >= 0 && channel < SOUND_SLOTS) {
    const own = slots.findIndex(
      (slot) => slot.owner === owner && slot.channel === channel,
    );
    if (own >= 0) {
      const { playing, priority: playingPriority } = slots[own];
      const waits = lowPriority || priority < playingPriority;
      if (playing && waits) return -1;
      return own;
    }
  }
  const free = slots.findIndex((slot) => !slot.playing);
  if (free >= 0) return free;
  if (lowPriority) return -1;
  const unnumbered = oldest(slots, (slot) => slot.channel < 0);
  if (unnumbered >= 0) return unnumbered;
  return oldest(
    slots,
    (slot) => slot.channel >= 0 && priority >= slot.priority,
  );
}
