# Side-by-side fidelity videos

Backlog item 052, roadmap decision `038` (Ikemen GO is the reference). One
command turns a recorded differential match (`docs/differential.md`) into a
video with Ikemen GO on the left and OpenKakutou on the right, both playing
the same scripted inputs from the same seed, frame by frame: frame k of the
video is simulation tick k on both sides, so it shows what the comparison
compared. The showcase site (roadmap 024) publishes the videos; the content is
never distributed.

```
match folder ──► ikemen-trace replay ──► Ikemen GO replay ──► Ikemen GO + okgame.lua (OK_SHOTS) ──► Ikemen_GO000.png...  + OKSHOT lines
 (match.json,                                                                                                   │
  inputs.txt,   ──► game-trace replay ──► game replay ──► openkakutou -replay -shots ──► tick-0001.png...  + OKSHOT lines
  baseline.json)                                                                                                │
        │                                                                                      game-trace video-frames
        └──► game-trace video-text (frame texts, captions)                                                      │
                                                          ffmpeg (hstack, labels, counter) ◄────────────────────┘
                                                                  │
                                                       video.mp4 + video.captions.txt
```

## Run

Needs `gh` (logged in), Docker, Go, `unzip` and `sha256sum`, as
`differential/record/record.sh` does. From `native/`:

```
differential/video/video.sh -w /tmp/fidelity-work testdata/differential/kfm-mirror -out /tmp/kfm-mirror.mp4
```

It writes `kfm-mirror.mp4` (1920x660, 60 fps, H.264 yuv420p, fast start, no
sound) and `kfm-mirror.captions.txt`. The work folder keeps the downloaded
nightly (the one `record.sh` uses), the captured images (about 1 MB a frame
and side) and the Go caches. A run of 999 frames takes a few minutes: Ikemen
GO draws about 12 frames a second under software OpenGL.

The characters, the stage and the common states come from
`native/testdata/reference`; the lifebar is Ikemen GO's own `data/fight.def`
from the nightly, which the game loads with `-fight`, so both sides draw the
same HUD. The video is never committed, nor is anything of the nightly.

## What the video shows

- "Ikemen GO" and "OpenKakutou" above their halves (each 960x540, from the
  1280x720 window both sides render at).
- The frame counter `frame k / N`.
- The comparison's own figure, from the match folder's `baseline.json`:
  `frames 1-423 identical` in green for the frames up to `identicalFrames`,
  then `diverged at frame 424` in orange. If the whole video is identical, only
  the first text shows.
- `<video>.captions.txt`: the characters, the stage and the lifebar with
  their authors (the `author` of each `.def`), sources and licences (the rows
  of `native/testdata/reference/PROVENANCE.md`; the lifebar's licence is
  Ikemen GO's).

## How a frame is tied to a tick

No wall clock on either side.

- Game: `openkakutou -replay FILE -shots DIR` (hidden options, not in the
  help) plays a game replay built by `game-trace replay` from the match
  folder, one tick per drawn frame, and saves `DIR/tick-NNNN.png` each time
  the replayed match advanced a tick (the KO slow motion draws frames that
  advance none). The replay holds the setup `RunGame` plays and the inputs its
  ticks read (a script line is a frame, and the KO slow motion takes several for a
  tick, so the match is played to write the replay); a test checks the replayed match is `RunGame`'s tick by tick.
- Ikemen GO: it draws at a fixed 60 Hz and skips drawing when late, so at its
  own pace software OpenGL shoots about a quarter of the ticks. With
  `OK_SHOTS` set, `okgame.lua` pauses the match after each tick, asks for a
  screenshot, and resumes once the PNG is whole (ends with its IEND chunk), which lets exactly one tick
  run (a paused match reads no replay input). It prints `OKSHOT <tick>` for
  each screenshot; Ikemen GO numbers them in order, so the Nth image is the
  Nth line. The filmed run's trace was checked equal, tick by tick, to a
  plain run's of the same nightly. It also turns Ikemen GO's sprite and
  window filtering off, as the game draws.
- `game-trace video-frames` links the images as `0001.png...` per side. A tick
  with no image on one side (skipped, or past the end of that side's run)
  shows the previous tick's image; the last image of Ikemen GO is dropped when it is not a whole PNG or is missing, as when
  its run ends, which is the only loss accepted, any other missing image is an
  error.

## Limits

- At most 999 frames: Ikemen GO numbers its screenshots 000 to 998. The
  kfm-mirror script has 1015 ticks, so its video stops at tick 999.
- No sound.
- Ikemen GO is the nightly of the day, not the commit of the recorded trace
  (`ikemen.commit`): when it moved, the left side and `baseline.json` can
  differ (player 2's velocity differs from tick 234 of kfm-mirror between the
  recorded nightly and the one of 2026-12-06). The figure shown is the
  comparison's.
- The game draws the replayed match with its HUD, announcer texts and round
  transitions; a drawn round is followed by the next one after the game's
  round-end delay, where `RunGame` starts it at once.
- One-on-one matches only (the game's replay holds one character a side).
