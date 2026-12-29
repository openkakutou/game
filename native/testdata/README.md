# Test fixtures

`content/stages/arena.wav` is 0.2 s of a 440 Hz sine (8000 Hz, mono, 16-bit),
the stage music used by the audio tests. Regenerate it with:

```
python3 -c "import wave,math,struct;w=wave.open('content/stages/arena.wav','wb');w.setnchannels(1);w.setsampwidth(2);w.setframerate(8000);w.writeframes(b''.join(struct.pack('<h',int(12000*math.sin(2*math.pi*440*i/8000))) for i in range(1600)));w.close()"
```

`reference/chars/kakou` is Kakou, the project's own character (`character-kakou`), its sprite file replaced by one with no picture: the comparison reads none, and the recorder and the videos download the real one.

The rest of `reference/` holds files copied unchanged from engine's `testdata/reference` (Kung Fu Man as `.cns` in `chars/kfm`, as `.zss` in `chars/kfm_zss`, and the two common-state files in `common/`; see `reference/PROVENANCE.md` and its licence). Intro, ending and movelist files are left out.

`model3d/mannequin/` is the CC0 3D fixture copied from character v0.29.1's `testdata/3d/mannequin` (without the Blender and Python sources; this repository added to it the `holdfwd` and `holdback` commands the walk needs, then its own moves, a move list and an AI, see its `README.md`); see its `CREDITS` and `README.md`. The `model3d` tests read its `.glb`.

## Lifebar of the kept pictures

`pictures/lifebar` is what the screenshots of the reference matches are drawn with (`docs/differential.md`, Pictures): `fight.def`, written for this repository, over the solid bars of `fight.sff`. Its font is `reference/fonts/jg.fnt` and its effects are those of `common/`, copied beside it by `differential/record/drawing.sh`. The sections without a value are there because Ikemen GO v1.0.0 stops when they are missing.
