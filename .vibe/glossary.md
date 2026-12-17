# Ubiquitous Language

## Roster
The characters a game can offer, listed in the deploy-time roster manifest. Each entry is discovered through the game core; an entry that fails to load is left out of the game, since the core only lists what it has files for.
_Sources: `src/roster/manifest.ts`, `src/roster/discovery.ts`, `src/main.ts`_

## State file
A file of a character's states, named by its `.def` (`st`, `st1`… , `stcommon`), in MUGEN's CNS or Ikemen GO's ZSS format. The match loads every one, searched in the character's folder then in the game's common folder, as Ikemen GO does; the common states (`common1.cns`) a character relies on come from that common folder. On the web, the files the core's loader looks for are fetched during roster discovery.
**Do not confuse with:** the roster manifest's files, which name only a character's main files.
_Sources: `native/internal/core/probe.go`, `native/internal/game/match.go`, `src/roster/discovery.ts`, `scripts/copy-common.mjs`_

## Stage list
The stages a game can offer, listed in the deploy-time stage manifest. Each entry is discovered through the game core, with its sprite sheet mounted; an entry that fails to load is left out of the game, as for the roster.
_Sources: `src/stage/manifest.ts`, `src/stage/discovery.ts`, `src/main.ts`_

## Screen flow
The sequence of screens the game goes through, from the title to the main menu, a mode's screens, the match, its pause menu and the results, plus the options pages. The core's `game.Flow` owns it for both targets: native draws it in a window, the web asks the core for each frame and paints it on a canvas, so both show the same screens in the same order for the same inputs.
_Sources: `native/internal/game/flow.go`, `native/internal/core/flow.go`, `src/main.ts`_

## Mode
A data file, not code, that lists the screens a player goes through and the rules of its matches. Arcade, Training, Versus and Watch are built in; the main menu lists the installed modes.
_Sources: `native/internal/mode/mode.go`, `native/internal/game/modes.go`, `docs/modes.md`_

## Screenpack screen
One screen of the flow as the screenpack lays it out (`title`, `characterSelect`, `stageSelect`, `matchSetup`, `versus`, `results`, `options`…). Its look comes from the screenpack's files, with a built-in default for whatever the pack lacks.
_Sources: `native/internal/game/menucues.go`, `native/internal/ui/flowscreens.go`_

## Menu input
An abstract menu action of a frame (up, down, left, right, confirm, back, pause), decoded from the keyboard or a gamepad and true only on the frame it is pressed. In a match only back (Escape) and pause (Start) are menu inputs; the other keys drive the fighters.
_Sources: `native/internal/game/flow.go`, `src/input/menu-input.ts`_

## Menu sound
A sound the screen flow plays on a menu action (move, confirm, cancel…), named by the screen it happened on and taken from the screenpack.
_Sources: `native/internal/game/menucues.go`, `src/audio/menu-audio.ts`_

## Round count
The number of rounds a match is played to, chosen on the match setup screen from positive odd values (1, 3, 5), or the mode's own value.
_Sources: `native/internal/game/flow.go`_

## Time limit
The per-round timer chosen on the match setup screen: a number of seconds, or 0 for no timer.
_Sources: `native/internal/game/flow.go`_

## Input source
Which device drives one player in a match: their keyboard keys or a gamepad assigned to them. Each player has exactly one at a time; a connected gamepad takes over, and the keyboard comes back the moment it disconnects.
_Sources: `src/input/tick-input-source.ts`_

## Placeholder sprite
The fixed fallback drawn in place of a fighter's or a stage layer's sprite whose reference fails to resolve, instead of a crash or a gap. A reference that legitimately draws nothing (a blank `.air` frame) gets no placeholder.
_Sources: `src/rendering/scene-composition.ts`_

## In-match HUD
The web's own DOM display over a match: each player's life and power bars, plus the round number, each player's round wins and the best-of, following the core's match snapshot every frame. Its bars hide while a lifebar is drawn; its round announcement for screen readers stays.
**Do not confuse with:** Lifebar
_Sources: `src/hud/hud-renderer.ts`_

## Lifebar
A MUGEN / Ikemen GO `fight.def` folder under `lifebars/` that draws the match's bars, names, timer, faces, win icons, combo counters and round calls. The core lays it out as one draw list for both builds; the player picks it in Options > Appearance, with a sample preview.
**Do not confuse with:** In-match HUD
_Sources: `native/internal/lifebarview/view.go`, `native/internal/core/lifebar.go`, `src/rendering/lifebar-painter.ts`, `src/lifebar/manifest.ts`_

