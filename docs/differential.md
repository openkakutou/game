# Full-match comparison with Ikemen GO

Backlog item 051, roadmap decision `038` (Ikemen GO is the reference). The
game and Ikemen GO v1.0.0 (the reference, roadmap decision `056`) play the same scripted match from the same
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
| `sc` | each side's points of the round, compared when the recording has them (since `kakou-score`) | `score` |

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

## Kakou's matches

Kakou is the project's own character ([`character-kakou`](https://github.com/openkakutou/character-kakou)), made to
play what the other matches do not. Each match shows one thing:

| match | what it shows |
|---|---|
| `kakou-normals`, `kakou-crouching`, `kakou-air` | the eighteen normal moves, from the fast to the slow |
| `kakou-chain` | light blows repeated in the corner: the chain must end |
| `kakou-specials`, `kakou-blue` | ball, counter and super, by player 1 then by player 2 |
| `kakou-zoom` | the super in the middle of the stage, then at its edge: `Zoom` leaves the recorded camera alone |
| `kakou-sounds` | the moves whose sounds have a side, a speed, repeats, a priority or an end of their own; its sound is recorded too (see Sound) |
| `kakou-score` | the moves that give points of their own (taunt, counter, drone, super, throw), with the bonuses of `score.zss` |
| `kakou-draws` | three rounds drawn on time: nobody wins the first, each side the next two, and the match ends at 2 to 2 |
| `kakou-text` | the texts Kakou writes on the screen (taunt, drone), on each side. The recording holds no text: its pictures do |
| `kakou-bars` | the bars Kakou hides (down and start): its own, the clock, then all, from each side; a pause gives them back. The recording holds no bar: its pictures do |
| `kakou-levels` | a level of power reached, then a full bar: the lifebar sounds each. Heard, not seen in the recording |
| `kakou-levels-hidden` | a level reached while the other fighter hides all the bars: no sound |
| `kakou-throws` | the throw, forward and backward |
| `kakou-gadgets`, `kakou-gadgets2` | the drone (a helper and its projectiles, `ModifyProjectile`), the shield, the diving kick; a throw through the shield |
| `kakou-kfm` | against Kung Fu Man, whose space is four times smaller: throws both ways, a counter, a guarded super |

## Brakk's matches

