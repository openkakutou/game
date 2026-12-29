# Game modes

A **mode** is a data file, not code: the sequence of built-in screens a player goes through, and the rules of the matches (roadmap decision `030`). The game ships Arcade (a ladder of CPU opponents), Bonus Games (characters listed as games of their own, played alone), Free Battle (one match against a CPU opponent you pick, then back to the select), Survival (CPU opponents until the first loss), Team Arcade and Team Versus (Arcade and Versus with teams), Team Co-op, Survival Co-op and Versus Co-op (a team played by several players), Time Attack (the Arcade ladder against the clock), Training (one player against a dummy, no time limit, life refilled), Versus and Watch (two CPUs fight, the player picks both fighters) built in; further modes are new files in the same format. A mode cannot script anything: it only combines what the game offers.

Versus (a mode) is not quick versus: quick versus starts one match straight from the command line, without any menu, as MUGEN and Ikemen GO do (see [command-line.md](command-line.md)).

- Examples: [`native/internal/mode/arcade.jsonc`](../native/internal/mode/arcade.jsonc), [`native/internal/mode/freebattle.jsonc`](../native/internal/mode/freebattle.jsonc), [`native/internal/mode/survival.jsonc`](../native/internal/mode/survival.jsonc), [`native/internal/mode/teamarcade.jsonc`](../native/internal/mode/teamarcade.jsonc), [`native/internal/mode/teamversus.jsonc`](../native/internal/mode/teamversus.jsonc), [`native/internal/mode/timeattack.jsonc`](../native/internal/mode/timeattack.jsonc), [`native/internal/mode/training.jsonc`](../native/internal/mode/training.jsonc), [`native/internal/mode/versus.jsonc`](../native/internal/mode/versus.jsonc), [`native/internal/mode/watch.jsonc`](../native/internal/mode/watch.jsonc)
- Where the game reads it: the desktop game reads every `.json` or `.jsonc` file of the `modes/` folder in its game folder (folder and extension in any case). It lists them in the main menu, in file-name order ignoring case, then Replays (see [replays.md](replays.md)), Options and Quit. A file that is not a valid mode is left out and its error (file, field, reason) is printed on stderr, as is a second file with the id of an earlier one. The built-in modes are Arcade, Bonus Games, Free Battle, Survival, Survival Co-op, Team Arcade, Team Co-op, Team Versus, Time Attack, Training, Versus, Versus Co-op and Watch: for each one, when no valid mode has its id (`arcade`, `bonusgames`, `freebattle`, `survival`, `survivalcoop`, `teamarcade`, `teamcoop`, `teamversus`, `timeattack`, `training`, `versus`, `versuscoop`, `watch`), the built-in (the same file as the shipped `modes/<id>.jsonc`) is added after the others, with a notice on stderr, e.g. `modes/watch.jsonc not found or invalid, using the built-in Watch mode`.
- JSON Schema: [`native/internal/mode/mode.schema.json`](../native/internal/mode/mode.schema.json)
- Loader: `native/internal/mode` (Go), imported by the native game and by the game core that `core.wasm` runs on the web; the web gets the built-in modes from it. `native/cmd/mode-wasm` still builds the loader alone to WebAssembly, but the web game no longer loads it.

## How a mode runs

```mermaid
flowchart LR
  cs[characterSelect<br/>sides p1, p2] --> ss[stageSelect] --> ms[matchSetup] --> vs[versus] --> m[match]
  m -- "onWin / onLose = results" --> r[results]
  r -- rematch --> m
  r -- back --> cs
```

The diagram shows Versus: the flow's screens in order, then what follows a match. Arcade, a ladder, sets `onWin: nextOpponent` and `onLose: continue`:

```mermaid
flowchart LR
  cs[characterSelect<br/>side p1] --> i[intro] --> vs[versus] --> m[match]
  m -- "onWin = nextOpponent,<br/>opponents left" --> vs
  m -- "onWin = nextOpponent,<br/>last opponent" --> v[victory] --> e[ending] --> menu[main menu]
  m -- "onLose = continue" --> c[continue]
  c -- "Yes" --> m
  c -- "No or 10 s" --> menu
```

