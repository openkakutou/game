---
date: 2026-12-22
status: accepted
---
# Storyboard videos, 3D scene models and fade sounds are left out

**Context:** Backlog item 120. Ikemen GO's storyboard has three features the game does not play: videos (a `type = video` background element), a 3D scene model (the `model` key of `[SceneDef]` and of the background definition), and the sound of a fade (`snd` of a fade). Ikemen GO decodes a video through the reisen FFmpeg binding (video_ffmpeg.go:11-13), draws the model with its 3D background renderer (storyboard.go:105 and 576-595, bgdef.go:73-87 and 386-395), and plays a fade's sound from the motif's sound file, `sys.motif.Snd` (rect.go:107-114) @ 54d4148a. None of the 82 storyboards of the real-file corpus uses a video or a model, and none uses a fade sound. The game has no video decoder and no 3D background renderer, and its screenpack has no sound addressed by (group, sample) (its sounds are sound paths, screenpack `docs/format.md:87`), only the storyboard's own sound file, which is not the file Ikemen GO plays a fade's sound from.

**Decision:** A video element draws nothing and a `model` is ignored: the storyboard plays on, with the rest of its background, its layers and its texts. A fade plays no sound, even when the storyboard's own sound file has the sample its `snd` names. The tests state it (`TestDraw_AVideoElementAndASceneModelDrawNothingAndTheRestStillPlays`, `TestStoryboardPlayer_AFadePlaysNoSoundEvenWhenTheStoryboardsFileHasIt`).

**Reason:** Nothing real depends on them, and each needs a part the game does not have (a decoder, a 3D background renderer, the motif's sound file) that would cost far more than the content it would serve. Playing a fade's sound from the storyboard's own file would play a different sound than Ikemen GO's whenever the two files differ, which is worse than a silent fade.

**When to reopen:** a community storyboard that uses a video or a model, or a screenpack sound addressed by (group, sample) (then a fade's sound is a cue to it).

**Rejected alternatives:** playing a fade's sound from the storyboard's own sound file (the earlier behavior: a sound Ikemen GO does not play); adding a video decoder or a 3D background renderer for no real file.
