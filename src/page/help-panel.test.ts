import { describe, expect, it } from "vitest";
import { renderHelpPanel } from "./help-panel.ts";

function panel(): HTMLElement {
  return renderHelpPanel();
}

describe("the controls shown before the first match", () => {
  it("is a region named by its heading", () => {
    const section = panel();
    const heading = section.querySelector("h2") as HTMLElement;
    expect(section.getAttribute("aria-labelledby")).toBe(heading.id);
    expect(heading.textContent).toBe("Controls");
  });

  it("gives the keys of the two players on one keyboard", () => {
    const text = panel().textContent ?? "";
    for (const key of ["W", "A", "S", "D", "F", "G", "H", "R", "T", "Y"]) {
      expect(text).toContain(key);
    }
    for (const key of ["J", "K", "L", "I", "O", "P", "Arrow keys"]) {
      expect(text).toContain(key);
    }
  });

  it("names which key is which button, for each player", () => {
    const rows = [...panel().querySelectorAll("tbody tr")].map((row) =>
      [...row.children].map((cell) => cell.textContent),
    );
    expect(rows).toContainEqual(["Move", "W A S D", "Arrow keys"]);
    expect(rows).toContainEqual(["Buttons a b c", "F G H", "J K L"]);
    expect(rows).toContainEqual(["Buttons x y z", "R T Y", "I O P"]);
  });

  it("tells the menus, the pause and the gamepad", () => {
    const text = panel().textContent ?? "";
    expect(text).toContain("Enter");
    expect(text).toContain("Esc");
    expect(text.toLowerCase()).toContain("gamepad");
  });

  it("points a first visitor at the quick match", () => {
    expect(panel().textContent).toContain("Quick match");
  });

  it("tells what the pause menu holds and the moves of the character the page ships with", () => {
    const text = panel().textContent ?? "";
    expect(text).toContain("move list");
    expect(text).toContain("crouching punch");
  });

  it("says a keyboard or a gamepad is needed, since there is no touch control", () => {
    const note = panel().querySelector(".help-needs-keys") as HTMLElement;
    expect(note.textContent).toMatch(/keyboard or a gamepad/i);
    expect(note.textContent).toMatch(/touch/i);
  });
});