The diagram shows what follows a match in a ladder mode: the next opponent's VS screen, the victory screen and then the ending after the last one, the continue screen after a loss, and where each ends. The intro comes once, after the select, before the first VS screen. The outcome `gameOver` goes straight to the main menu.

## File

A mode is one JSONC file: JSON with `//` and `/* */` comments and trailing commas allowed.

| Field | Type | Meaning |
|---|---|---|
| `$schema` | string, optional | Path or URL of the schema, for editors. |
| `formatVersion` | `1` | Format version. Only `1` exists. |
| `id` | non-empty string | Stable identifier, e.g. `versus`. |
| `name` | non-empty string | Name the main menu shows. |
| `flow` | non-empty array of steps | The screens, in order. Must include a `match` screen. |
| `rules` | object | The match rules, below. |
| `pause` | array of ids, optional | Entries the pause menu gets besides the game's own, from the set the game offers, see below. |

Unknown fields are refused, so a typo is reported instead of silently ignored.

### Flow steps

Each step is `{ "screen": <type>, "params": { ... } }`; `params` is optional.

| `screen` | Shows | `params` |
|---|---|---|
| `characterSelect` | The character select screen. | `sides` (required): the sides that pick here, `["p1"]`, `["p2"]` or `["p1", "p2"]`. |
| `stageSelect` | The stage select screen. | none |
| `matchSetup` | Rounds, time limit and who controls player 2, when the rules leave it open. | none |
| `versus` | The VS screen before a match. | none |
| `match` | The fight. | none |
| `results` | The match result, with rematch or back to selection; at the end of an endless run, the fights won, with try again or back to selection. Must come after a `match`. | none |
| `continue` | The continue countdown after a loss. | none |
| `victory` | The victory screen after the last ladder opponent. | none |
| `intro` | The intro storyboard of side 1's first character, see [Storyboards](#storyboards). Goes on to the next step when the character has none. | none |
| `ending` | The ending storyboard of side 1's first character, see [Storyboards](#storyboards). Goes on to the next step, to the main menu after the last one, when the character has none. | none |

Title, main menu, options, pause and move list belong to the game itself, not to a mode's flow. How each screen looks comes from the screenpack (decision `029`), never from the mode.

### Rules

| Field | Type | Meaning |
|---|---|---|
| `sides` | exactly 2 objects | Player 1's side, then player 2's. |
| `sides[].control` | `human`, `cpu` or `humanOrCpu` | Who plays the side; `humanOrCpu` is chosen on the match setup screen. |
| `sides[].characters` | integer ≥ 1 | Characters per side. A team's size is chosen on the team menu instead (`teams`). |
| `sides[].teams` | non-empty array of `single`, `simul`, `turns`, `tag`, each once; optional | The team modes the side offers on the character select. Default `["single"]`. A side that offers more than `single` first shows the screenpack's team menu: the mode, then for `simul`, `turns` and `tag` the number of fighters (2 to 4), and picks that many characters one after another. |
| `sides[].coop` | boolean; optional | Default `false`. A co-op side's team has one player per member (see Co-op). The side must offer `simul` and `tag` only: a file whose co-op side offers `single`, `turns` or no `teams` is refused. |
| `rounds` | odd integer ≥ 1 | Best of N rounds. |
| `timeLimitSeconds` | integer ≥ 0 | Round time limit; `0` means no limit. |
| `opponents.kind` | `chosen`, `ladder` or `endless` | Opponents picked on the select screen, a ladder of CPU opponents, or CPU opponents until the first loss (see Survival). |
| `opponents.count` | integer ≥ 1 | Ladder length. Required for `ladder`, refused otherwise. |
| `opponents.final` | non-empty string, optional | Folder name of a character fought after the `count` ladder opponents (a boss). `ladder` only. |
| `onWin`, `onLose` | `results`, `nextOpponent`, `continue`, `gameOver` or `select` | What follows a won or a lost match. |
| `roster` | object, optional | Which characters and stages the mode shows, see below. Absent: everything. |
| `training` | boolean, optional | `true` turns on the training behaviour, see Training. Default `false`. |
| `persistLife` | boolean, optional | `true`: each member of the players' side starts each next fight of a run with the life it was left with, see Survival. Default `false`. |
| `noDraws` | boolean, optional | `true`: both sides win a drawn round from the first one, so a match of one round ends on it and the fight is lost. Default `false`: nobody wins the first drawn round of a match, both sides win the next ones. |
| `recordTime` | boolean, optional | `true`: the fight time of the run is counted, shown when the run is cleared and kept as the character's best time, see Time Attack. Default `false`. |
| `bonus` | boolean, optional | `true`: a bonus games mode, see Bonus games. Needs `roster.characters.opponents.include`. Default `false`. |
| `aiRamp` | `arcade` or `survival`, optional | The CPU level rises fight after fight in a run, as Ikemen GO's, see AI ramp. `ladder` and `endless` opponents only. Absent: the CPU plays every fight at the Difficulty setting. |