## Match result
The results screen after a match. It offers Rematch (same characters and stage) or Back to selection.
_Sources: `native/internal/game/flow.go`_

## CPU opponent
A computer-controlled fighter, chosen by the setup screen's Player 2 row or by a mode's side control (`cpu`). The core plays it, so web and native fight the same opponent.
_Sources: `native/internal/game/cpu.go`, `native/internal/game/flow.go`_

## AI ramp
The CPU opponent's level rising fight after fight in a run (arcade, time attack, survival and their team and co-op versions), as Ikemen GO's: a mode file picks the arcade or the survival ramp, which starts from the Difficulty (or `-ailevel`) and stays within 1-8. A fight played again after a continue keeps its level.
**Do not confuse with:** the Difficulty setting, the ramp's starting point.
_Sources: `native/internal/game/ai_ramp.go`, `native/internal/game/arcade.go`, `native/internal/mode/mode.go`_

## Power / meter
A fighter's super gauge, gained and spent during a match, shown as its own bar in the HUD. The core reports it with the character's own cap (`powerMax`), and the bar fills as a share of that cap.
_Sources: `src/hud/hud-renderer.ts`, `native/internal/core/snapshot.go`_

## Versus
A built-in game mode (`versus.jsonc`): both players go through character select, stage select and match setup, fight, then see the results. Not quick versus.
_Sources: `native/internal/mode/versus.jsonc`, `docs/modes.md`_

## Quick versus
Starting one match straight from the command line, with no menu, then quitting when it ends, as MUGEN and Ikemen GO do (`openkakutou kfm kfm -s Training`). A capability of the program, not a mode.
_Sources: `native/internal/game/cmdline.go`, `docs/command-line.md`_

## Team mode
How a side forms its team before a match, as in Ikemen GO: Single (one fighter), Simul (2 to 4 fighters on the field together, teammates under CPU control), Turns (2 to 4 fighters, the next one enters after a KO) or Tag (2 to 4 fighters, one on the field, partners switching in). A mode file lists the team modes each side offers; the side chooses one and its size on the screenpack's team menu, then picks its members.
**Do not confuse with:** Mode (a mode file: the flow of screens and the match rules).
_Sources: `native/internal/mode/mode.go`, `native/internal/game/team.go`, `native/internal/game/match_team.go`_

## Storyboard
A character's intro or ending, a sequence of scenes with timed layers, dialogue, fades, a background and music, named by the `[Arcade]` section of its `.def`. Arcade, Team Arcade and Team Co-op play side 1's leader's intro before the first fight and its ending after the final win, when the mode file lists the `intro` and `ending` screens.
**Do not confuse with:** the versus and victory screens, which come from the screenpack, not the character.
_Sources: `native/internal/game/storyboard.go`, `native/internal/game/storyboard_screen.go`, `native/internal/mode/mode.go`_

## Dialogue
The text layers of a storyboard scene, typed letter by letter in the storyboard's font and taken in order of their start time, then layer number. The storyboard's skip key first finishes the line being typed, then moves to the next line, and once every line is done it moves to the next scene.
**Do not confuse with:** the cancel key, which ends the whole storyboard.
_Sources: `native/internal/game/storyboard_text.go`, `native/internal/game/storyboard_dialogue.go`_

## Touch layout
The on-screen controls of a touchscreen: a directional pad, the six attack buttons a b c / x y z and Start. They appear on the first touch and drive the player the keyboard would drive, in menus and in a match. Using a key or a gamepad button hides them.
**Do not confuse with:** the controls bindings of `controls.json`, which map keys and gamepad buttons, not touches.
_Sources: `native/internal/touch/pad.go`, `native/internal/gfx/touch.go`, `native/internal/gfx/input.go`_

## 3D character
An OpenKakutou-only character whose body is a glTF model (the `.def` `model` key) posed by `Pose3D` frames, instead of sprites. It is read and posed once in Go and drawn by each build's GPU code; it turns around by a half turn, wears its palette slot's material variant, and is refused over the asset budget.
**Do not confuse with:** Placeholder sprite (the stand-in a fighter shows when its model or clip is missing is the same placeholder body).
_Sources: `native/internal/model3d/model.go`, `native/internal/game/frame.go`, `src/rendering/model-painter.ts`_

## Clsn boxes
A fighter's collision boxes for its current frame: Clsn1 where it hits, Clsn2 where it can be hit. The native game shows them on Ctrl+C or `-clsn`, mirrored with the fighter's facing.
_Sources: `native/internal/game/clsn.go`, `native/internal/gfx/clsn.go`_