Brakk is the second one ([`character-brakk`](https://github.com/openkakutou/character-brakk)), a colossus who grabs. He
meets Kung Fu Man, and Kakou in `brakk-rage`:

| match | what it shows |
|---|---|
| `brakk-throws` | the throw, forward and backward, the piledriver and the super: throws of several steps, the enemy bound to him, a `Gravity` given to one whose space is another |
| `brakk-hugs` | the bear hug, broken by the buttons of the other player; the enemy comes out dizzy (`dizzy.zss`) and recovers sooner by pressing keys; a second hug too soon after leaves it steady |
| `brakk-guard` | the strong headbutt on a guard: it breaks (`guardbreak.zss`) |
| `brakk-rage` | the roar: red life healed, blows stronger and life better kept (`AttackMulSet`, `DefenceMulSet`); the charge goes through a strong punch; the taunt |
| `brakk-normals` | the normal moves, the stomp |

## Kagé's matches

Kagé is the third one ([`character-kage`](https://github.com/openkakutou/character-kage)), a lynx ninja whose shadows act
for him. He meets Kung Fu Man:

| match | what it shows |
|---|---|
| `kage-teleport` | behind the enemy, far from it, above it: a fighter unseen, not pushed, not held by the screen |
| `kage-shadows` | one to three shadows, one of them called by another; they strike after him, count together (maps of the parent, the root and the team), and give him their victim (`TargetAdd` through `redirectid`); they go when he is hit |
| `kage-walls` | jumps off the edges of the screen, the diving claws, the pounce that lands on the enemy |
| `kage-flurry` | five claws, the counter they add to (`HitAdd`), one followed by the super |
| `kage-decoy` | the decoy takes a blow in his place, shown struck (`RemapSprite`); the throw; the super, then a guarded one |
| `kage-normals` | the normal moves |
| `kage-faces` | the portraits of the bars: his own shows him struck (`RemapSprite` with a `preset`), that of his enemy goes during the super (`redirectid`, a sprite it does not have) and comes back. With `probe-colours`, the only match whose pictures have portraits (`faces.txt`) |

## The probe's matches

The `probe-*` folders check what triggers read, tick for tick. Each of our characters has a second definition,
`NAME-probe.def`, which adds `probe.cns` to it: every tick this file writes a group of triggers, of the fighter then of its
nearest enemy, in the score, which a recorded match compares. A trigger that reads something else than in Ikemen GO shows
at once, a turn made a tick late as well.

```mermaid
flowchart LR
  T["triggers of the fighter<br/>and of its enemy"] -->|probe.cns, ScoreAdd| S[score]
  S --> I["ikemen.jsonl<br/>(Ikemen GO v1.0.0)"]
  S --> G[the game's trace]
  I --> C{the same<br/>each tick?}
  G --> C
```

Read there: `AirJumpCount`, `AnimLength`, `AttackMul`, `InCustomAnim`, `LeftEdge`, `NumText`, `Physics`, `PrevAnim`,
`PrevMoveType`, `PrevStateType`, `RightEdge`. The key presses are those of the match each is named after, whose pictures
are kept there; `probe-airjump` is a match of its own, where Kung Fu Man jumps in the air. The three `probe.cns` are the
same file: a character's files stay in its folder. To check another trigger, add a group to it and record these matches
again.

The `probe-match-*` folders do the same with `probe-match.cns` (`NAME-probe-match.def`) for `DecisiveRound`, `Defence`,
`DefenceMul`, `FightTime`, `IsAsserted`, `LayerNo`, `SprPriority`, `StageBackEdgeDist`, `StageFrontEdgeDist`, `StageTime`,
`TimeElapsed` and `TimeTotal`. This file also asserts three flags by turns, which it reads before and after.
`probe-match-throws` has no time limit; it stops a fighter at the edge of the screen, whose last bits its distances read: the
camera has to count in float32 as Ikemen GO's (decision 215).

The `probe-hit.cns` file (`NAME-probe-hit.def`) reads `AnimElemVar`, `HitByAttr` and `MoveHitVar`, and on the tick after a
contact what lasts that tick only. `probe-hit-decoy` plays it with the keys of `kage-decoy`, where a `HitOverride` catches
a blow; the whole fights below play it to the end.

The `probe-explod.cns` file (`NAME-probe-explod.def`) makes, changes and removes three explods every 36 ticks and reads
`ExplodVar` in the same ticks, one variable a tick; `probe-clsn.cns` (`NAME-probe-clsn.def`) reads `ClsnOverlap` every
tick. `probe-explods` and `probe-clsn` play them with the first 1,307 ticks of the keys of `fight-kakou-kage`, whose pictures are kept there. The dust
Ikemen GO draws from its own files is left out of what they read: these tests have not those files, so not how long it
lasts.

The `probe-redirect.cns` file (`NAME-probe-redirect.def`) reads what is behind a redirection: the arguments of a trigger,
`Cond`, `Random` and `RandomRange`, a variable written in the enemy, in a helper and from a helper in its player, and the
`RunOrder` of a helper just made. Its random numbers show any draw the game makes more or less than Ikemen GO:
`probe-redirect` (the first 700 ticks of the same keys) found that a helper lying down draws one when its player presses a
key.

The `probe-act.cns` and `probe-act.zss` files (`NAME-probe-act.def`) do the reverse: a fighter changes another, or its own
player when it is a helper, and reads what it changed later in the same turn, where Ikemen GO has already done it. Fifteen
scenarios take turns, each on a tick of its own and undone at once; the score says which one (`30003` is scenario 3, which
read 3), and the files say what each does. `probe-act` plays them with the keys of `probe-redirect`. Kagé has an
`ikemenversion` there, as the version of the fighter that heals another decides whether the defence of the other counts.
Player 2 dies on tick 631, for the scenario of the time where no damage is taken: `p2life`, which is Kagé's own, tells
`record.sh` that the slow motion makes fewer ticks than the script has lines.

The `probe-named.cns` file (`NAME-probe-named.def`) checks that a controller acts on the fighter its `redirectid` names,
not on the one that runs it. `probe-named` plays its 82 scenarios without any key pressed. Kakou runs each one on Kagé, who
has not acted yet in the tick, then Kagé on Kakou, who has: what another changes must not be wiped by the fighter's own turn,
nor come too late when that turn is over. Kagé has there half his `localcoord`, so that a length is converted from one space
to the other, and an `ikemenversion`, as some defaults follow the version of the one that runs the controller. The score says
which scenario it is and what was read, as in `probe-act`; both fighters put themselves back at the end of each. The first
scenarios name nobody (99999, -1, a helper gone earlier in the tick): nothing changes, and the next random number tells that
nothing was drawn. Three others give a `redirectid` to a controller which has none in v1.0.0 (`EnvShake`, `Zoom`,
`ModifyStageVar`): it acts all the same, and `record.sh` shows a warning for each. What the recording does not hold
(sounds, drawing) is in `probe-named-seen`.

`probe-named-seen` (`probe-named-seen.cns`) is the same meeting for the ear and the eye: each fighter plays a sound in a channel
of the other, moves it to the other side, slows it and stops it, while a stop that names nobody or its own channel leaves it
alone (`sounds.txt`, `ikemen-sound.txt`); then each gives the other a trail, a turn, a transparency, an offset, a colour, dust, a
text and a shadow, with a value of its own (`pictures/`).

The `probe-hits.cns`, `probe-boxes.cns`, `probe-ground.cns`, `probe-edges.cns`, `probe-commands.cns`, `probe-shifts.cns` and
`probe-clock.cns` files (`NAME-probe-*.def`) play the controllers that change a blow, a box, the ground, the keys and the clock
(`ModifyHitDef`, `ModifyReversalDef`, `TransformClsn`, `OverrideClsn`, `GroundLevelOffset`, `AssertCommand`, `ShiftInput`,
`RoundTimeAdd`, `RoundTimeSet`), written from the source of v1.0.0 and not from the game. Each scenario has two turns of 20
ticks, Kakou running it on itself and on Kagé in the first, Kagé in the second, so that both orders of the tick are played;
`Var(54)` is 1 for the runner, `Var(55)` is the tick of the turn and `Var(57)` the scenario. Its comment says what it proves.
What is read goes in the score as in `probe-named` (`N * 100000 + what is read`), or is a field the trace already holds (the
life, the state, the position). A blow is armed on an animation whose first element has no hit box, so that a change made
after it was armed lands before it touches; both fighters are put back on the last tick. `probe-hits` changes the damage, the
pause time, the velocities, the sounds, the spark, the attr and the flags of a `HitDef` and of a `ReversalDef`, on itself, through
`redirectid` and in a hit pause; `probe-boxes` scales, turns, takes away, moves and adds boxes (hit, hurt and size) and reads them
with `ClsnOverlap`, `ClsnVar` and `P2BodyDist`; `probe-ground` moves the floor under a jump's landing; `probe-commands` asserts a
command for 1, several and 0 ticks on itself and on the other, and in a hit pause; `probe-shifts` exchanges, crosses and removes keys
(`inputs.txt` holds them; the commands are in `probe-keys.cmd`, added to the commands of the fighter); `probe-clock` adds to and
sets the round's clock, and ends a round by setting it to 0 (Kagé having less life), then a second round. `probe-edges` holds the
cases where the source and a reading of it do not agree: a change of one tick in the boxes that the box tests keep, a `HitDef`
changed in the tick it is armed, the values that the `HitDef` fills in and a change does not, a touched `hitonce` blow, and
`ProjClsnOverlap` on a fighter whose boxes were changed. All seven play as Ikemen GO v1.0.0 does on every frame.

The `probe-borrow.cns` file (`NAME-probe-borrow.def`) shows the animation or the sprites of the other fighter
(`ChangeAnim` with `animplayerno`, `spriteplayerno`, `readplayerid`): one, the other, both, by the id, then while the other or
the one that borrows changes its palette, with an `elem` read before the `value`, a player that is not there, and two helpers,
without and with `ownpal`. Player 1 acts from tick 160, player 2 from tick 460, 30 ticks each time, and what is read goes in the
life of the one that acts. Two matches play it, for the colours depend on the number of palettes of the two characters
(decision 214): `probe-borrow` has Kakou (26) and Kagé (10), `probe-borrow-even` Brakk and Kagé (10 each). Both read the same
as Ikemen GO v1.0.0 on every frame; the two colours that differ in the pictures of the first are in backlog item 215.

A third match, `probe-borrow-sizes`, puts Kagé in a 640-wide space against Kakou in a 1280-wide one
(`NAME-probe-borrow-wide.def`), with frames that have offsets (`probe-borrow-wide.air`). A borrowed sprite keeps the size of
its owner, but only by the ratio of its `localcoord`: `size.xscale` and `size.yscale` stay the fighter's. The offset of a
frame follows the owner of the animation, and is not the same for the body and for its shadow.
It reads the same as Ikemen GO v1.0.0 on every frame, and its pictures are the same but for the colours of item 215.

The `probe-max.cns` file (`NAME-probe-max.def`) changes the largest life and the largest power during a round (`ModifyPlayer`
with `lifemax` and `powermax`), on itself and on the other, larger then smaller than what the fighter has, and asks for more than
it may have after each change. The score holds `LifeMax * 10000 + PowerMax` at all times. Player 1 wins the first round at the
end of the time, and a second round shows that the changes stay.
Its last tick is the one Ikemen GO plays once the match is over, as in `kfm-ko`.

The `probe-lying.cns` file (`NAME-probe-lying.def`) throws a projectile, then lies down with an attack still armed. The
projectile does not hit while its thrower lies, and the armed attack loses the kind of its stance on the tick of the touch.
Kakou throws three times: the projectile hits once he stands again, goes through, then goes through before he hits with the
attack he kept. The score holds what `HitDefAttr` reads and the number of projectiles.

The `probe-unarmed.cns` file (`NAME-probe-unarmed.def`) does it with no attack armed at all. In the source that touch gives the
thrower an attack of its stance alone; the recording shows that it hits nobody, and that the other is pushed as before.

The `probe-helper-empty.cns` file (`NAME-probe-helper-empty.def`) makes a helper in a state that does not exist, which is made,
counted and stays there until a `ChangeState` sends it elsewhere, then one in state -5, which starts in state 0. The score holds
the number of helpers and their states.

The `probe-borrow-stop.cns` file (`NAME-probe-borrow-stop.def`) changes what a fighter borrows while a hit holds it: Kakou
hits four times and, in the pause that holds both of them, changes the animation or the sprites it shows (the other's, or
back to its own). The picture stays at its size until the pause ends, while the place of its frame already follows the new
animation. It has the animations and the space of `probe-borrow-wide` (Kagé 640 wide, Kakou 1280 wide). The score holds
`HitPauseTime * 100 + AnimPlayerNo * 10 + SpritePlayerNo` at all times.

The `probe-given.cns` file (`NAME-probe-given.def`) shows whose state a hit gives (`p2stateno` with `p2getp1state`): Kakou
hits eight times, giving a state that he does not have, one of the fighter hit, or one of his own, with `p2getp1state` written
or not. A state that nobody has is entered empty, and it keeps the fighter until the next hit. The score of each holds the tick
of the state. Kagé is in a 640-wide space and Kakou in a 1280-wide one.

The `probe-target.cns` file (`NAME-probe-target.def`) shows whose states a `TargetState` gives: Kakou, sent into a state of Kagé,
hits back and sends Kagé away, first from Kagé's state (Kagé's own 9411), then from Kakou's `-2` (Kakou's). That `-2` is the
second of the character, after the one of `kakou.cns`: a character of Ikemen GO keeps both. Their `-3` is in `probe-target.zss`, then
in `probe-target.cns`: the power at tick 180 (507) tells that both run, in this order,
and so does the one at tick 741, after a `ChangeState` that continues. Then Kagé, whose common states leave 150 and
5120 out (`probe-target-common.cns`), guards a hit, then lies down: each missing state is entered empty. It lies down again in the
states of Kakou, and gets up in his 5120; falls in them, and lands in his 52; last, with 2 of life, it guards a trip that kills it, and takes the fall of a trip (5070).

The `probe-colours.cns` file (`kage-probe-colours.def`) shows the colours a fighter starts in: with an SFF v2, those of its own
sheet whatever palette was chosen, until a `RemapPal`. The common state 5900 usually has one; that of this file does not. Kagé,
in palette 2, is orange (palette 1), then blue from tick 100 (`RemapPal` to `PalNo`), then orange again from tick 150 (remaps
cleared), and so is the portrait. Only the pictures tell.

The `probe-side.cns` file (`NAME-probe-side.def`) changes the side of a fighter during the match and reads who it sees
then: eleven scenarios take turns, each from a tick of its own and each putting the sides, the places, the life, the
power, the state and the facing back at its end. Kakou acts on Kagé, who walks, jumps over Kakou and walks on: Kakou makes
Kagé neutral (1), makes itself neutral (2), both (3), sends Kagé to its own side (4); a punch of Kakou close to a neutral
Kagé (5), to a Kagé on its side (6) and guarding (7); a ball of Kakou meeting a neutral Kagé (8); Kagé walking into Kakou
when it is neutral (9), when both are (10), and on its side (11). Each reads `NumEnemy`, `Enemy`, `EnemyNear`, `P2`,
`P2Dist X`, `P2BodyDist X`, `TeamSide`, `Facing`, the contacts of its blows and `NumProj`, and in the first three the helper
of each reads the same with its own eyes. A neutral fighter has no score and the power cannot change once a round is ending,
so what is read goes in the life of the one that reads (its largest life is raised): `(1500 + A) * 3000 + 1500 + B` for the
two values A and B read on the tick, written in the header of the file. In v1.0.0 a round ends ten ticks after a side
has only neutral fighters, so no neutral window lasts more than eight ticks; the recording has 534 ticks for 620 lines of the script, which `p2life`
tells `record.sh`.

The `probe-stage.cns` file (`NAME-probe-stage.def`) reads every key of `StageVar`, then `StageConst` and `StageTime`, on
`stages/reads.def`, which gives each key a value of its own. `probe-stage` plays two short rounds with a pause in the
first: the stage's clock and its moving background stand still in the pause and go on in the second round (`resetbg = 0`).
Its last tick is the one Ikemen GO plays once the match is over, as in `kfm-ko`.

The `probe-background.cns` file changes the moving background of `stages/changes.def` with `ModifyStageBG` and
`ModifyBGCtrl`, and reads it with `StageBGVar`; `probe-stage-changes.cns` changes the settings of the stage with
`ModifyStageVar` (the arena, the camera, the shadow, the reflection, the ground, the places the fighters start from) while
they walk and jump, and reads them with `StageVar`; the second round closes the arena on itself, gives it a perspective
and puts its ground at 0. Both go on into the next round, which keeps what was changed. The
colour of the reflection is not in the match: ours is not that of v1.0.0, on purpose (decision 206).

The `probe-triggers.cns` file (`NAME-probe-triggers.def`) reads the last triggers of v1.0.0 the engine learnt: the settings of a
blow (`HitDefVar`), of a projectile (`ProjVar`) and of a helper (`HelperVar`), the boxes and the sprite shown (`ClsnVar`,
`SpriteVar`, `DrawPal`), and what the game holds around the fight (`SoundVar`, `EnvShakeVar`, `ZoomVar`, `GameVar`, `IntroState`).
Every 240 ticks it throws a projectile, makes a helper, shakes and zooms the screen, plays a sound and remaps its palette.
`probe-triggers` plays it with the keys of `probe-explods`; it found that a helper blocks with the keys of its player. `IsHost`
and `FightScreenState` are not in it: a recording is a replay, which has a host in v1.0.0, and the comparison has no lifebar.

## Whole fights

The matches above are short and show one thing each, as a unit test does: a red one says what is wrong. The `fight-*`
folders are the end-to-end tests: two of our characters, full life, two rounds to win, to the last KO. What only comes with
time is there: the life going down, the KO and its slow motion, the pose, the next round, the power kept.

| match | who |
|---|---|
| `fight-kakou-kage` | Kakou, Kagé |
| `fight-kage-brakk` | Kagé, Brakk |
| `fight-brakk-kakou` | Brakk, Kakou |

Their `inputs.txt` is written by the game itself: two players choose their moves by turns, by their distance.

```
go run ./cmd/game-trace fight -match testdata/differential/fight-kakou-kage -seed 3
```

The seed is on the first line of the script. When nobody wins, the command says so and leaves the folder as it was.

The fight is then recorded like the others (`record.sh` refuses a recording that stops before the last round is won) and its `inputs.txt` does not change again. A few of them are enough: a new
subject gets one short match, and a new whole fight only with a new character.

## Their versions

The version of each is fixed: `testdata/reference/chars/NAME` and `own_characters` in `differential/record/drawing.sh`.
With a new version, the matches that play what changed are recorded again, the others only compared. The sprite file is replaced by one that keeps the sizes, axes and palette numbers of its sprites and not their pixels; the recorder
and the videos download the real one from the release.

## Recording

Needs `gh` (logged in), `curl`, Docker, Go, `unzip` and `sha256sum`. Ikemen GO is
set to a 4:3 fight aspect (`FightAspectWidth`, `FightAspectHeight` of its
`save/config.ini`), as the game views every stage at 320x240: Ikemen GO's
default widens its view to the stage's own aspect (426 x 240 on a 16:9 stage),
and the camera's numbers follow it. The stages written for the matches
(`testdata/reference/stages`, camera keys of real stages over the test art)
are copied into it. From `native/`:

```
differential/record/record.sh -w /tmp/ikemen-work testdata/differential/kfm-mirror testdata/differential/kfm_zss-mirror
go run ./cmd/game-trace compare -update-baseline testdata/differential/kfm-mirror testdata/differential/kfm_zss-mirror
```

`record.sh` downloads v1.0.0 (`-r` names another release, `nightly` among them) and checks its SHA-256, copies the
reference characters and common states into it, installs
`differential/record/okgame.lua` as a module, checks the match against the
release's stage and `fight.def` (the engine's `ikemen-trace setup`) and that
its stage `.def` is the committed one, then runs Ikemen GO under
Xvfb and extracts its `IKEMEN_DUMP:` lines. v1.0.0 has no `-debugdump`: the
module prints the lines itself. Nothing is drawn (`nodraw.c`), and a run that
skips a frame is played again, as in the engine's recorder. `game-trace compare` without
`-update-baseline` only prints the report lines; it refuses to lower a
baseline unless `-allow-lower` is given.

## Sound

`sounds.txt` of each `kakou-*`, `brakk-*` and `kage-*` folder is the list of what the game plays, kept once the match sounds as in Ikemen GO:

```
221 play sound 1: own 195,0 player 1 owner 0 channel -1 left 1.600 right 0.400
360 sound 5 left 1.124 right 0.470
501 stop owner 9 channel 0
```

A line starts with its tick. A sound is the character's `own`, a `common` one or the `lifebar`'s, and has a number of its
own; how loud each side has become is told every 10 ticks. `TestSoundList_IsTheOneKept` compares the list word for word
and needs neither Ikemen GO nor a sound device. When a scenario is new or changes:

1. record its loudness on Ikemen GO v1.0.0 (`differential/record/sound.sh`, below);
2. `go run ./cmd/game-trace compare-sound -common DIR MATCHDIR`, where `DIR/common/common.snd`, `DIR/fight.snd` and `DIR/gofx.snd` are
   Ikemen GO's own files (its release's `data/common.snd`, `data/fight.snd` and `data/gofx/gofx.snd`), so that the hits, the lifebar and the common states are compared too: find the cause of each gap;
