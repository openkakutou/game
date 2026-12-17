import type { MenuInput } from "../wasm/core-types.ts";
// The menu inputs of a frame -- up, down, left, right, confirm, back, pause --
// read from the keyboard and the gamepads the way the native program reads
// them (`native/internal/gfx/input.go`): a flag is true on the frame its key
// or button went down, never while it stays held. In a match only Escape (back,
// which the core turns into a pause) and a gamepad's Start (pause) are read:
// the other keys and buttons are the fighters'. On a storyboard the keyboard
// has Ikemen GO's storyboard keys: Enter is the start button (pause, which
// skips), player 1's attack keys are an attack press (confirm, which cancels
// as `key.cancel` says), Escape and Backspace are back.
import {
  BUTTON_NAMES,
  DEFAULT_KEYBOARD_BINDINGS,
  GAMEPAD_DIRECTION_INDEXES,
} from "./key-bindings.ts";
import type { KeyboardPlayerBindings } from "./key-bindings.ts";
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

/** The keys that are the start button on a storyboard, a confirm elsewhere. */
const START_KEYS: ReadonlySet<string> = new Set(["Enter", "NumpadEnter"]);

export interface MenuInputOptions {
  /** Player 1's keys, whose attack keys cancel a storyboard. Defaults to `DEFAULT_KEYBOARD_BINDINGS[0]`. */
  bindings?: KeyboardPlayerBindings;
  /** Defaults to the real `window`. */
  target?: KeyboardEventTarget;
  /** Defaults to `navigator.getGamepads`, feature-detected. */
  getGamepads?: () => (Gamepad | null)[] | null;
}

export interface MenuInputSource {
  /**
   * What was pressed since the last read. `inMatch` limits it to Escape and
   * Start; `onStoryboard` gives the storyboard's keys (it is false in a match).
   * The same object is returned and mutated on every call, and the
   * presses are consumed.
   */
  read(inMatch: boolean, onStoryboard?: boolean): MenuInput;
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
  const bindings = options.bindings ?? DEFAULT_KEYBOARD_BINDINGS[0];
  const attackKeys = new Set(
    BUTTON_NAMES.map((name) => bindings.buttons[name]),
  );
  let startPressed = false;
  // Start and attack presses that are not a held key repeating: the storyboard
  // takes only these, as Ikemen GO fires a button on its press frame.
  let startFresh = false;
  let attackFresh = false;
  let escapePressed = false;
  const wasDown: boolean[] = [];

  function onKeyDown(event: Event): void {
    const code = (event as KeyboardEvent).code;
    const fresh = !(event as KeyboardEvent).repeat;
    if (attackKeys.has(code)) {
      if (fresh) attackFresh = true;
    }
    if (START_KEYS.has(code)) {
      startPressed = true;
      if (fresh) startFresh = true;
      event.preventDefault();
      return;
    }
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
    read(inMatch, onStoryboard = false) {
      readPads();
      settle(pressedExtra[0], outExtra[0], inMatch);
      settle(pressedExtra[1], outExtra[1], inMatch);
      out.up = !inMatch && pressed.up;
      out.down = !inMatch && pressed.down;
      out.left = !inMatch && pressed.left;
      out.right = !inMatch && pressed.right;
      const storyboard = onStoryboard && !inMatch;
      out.confirm = !inMatch && pressed.confirm;
      if (storyboard) out.confirm = out.confirm || attackFresh;
      if (!inMatch && !storyboard) out.confirm = out.confirm || startPressed;
      out.back = inMatch ? escapePressed : pressed.back;
      out.pause = pressed.pause;
      if (storyboard) out.pause = out.pause || startFresh;
      Object.assign(pressed, newMenuInput());
      escapePressed = false;
      startPressed = false;
      startFresh = false;
      attackFresh = false;
      return out;
    },
    dispose() {
      target.removeEventListener("keydown", onKeyDown);
    },
  };
}
