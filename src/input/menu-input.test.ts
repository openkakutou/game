import { describe, expect, it } from "vitest";
import type { KeyboardEventTarget } from "./keyboard-input.ts";
import { createMenuInput } from "./menu-input.ts";

/** A window stand-in the test fires key events on. */
function fakeTarget() {
  const listeners = new Map<string, Set<(event: Event) => void>>();
  const target: KeyboardEventTarget = {
    addEventListener(type, listener) {
      let set = listeners.get(type);
      if (!set) {
        set = new Set();
        listeners.set(type, set);
      }
      set.add(listener);
    },
    removeEventListener(type, listener) {
      listeners.get(type)?.delete(listener);
    },
  };
  return {
    target,
    listenerCount: () =>
      [...listeners.values()].reduce((sum, set) => sum + set.size, 0),
    press(code: string) {
      const event = new KeyboardEvent("keydown", { code, cancelable: true });
      for (const listener of listeners.get("keydown") ?? []) listener(event);
      return event;
    },
  };
}

function fakePad(down: number[], connected = true): Gamepad {
  const buttons = Array.from({ length: 17 }, (_, index) => ({
    pressed: down.includes(index),
    touched: false,
    value: 0,
  }));
  return { connected, buttons } as unknown as Gamepad;
}

const none = {
  up: false,
  down: false,
  left: false,
  right: false,
  confirm: false,
  back: false,
  pause: false,
};

describe("menu input from the keyboard", () => {
  it.each([
    ["ArrowUp", "up"],
    ["ArrowDown", "down"],
    ["ArrowLeft", "left"],
    ["ArrowRight", "right"],
    ["KeyW", "up"],
    ["KeyS", "down"],
    ["KeyA", "left"],
    ["KeyD", "right"],
    ["Enter", "confirm"],
    ["NumpadEnter", "confirm"],
    ["Space", "confirm"],
    ["Escape", "back"],
    ["Backspace", "back"],
  ])("reads %s as %s, on the frame it went down only", (code, flag) => {
    const keys = fakeTarget();
    const menu = createMenuInput({
      target: keys.target,
      getGamepads: () => [],
    });

    keys.press(code);
    const first = { ...menu.read(false) };
    const second = { ...menu.read(false) };

    expect(first).toEqual({ ...none, [flag]: true });
    expect(second).toEqual(none);
  });

  it("keeps a key pressed twice between two frames as one press", () => {
    const keys = fakeTarget();
    const menu = createMenuInput({
      target: keys.target,
      getGamepads: () => [],
    });

    keys.press("Enter");
    keys.press("Enter");

    expect(menu.read(false).confirm).toBe(true);
    expect(menu.read(false).confirm).toBe(false);
  });

  it("reads two keys of one frame together", () => {
    const keys = fakeTarget();
    const menu = createMenuInput({
      target: keys.target,
      getGamepads: () => [],
    });

    keys.press("ArrowDown");
    keys.press("Enter");

    expect(menu.read(false)).toEqual({ ...none, down: true, confirm: true });
  });

  it("keeps the page from scrolling on the keys it reads and leaves the others alone", () => {
    const keys = fakeTarget();
    createMenuInput({ target: keys.target, getGamepads: () => [] });

    expect(keys.press("Space").defaultPrevented).toBe(true);
    expect(keys.press("KeyQ").defaultPrevented).toBe(false);
  });

  it("only lets Escape through in a match, as a back the core turns into a pause", () => {
    const keys = fakeTarget();
    const menu = createMenuInput({
      target: keys.target,
      getGamepads: () => [],
    });

    for (const code of ["ArrowDown", "KeyW", "Enter", "Space", "Backspace"]) {
      keys.press(code);
    }
    expect(menu.read(true)).toEqual(none);

    keys.press("Escape");
    expect(menu.read(true)).toEqual({ ...none, back: true });
  });

  it("stops listening once disposed", () => {
    const keys = fakeTarget();
    const menu = createMenuInput({
      target: keys.target,
      getGamepads: () => [],
    });

    menu.dispose();

    expect(keys.listenerCount()).toBe(0);
  });
});

describe("menu input from a gamepad", () => {
  function padSource(frames: Gamepad[][]) {
    let frame = 0;
    const menu = createMenuInput({
      target: fakeTarget().target,
      getGamepads: () => frames[Math.min(frame++, frames.length - 1)],
    });
    return menu;
  }

  it.each([
    [12, "up"],
    [13, "down"],
    [14, "left"],
    [15, "right"],
    [0, "confirm"],
    [1, "back"],
    [9, "pause"],
  ])(
    "reads button %i as %s, on the frame it went down only",
    (button, flag) => {
      const menu = padSource([[fakePad([button])], [fakePad([button])]]);

      const first = { ...menu.read(false) };
      const held = { ...menu.read(false) };

      expect(first).toEqual({ ...none, [flag]: true });
      expect(held).toEqual(none);
    },
  );

  it("presses again after the button was released", () => {
    const menu = padSource([[fakePad([0])], [fakePad([])], [fakePad([0])]]);

    expect(menu.read(false).confirm).toBe(true);
    expect(menu.read(false).confirm).toBe(false);
    expect(menu.read(false).confirm).toBe(true);
  });

  it("reads each connected pad on its own", () => {
    const menu = padSource([
      [fakePad([0]), fakePad([1])],
      [fakePad([0]), fakePad([1, 0])],
    ]);

    expect(menu.read(false)).toEqual({ ...none, confirm: true, back: true });
    expect(menu.read(false)).toEqual({ ...none, confirm: true });
  });

  it("gives the third and fourth connected pads' presses to players 3 and 4, not to the main menu", () => {
    const menu = padSource([
      [fakePad([]), fakePad([]), fakePad([13]), fakePad([0])],
    ]);

    const main = { ...menu.read(false) };

    expect(main).toEqual(none);
    expect(menu.extra[0]).toEqual({ ...none, down: true });
    expect(menu.extra[1]).toEqual({ ...none, confirm: true });
  });

  it("follows pads by connection order: players 1 and 2 are the first two connected pads", () => {
    const menu = padSource([
      [
        fakePad([], false),
        fakePad([0]),
        fakePad([1]),
        fakePad([13]),
        fakePad([12]),
      ],
    ]);

    const main = { ...menu.read(false) };

    expect(main).toEqual({ ...none, confirm: true, back: true });
    expect(menu.extra[0]).toEqual({ ...none, down: true });
    expect(menu.extra[1]).toEqual({ ...none, up: true });
  });

  it("only lets Start through to players 3 and 4 in a match", () => {
    const menu = padSource([[fakePad([]), fakePad([]), fakePad([0, 9])]]);

    menu.read(true);

    expect(menu.extra[0]).toEqual({ ...none, pause: true });
  });

  it("ignores a disconnected pad and an absent slot", () => {
    const menu = padSource([[fakePad([0], false), null as unknown as Gamepad]]);

    expect(menu.read(false)).toEqual(none);
  });

  it("only lets Start through in a match, as a pause", () => {
    const menu = padSource([[fakePad([0, 1, 12])], [fakePad([9])]]);

    expect(menu.read(true)).toEqual(none);
    expect(menu.read(true)).toEqual({ ...none, pause: true });
  });

  it("reads no pad when the Gamepad API is missing or throws", () => {
    const menu = createMenuInput({
      target: fakeTarget().target,
      getGamepads: () => {
        throw new Error("no gamepads here");
      },
    });

    expect(menu.read(false)).toEqual(none);
  });
});