### The home side

Characters can ask which side is at home (`IsHomeTeam`); some, such as CvS Haohmaru, turn their own computer play on by it. A mode file does not write it: the game takes it from `sides` and `training`, as Ikemen GO's modes set theirs (`external/script/main.lua:2145`, `2403`, `2668`, `2703`, `2728` and `2753` at `54d4148a`).

| Player 2 is at home | Player 1 is at home |
|---|---|
| Side 1 is a person (`human` or `humanOrCpu`) and side 2 is `cpu`, without `training`: Arcade, Bonus Games, Free Battle, Survival, Survival Co-op, Team Arcade, Team Co-op, Time Attack; the title's demo too | Every other mode: Versus, Team Versus, Versus Co-op, Training, Watch; a match started from the command line |

A Versus match whose player 2 is given to the CPU on the match setup screen stays a Versus match: player 1 is at home. The home side is part of the match's setup, so a replay keeps it.

### Pause entries

The pause menu always lists the game's own entries: Continue, Restart, Character Change (not in quick versus), Move List, Options and Exit. A mode's `pause` array adds entries from the set the game offers, inserted after Restart in the order the mode lists them. An id outside the set, or listed twice, is refused with the usual file, field (`pause[1]`) and reason error. Training is the only built-in mode that lists any.

| Id | Entry | Does |
|---|---|---|
| `resetPositions` | Reset Positions | Puts both fighters back at their round-start positions, life and state, keeps the other settings (the dummy) and closes the menu. |
| `dummy` | Dummy: Stand | Confirm cycles the dummy (side 2) through Stand (no input), Crouch (holds down), Jump (holds up), Guard (holds back, away from player 1, whichever side it stands on) and CPU (the CPU opponent drives it), then Stand again. Stand is the default each time the mode is entered. The menu stays open. |

Guard only holds back: the dummy blocks once the engine guards (engine backlog item 023); until then it takes the hits.

### Training

`rules.training: true` makes a match a training match: a fighter whose life is below its maximum and has not changed for 60 ticks (1 second without a hit) gets its full life back, and a life that reaches 0 is refilled at once, so no round ends by KO and the match never ends (`onWin` and `onLose` are required by the format but never followed). With `timeLimitSeconds: 0` there is no timer either. The built-in Training mode has side 1 `human`, side 2 `cpu` (the dummy; its input follows the Dummy pause entry), one round, no `matchSetup`, `versus` or `results` screen, and `pause: ["resetPositions", "dummy"]`; Move List stays reachable from its pause menu.

A KO the engine reports in the tick it happens is dropped, not undone: the fighter's life is back before the next tick, but the hit reaction that took it to 0 still plays.

### Ladder

