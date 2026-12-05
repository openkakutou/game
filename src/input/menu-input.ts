import type { MenuInput } from "../wasm/core-types.ts";
// The menu inputs of a frame -- up, down, left, right, confirm, back, pause --
// read from the keyboard and the gamepads the way the native program reads
// them (`native/internal/gfx/input.go`): a flag is true on the frame its key
// or button went down, never while it stays held. In a match only Escape (back,
// which the core turns into a pause) and a gamepad's Start (pause) are read:
// the other keys and buttons are the fighters'.
import { GAMEPAD_DIRECTION_INDEXES } from "./key-bindings.ts";
import type { KeyboardEventTarget } from "./keyboard-input.ts";
import { newPadAssignment, updatePadAssignment } from "./pad-assignment.ts";

type MenuFlag = keyof MenuInput;

const KEY_FLAGS: Readonly<Record<string, MenuFlag>> = {
  ArrowUp: "up",
  KeyW: "up",
  ArrowDown: "down",
  KeyS: "down",
  ArrowLeft: "left",
  KeyA: "left",
  ArrowRight: "right",
  KeyD: "right",
  Enter: "confirm",
  NumpadEnter: "confirm",
  Space: "confirm",
  Escape: "back",
  Backspace: "back",
};

/** The standard Gamepad API buttons: A confirms, B goes back, Start pauses. */
const PAD_FLAGS: readonly (readonly [number, MenuFlag])[] = [
  [GAMEPAD_DIRECTION_INDEXES.up, "up"],
  [GAMEPAD_DIRECTION_INDEXES.down, "down"],
  [GAMEPAD_DIRECTION_INDEXES.left, "left"],
  [GAMEPAD_DIRECTION_INDEXES.right, "right"],
  [0, "confirm"],
  [1, "back"],
  [9, "pause"],
];

/** Room for the button indexes of one pad in the held-state table. */
const BUTTONS_PER_PAD = 32;

export interface MenuInputOptions {
  /** Defaults to the real `window`. */
  target?: KeyboardEventTarget;
  /** Defaults to `navigator.getGamepads`, feature-detected. */
  getGamepads?: () => (Gamepad | null)[] | null;
}

export interface MenuInputSource {
  /**
   * What was pressed since the last read. `inMatch` limits it to Escape and
   * Start. The same object is returned and mutated on every call, and the
   * presses are consumed.
   */
  read(inMatch: boolean): MenuInput;
  /**
   * What players 3 and 4 pressed on their gamepads as of the last `read()`
   * (same rules as `read`; they have no keyboard keys). The same two objects
   * are mutated on every call.
   */
  readonly extra: readonly [MenuInput, MenuInput];
  dispose(): void;
}

function defaultGetGamepads(): (Gamepad | null)[] {
  const fn = (navigator as Partial<Navigator>).getGamepads;
  if (typeof fn !== "function") return [];
  const result = fn.call(navigator);
  return result ? Array.from(result) : [];
}

function newMenuInput(): MenuInput {
  return {
    up: false,
    down: false,
    left: false,
    right: false,
    confirm: false,
    back: false,
    pause: false,
  };
}

export function createMenuInput(
  options: MenuInputOptions = {},
): MenuInputSource {
  const target = options.target ?? window;
  const getGamepads = options.getGamepads ?? defaultGetGamepads;
  // The presses of players 1 and 2 (and the keyboard), then of players 3 and 4.
  const pressed = newMenuInput();
  const out = newMenuInput();
  const pressedExtra = [newMenuInput(), newMenuInput()] as const;
  const outExtra = [newMenuInput(), newMenuInput()] as const;
  const assigned = newPadAssignment();
  let escapePressed = false;
  const wasDown: boolean[] = [];

  function onKeyDown(event: Event): void {
    const code = (event as KeyboardEvent).code;
    const flag = KEY_FLAGS[code];
    if (flag === undefined) return;
    pressed[flag] = true;
    if (code === "Escape") escapePressed = true;
    event.preventDefault();
  }
  target.addEventListener("keydown", onKeyDown);

  function readPads(): void {
    let pads: (Gamepad | null)[] = [];
    try {
      pads = getGamepads() ?? [];
    } catch {
      // The Gamepad API can be absent or throw: no pad is read.
    }
    updatePadAssignment(assigned, pads);
    for (let padIndex = 0; padIndex < pads.length; padIndex++) {
      const pad = pads[padIndex];
      const connected = pad != null && pad.connected !== false;
      // A pad of players 3 and 4 presses for them, any other for the main menu.
      const player = assigned.indexOf(padIndex);
      const target = player >= 2 ? pressedExtra[player - 2] : pressed;
      for (const [button, flag] of PAD_FLAGS) {
        const slot = padIndex * BUTTONS_PER_PAD + button;
        const down = connected && pad.buttons[button]?.pressed === true;
        if (down && !wasDown[slot]) target[flag] = true;
        wasDown[slot] = down;
      }
    }
  }

  // What a frame's presses are in the menus, or in a match: only Start.
  function settle(from: MenuInput, to: MenuInput, inMatch: boolean): void {
    to.up = !inMatch && from.up;
    to.down = !inMatch && from.down;
    to.left = !inMatch && from.left;
    to.right = !inMatch && from.right;
    to.confirm = !inMatch && from.confirm;
    to.back = !inMatch && from.back;
    to.pause = from.pause;
    Object.assign(from, newMenuInput());
  }

  return {
    extra: outExtra,
    read(inMatch) {
      readPads();
      settle(pressedExtra[0], outExtra[0], inMatch);
      settle(pressedExtra[1], outExtra[1], inMatch);
      out.up = !inMatch && pressed.up;
      out.down = !inMatch && pressed.down;
      out.left = !inMatch && pressed.left;
      out.right = !inMatch && pressed.right;
      out.confirm = !inMatch && pressed.confirm;
      out.back = inMatch ? escapePressed : pressed.back;
      out.pause = pressed.pause;
      Object.assign(pressed, newMenuInput());
      escapePressed = false;
      return out;
    },
    dispose() {
      target.removeEventListener("keydown", onKeyDown);
    },
  };
}
