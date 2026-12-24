# Mannequin: sample 3D character

A complete 3D character (`docs/3d-character-extension.md`) for apps to test
against: the Quaternius mannequin, fighting-game moves added on its rig, every
standard action of section 6 of the spec, and two palettes. CC0 1.0, see
`CREDITS`.

| File | Role |
|---|---|
| `mannequin.def` | character definition, `model = mannequin.glb`, no sprite file |
| `mannequin.air` | 68 actions of `Pose3D` frames with hand-written `Clsn1`/`Clsn2` boxes |
| `mannequin.cns`, `mannequin.cmd` (this repository adds `holdfwd` and `holdback` to it: the walk of `common1.cns` reads them, and without them the fighter enters the walk and stands still) | constants, and the states and buttons of its own attacks (200 jab, 210 cross, 230 kick, 400 crouching punch); the rest comes from the engine's `common1.cns` (`stcommon`, not shipped) |
| `mannequin.glb` | the model and 25 clips; declares `OPENKAKUTOU_character` (scale 93, root bone `root`) and `KHR_materials_variants` (`pal1` orange and purple, `pal2` blue and yellow) |
| `mannequin.blend` | Blender source of the glb (compressed) |
| `build_blend.py`, `author_actions.py` | build the `.blend` from the Quaternius pack |
| `export_glb.py` | exports the `.blend` to the `.glb` and adds the two extensions |
| `render_sheet.py` | optional dev aid, not needed to rebuild the fixture: renders a contact sheet of every clip, for a visual check |

The facing is the spec's: the model looks toward +X, in-place clips (the `_RM`
root motion clips are not used), the root bone does not move, feet at Y = 0.
The attack actions play `Punch_Jab`, `Punch_Cross`, `Kick_Mid` and
`Crouch_Punch`. Walking back (action 21) plays `Walk_Loop` backward, and
standing up from a crouch (12) plays `Crouch_Down` backward, by listing
descending ticks in the `.air`.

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