3. `go run ./cmd/game-trace keep-sounds MATCHDIR`.

`kakou-draws` has no recording of its sound: the lifebar alone speaks in it.

`ikemen-sound.txt` of a match folder holds how loud each tick is in Ikemen GO v1.0.0, left then right (the root mean
square of its samples, 1 the loudest a file holds, `NaN` for a tick that was not heard as it should).
`TestSoundLevels_AreIkemenGOs` plays the match, mixes the fighters' own sounds with the rules of the game (channels,
volume, side, speed, repeats, stops) and compares both sides, 12 ticks at a time, within 10 %, a sound being up to 5
ticks from its place. Two equal sounds asked for one tick apart may start together in Ikemen GO, and are then louder: the
test names those ticks (`soundsStartedTogether`). From `native/`, on a machine that does nothing else:

```
differential/record/sound.sh -w /tmp/ikemen-work testdata/differential/kakou-sounds
```

```mermaid
flowchart LR
  match["match folder"] --> ikemen["Ikemen GO v1.0.0, its sound written to a file by SDL"]
  ikemen --> samples["samples"] --> levels["game-trace sound: the samples of each tick"]
  ikemen --> times["the time each tick is printed"] --> levels
  levels --> file["ikemen-sound.txt"] --> test["TestSoundLevels_AreIkemenGOs"]
  match --> game["the game's own cues and gains, mixed without a sound device"] --> test
```