A mode whose `opponents.kind` is `ladder` draws its ladder once the player has picked (the first `versus` or `match` screen after the `characterSelect`; going back to the select draws it again): `count` characters at random, without repeats, from the opponent pool (`roster.characters.opponents`) less the `final` and less every character the player picked (the whole team, as Ikemen GO takes each picked character out of the available ones, `start.lua:2256` and `2280` at `54d4148a`), which are fought only when nothing else is left; then the `final`, when it is installed (a `final` that is not is reported on stderr at startup and skipped). A pool with fewer candidates than `count` gives a shorter ladder, and a ladder with nobody to fight shows an error screen. Every fight is on a stage drawn at random among the visible stages (`roster.stages.select`), unless the flow has a `stageSelect` step: then every fight is on the stage the player picked. The game seeds its random source from the clock.

**A ladder's CPU team.** When the CPU side of a ladder mode (`sides[1]`) offers more than `single` in `teams` and no `characterSelect` step lists it, the select shows that side's team menu after player 1's last pick, with the enemy title: its mode and number of fighters start on player 1's own team (Ikemen GO, `start.lua:4134-4135` at `54d4148a`), and the player may change them; Confirm draws the ladder, Cancel returns to player 1's last pick. The CPU side picks no character. For each fight the ladder's opponent leads the team and the other members are drawn at random from the same opponent pool (less the `final`), leaving out player 1's members and the characters already in that fight's team; only when nobody is left is the pool drawn again, so a team repeats a character only when the pool is too short (`start.lua:2317-2320`). For the same seed of the random source, the web and native games draw the same teams (the equivalence test fixes it). A continue after a loss, and a restart from the pause menu, fight the same team; the next fight draws a new one. The `final` leads its team like any other opponent. When the pool less the `final` is empty (the ladder is the `final` alone) the team is drawn with the `final` in the pool; when the pool is empty altogether, the `final` fights alone, as a Single team.

- `onWin: nextOpponent`: the `versus` screen of the next opponent (the `match` screen when the flow has no `versus`), and after the last one the `victory` screen, then the main menu; a flow without a `victory` step ends on its `results` screen (see Time Attack). With neither the mode shows an error screen.
- `onLose: continue`: the `continue` screen shows the player's character, "Continue?", a 10 second countdown (one `tick` sound each second) and Yes / No, laid out as the screenpack's `continue.json` says (horizontal menus follow `direction: "horizontal"`; left and right choose). Yes fights the same opponent again, on the same stage; No, or the end of the countdown, plays the `gameOver` sound and shows the main menu. Without a `continue` step the mode shows an error screen.
- `gameOver`: straight to the main menu.
- `select`: back to the first `characterSelect` step, player 1 picking again, with every previous pick (both sides' characters, teams and the stage) kept under the cursors; a flow without a `characterSelect` step shows the main menu. Free Battle (Ikemen GO's `freebattle`, `main.lua:2241-2265`) uses it for a win and a loss: player 1 picks both sides, the stage, then one match against the CPU with the Versus defaults (3 rounds, 99 seconds, no match setup screen), both sides offering Single, Simul, Turns and Tag.
- The `victory` screen shows the player's character and name and a message for the screenpack's `durationMs` (default 8000), then the main menu; confirm skips it.

The screenpack draws both screens and decides their music (`continue.json` is silent by default) and the `tick` and `gameOver` sounds. The Arcade mode is `onWin: nextOpponent`, `onLose: continue`, a ladder of 6, 3 rounds, 99 seconds and no roster filter; to add a boss, edit the file: set `opponents.final` and hide the boss from the select screen with `roster.characters.select.exclude`.

### AI ramp

`rules.aiRamp` raises the CPU level fight after fight in a run, as Ikemen GO's `start.f_aiRamp` (`external/script/start.lua:203-234` at the reference commit `54d4148a`). The ramp starts from the Difficulty setting, or from `-ailevel` when it is given, with Ikemen GO's default offsets (`src/resources/defaultConfig.ini:362-373`), and every level stays between 1 and 8 without rounding:

