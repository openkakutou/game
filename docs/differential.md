# Full-match comparison with Ikemen GO

Backlog item 051, roadmap decision `038` (Ikemen GO is the reference). The
game and an Ikemen GO nightly play the same scripted match from the same
seed; `native/internal/differential` compares their state frame by frame and
reports the first frame where they differ. It extends the engine's
comparison (engine `docs/differential.md`): the fighters' state is the
engine's trace format, and the game adds what it owns around the fight.

```
inputs.txt + seed ──► ikemen-trace replay (engine) ──► .replay ──► Ikemen GO + okgame.lua (Docker) ──► stdout
                                                                                                        │ game-trace extract
native/testdata/differential/<match>/ikemen.jsonl  ◄────────────────────────────────────────────────────┘
        │ committed
        ▼                                     inputs.txt ──► game.Match (differential.RunGame)
  differential.Compare  ◄────────────────────────────────────────────┘
        │
        └─► report line, and a failure when the figures move away from baseline.json
```

The diagram shows the two sides: Ikemen GO is run once, locally, to record a
trace that is committed; CI (`native/scripts/test.sh`, `go test ./...`)
only plays the game's side and compares.

## What is compared, every frame

| key | value | Ikemen GO source |
|---|---|---|
| `t`, `rs`, `p` | tick, round state, both fighters (state, animation and element, position, velocity, life, power, control, move and state type, contact flags) | engine's `okdiff.lua` fields |
| `cam` | camera `x`, `y` (the match's camera: it follows the fighters, `y` down positive), zoom `z` | `cameraPosX`, `cameraPosY`, `cameraZoom` |
| `tr` | round time left, in ticks | `timeRemaining` |
| `cb` | each side's combo count: the unguarded hits its team landed, until none of its opponents is hit | `comboCount` |
| `rw` | each side's rounds won | `roundsWon` |

Floats are equal within 0.001 (Ikemen GO stores float32). The fighters'
fields are compared first, then the game's, in the order of the table.

Two figures come out, as in the engine: `identicalFrames` (frames identical
before the first divergence, the headline) and `matchingFrames` (frames
identical anywhere in the match). `TestDifferential_RecordedMatches` fails
when either moves away from `baseline.json`, up as well as down.

## A match folder

`native/testdata/differential/<name>/` holds `match.json` and `inputs.txt`
(the engine's format, the same files as the engine's matches of the same
name), `ikemen.jsonl`, `ikemen.commit` and `baseline.json`. The characters,
the stage and the common state files are read from `native/testdata/reference`
(`chars/`, `stages/`, `common/`), each listed with its SHA-256 in
`PROVENANCE.md`, which a test checks. A `match.json` without `callTime` means
60, as in the engine's own matches; the game's setup reads a call time of 0 as
no hold, so the differential run applies the 60 itself.

## Recording

Needs `gh` (logged in), Docker, Go, `unzip` and `sha256sum`. The nightly is
set to a 4:3 fight aspect (`FightAspectWidth`, `FightAspectHeight` of its
`save/config.ini`), as the game views every stage at 320x240: Ikemen GO's
default widens its view to the stage's own aspect (426 x 240 on a 16:9 stage),
and the camera's numbers follow it. The stages written for the matches
(`testdata/reference/stages`, camera keys of real stages over the test art)
are copied into the nightly. From `native/`:

```
differential/record/record.sh -w /tmp/ikemen-work testdata/differential/kfm-mirror testdata/differential/kfm_zss-mirror
go run ./cmd/game-trace compare -update-baseline testdata/differential/kfm-mirror testdata/differential/kfm_zss-mirror
```

`record.sh` downloads the nightly and checks its SHA-256, copies the
reference characters and common states into it, installs
`differential/record/okgame.lua` as a module, checks the match against the
nightly's stage and `fight.def` (the engine's `ikemen-trace setup`) and that
the nightly's stage `.def` is the committed one, then runs Ikemen GO under
Xvfb and extracts its `IKEMEN_DUMP:` lines. `game-trace compare` without
`-update-baseline` only prints the report lines; it refuses to lower a
baseline unless `-allow-lower` is given.

## Video

`differential/video/video.sh` turns a match folder into a side-by-side video
of Ikemen GO and the game, frame by frame: see `docs/fidelity-videos.md`.

## Known limits

- The game plays a one-round match, as Ikemen GO's `-rounds 1`: a drawn
  round (double KO, time over at equal life) is followed by another until a
  side wins.

- One script frame is one simulation tick: the KO slow motion, which the
  game's frame loop applies, is not played.
- The lifebar is compared through its values (life, power, timer, combos,
  rounds won), not the state of what it draws (bar animations, round
  indicators): the screenshots (item 105) are where that shows.
- Not compared yet: the stage elements (position, animation element, BGCtrl;
  Ikemen GO does not expose their visibility), sounds, helpers, projectiles
  and explods, and screenshots (backlog items 105 and 108).
