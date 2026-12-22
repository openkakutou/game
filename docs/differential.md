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
| `cam` | camera `x`, `y` (the match's camera: it follows the fighters, `y` down positive), zoom `z` (always 1) | `cameraPosX`, `cameraPosY`, `cameraZoom` |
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

Needs `gh` (logged in), Docker, Go, `unzip` and `sha256sum`. From `native/`:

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

  `TestStageCamera_FollowYIsIkemenGOsCameraHeightOnEveryRecordedFrame` shows
  the camera reproduces all 1015 recorded frames given the heights Ikemen GO
  followed. kfm_zss-mirror stops at tick 208, where Ikemen GO holds the round
  for the character's dialogue (engine item 097).
- The camera's `heightScale` (screen rows per view row, which decides when
  its eased height lands on its target, `camera.go:491`) is 3: the 720 rows of
  the 1280x720 window Ikemen GO renders in (`docs/fidelity-videos.md`) over its
  240-row base, and the only value tried that reproduces the recording (0.5,
  1, 1.5, 2 and 4 leave 28 to 72 frames off). A game has no window to read it
  from.
- A stage that writes `tensionlow` (14 of the 58 stage files of the
  `ikemen-quick-versus` collection), or a negative `verticalfollow`, makes Ikemen
  GO follow the height another way (`stage.go:1442-1445`, `camera.go:166-170`,
  508-543): the game still uses `verticalfollow`, 0 when it is negative (item
  129).
- Not read by the game's camera: `yscrollspeed` and `lowestcap`, and, not read
  by the stage library, `tensionlow`, `tensionhigh`, `zboundtop`, `zboundbot`,
  `autozoom`, and a BG element's `yscaledelta`, `window` and `windowdelta`. A
  stage's `scaledelta` x is not applied with the camera's x.
- An explod's own `space` parameter wins over its postype for whether the
  camera's height moves it (`char.go:1996-2003`); the engine does not report
  it, so the game decides by the postype alone.
- During the KO slow motion the game's camera acts on every displayed frame,
  as Ikemen GO's does (`system.go:2950`), but on the fighters where they stand,
  where Ikemen GO interpolates them between two ticks (`char.go:13004-13016`).
  The differential plays no slow motion.
