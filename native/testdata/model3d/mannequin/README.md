# Mannequin: sample 3D character

A complete 3D character (`docs/3d-character-extension.md`) for apps to test
against: the Quaternius mannequin, fighting-game moves added on its rig, every
standard action of section 6 of the spec, and two palettes. CC0 1.0, see
`CREDITS`.

| File | Role |
|---|---|
| `mannequin.def` | character definition, `model = mannequin.glb`, no sprite file |
| `mannequin.air` | 74 actions of `Pose3D` frames with hand-written `Clsn1`/`Clsn2` boxes |
| `mannequin.cns`, `mannequin.cmd` (this repository adds `holdfwd` and `holdback` to it: the walk of `common1.cns` reads them, and without them the fighter enters the walk and stands still) | constants, and the states and buttons of its own moves (200 jab, 210 cross, 230 kick, 400 crouching punch, 440 sweep, 600 jump kick, 800 throw, 1000 dive) and its AI (700, 701 and the `AILevel` states of `[Statedef -1]`); the rest comes from the engine's `common1.cns` (`stcommon`, not shipped) |
| `movelist.dat` | the move list the pause menu shows (`movelist` in the `.def`) |
| `mannequin.glb` | the model and 25 clips; declares `OPENKAKUTOU_character` (scale 93, root bone `root`) and `KHR_materials_variants` (`pal1` orange and purple, `pal2` blue and yellow) |
| `mannequin.blend` | Blender source of the glb (compressed) |
| `build_blend.py`, `author_actions.py` | build the `.blend` from the Quaternius pack |
| `export_glb.py` | exports the `.blend` to the `.glb` and adds the two extensions |
| `render_sheet.py` | optional dev aid, not needed to rebuild the fixture: renders a contact sheet of every clip, for a visual check |

The facing is the spec's: the model looks toward +X, in-place clips (the `_RM`
root motion clips are not used), the root bone does not move, feet at Y = 0.
The attack actions play `Punch_Jab`, `Punch_Cross`, `Kick_Mid` and
`Crouch_Punch`. The model has no clip made for a sweep, a jump kick, a throw or
a dive, so the added moves reuse clips: the sweep and the jump kick play
`Kick_Mid` (the foot measured 36 to 60 high on the sweep's frames, 59 to 83 on
the jump kick's), the throw plays `Punch_Enter` (hands 90 to 145 high) then
`Punch_Cross`, and the dive plays `Trip` forward (head and arms 110 forward and
47 to 128 high at the end). The hit boxes are measured on the skinned poses.

| Move | Command | State | Damage |
|---|---|---|---|
| Jab, cross, kick | x, y, a | 200, 210, 230 | 40, 60, 80 |
| Chain | x, then y, then a, each must hit | | |
| Crouching punch | down + x | 400 | 40 |
| Sweep (low, trips) | down + a | 440 | 66 |
| Jump kick | a in the air | 600 | 72 |
| Throw (nothing guards it) | b, close | 800, 810 | 60 |
| Dive (knocks down) | quarter circle forward, x | 1000 | 145 | Walking back (action 21) plays `Walk_Loop` backward, and
standing up from a crouch (12) plays `Crouch_Down` backward, by listing
descending ticks in the `.air`.

## The computer's play

The computer plays the mannequin with states of its own, as MUGEN and Ikemen
GO authors write an AI: the `[State -1, AI ...]` controllers at the end of
`mannequin.cmd`, gated on `AILevel` (1 to 8; 0 for a person), and the states
700 (come closer: the common walk needs a held command, which a computer that
does not press keys has not) and 701 (step back) of `mannequin.cns`. It asserts
`NoAIButtonJam`, so the random presses the engine's CPU would jam do not
disturb it. It comes closer until `P2BodyDist X` is under reach, attacks by
distance (throw and a first jab at point blank, jab, cross, kick, sweep from
level 2, dive from level 4), chains after a hit, guards an attack it saw start
(`AutoGuard`, crouching against a low attack from level 3) or steps back, and
waits now and then. The chances per tick rise with the level: a level 1 fighter
is slow and guards one attack of ten, a level 8 one attacks every few ticks and
guards eight of ten.

## Regenerate

Needs Blender 4.0.x with numpy available to its Python (`blender -b
--python-expr "import numpy"` must succeed), headless, no GPU.

```sh
cd testdata/3d/mannequin
# 1. the .blend: downloads the Quaternius zip and checks its sha256
#    (18ff1a72...3ac2), or pass a path to the zip or to its .glb before the output
blender -b --python build_blend.py -- mannequin.blend
# 2. the .glb
blender -b mannequin.blend --python export_glb.py -- mannequin.glb
# 3. optional: a contact sheet, one frame per clip ("pal2" renders the second
#    palette, "clips=A,B" limits the sheet)
blender -b mannequin.blend --python render_sheet.py -- /tmp/sheet.png
```

Step 2 is byte-identical: exporting the committed `.blend` again, or a `.blend`
rebuilt by step 1, gives the committed `.glb` (checked with `md5sum`, Blender
4.0.2). The `.blend` itself is not byte-identical from one build to the next.
The exporter prints a Draco "ERROR" line that can be ignored: Draco is off.

The `.air` is authored text, not generated. The poses are written in
`author_actions.py` (joint angles in the fight plane, on top of the first
frame of `Idle_Loop`).

## Size

| File | Bytes |
|---|---|
| `mannequin.glb` | 1 784 644 |
| `mannequin.blend` | 1 961 664 |
| `.air`, `.cns`, `.cmd`, `.def`, scripts, `CREDITS`, this file | about 40 000 |

About 3.8 MB in total. The Quaternius clips not used by the `.air` (34 of 46)
are stripped, and so are the animation curves that never leave their rest
value.
