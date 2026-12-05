// Which connected gamepad plays which player: the connection order, first free
// player first, and a pad that stays connected keeps its player. Players 1 and
// 2 fall back to the keyboard without a pad; players 3 and 4 have no keyboard
// keys (Ikemen GO's Players = 4), so only a pad plays them.
// `gamepad-input.ts` and `menu-input.ts` each keep their own assignment and
// update it on every frame with the same pads, so both give the same players.

/** How many players the game has. */
export const PLAYER_COUNT = 4;

export type PlayerIndex = 0 | 1 | 2 | 3;

/** The pad (an index of `getGamepads()`) of each player, null for none. */
export type PadAssignment = (number | null)[];

export function newPadAssignment(): PadAssignment {
  return new Array<number | null>(PLAYER_COUNT).fill(null);
}

function isConnected(pad: Gamepad | null | undefined): pad is Gamepad {
  return pad != null && pad.connected !== false;
}

/**
 * Frees the players whose pad left, then gives each free player the first
 * connected pad nobody holds. `onChange` hears every gain and loss.
 */
export function updatePadAssignment(
  assigned: PadAssignment,
  pads: readonly (Gamepad | null)[],
  onChange?: (player: PlayerIndex, connected: boolean) => void,
): void {
  for (let player = 0; player < PLAYER_COUNT; player++) {
    const index = assigned[player];
    if (index !== null && !isConnected(pads[index])) {
      assigned[player] = null;
      onChange?.(player as PlayerIndex, false);
    }
  }
  for (let player = 0; player < PLAYER_COUNT; player++) {
    if (assigned[player] !== null) continue;
    const free = pads.findIndex(
      (pad, index) => isConnected(pad) && !assigned.includes(index),
    );
    if (free === -1) continue;
    assigned[player] = free;
    onChange?.(player as PlayerIndex, true);
  }
}