| `aiRamp` | Modes that use it | Offsets (start → end) | Difficulty 4 gives |
|---|---|---|---|
| `arcade`, CPU side Single | Arcade, Time Attack, and Team Arcade or Team Co-op against a Single CPU | +0 → +2 | 4, 4, 4, 4, 5, 6, … |
| `arcade`, CPU side a team | Team Arcade and Team Co-op against a CPU team | +0 → +2 | 4, 4, 4, 5, 6, … |
| `survival` | Survival, Survival Co-op | -3 → +4 | 1, 1, 1.4375, 1.875, … 8 |

The levels follow Ikemen GO's code, which sets them one fight later than the examples in its config comments. Each CPU fighter of the side, team mates included, plays at the fight's level. A fight played again after a continue keeps its level. When Survival draws its opponents anew, one level is repeated, as in Ikemen GO. A character's own `ai` level in `select.def` is not read.

### Storyboards

The `intro` and `ending` steps play the storyboard that the `.def` of side 1's first character names in its `[Arcade]` section (`intro.storyboard`, `ending.storyboard`), as Ikemen GO's Arcade, Team Arcade and Team Co-op do (`external/script/default.lua:7-8` and `22-25`, `main.lua:2185-2188` and `2585-2588` at `54d4148a`). Arcade, Team Arcade and Team Co-op list `intro` right after the character select, and `ending` after `victory`; any other mode file may list them too.

