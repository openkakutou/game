OpenKakutou
===========

Put your characters in chars/ and your stages in stages/ (one folder each, as
MUGEN and Ikemen GO ship them), then start the program of your system:

  Windows   openkakutou.exe
  macOS     OpenKakutou.app (Apple silicon). It is not signed: the first time,
            right-click it and choose Open.
  Linux     ./openkakutou (x86-64). It needs SDL2 and SDL2_mixer, for example
            "sudo apt install libsdl2-2.0-0 libsdl2-mixer-2.0-0".

The game needs at least one character and one stage; none is included.

The same folder works on the three systems:

  chars/        characters
  stages/       stages
  lifebars/     lifebars (optional): one folder each, with its fight.def
  screenpacks/  the menus' look, in OpenKakutou's own format: copy "default"
                to make yours
  modes/        the game modes: change them or add yours
  common/       the files every character shares
  config/       your settings, written by the game

The licenses are in LICENSE.txt, common/LICENSES.md and licenses/.
