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

interface PlayerKeys {
  x: string;
  y: string;
  a: string;
  b: string;
  up: string;
  down: string;
  forward: string;
}

/** The keys of the buttons and directions the mannequin's moves use (`src/input/key-bindings.ts`). */
function playerKeys(): PlayerKeys[] {
  return [
    { x: "R", y: "T", a: "F", b: "G", up: "W", down: "S", forward: "D" },
    {
      x: "I",
      y: "O",
      a: "J",
      b: "K",
      up: t("help.upArrow", "Up arrow"),
      down: t("help.downArrow", "Down arrow"),
      forward: t("help.rightArrow", "Right arrow"),
    },
  ];
}

/** The moves of the mannequin the page ships with, as the keys of one player press them. */
function mannequinMoves(): { name: string; keys: (k: PlayerKeys) => string }[] {
  const close = t("help.moves.close", "close");
  const inAir = t("help.moves.inAir", "in the air");
  const then = t("help.moves.then", "then");
  return [
    { name: t("help.moves.jab", "Jab"), keys: (k) => k.x },
    { name: t("help.moves.cross", "Cross"), keys: (k) => k.y },
    { name: t("help.moves.kick", "Kick"), keys: (k) => k.a },
    { name: t("help.moves.throw", "Throw"), keys: (k) => `${k.b}, ${close}` },
    {
      name: t("help.moves.crouchingPunch", "Crouching punch"),
      keys: (k) => `${k.down} + ${k.x}`,
    },
    {
      name: t("help.moves.sweep", "Sweep"),
      keys: (k) => `${k.down} + ${k.a}`,
    },
    {
      name: t("help.moves.jumpKick", "Jump kick"),
      keys: (k) => `${k.a}, ${inAir}`,
    },
    {
      name: t("help.moves.dive", "Dive"),
      keys: (k) =>
        `${k.down}, ${k.down} + ${k.forward}, ${k.forward}, ${then} ${k.x}`,
    },
    {
      name: t("help.moves.chain", "Chain"),
      keys: (k) => `${k.x}, ${k.y}, ${k.a}`,
    },
  ];
}

function renderMovesTable(): HTMLElement {
  const table = document.createElement("table");
  table.className = "help-moves";
  const head = document.createElement("thead");
  const headRow = document.createElement("tr");
  headRow.append(
    cell("th", t("help.moves.title", "Mannequin moves"), "col"),
    cell("th", t("help.player1", "Player 1"), "col"),
    cell("th", t("help.player2", "Player 2"), "col"),
  );
  head.append(headRow);
  const [first, second] = playerKeys();
  const body = document.createElement("tbody");
  for (const move of mannequinMoves()) {
    body.append(row(move.name, move.keys(first), move.keys(second)));
  }
  table.append(head, body);
  return table;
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
      "The mannequin the page ships with has the moves of the table above: jump with up. The throw needs you close and no guard stops it, the sweep is guarded only crouching, the chain is a jab, a cross and a kick that each land.",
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

  section.append(heading, needs, table, renderMovesTable(), list);
  return section;
}
