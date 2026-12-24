# game

The first complete, standalone, playable [OpenKakutou](https://github.com/openkakutou) game: a standard two-player, one-character-each versus match. It consumes the `character`, `stage`, `sff`, and `engine` libraries (on web through the game core, `core.wasm`, built from `native/` on them), plus its own lifebar-rendering logic (mirroring `lifebar-viewer-web`'s in-app parsing approach), and owns its own character-selection, match, and result flow. Not a component meant to be embedded — a finished game on its own.

<!-- vibe:begin:features -->
This project is in early-stage development. Available now:

In both the web game and the desktop game:

- Attract mode: a title screen left alone for 10 seconds plays a computer-vs-computer demo fight until a key is pressed (settable in the screenpack's title `demo` part).
- The same screens, in the same order, for the same inputs: title screen, main menu, character and stage select, match setup, VS screen, match, pause menu, results, continue, victory and Options. They are drawn from the screenpack, with its backgrounds, fonts, cursors and menu sounds.
- Thirteen game modes. Bonus Games: characters a mode file lists as bonus ones are left out of the other modes and played alone from a menu of their own, shown only when one is installed. Free Battle: you pick your fighter, a CPU opponent and the stage, play one match, and come back to the select with your picks kept. Versus: two players pick their fighters and a stage. Arcade: you fight a ladder of random CPU opponents on random stages, with a continue countdown after a loss and a victory screen at the end. Survival: one-round fights against random CPU opponents until you lose, your life carried from one fight to the next, then the number of fights won. Time Attack: the Arcade ladder against the clock, ending on your clear time and your best time with that character, kept between sessions. Training: you face a dummy with no time limit and life that refills, and the pause menu can reset positions and set how the dummy acts. Watch: two CPU fighters of your choice fight each other. Team Arcade: Arcade with a team of 2 to 4 (Simul, Turns or Tag) against CPU teams you size and that are drawn fight by fight. Team Versus: Versus with a team on each side. Team Co-op, Survival Co-op and Versus Co-op: Team Arcade's ladder, Survival and Versus where a team's members are played by different players (up to four players: players 3 and 4 use the third and fourth gamepads; a member without a gamepad is played by the computer).
- Replays: every finished match is saved on its own (the 10 most recent are kept), and the main menu's Replays entry plays one again, frame for frame, from a list of the saved ones (see [docs/replays.md](docs/replays.md)).
- Matches play as in Ikemen GO: round intros, a "Round" and "Fight!" banner, KO slow motion, win poses, and the rounds and time chosen in match setup. Fighters walk, jump, guard, throw and fire projectiles, and each character uses its own life, power and physics.
- Many community MUGEN and Ikemen GO characters and stages load and play. Stages show their background and foreground layers, animated parts and distant layers that scroll slower, and follow their own camera, high-resolution stages included.
- Team matches as in Ikemen GO, when a mode file offers them: each side chooses Single, Simul, Turns or Tag and 2 to 4 fighters on the screenpack's team menu, then picks them; Simul and Tag teammates fight under the computer's control, Turns sends the next fighter in after a KO, and the lifebar draws every fighter from its team layouts. Team Arcade and Team Versus offer them; the co-op modes give each Simul or Tag member to a player.
- A CPU opponent that plays like Ikemen GO's, at a Difficulty from 1 to 8. A character with its own AI plays with it. In Arcade, Time Attack, Survival and their team and co-op versions, the CPU gets stronger fight after fight, as in Ikemen GO.
- Character intros and endings play in Arcade as in Ikemen GO, before the first fight and after the last: their scenes, music and sounds, and their dialogue typed letter by letter in the character's own font (TrueType fonts included). Their pictures can move, turn and be cut to a window, and fades play their own animation.
- Each player has their own keyboard keys (player 1: W A S D and F G H R T Y; player 2: the arrow keys and J K L I O P). A gamepad is used as soon as it is connected, the first for player 1 and the second for player 2, the third and fourth for players 3 and 4 (co-op modes only). If it is unplugged, that player goes back to the keyboard.
- Menus use the arrow keys or W A S D, Enter or Space to confirm, and Escape or Backspace to go back; on a gamepad, the d-pad, A and B. During a match, Escape or the gamepad's Start opens the pause menu. During a character's intro or ending, Enter (or a gamepad's Start) finishes the line being written, then moves to the next one, and the players' attack keys (or a gamepad's attack buttons) end it, as in Ikemen GO; a storyboard that sets its own skip and cancel buttons is followed button by button.
- The pause menu freezes the match and its sound. It offers Continue, Restart, Character Change, Options and a Move List that shows the paused player's moves with button icons.
- The stage music loops through the rounds and on the results screen, and each fighter's sounds play as they happen. Options sets the master, music and effects volumes. Missing or broken sound only means silence, never a stopped match.
- A character or stage that fails to load is left out, and the game keeps working.
- OpenKakutou 3D characters: a character made of a 3D model (an OpenKakutou-only format) fights sprite characters or other 3D ones. It takes the pose each frame asks for, turns around by a half turn instead of a mirror image, and wears its palette's colours. It needs no sprite file, and a missing or broken model only shows a placeholder.

In the web game:

- Play in the browser, with nothing to install. Every update is tested and checked, then published live.
- The match draws the same MUGEN or Ikemen GO lifebar as the desktop game, from the lifebars the site lists, with its preview on the Appearance page. Without one, it shows simple life bars, power bars, the round number and each player's round wins over the stage; rounds are announced to screen readers either way. These bars and the page's own messages are in English or French, with a language switcher; the chosen language is remembered.
- A character plays with every state file its definition names, as in the desktop game: extra state files, ZSS scripts, files in subfolders and the common states the web game ships. The roster lists only a character's main files; the rest is found on its own.
- If the game fails to load, the page says so instead of staying blank.
- Play at once with the character, stage and lifebar the page ships with, or open a folder of your own characters, stages and lifebars (read in the browser, sent nowhere). Settings are kept from one visit to the next.
- Not there yet on the web: there is no Quit entry and no Controls or Video page. The screens are in English, as in the desktop game. Some sounds do not play yet: the common hit sounds, the round announcer, and sounds that stop other sounds. Effects such as hit sparks, projectiles and explosions are drawn only in the desktop game.

In the desktop game:

- A program for Linux (also built for Windows and macOS, neither verified yet). It finds its characters, stages, screenpacks, lifebars and modes in the folder that holds it, so the same unzipped folder plays as is. File names work in any letter case, characters and stages are listed in alphabetical order, and a missing characters or stages folder is named on screen.
- Hit sparks, guard sparks, projectiles, helpers, explosions and other effects, with their transparency, scale, rotation and colour tints. Super moves darken the screen, and heavy hits and falls shake it. Afterimage trails follow fast moves. The game ships its own common sparks, sounds and states, so characters that rely on them work.
- The match draws a MUGEN or Ikemen GO lifebar: life and power bars, names and timer in the lifebar's own fonts, portraits, win icons that show how each round was won, a combo counter, and the round, fight and KO calls with their sounds.
- Options to change the rounds, the time limit, the CPU difficulty, the sound volumes and the display (fullscreen, vsync, window size), and to pick a screenpack and a lifebar with a live preview. Each player can rebind their keys and gamepad buttons; a key already in use is never taken silently. Settings are saved in the game folder.
- Game modes are data files in the game folder: change one, or add one, without touching the program. A broken file is left out with a message saying why.
- An Android version: fullscreen and landscape, played with a gamepad or with on-screen touch controls (a directional pad, six attack buttons and Start). It reads the game folder from the app's own storage, filled over USB (see [docs/deployment.md](docs/deployment.md)).
- Ctrl+C shows or hides the fighters' collision boxes, as in Ikemen GO.
- Ikemen GO's command line works, so a launcher made for Ikemen GO or MUGEN can start a match straight away, with no menu (see [docs/command-line.md](docs/command-line.md)).

Planned:

- Web settings saved between visits, and a Controls page on the web.
- More game modes: free battle and bonus games.
- Picking the game folder on Android, and checking the Android build on a real device.
<!-- vibe:end:features -->

<!-- vibe:begin:install -->
Requires [Node.js](https://nodejs.org/) `^20.19.0` or `>=22.12.0`.

```sh
npm install
```

Verify the install worked by running the test suite:

```sh
npm test
```

To update dependencies to their latest allowed versions:

```sh
npm update
```

Build the game core's WebAssembly module (needed to load characters and stages, draw them, and to run a match; uses Go on the PATH, else the native toolchain container):

```sh
npm run wasm:core
```
<!-- vibe:end:install -->

<!-- vibe:begin:usage -->
Start a local dev server with hot reload:

```sh
npm run dev
```

Build the static site for production (output in `dist/`):

```sh
npm run build
```

Preview a production build locally:

```sh
npm run preview
```

Run the test suite:

```sh
npm test
```

Run the linter/formatter (auto-fixes issues in place):

```sh
npm run lint
```

Run the visual regression suite (requires the game core built with `npm run wasm:core` — see Installation above):

```sh
npm run test:visual
```
<!-- vibe:end:usage -->

<!-- vibe:begin:docs-index -->
- [docs/architecture.md](docs/architecture.md) — how the web app is put together: its modules, how each frame goes from the inputs to the game core and back to the canvas, and the roster and stage manifests.
- [docs/command-line.md](docs/command-line.md) — the desktop game's command-line options, including starting a match straight away with no menu.
- [docs/deployment.md](docs/deployment.md) — how the web build is published to GitHub Pages, and how the desktop game is built, tested, run and configured.
- [docs/differential.md](docs/differential.md) — how a whole match played by the game is compared, frame by frame, with the same match recorded in Ikemen GO.
- [docs/modes.md](docs/modes.md) — how a game mode is described as a data file, with the built-in modes as examples.
- [docs/testing.md](docs/testing.md) — what the test suite covers and how to run it, visual regression tests included.
<!-- vibe:end:docs-index -->
