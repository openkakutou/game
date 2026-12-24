// The controls, shown beside the game before the first match: two players on
// one keyboard, a gamepad each, the menus and the pause. The keys are the
// game's defaults (`src/input/key-bindings.ts`).

import { t } from "../i18n/i18n.ts";

function cell(tag: "th" | "td", text: string, scope?: string): HTMLElement {
  const element = document.createElement(tag);
  element.textContent = text;
  if (scope) element.setAttribute("scope", scope);
  return element;
}

function row(...texts: string[]): HTMLElement {
  const tr = document.createElement("tr");
  texts.forEach((text, index) => {
    tr.append(
      cell(index === 0 ? "th" : "td", text, index === 0 ? "row" : undefined),
    );
  });
  return tr;
}

export function renderHelpPanel(): HTMLElement {
  const section = document.createElement("section");
  section.className = "app-help";

  const heading = document.createElement("h2");
  heading.id = "app-help-title";
  heading.textContent = t("help.title", "Controls");
  section.setAttribute("aria-labelledby", heading.id);

  const needs = document.createElement("p");
  needs.className = "help-needs-keys";
  needs.textContent = t(
    "help.needsKeys",
    "You need a keyboard or a gamepad: there is no touch control yet.",
  );

  const table = document.createElement("table");
  const head = document.createElement("thead");
  const headRow = document.createElement("tr");
  headRow.append(
    cell("th", t("help.action", "In a match"), "col"),
    cell("th", t("help.player1", "Player 1"), "col"),
    cell("th", t("help.player2", "Player 2"), "col"),
  );
  head.append(headRow);
  const body = document.createElement("tbody");
  body.append(
    row(t("help.move", "Move"), "W A S D", t("help.arrowKeys", "Arrow keys")),
    row(t("help.buttonsABC", "Buttons a b c"), "F G H", "J K L"),
    row(t("help.buttonsXYZ", "Buttons x y z"), "R T Y", "I O P"),
  );
  table.append(head, body);

  const list = document.createElement("ul");
  for (const text of [
    t(
      "help.menus",
      "Menus: arrow keys or W A S D, Enter or Space to confirm, Esc or Backspace to go back. Press Enter on the title screen, then Enter on Quick match: pick your fighter and the computer's, then the stage, and fight for a minute.",
    ),
    t(
      "help.pause",
      "In a match, Esc opens the pause menu, with the move list of your character.",
    ),
    t(
      "help.mannequin",
      "The mannequin the page ships with: x jab, y cross, a kick, down and x a crouching punch (R, T, F and S then R for player 1). Jump with up.",
    ),
    t(
      "help.gamepad",
      "A gamepad is used as soon as it is connected, the first for player 1 and the second for player 2: the d-pad moves, A and B confirm and go back, Start pauses.",
    ),
  ]) {
    const item = document.createElement("li");
    item.textContent = text;
    list.append(item);
  }

  section.append(heading, needs, table, list);
  return section;
}
