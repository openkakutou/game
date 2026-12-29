---
date: 2026-12-29
status: accepted
---
# The match says how each sound is heard, the player only plays it

**Context:** In Ikemen GO v1.0.0 a sound has a volume, a speed, repeats, a priority and a side that follows its fighter, and ends when its fighter is hit or changes state (item 136 of the engine). Decision 029 knew channels only.
**Decision:** The engine works out how a sound plays; `game.Match` follows the sounds that may still play (`voices.go`) and gives at each frame how loud each is on both sides; the native and the web players apply it. The 32 channels of decision 029 stay, with the priority, and a helper's channels are its own. In the native build one function of ours, called after the mixer has mixed the menu sounds and the music, adds the voices to its output.

```mermaid
flowchart LR
  engine["engine: volume, speed, repeats, what ends it"] --> match["game.Match: which sounds are followed, their gains"]
  match -- cues, stops, gains --> native["native player: a voice for each channel"]
  match -- the same, in the frame --> web["web player: Web Audio nodes"]
```

The schema shows who decides what between a `PlaySnd` and the speakers.
**Reason:** One rule for both builds, tested without a sound device and compared with the sound Ikemen GO puts out (`docs/differential.md`). SDL_mixer alone cannot loop between two samples, change a speed or raise a side.
**Rejected alternatives:** the players working out the side themselves (the rule twice, and the web page does not know the camera); an effect of the mixer for each sound or each channel (`mix.RegisterEffect`): go-sdl2 v0.4.40 passes the number of the effect as a pointer, and Go stops the program when it meets one while it moves a stack. Seen in CI, then once in 240 openings; none in 1200 with one function.