It shows how a sound of Ikemen GO becomes numbers a test compares. A second after each sound of the common file or of the lifebar's (a second and a half for one of the prefix GO), and
before the fight, when the lifebar calls the round, is left out: these files of Ikemen GO are not in this repository (`compare-sound -common`
hears them, the calls of the round excepted). In these matches the game has the level sounds of Ikemen GO's own lifebar, `recordedLifebar`.

The recording is laid over the sounds of the game to find when it starts: where the game lacks a loud sound, it may be laid
at the wrong place and look silent from then on. Listen to `sound.raw` before believing it.
 The second that follows a late tick is left out too, as the sound
plays on while the match waits.

Two recordings of one match are not the same: Ikemen GO starts a sound up to 4 ticks late, not always by the same time,
so where two loud sounds play over each other their sum changes (0.36 then 0.47 at tick 853 of `kakou-sounds`, recorded
twice on 2026-12-29). A new recording may then fail there with nothing wrong in the game: record again, and compare the two
recordings before looking for a cause.

What stays apart, looked at on 2026-12-29:

- `kakou-kfm`, ticks 799 to 840: v1.0.0 plays the sound of the counter's hits on the wrong side. The sound follows the
  fighter hit but keeps the scale he had, and Kung Fu Man changes scale when the counter takes him (`char.go:11553`,
  `sound.go:943`). The game plays it where he stands (roadmap decision `062`); the test names these ticks.
