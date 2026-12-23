import type { MenuInput, StoryboardButton } from "../wasm/core-types.ts";
// The menu inputs of a frame -- up, down, left, right, confirm, back, pause --
// read from the keyboard and the gamepads the way the native program reads
// them (`native/internal/gfx/input.go`): a flag is true on the frame its key
// or button went down, never while it stays held. In a match only Escape (back,
// which the core turns into a pause) and a gamepad's Start (pause) are read:
// the other keys and buttons are the fighters'. On a storyboard the buttons go
// by name, as Ikemen GO checks them against `key.skip` and `key.cancel`
// (`storyboard.go:857-865` @ 54d4148a, every player's device,
// `system.go:1404-1515`): the attack keys of both keyboard players, Enter
// (start), Space (a) and every pad's attack buttons and Start, each press
// once; Escape and Backspace are back.
import {
  BUTTON_NAMES,
  DEFAULT_GAMEPAD_BUTTON_INDEXES,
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

/** The menu inputs a pad gives only by button name on a storyboard. */
const PAD_STORYBOARD_FLAGS: ReadonlySet<MenuFlag> = new Set([
  "confirm",
  "back",
  "pause",
]);

/** The standard Gamepad API buttons a storyboard reads, by name: the attack buttons, and Start. */
const PAD_STORYBOARD_BUTTONS: readonly (readonly [number, StoryboardButton])[] =
  [
    ...BUTTON_NAMES.map(
      (name) => [DEFAULT_GAMEPAD_BUTTON_INDEXES[name], name] as const,
    ),
    [9, "s"],
  ];

export interface MenuInputOptions {
  /** The keyboard players' keys, whose attack keys are storyboard buttons. Defaults to `DEFAULT_KEYBOARD_BINDINGS`. */
  bindings?: readonly KeyboardPlayerBindings[];
  /** Defaults to the real `window`. */
  target?: KeyboardEventTarget;
  /** Defaults to `navigator.getGamepads`, feature-detected. */
  getGamepads?: () => (Gamepad | null)[] | null;
}

export interface MenuInputSource {
  /**
   * What was pressed since the last read. `inMatch` limits it to Escape and
   * Start; `onStoryboard` (false in a match) gives the buttons by name in
   * `storyboardButtons` instead of confirm and pause; `onCharacterSelect`
   * (false in a match) also gives the keyboard players' attack keys by name
   * there, without taking anything from the menu inputs (the button a player
   * confirms a character with chooses its palette). The same object is
   * returned and mutated on every call, and the presses are consumed.
   */
  read(
    inMatch: boolean,
    onStoryboard?: boolean,
    onCharacterSelect?: boolean,
  ): MenuInput;
  /**
   * The storyboard buttons pressed since the last `read()`, in order, each
   * press once: empty off a storyboard. The same array is mutated on every call.
   */
  readonly storyboardButtons: readonly StoryboardButton[];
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
  const bindings = options.bindings ?? DEFAULT_KEYBOARD_BINDINGS;
  const keyButtons = new Map<string, StoryboardButton>();
  for (const player of bindings) {
    for (const name of BUTTON_NAMES) keyButtons.set(player.buttons[name], name);
  }
  // The attack keys alone: Enter and Space confirm a character without a button.
  const attackKeyButtons = new Map(keyButtons);
  keyButtons.set("Enter", "s");
  keyButtons.set("NumpadEnter", "s");
  keyButtons.set("Space", "a");
  // The buttons pressed since the last read: keys, then pads.
  const pressedButtons: StoryboardButton[] = [];
  const pressedAttackKeys: StoryboardButton[] = [];
  const outButtons: StoryboardButton[] = [];
  let startPressed = false;
  let escapePressed = false;
  const wasDown: boolean[] = [];
  const buttonWasDown: boolean[] = [];

  function onKeyDown(event: Event): void {
    const code = (event as KeyboardEvent).code;
    const button = keyButtons.get(code);
    if (button !== undefined && !(event as KeyboardEvent).repeat) {
      pressedButtons.push(button);
    }
    const attack = attackKeyButtons.get(code);
    if (attack !== undefined && !(event as KeyboardEvent).repeat) {
      pressedAttackKeys.push(attack);
    }
    if (START_KEYS.has(code)) {
      startPressed = true;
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

  function readPads(onStoryboard: boolean): void {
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
        const byName = onStoryboard && PAD_STORYBOARD_FLAGS.has(flag);
        if (down && !wasDown[slot] && !byName) target[flag] = true;
        wasDown[slot] = down;
      }
      for (const [button, name] of PAD_STORYBOARD_BUTTONS) {
        const slot = padIndex * BUTTONS_PER_PAD + button;
        const down = connected && pad.buttons[button]?.pressed === true;
        if (down && !buttonWasDown[slot]) pressedButtons.push(name);
        buttonWasDown[slot] = down;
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
    storyboardButtons: outButtons,
    read(inMatch, onStoryboard = false, onCharacterSelect = false) {
      const storyboard = onStoryboard && !inMatch;
      readPads(storyboard);
      settle(pressedExtra[0], outExtra[0], inMatch);
      settle(pressedExtra[1], outExtra[1], inMatch);
      out.up = !inMatch && pressed.up;
      out.down = !inMatch && pressed.down;
      out.left = !inMatch && pressed.left;
      out.right = !inMatch && pressed.right;
      out.confirm =
        !inMatch && !storyboard && (pressed.confirm || startPressed);
      out.back = inMatch ? escapePressed : pressed.back;
      out.pause = !storyboard && pressed.pause;
      outButtons.length = 0;
      if (storyboard) outButtons.push(...pressedButtons);
      if (onCharacterSelect && !inMatch) outButtons.push(...pressedAttackKeys);
      pressedButtons.length = 0;
      pressedAttackKeys.length = 0;
      Object.assign(pressed, newMenuInput());
      escapePressed = false;
      startPressed = false;
      return out;
    },
    dispose() {
      target.removeEventListener("keydown", onKeyDown);
    },
  };
}