- The recorded traces (nightly `35d1f0d`) match for their first 423 ticks
  (kfm-mirror) and 207 ticks (kfm_zss-mirror); the engine alone matches all of
  kfm-mirror's 1015 frames. In kfm-mirror the game diverges first at tick 424
  on the camera's height (item 106), and 998 of its 1015 frames match (the
  combo count matches on every frame: it counts each hit as one, where Ikemen
  GO adds the HitDef's `numhits`, which this recording never sets: engine item
  096). The camera's height is Ikemen GO's on every frame but the 17 of ticks
  424 to 440, where the error of three pushed ticks fades: the fighters are
  pushed apart (P1's x moves at 423 to 425), and Ikemen GO at ticks 424 to 426 follows the
  jumping fighter's height of the tick before, a pushed fighter's interpolated
  position being its old one (`char.go:13004-13010`, `14673`). The engine does
  not report which fighters were pushed, so the game's camera follows the
  height of the tick itself:

  | tick | P2 height | camera y, Ikemen GO | camera y, game |
  |---|---|---|---|
  | 423 | -16.36 | -1.6607 | -1.6607 |
  | 424 | -23.88 | -2.2825 | -2.8628 |

  `TestStageCamera_StepGivesIkemenGOsCameraHeightOnEveryRecordedFrame` shows
  the camera reproduces all 1015 recorded frames given the heights Ikemen GO
  followed. kfm_zss-mirror stops at tick 208, where Ikemen GO holds the round
  for the character's dialogue (engine item 097).
- The camera's `heightScale` (screen rows per view row, which decides when
  its eased height lands on its target, `camera.go:491`) is 3: the 720 rows of
  the 1280x720 window Ikemen GO renders in (`docs/fidelity-videos.md`) over its
  240-row base, and the only value tried that reproduces the recording (0.5,
  1, 1.5, 2 and 4 leave 28 to 72 frames off). A game has no window to read it
  from.
- The camera zooms as Ikemen GO's does (backlog item 129): `x`, height and zoom
  come out of one step (`StageCamera.Step`, Ikemen GO `camera.go:340-625`),
  and the screen edges the fighters meet follow the zoom. Three matches of
  the same script (the fighters walk apart to the screen's edges, come
  together, jump apart and together, one walks away alone) record it on stages
  written for them: `zoomout-mirror` (`zoomout` .8), `tensionlow-mirror`
  (`zoomout` .8, `tensionlow` 20, `tensionhigh` 90, the keys of
  Dengeki_Subway) and `zoomin-mirror` (`zoomin` .8, `zoomout` .5, tension
  keys of Training, localcoord 1280x720). The camera's `x`, `y` and zoom are
  Ikemen GO's on every frame but those where the fighters are in contact
  (below): 126, 87 and 87 of 1424 (largest gaps 4.7 on `y` at the first
  frames of a jump, 1.2 on `x`, 0.00001 on the zoom).
- The fighters start where the stage says (backlog item 130): `pNstartx` and
  `pNstarty` times the stage's scale to the fighters' space (`char.go:7743-7758`),
  `pNfacing`, for every slot of a team (a Turns member at its side's first), in
  each round, each training reset and each team match. Nothing is forced:
  `starts-mirror` records Ikemen GO on a stage written for it (players at -120
  and 40, `startx` 20, `startzoom` .9 held 30 ticks by `zoomindelay`, then
  zooming in at `zoominspeed` .5, `tension` 0) and the game is identical to tick
  729 (the jump in contact, as in `zoomout-mirror`), 1385 of 1424 frames matching.
  Run with their own `.def` unmodified, the real stages give: Dengeki_Subway and
  Training 1284 identical frames of 1424 (tick 1285), Otherworldly Forest 722
  (tick 723, a jump in contact; 283 before `tension = 0` was followed), Crimson
  Chapel 730 (tick 731, the same lag; a gap of 0.0008 of zoom on ticks 690-697).
- Ikemen GO leaves `pNfacing` of players 1 and 2 at 0 when the stage omits it
  (`stage.go:1083, 1351-1356`): recorded on a test stage, such a fighter is taken
  for facing right (an `R` walks it "forward") but never moves along x and never
  turns. The engine has no facing 0, so the game gives such a fighter its side's
  usual facing. All 58 stages of the collection write both `p1facing` and
  `p2facing`.
- Not read by the game's camera: `zoomanchor` (the zoom keeping the bottom of
  the screen fixed moves the ground line, `camera.go:276-284`), what `autozoom`
  also changes in `Camera.Reset` (the zoom range from the bounds, the extra
  `boundhigh`, `camera.go:158-191`; the zoom speeds, delay and `zoomout` it
  implies are applied), `ztension` and the 3D keys (`zboundtop`, `zboundbot`,
  `fov`...), `cuthigh` and `cutlow` (no stage of the collection is taller than
  the 4:3 view, so nothing is cropped). A BG element's `yscaledelta`, `window`
  and `windowdelta` are not read, and a stage's `scaledelta` x is not applied
  with the camera's x.
- What the engine does not give for the starts: a facing 0; the `StageVar`
  triggers of `playerinfo.pNstartx` and the like (they read 0,
  `evaluator/triggers.go:383-388`); a Turns member is placed by the game, as the
  team runner takes a start per member.
- A fighter pressed against the other one (the two walk into each other, or
  one jumps in contact) is "pushed": Ikemen GO's camera follows its position of
  the tick before (`char.go:13004-13010`), the engine does not report which
  fighters were pushed. The camera's difference in
  `tensionlow-mirror` and `zoomin-mirror` (ticks 1285 to 1371, Ikemen GO's `x`
  is the game's of the tick before) and, with a jump in contact, of
  `zoomout-mirror` (from tick 730) are that same lag: attributed by their
  shape and by the fighters' contact on those ticks, not proven frame by frame.
  On Crimson Chapel (not committed), Ikemen GO's camera zooms in a little
  faster than the game's for the eight ticks 690-697, with the fighters
  pressed together on a stage whose tension is wide (0.0008 of zoom): not
  explained.
- The 3D bodies of the fighters (`model` frames) are not zoomed.
- An explod's own `space` parameter wins over its postype for whether the
  camera's height moves it (`char.go:1996-2003`); the engine does not report
  it, so the game decides by the postype alone.
- During the KO slow motion the game's camera acts on every displayed frame,
  as Ikemen GO's does (`system.go:2950`), but on the fighters where they stand,
  where Ikemen GO interpolates them between two ticks (`char.go:13004-13016`).
  The differential plays no slow motion.