- `intro` plays once per run, before the first VS screen: a retry after Continue, and the next opponents, do not replay it; going back to the character select and picking again does.
- `ending` plays after the victory screen of a cleared run (a confirm on the victory screen goes on to it), then the main menu. A lost run, a game over and a mode without `victory` play none.
- A character without a storyboard, or whose storyboard cannot be read (a missing file, a parse error, a sprite or sound file that does not load; the problem is in `character.Intro.Error`), skips the step. Ikemen GO then plays the motif's default ending (`default.lua:23-24`); the screenpack format has no such ending, so nothing plays here.
- Playing follows Ikemen GO's `src/storyboard.go` (`step`, 60 ticks per second): the scenes in file order from `startscene`, a scene's `jump`, `end.time` with the fade-out starting `fadeout.time` before it, fade-in and fade-out as a color and a time, or as an animation (`anim`, which sets the fade's length and replaces the color; its `snd` is not played, `.vibe/decisions/050`), the clear color, `layerall.pos`, the layers' `offset`, `starttime`, `endtime` and animation (stepped only while the layer shows), the scene's `bg.name` background, the scene's `bgm` (one candidate picked at random, found beside the storyboard, from the content root or in `data/`, each also under `sound/`) and `stopmusic` with the track's `loopstart`, `loopend`, `startposition`, `loopcount` and `freqmul` (in samples of the music file's own rate), and the `sound` cues of the storyboard's own sound file with their `pan` and `startposition`; the scene's `clearalpha` and `cleartrans` (add, sub and subadd weigh the clear color against what is behind it; the web subtracts with the canvas's "difference" and "lighter" blends).
- A layer's `palfx` is read but never shown, as in Ikemen GO at the reference commit: `storyboard.reset` copies it into the layer's `PalFX` then calls `clear()`, which writes the defaults (time 0) over it, and a `PalFX` of time 0 is disabled (`src/storyboard.go:693-702`, `src/image.go:81-88` and `287-291` at 54d4148a).
- Skip and cancel: each button pressed (`a b c x y z`, and `s`, the start button) is checked by its own name against `key.skip` and `key.cancel`, as Ikemen GO does (`uiRawInput(Key.Skip, -1)` and `Key.Cancel`, `src/storyboard.go:857-865`), so with `key.skip = x` and `key.cancel = a`, x only skips and a only cancels (the defaults are `s` to skip and `a b c x y z m` to cancel). Every player's device counts (`src/system.go:1404-1515`): the bound attack keys of keyboard players 1 and 2 (F G H R T Y and J K L I O P by default; the web reads the default keys), every connected pad's bound buttons and Start. Return and keypad Enter are the start button (Ikemen GO's player 1 start key, `defaultConfig.ini:453`) and Space is `a`. A button counts once per press, a held key repeating gives nothing (`system.go:1419-1474`). Escape and Backspace cancel the whole storyboard unless `disablecancel` (`sys.esc`, `storyboard.go:857-861`); a pad's B is the button `b`, not a cancel. A name the game has no button for (`d`, `w`, `m`) never matches. Only on a storyboard: menus and matches keep their keys. Skipping or cancelling cuts the fade-out short, as Ikemen GO does (`startFadeOutFrom` with the storyboard's `FadeStop` policy). The flow gets the buttons by name (`Flow.PressStoryboardButton`; the web sends them as the frame request's `storyboardButtons`).
- Text layers type their dialogue: the fonts the storyboard declares (`fontN`, a `.fnt`, or a `.def` of a bitmap or TrueType font, found beside the storyboard, at the content root or in `data/`, each also under `font/`; TrueType glyphs are rasterized once per size as Ikemen GO does, 72 DPI and full hinting), `layerN.font` (font, bank, alignment, color, opacity), `textdelay` (one character every `textdelay` ticks), `textwrap` (`w` words, `c` characters, `n` none), `textspacing`, `textwindow`, `velocity`, `accel` and `friction`, and `angle`, `xangle`, `yangle`, `xshear`, `projection` and `focallength` (turned about the start of each line), with the dialogue skip: a skip brings the next text layer (by `starttime`, then layer number) to its start, a second finishes its typing, a third moves on, and once every text layer is done a skip advances the scene (`src/storyboard.go:734-910`). A font that cannot be loaded, or one a layer names that the storyboard does not declare, is logged once and the layer plays without its text.
- `waitforloading` is played: skip is disabled, and as nothing loads while a storyboard plays, the first scene fades out at once and the storyboard ends with that fade-out (`src/storyboard.go:930-963, 1036-1048`). A storyboard whose `localcoord` is wider than 4:3 is shown as Ikemen GO shows it at its default 1280x720 screen: the whole 16:9 picture, with black bands above and below on the game's 4:3 screen (`.vibe/decisions/049`).
- Left out on purpose: videos, 3D scene models and a fade's sound; no real storyboard of the corpus uses them (`.vibe/decisions/050`).

The core plays the storyboard (`internal/game/storyboard.go`) and exposes, per tick, what to draw (the clear color, the background and its ticks, each visible layer with its sprite, position, flip, blend, turn and window, the texts as glyphs, the fade) as a flat list of rectangles, sprites, quads, glyphs and clip windows, and the music and sound commands; the adapters draw and play them.

### Survival

A mode whose `opponents.kind` is `endless` fights CPU opponents in a row until the first loss, as Ikemen GO's survival (`external/script/main.lua:2475` and `start.lua:44-66, 1840-1845` at the reference commit `54d4148a`). Once the player has picked, the whole opponent pool (less the player's own character, unless it is all the pool has) is drawn in random order without repeats; when it runs out, it is drawn again. `count` and `final` are refused.

- `onWin: nextOpponent`: the next opponent's `versus` screen; an endless run never reaches `victory`.
- `onLose: results`: the `results` screen says the run is over and how many fights were won. Try again starts a new run with the same character and stage (a new draw, full life, no win); Back to selection goes to the character select.
- `persistLife: true`: every member of the players' side starts the next fight with the life it was left with, as Ikemen GO keeps the life of a fighter who was not KOed (`start.lua:1735-1745`; a one-on-one run has one member, player 1's). A single fighter gets no recovery between fights: Ikemen GO's recovery (`Options.Turns.Recovery`) applies to a team member between Turns fights, which the team match does; a single fighter is not a team. A member with no life left (KOed in a Simul team that won, or a double KO) comes back with Ikemen GO's recovery: `Options.Turns.Recovery.Base` (0) percent of its life max plus `Bonus` (27.5) percent of it scaled by the share of the finished round's time that was left, rounded, and at least 1 (`start.lua:1655-1661`).