- With the common sounds, one window of 12 ticks each in `kakou-chain` (409), `kakou-score` (829), `kakou-zoom` (499) and
  `kakou-bars` (595) is 12 to 20 % louder than in Ikemen GO. The cause is not known.
- With the common sounds, Brakk's matches, recorded twice on 2026-12-30: a window or a few stay 15 to 45 % apart where
  sounds end or play over each other, in `brakk-guard` (769), `brakk-rage` (787) and `brakk-normals` (1159 to 1201). Every
  sound is there on both sides; the late start told above would do this, which is not proven.

## Pictures

The traces say where the fighters are, not what is drawn: `kakou-text` was identical at every tick while its texts were
missing on the screen. Each match of Kakou and of Brakk keeps screenshots of the game in `pictures/tick-NNNN.png` (640x480), at the
ticks where what the match shows is on the screen. The names of the files are the list of the ticks.

```mermaid
flowchart LR
    change["match new or changed,<br/>a new version of its characters included"] --> film["film beside Ikemen GO v1.0.0<br/>video.sh -pictures"]
    film --> look["compare every tick<br/>game-trace compare-pictures"]
    look -->|"same, or the difference is written below"| keep["keep a few ticks of the game<br/>pictures.sh -keep"]
    keep --> push["every push that touches native/ or common/, without Ikemen GO<br/>pictures.sh"]
```

