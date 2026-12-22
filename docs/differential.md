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
| `cam` | camera `x`, `y`, zoom `z` | `cameraPosX`, `cameraPosY`, `cameraZoom` |
| `tr` | round time left, in ticks | `timeRemaining` |
| `cb` | each side's combo hits | `comboCount` |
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
- The recorded traces (nightly `35d1f0d`) match for their first 234 ticks
  (kfm-mirror) and 207 ticks (kfm_zss-mirror), the intro and the call hold
  included: the round clock steps before the fighters and holds the intro for
  the lifebar's `round.time`, then `callfight.time` (engine item 092, done).
  They diverge first at tick 235 (kfm-mirror, the second fighter's state:
  Ikemen GO 130, the game 20) and tick 208 (kfm_zss-mirror, the round state:
  Ikemen GO 1, the game 2); the causes are not diagnosed yet, the engine's item 093 lists the known
  one-on-one mismatches after the intro. The camera's height (106) and the
  combo count (107) also differ; the camera's `x` and zoom matched on every
  frame of the first traces (not re-checked since).