The built-in Survival mode picks the character and the stage, then plays one-round fights of 99 seconds: `onWin: nextOpponent`, `onLose: results`, `persistLife: true`, `noDraws: true`. Survival Co-op is the same with a co-op team on side 1 (see Co-op).

### Team Arcade and Team Versus

Team Arcade is Arcade (same ladder of 6, 3 rounds, 99 seconds, continue and victory) and Team Versus is Versus, with `teams: ["single", "simul", "turns", "tag"]` on both sides, as Ikemen GO's `teamarcade` and `teamversus` (`external/script/main.lua:2161-2202` and `2686-2696`). In Team Arcade the CPU team is chosen and drawn as described under Ladder. Ratio, Ikemen GO's fifth team mode, is not offered (roadmap decision 052).

### Co-op

A side with `coop: true` is a team of players, not one player and CPU teammates (Ikemen GO's `main.coop`, `start.lua:255-280, 4155-4170` at `54d4148a`). The game has four players: players 1 and 2 on the keyboard or the first two gamepads as ever, player 3 on the third connected gamepad and player 4 on the fourth (no keyboard keys, and the pad layout is the default one; there is no rebinding screen for them yet).

- Member to player. When only side 1 is co-op, its member k is player k (Team Co-op, Survival Co-op: players 1 to 4). When both sides are co-op, side 1's member k is player 2k-1 and side 2's is player 2k (Versus Co-op: players 1 and 3 against players 2 and 4).
- Team size. A co-op side offers Simul and Tag only, of 2 to 4 members, but Versus Co-op's two co-op sides share the four players, so they offer 2.
- Picking. After the side's team menu, its members are picked one after another: each member's cursor is moved and confirmed by that member's player alone (the other players' menu inputs do nothing meanwhile). Players 1 and 2 share the menu device (the keyboard, or the web page's one menu input, both arrive as player 1), so a member of player 1 or 2 takes the shared menu; a member of player 3 or 4 takes its own pad, or the shared menu when that player has no pad. Cancel backs out of a pick from the shared menu whoever is picking. This is Ikemen GO's queue variant (`coopqueue`, `defaultMotif.ini:701`), which a screenpack cannot choose in this format. The team menu itself is answered by any player.
- CPU fallback. A member whose player has no controller (no third or fourth gamepad connected) is played by the CPU at the match difficulty, and player 1 picks it, so two players on a keyboard still play a co-op mode with CPU teammates. Ikemen GO leaves such a member idle. A gamepad connected or lost during a fight does not change who plays a member until the next fight.
- Fight. Each co-op member fights under its player's held input. A Simul member a person plays loses the round alone when knocked out (Ikemen GO's `Simul.LoseOnKO` for `aiLevel` 0, `system.go:3590`), so in a co-op Simul team any member's KO ends the round; a CPU-played member does not. The pause menu opens the move list of the side of the player who paused. Shortcut: in a Tag team each person keeps its own member, a Tag switch hands the lead to the partner without handing over the player.

Built in: Team Co-op is Team Arcade's ladder (continue, victory, the CPU team set on the enemy team menu) with a co-op Simul or Tag team on side 1 (`main.lua:2561-2600`); Survival Co-op is Survival (endless, one round, `persistLife`, `noDraws`, results) with the same side 1 (`main.lua:2519-2560`); Versus Co-op is Team Versus with two human co-op teams of 2, Simul or Tag (`main.lua:2710-2730`).

### Time Attack

`rules.recordTime: true` times a run, as Ikemen GO's time attack (`external/script/main.lua:2602`, ranking in `src/hiscore_rank.go:60-105, 179-182` at the reference commit `54d4148a`):