**Ikemen GO is run again only when a match is new or changes**, its characters included. The rest of the time the kept
pictures are the reference:

```
native/scripts/pictures.sh                                                    # every match, as the Native workflow does
native/scripts/pictures.sh native/testdata/differential/kakou-text            # one match
```

It draws with the software renderer of the repository's image, and a pixel may move by 2 out of 255. A tick that differs
leaves three images in `native/dist/pictures/MATCH/`: the one kept, the one drawn and their difference; the workflow
uploads them.

For a match that is new or changes, from `native/`:

```
differential/video/video.sh -w /tmp/ikemen-work -pictures testdata/differential/kakou-text
go run ./cmd/game-trace compare-pictures /tmp/ikemen-work/frames
scripts/pictures.sh -keep 200,355,430,560 testdata/differential/kakou-text
```

Ikemen GO names 999 screenshots at most. To see a whole fight, name the ticks to draw, however far they are
(the 120 ticks before each are drawn too: Ikemen GO records no afterimage on a frame it skips):

```
differential/video/video.sh -w /tmp/ikemen-work -pictures -at 1449,1600,3400,4000 testdata/differential/fight-kage-brakk
```

With `-boxes` both programs show their hit and hurt boxes, to check those a `TransformClsn` or an `OverrideClsn` changed
(Ikemen GO fills them and shows the size box too, the game draws their outline):

