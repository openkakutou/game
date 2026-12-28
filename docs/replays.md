# Replays

Every match that reaches its end, in any mode (one-on-one, team, co-op), is saved as a replay file, and the main menu's **Replays** entry plays one again. Training has no end and leaves none. Ikemen GO has the same entry (`main.lua:2419-2423`, `main.f_replay` at `3270-3320`: the files of `save/replays`, then Back).

```mermaid
flowchart LR
    match["a match<br/>(Flow.Tick)"] -- "slot inputs, per tick" --> tape["tape<br/>(runs of equal inputs)"]
    tape -- "the match ends" --> save["Replays.Save<br/>save/replays/*.replay"]
    save --> menu["Replays menu<br/>newest first, Back"]
    menu -- "choose one" --> play["replayPlayer<br/>same match, no CPU, no player input"]
    play --> menu
```

## Saving

- It is automatic, when the match is decided, with no prompt. A match left before its end (pause menu, closing the window) is not saved.
- The file is `save/replays/<date-time>_<leader 1>_vs_<leader 2>.replay`, for example `2026-12-05_15-30-12_kfm_vs_kfm.replay`: the UTC time of the match's end (names sort in time order whatever the time zone or daylight saving), then the `.def` file names, lower case, of each side's first fighter (the key of the best times). A second match of the same second and fighters gets `-2`, `-3`.
- The 10 most recent are kept: saving an 11th removes the oldest, by name. The files this game wrote count, those of an older format version included, so they do not stay for ever; other files of the folder (Ikemen GO keeps its own `.replay` files there, `main.lua:3270-3320` lists every `*.replay`) and those of a newer version are left alone.
- Natively the files are on disk in the game folder, like `save/records.json`. On the web the core hands each file over in the frame's `saves` and `src/saves/` keeps it in the browser's storage; a removed replay goes out with an empty text, and the store forgets it. A file that cannot be written is a notice (stderr natively), the match is not affected.

## The file

A JSON file, `formatVersion` 24:

| Key | Content |
|---|---|
| `mode` | id of the mode the match was played in, `""` for a quick versus from the command line |
| `sides` | for each side: `team` (`single`, `simul`, `turns`, `tag`) and `characters`, the `.def` of each member, leader first (the roster's def paths) |
| `stage` | the stage's `.def` |
| `setup` | the match setup as it started: rounds, time limit, carried life, AI levels, persons of a co-op side, round timings, KO slow motion, seed, home side (the `Setup` of the match) |
| `inputs` | what every slot received, one line per run of equal inputs |

`inputs` uses the line format of the differential tests' script (`engine/differential`, `docs/differential.md`): `<ticks> <p1> <p2>`, each slot `-` or the letters held (`U D L R`, then the buttons `a b c x y z s d w m`). It is widened from four players to the match's eight slots (a line lists the slots up to the last one that holds something) and takes the buttons `d` and `m`, which the engine's script parser does not know. One line is one run of ticks, so a match of a few minutes is a few kilobytes.

The inputs are the ones the match received, CPU's and players' alike, one entry for each tick the match advanced (the KO slow motion's held ticks and the pauses have none). Replaying them through the same match setup gives the same match, tick for tick: `TestReplay_PlaysBackTheSameMatchTickByTick` and `TestReplay_PlaysBackATeamMatchTickByTick` compare the whole state of every fighter after every tick, and `TestEquivalence_ReplayWasmRepliesAsNative` plays a replay natively and through `core.wasm` with identical frames.

## Playing

- **Replays** sits after the last mode and before Options, where Ikemen GO's main menu puts its optional entries (its default motif leaves the item commented out, `defaultMotif.ini:453`). It lists the replays newest first by name, then Back; Escape goes back.
- Choosing one skips the VS screen and plays the match screen with its lifebar. The CPU is not run and the players' inputs are ignored; Escape (Pause) stops it. At the end, or on stop, the replays menu shows again.
- A replay naming a character or stage the roster lacks still plays when the file exists in the game folder (a quick versus can name any `.def`). One naming a mode, character or stage that is no longer installed shows an error message naming it; confirming goes back to the replays menu.
- A file that does not parse (not JSON, another `formatVersion`, a bad `inputs` line, no stage, a team of the wrong size) is left out of the menu with a notice (stderr natively; the web shows none), like a broken mode file. The version goes up when the fight's rules change (the engine's, and the game's: version 6 is the camera's zoom, which widens the view the fighters stay in on a stage that zooms out, and the stage's start positions for the fighters; version 8 is the engine's v2.90.0, where a character of another localcoord fights at its size and the camera moves before the fighters are kept inside the screen; version 12 is the engine's v2.97.0, with the attacker's corner push, the size boxes `Width` and `Height` change, and the end of a round; version 12 also holds engine v2.99.0 and the stock fightfx numbers, so an Explod of an F animation the stock file lacks is not made, and the palette number the fighters read; version 18 is the engine's v2.108.0, where the clock counts ticks after a KO, a button in the win poses goes to the round's fade out, and the setup holds the home side; version 19 the engine's v2.109.0, where helpers are hit and held as players are; version 20 the engine's v2.111.0, which plays by the rules of Ikemen GO v1.0.0; version 21 the engine's v2.112.0, where effects are held and tied otherwise, and a stage's music takes one random number; version 22 the engine's v2.113.0, with the rest of Ikemen GO v1.0.0's rules and a camera that follows helpers; version 23 the engine's v2.114.0, where `GameMakeAnim` makes explods that `NumExplod` counts, helpers have ids of their own, `GameTime` and the variables a character keeps go on from round to round, and the keys do nothing once the time is over; with it a team starts with the power it was given and `-maxpowermode` keeps the power full; version 24 the engine's v2.115.0, where the names in a character dialogue are typed and its tags act on the fighters, which moves the start of the fight), because an older file would play another match.

## Known limits

- The seed is the setup's `Seed`: the game takes Ikemen GO's `sys.randseed` from the clock once, when it starts (`Flow.SeedRandom`), and each match goes on from where the last one left it. A replay is played from its own seed and does not move the next match's. A replay saved before matches were seeded holds the seed 0 it was played with and still plays.
- A replay depends on the installed content being the same files: a changed character plays differently.