- The run's time is the fight time of every round of every fight, from "Fight!" to the round's decision, pauses and super pauses left out; a fight lost before a continue counts too. It starts again at 0 when the ladder is drawn again (a new run).
- Clearing the ladder (the last opponent beaten) records the time: it becomes the character's best time in this mode when there is none or it is faster. A run that ends on a game over records nothing.
- The `results` screen of a cleared run shows "Clear time" with the time as minutes, seconds and hundredths (`01:23.45`, Ikemen GO's `%m:%s.%x`), then the character's best time, or "New best time!" when the run just set it. Try again starts a new run with the same character (a new draw, time at 0); Back to selection goes to the character select.
- Best times are kept per mode id and per character (the `.def` file name in lower case, without its extension, Ikemen GO's ranking key) in `save/records.json` of the game folder natively, and in the browser's storage on the web. An unreadable or invalid file is ignored, with a notice on stderr, and replaced by the next best time; a file that cannot be written is a notice, the best time stays for the session.

The built-in Time Attack mode is the Arcade ladder (6 opponents, 3 rounds, 99 seconds, a continue after a loss) whose flow ends on `results` instead of `victory`. Ikemen GO shows its time on a dedicated results screen and keeps a ranking table; here the results screen carries the time, and only the best time is kept.

### Bonus games

Ikemen GO's bonus games (`main.lua:2217-2233`, `3104` @ 54d4148a): characters that are games of their own, played alone. Without `select.def` there is no per-character bonus mark (roadmap decision `034`): the mode says which characters are bonus ones. A mode with `"bonus": true` lists them, by folder name, in `roster.characters.opponents.include`; the built-in Bonus Games mode (`modes/bonusgames.jsonc`) ships with an empty list:

```jsonc
"bonus": true,
"roster": { "characters": { "opponents": { "include": ["bonus1", "bonus2"] } } }
```

- The main menu shows the mode only while one listed character is installed (Ikemen GO skips the bonus games menu without bonus characters, `main.lua:3104`).
- Choosing it opens a menu of the listed characters' names, then Back; Back and Cancel return to the main menu. The menu shows even for one character: Ikemen GO's single-item shortcut excludes the `bonusgames` menu (`main.lua:2824`).
- Choosing a character has player 1 pick a fighter (one character, no team), then fights the bonus character as player 2 under CPU control, one against one, on a random stage, with the rounds and time of the mode's rules (Ikemen GO takes them from the character's `select.def` parameters, which this game has not). The VS screen shows first, and after the match the bonus menu shows again.
- A listed character is left out of every mode's select roster and opponent pool, this mode's included; its own opponent pool is the list.

### Roster filter

`rules.roster` lets a mode hide characters and stages, by folder name for a character and by file name (without `.def`) for a stage, matched ignoring case. Every level is optional:

```jsonc
"roster": {
  "characters": {
    "select":    { "include": ["..."], "exclude": ["..."] }, // what the character select screens show
    "opponents": { "include": ["..."], "exclude": ["..."] }  // the pool a CPU opponent can come from
  },
  "stages": {
    "select": { "include": ["..."], "exclude": ["..."] }     // what the stage select screens show
  }
}
```

In a list, `include` absent means every name, an `include` that is an empty array means none, and `exclude` then removes names. Both are arrays of non-empty strings; any other key is refused with the usual file, field and reason error. An arcade-like mode keeps its boss off the select screen but fights it:

```jsonc
"roster": {
  "characters": {
    "select":    { "exclude": ["boss"] },
    "opponents": { "include": ["kfm", "boss"] }
  }
}
```

A mode that leaves no character (or no stage) on a select list shows an error screen naming the mode and the list, and Enter goes back to the main menu. A name that matches no installed character or stage is not an error: the game prints a notice on stderr once at startup, and the name matches nothing. The native game uses `opponents` through the opponent pool, which a ladder (`opponents.kind: "ladder"`) draws from; `chosen` modes ignore it.

## Errors

A mode that breaks a rule is refused with an error naming the file, the field as a JSON path, and the reason, e.g. `modes/arcade.jsonc: rules.rounds: must be odd (best of N)`. The WebAssembly build returns the same three parts as `{"ok": false, "error": {"file", "field", "reason"}}`.