```
differential/video/video.sh -w /tmp/ikemen-work -pictures -boxes -at 526,606,766,846 testdata/differential/probe-boxes
```

With `-pictures` both programs draw the lifebar of `testdata/pictures/lifebar` (with the lines of the match's `faces.txt` in its
`[Face]`, when it has one) and the effects of `common/`, in a 4:3
window. `compare-pictures` compares the mean color of squares of 8 pixels, with a tolerance of 40 out of 255: the two
programs choose the pixels of a scaled sprite their own way, which moves its edges by one pixel.

What stays apart, on the 18 matches of Kakou compared on 2026-12-30: of the first 999 ticks of
each, the most a film holds, all are the same but 20, in six matches
(`kakou-bars`, `kakou-crouching`, `kakou-gadgets`, `kakou-normals`, `kakou-score`, `kakou-zoom`), where a single square of the sparks
or of the super's swirl differs, by the choice of pixels above.

Look at the new pictures before committing them. A picture that changes while the match does not is a change of the
drawing: say in the commit why it is right.

## Video

`differential/video/video.sh` turns a match folder into a side-by-side video
of Ikemen GO and the game, frame by frame: see `docs/fidelity-videos.md`.

## Known limits

- The game plays a one-round match, as Ikemen GO's `-rounds 1`, unless
  `match.json` gives `rounds`, those a side needs to win. The first drawn
  round (double KO, time over at equal life) is won by nobody, the next ones
  by both sides.

- During the KO slow motion a tick takes several frames, so several lines of
  the script, and reads the first of them, as Ikemen GO's replay is read on every
  frame (`netplay.go:1257`): the run follows it. The recording holds one line a
  tick, so a match with a KO has fewer than its script. `kfm-ko`, `kfm-doubleko`
  and `kfm-ko-press` (the engine's matches of the same names, recorded here again
  for the camera, the timer and the wins) go through a KO: the fighters, the
  timer and the wins are the real program's on every tick, the slow motion, the
  win poses, their skip, the fade out and the camera included. A tick is compared
  on its last frame, the one the recording holds. The recordings of `kfm-ko` and
  `kfm-ko-press` have one more
  tick, which Ikemen GO plays after the match is over (`system.go:4500`).
- The lifebar is compared through its values (life, power, timer, combos,
  rounds won), not the state of what it draws (bar animations, round
  indicators): the screenshots (item 105) are where that shows.
- Not compared yet: the stage elements (position, animation element, BGCtrl;
  Ikemen GO does not expose their visibility), helpers, projectiles
  and explods, and screenshots (backlog items 105 and 108).
- The recorded traces (v1.0.0) match on every frame of kfm-mirror
  and kfm_zss-mirror (1015 each). The camera follows the position the engine gives each fighter
  (`InterPos`, the interpolated position Ikemen GO's camera reads, a pushed
  fighter's being its old one, `char.go:13004-13010`, `14673`) and the game
  gives the engine its camera each tick (`TickConfig.Camera`), as Ikemen GO's
  characters see it. The combo count matches on every frame: it counts each hit
  as one, where Ikemen GO adds the HitDef's `numhits`, which this recording
  never sets (engine item 096).
  `TestStageCamera_StepGivesIkemenGOsCameraHeightOnEveryRecordedFrame` still
  feeds the camera the heights Ikemen GO followed.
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
  Ikemen GO's on every frame (1424 of 1424 each; the zoom within 0.0001).
- The fighters start where the stage says (backlog item 130): `pNstartx` and
  `pNstarty` times the stage's scale to the fighters' space (`char.go:7743-7758`),
  `pNfacing`, for every slot of a team (a Turns member at its side's first), in
  each round, each training reset and each team match. Nothing is forced:
  `starts-mirror` records Ikemen GO on a stage written for it (players at -120
  and 40, `startx` 20, `startzoom` .9 held 30 ticks by `zoomindelay`, then
  zooming in at `zoominspeed` .5, `tension` 0) and the game is identical on all
  1424 frames. Run with their own `.def` unmodified, the real stages give 1424
  identical frames for Dengeki_Subway, Training, Crimson Chapel (a stage whose
  shift is 30: its `cam.y` is on 200 frames not 0, and equals Ikemen GO's
  `cameraPosY`, which has no `aspectcorrection` added) and XXNEZUMIXX (localcoord
  425, `startzoom` .84). Otherworldly Forest differs on 7 frames, ticks 835 to
  841, by 0.34 at most: at 835 the fighters land (height 1.56 to 0) and are
  pushed apart, Ikemen GO's camera sees the landed height 0 (the game with it
  gives `y` -7.1875, Ikemen GO's), the engine's `InterPos` the 1.56 of the tick
  before (`y` -7.5246). Kung Fu Man lands with a PosSet, which sets Ikemen GO's
  `interPos` at once (`char.go:7778-7783`, `bytecode.go:6382-6384`): the engine's
  PosSet does not move `InterPos`.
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
- The 3D bodies of the fighters (`model` frames) are not zoomed.
- The textures of the four Capcom vs SNK 2 stages are not smeared as in Ikemen GO,
  on purpose: they look as in Ikemen GO before January 2025 (`.vibe/decisions/204`).
- An explod's space (`Explod.Space`, the engine's, from its `space` parameter or
  its postype, `char.go:1996-2003`) decides how it is drawn: a screen-space one
  is placed on the view, unmoved by the camera and not zoomed
  (`anim.go:1579-1582`), a stage one follows the camera and its zoom. Not
  compared in the differential (no explod is exposed).
- During the KO slow motion the game's camera acts on every displayed frame,
  as Ikemen GO's does (`system.go:2950`), but on the position the engine gave each
  fighter at the last tick, where Ikemen GO interpolates it between two ticks
  (`char.go:13004-13016`).
  The differential plays no slow motion.
