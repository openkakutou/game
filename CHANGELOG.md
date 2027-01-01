# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.106.0] - 2027-01-01

### Fixed

- The camera of a fight counts as Ikemen GO v1.0.0's does, to the last bit, and so do the edges of the screen that stop a fighter: a character that reads its distance to them no longer finds one more or one less. Of the 97,427 recorded ticks, 97,419 have the same camera (85,263 before).
- On a stage in depth (`topscale`), a round's first tick has the edges and the zoom of Ikemen GO v1.0.0, and a camera a character freezes still takes its ground.
- The engine 2.156.0: a `Helper` whose state does not exist is made, and one of a negative state starts in state 0.

## [0.105.0] - 2027-01-01

### Fixed

- A fighter with an SFF v2 sheet starts in the colours of its sheet and takes the palette chosen when a `RemapPal` gives it, as in Ikemen GO v1.0.0. The common state 5900 does it for nearly every character: only one whose own 5900 does not is drawn otherwise than before, portrait included.
- The engine 2.155.0: a character made for Ikemen GO keeps the general rules (states -4 to -1) of all its files, a target goes to the states of the character that sends it, a missing guard or get-up state is entered empty, and a guard that kills gives the fall of the hit. The new reference match `probe-target` shows them, the same as in Ikemen GO v1.0.0 on its 1,234 ticks.

## [0.104.0] - 2027-01-01

### Changed

- Engine 2.154.0.
- A replay recorded with an earlier version is refused: the rules of the fight changed (`ReplayFormat` 28).

### Fixed

- A fighter or a helper that shows the sprites of another character draws them at the scale of that character's `localcoord`, with the frame at its place, for the body and for the shadow, in a hit pause too, as Ikemen GO v1.0.0 does. The pictures of two recorded matches, `probe-borrow-sizes` and `probe-borrow-stop`, hold it.
- A 3D body that borrows sprites keeps the size of its own model.
- A fighter that is hit plays its own state when the attack says so (`p2getp1state = 0`), and a state the character does not have is entered empty, as in Ikemen GO v1.0.0: an attack armed just before still hits. A recorded match, `probe-given`, holds it.
- An attack that has hit is over at the end of the same tick, no more one tick later, and a projectile thrown by a fighter that lies down goes through the other, as in Ikemen GO v1.0.0. A recorded match, `probe-lying`, holds it.
- A hit spark drawn with the attacker's own sprites keeps its size while the attacker shows the animation of another character.

## [0.103.0] - 2027-01-01

### Added

- Nine more controllers of Ikemen GO v1.0.0 work in a match: `ModifyHitDef`, `ModifyReversalDef`, `TransformClsn`, `OverrideClsn`, `GroundLevelOffset`, `RoundTimeAdd`, `RoundTimeSet`, `AssertCommand` and `ShiftInput`.
- Seven recorded matches use them, `probe-hits`, `probe-boxes`, `probe-ground`, `probe-edges`, `probe-commands`, `probe-shifts` and `probe-clock`, the same as Ikemen GO v1.0.0 on their 7,330 frames.
- A fighter can show the animation, the sprites and the colours of another player: `ChangeAnim` reads `animplayerno`, `spriteplayerno` and `readplayerid`. Two recorded matches use them, `probe-borrow` and `probe-borrow-even`, the same as Ikemen GO v1.0.0 on their 1,520 frames.
- A character can change its largest power during a match (`ModifyPlayer` with `powermax`). A recorded match of two rounds, `probe-max`, changes the largest life and power, the same as Ikemen GO v1.0.0 up to the end of the match.

### Changed

- Engine 2.152.0.

### Fixed

- In a team match, a fighter that shows the animation of an opponent keeps showing it when another opponent comes nearer.
- The life and power bars, the percentage of a combo, the clutch win and the refill of the training follow a largest life or power changed during the match, in a team match too.
- The boxes shown are those the fight tests, scaled, turned, moved or taken away by the character.
- A projectile changed after its throw keeps the values its change does not name.
- An attack that was reversed is spent and no longer cancels projectiles, and an attack without a valid `attr` forgets the one before, as in Ikemen GO v1.0.0.

## [0.102.0] - 2027-01-01

### Added

- A recorded match where a fighter becomes neutral or goes to the other side, `probe-side`, the same as Ikemen GO v1.0.0 on its 534 frames.

### Changed

- Engine 2.149.0. `tag.zss` is loaded for the fighters of every mode, as Ikemen GO does.

### Fixed

- A fighter that becomes neutral, or goes to the other side, no longer stops the match, and a round decided goes back to the fight when its reason is gone in time.
- A fighter held or thrown gets out with the commands its opponent defines, and a computer draws its command among them, as in Ikemen GO.
- A change of state written with `continue = 1` runs the new state before the rest of the old one, as in Ikemen GO v1.0.0, and the keys that change partner (`d` and `w` by default) are read in every mode.
- A projectile thrown or changed for another fighter, a sound stopped for everyone, and a fighter moved while another one holds it follow the rules of Ikemen GO v1.0.0.
- The first attack is no longer given to player 1 when nobody has hit, and a "perfect" is no longer given to a winner that has lost life.

## [0.101.0] - 2026-12-31

### Changed

- The check made before a release judges the page on the 60 Hz frames it misses, 2 % at most, in a match left to the browser's own clock, and measures the match of the 3D stage with its stage (decision 212).

### Fixed

- Every sprite of a match (fighter, helper, explod, projectile, trail) is mixed with what is behind it as in Ikemen GO v1.0.0: the alphas of `add`, `sub`, `subadd` and `addalpha` are followed, the controller's or the animation's, `SS` and `SAS` included. `trans = add` with an alpha, common for a fading glow, was drawn at full strength.
- A controller written with a `redirectid` acts at once on the fighter it names, as in Ikemen GO v1.0.0 (engine v2.143.0), checked in a new match that is seen and heard.
- In Chromium on Linux with an AMD card, a match no longer costs about 10 ms more a frame: the pattern of the title screen took the page's canvas off the graphics card for good.
- What a character does to another one in a custom state follows the MUGEN or Ikemen GO version of the one it touches, and `noaicheat` holds from the moment it is asserted, as in Ikemen GO v1.0.0 (engine v2.144.0).
- A player sees at once the command the computer gives to its helper, and `root, map(x) := 3` writes the map of the player, as in Ikemen GO v1.0.0 (engine v2.142.0).

## [0.100.0] - 2026-12-31

### Added

- The characters read what is around the fight, as in Ikemen GO v1.0.0: the music, the sounds that play, the size and the palette of their sprites, the shake and the zoom of the screen, the times of the lifebar, the demo. A character that read one of these, or a setting of its blows, its projectiles or its helpers, stopped the match.

### Changed

- Engine v2.141.0.

### Fixed

- A helper that a character does not steer with the keys blocks a blow while its player holds back, as in Ikemen GO v1.0.0.

## [0.99.0] - 2026-12-31

### Added

- The characters can change the stage they fight on, as in Ikemen GO v1.0.0: a character reads its moving background, moves, hides or replaces parts of it, and changes the settings of the stage (its limits, camera, shadows, reflections, ground). A character that read the background stopped the match.

### Changed

- Engine v2.140.0, stage v0.44.0.

### Fixed

- A slanted reflection is slanted by its own height, as in Ikemen GO v1.0.0; on a stage that also squashes its reflections it leaned too much.
- The fighters stop exactly at the limits of a high-resolution stage; they were rounded by up to half a pixel.
- A subtractive transparency (`trans = sub`) ignores `alpha` for a character not made for Ikemen GO, as in v1.0.0.
- Fighters do not turn by themselves on a stage that asks for it (`autoturn = 0`).

## [0.98.0] - 2026-12-31

### Added

- The characters read the stage they fight on, as in Ikemen GO v1.0.0: its name, its author, its limits, its camera, its shadows and its own constants. A character that behaves its own way on some stages now does so.

### Changed

- Engine v2.139.0, stage v0.43.0.

### Fixed

- A stage that writes no limits for the fighters has those of Ikemen GO v1.0.0 whatever its size; they were too narrow on a wide one.
- A background goes on from one round to the next when its stage asks for it (`resetbg = 0`); it started again each round.
- The moving backgrounds stand still during a pause or a super move's pause, as in Ikemen GO v1.0.0.

## [0.97.0] - 2026-12-31

### Added

- Two more conditions characters can read, as in Ikemen GO v1.0.0: the state of an effect on screen, and whether two collision boxes overlap. A character that read one stopped the match.

### Changed

- Engine v2.138.0.

### Fixed

- A condition read on another fighter takes its arguments from the character that reads it, as in Ikemen GO v1.0.0.
- A variable that a character writes in another fighter's is kept; it was lost.
- The random numbers a character reads through another fighter follow those of the match; they were always the same.
- A helper lying on the ground gets up sooner when its player presses a key, as in Ikemen GO v1.0.0.

## [0.96.0] - 2026-12-30

### Added

- Three more conditions characters can read, as in Ikemen GO v1.0.0: the animation element shown, the attacks that can hit now, and the last hit given. A character that read one stopped the match.
- Whole fights between our characters, to the last KO, compared with Ikemen GO v1.0.0 on every frame.

### Changed

- Engine v2.137.0.

### Fixed

- An invulnerability or a counter that a character gives to another lasts its whole time; it could lose a tick.

## [0.95.0] - 2026-12-30

### Added

- Eleven more conditions characters can read, as in Ikemen GO v1.0.0: the distances to the ends of the stage, the time of the stage, of the fight and of the match, the decisive round, the defence and its multiplier, the drawing order and layer, and the flags in force. A character that read one stopped the match.

### Changed

- Engine v2.136.0.

### Fixed

- The time played that a character reads in a round without a time limit is counted; it stayed at 0.

## [0.94.0] - 2026-12-30

### Added

- Eleven conditions characters can read, as in Ikemen GO v1.0.0: the animation and the types before the last change, the physics, the length of the animation, whether it is another character's, the jumps made in the air, the damage multiplier, the texts shown, the left and right edges of the screen. A character that read one stopped the match.

### Changed

- Engine v2.135.0.

### Fixed

- A fighter that turns to face its opponent is seen turned by the one that acts first, in the same tick, as in Ikemen GO v1.0.0.
- The size of the screen a character reads while it is thrown is counted in the lengths of the one that throws it, as in Ikemen GO v1.0.0.
- A state change that names an animation shows the fighter's own, also when it was showing its opponent's, and leaves the animation as it is when the fighter does not have it, as in Ikemen GO v1.0.0.

## [0.93.0] - 2026-12-30

### Added

- The portrait beside a life bar follows the sprites its fighter shows in place of others (`RemapSprite`), as in Ikemen GO v1.0.0: a character can change its face in a match, or that of its opponent. Kagé does both.
- A character can list these changes in its constants file (`[RemapPreset name]`).

### Changed

- Engine v2.134.0, lifebar v0.32.1.

### Fixed

- In a Turns match, the portrait of the second member and of those after follows its colours and its sprites; that of a waiting member keeps its own.
- The KO mark of the life bars is not drawn for a fighter that has no portrait, as in Ikemen GO v1.0.0.

## [0.92.0] - 2026-12-30

### Added

- Kagé, the project's third original character, a lynx ninja, plays the reference matches of teleports, shadows that act for their owner, wall jumps and a decoy: six matches the same as Ikemen GO v1.0.0 tick for tick.
- A character can show a sprite in place of another (`RemapSprite`), make a fighter its target (`TargetAdd`), write in the maps of its parent, its root and its team, and use `Clamp`, `Lerp`, `Sign`, `Rad`, `Deg`, `Atan2` and `ParentExist`, as in Ikemen GO v1.0.0.

### Changed

- Engine v2.133.0.

### Fixed

- An effect made by a helper that had coloured itself keeps that colour once the helper is gone, as in Ikemen GO v1.0.0.
- A helper bound to a fighter that pushes another is drawn at its place: it was a few pixels behind.

## [0.91.0] - 2026-12-30

### Added

- Dizziness and guard break, as Ikemen GO v1.0.0 plays them: a character can make another dizzy, which recovers faster when its player presses keys, or break its guard. Effects and sounds of our own go with them (`common/gofx`, from pictures of Kenney's Particle Pack, CC0).
- Brakk, the project's second original character, plays the reference matches of throws of several steps, dizziness, guard break, armour and red life: five matches the same as Ikemen GO v1.0.0 tick for tick.
- A character can change the volume, the speed and the priority of a sound that plays (`ModifySnd`), and play the sounds of the prefix `GO`.

### Changed

- Engine v2.132.0, character v0.44.0. A fighter held by a character of another size of screen falls at its own speed: it fell four times too slowly.

### Fixed

- The stage takes the whole of a palette effect a character gives it (`BGPalFX`, `AllPalFX`), its loss of colour, its hue and its inversion too: a screen that should turn red turned black.
- An animation whose pictures grow, turn, slide or fade (`Interpolate`, and the size and angle written in the animation) is drawn so, its shadow and its reflection too: its pictures stayed still.
- The images of a trail are drawn in the order of Ikemen GO when the character changes its priority as they show: the newest is over an older one.
- An effect is turned by the angle its character gives it (`Explod`, `ModifyExplod`).
- A hit spark whose animation gives its own transparency is drawn with it.

## [0.90.0] - 2026-12-30

### Added

- The lifebar's sounds when a fighter reaches a level of power or fills its bar, as in Ikemen GO v1.0.0.

### Changed

- Engine v2.130.0, lifebar v0.32.0, snd v0.9.0. The flags a character gives with AssertSpecial, to itself, to another or to the whole match, are held and forgotten when Ikemen GO v1.0.0 does.

### Fixed

- The life, power, guard and stun bars end at the same pixel as in Ikemen GO v1.0.0, and move by one pixel of the window: they moved by steps of a 320x240 screen, three pixels in a 1280x720 window.
- A sound of 24 bits is heard, as in Ikemen GO (snd v0.9.0): two of the sounds of its own lifebar are.

## [0.89.0] - 2026-12-30

### Changed

- Engine v2.129.0, lifebar v0.30.0. The fights are the same; Reset Positions in a later round, where a mode offers it, no longer has the characters forget the rounds already won.

### Fixed

- A character that hides the bars of the screen, for all or only its own, during a super or an introduction for instance, now does so, as in Ikemen GO. The calls and the combo counters stay.
- A stage, a foreground or the shadows a character hides show again while a pause holds that character, as in Ikemen GO.

## [0.88.0] - 2026-12-30

### Changed

- Engine v2.127.1.

### Fixed

- The sound of a super move comes from the middle of the screen, as in Ikemen GO, not from the side of the character.
- The last sound of a helper that ends in the same tick (a drone that explodes) is heard from where it was.

## [0.87.0] - 2026-12-29

### Added

- The texts a character writes on the screen (`Text`, `ModifyText`, `RemoveText`), in the fonts of the lifebar.

### Changed

- Engine v2.127.0, lifebar v0.29.0. Replays saved by an earlier version are refused (`ReplayFormat` 27).

### Fixed

- A text of a lifebar with a negative scale turns each letter over at its place, instead of being written backwards.

## [0.86.0] - 2026-12-29

### Added

- A match can end in a draw: the results then say "Draw game". In a run, a drawn match counts as lost.
- A mode can allow no drawn round (`rules.noDraws`), as the survival modes do.

### Changed

- Engine v2.126.0. Replays saved by an earlier version are refused (`ReplayFormat` 26).

### Fixed

- A match allows one drawn round, none in the survival modes, as in Ikemen GO v1.0.0; after it, both sides win a drawn round, and both teams that take turns lose their fighter. Two such teams knocked out together each round never ended their match.

## [0.85.0] - 2026-12-29

### Added

- The points of a match, as Ikemen GO v1.0.0 counts them: those of the first attack, the counters, the damage, the combos and the wins, and those a character gives itself. In a run, a fight won adds its points to the next one's. In teams that relay or take turns, only the characters' own points count for now.
- In a run against the computer, a match won without losing a round gives 30000 points, and 10000 more for each such match just before it; the first match of a run gives it only if it has more than one round. Teams that relay or take turns do not get it yet. Ikemen GO v1.0.0 has this bonus in its files but never gives it.
- After a fight lost then continued, a run keeps its points and its time, where Ikemen GO v1.0.0 loses most of its points one fight later.
- A lifebar shows its points, match number, run time, computer level and wins, in the game modes it lists.
- Kakou gives points of its own (`character-kakou` v0.8.0), and a match recorded on Ikemen GO v1.0.0 checks them at every tick.

### Changed

- Engine v2.125.0, lifebar v0.28.1. Replays saved by an earlier version are refused (`ReplayFormat` 25).
- `MatchNo` tells a character the number of the fight in the run; it read 1 always.
- A replay holds what its match took from the fights before it: the match number, the points, the time and the wins.

## [0.84.0] - 2026-12-29

### Added

- A sound of a move plays as in Ikemen GO v1.0.0: its volume, its speed, its repeats, its priority, and the side of the screen it comes from, which follows the fighter. A hit is heard from the fighter hit.
- `SndPan`: a move can send its sound from one side to the other while it plays.
- The echo of a K.O. for the characters that ask for one.

### Changed

- A sound that must stop when its fighter is hit or changes its move does. A round that ends stops every sound, as in Ikemen GO.
- On the web, the sounds and the music wait with the match while the tab is hidden.

### Fixed

- On the desktop, a storyboard's music with loop points, a start position or a speed could, rarely, stop the game: the library that plays the sound gave Go a number in place of an address. It no longer goes that way.
- A helper's sounds have channels of their own: they no longer cut those of its player.
- The volume a dialogue names for its sound is used, and the sound comes from its fighter.

## [0.83.0] - 2026-12-29

### Added

- `Zoom`: a move can have the match seen from nearer for a moment, as in Ikemen GO v1.0.0. Only the picture changes: the fighters, the camera and the edges of the screen stay where they are.

### Changed

- A body that hits the ground raises a flat ring, as wide and as long as in Ikemen GO v1.0.0, where a glow showed too low.

### Fixed

- The shake, the colour and the palette effects a helper asks for are no longer lost when the helper acts before its player.
- The trail of a helper is no longer drawn on its player.
- Skipping the intros ends the effects of the screen: shake, colour, palette and zoom.
- The spark of a hit is where the fighter is drawn: a blow that jumps as it lands had its spark too high.

## [0.82.0] - 2026-12-29

### Added

- `ModifyProjectile`: a character can change its projectiles in flight, their speed, their angle, their hit.
- A projectile is drawn at its angle (`projangle`).

### Fixed

- `BGPalFX` and `AllPalFX` running together combine, on the stage, instead of the last one replacing the other. `AllPalFX` is over a fighter's own `PalFX` too, and over the lifebar, the hit sparks, the afterimages, an `EnvColor` and what the stage leaves bare; its `color`, `hue` and `invertall` are drawn on the sprites.
- A palette effect that lightens and darkens the stage at once does both: the addition was not multiplied.
- The trail of a fighter that leans, or that `AngleDraw` resizes, leans and has the size of the fighter.
- When a fighter starts to attack while another already attacks, the one that attacked first stays in front for that tick, as in Ikemen GO v1.0.0.

## [0.81.0] - 2026-12-29

### Added

- 3D characters have what sprites have: a shadow and a reflection, the trail of afterimages, the palette effects, transparency and rotation. Their helpers and effects can be 3D too.
- A 3D character whose model asks for it is drawn as a cartoon: flat tones and a dark outline.

### Changed

- The light on a 3D character comes from in front of it, whichever side it faces.

### Fixed

- A 3D character is drawn at the size its files give (`[Size]` and `localcoord`), as a sprite is.

## [0.80.0] - 2026-12-28

### Added

- Small clouds of dust under a fighter pushed back on the ground or landing from a jump, as in Ikemen GO v1.0.0, and those a character asks for itself (`MakeDust`). The drawing is our own.

### Changed

- Engine v2.119.0.

## [0.79.2] - 2026-12-28

### Fixed

- When a super stops the time, the opponent, the effects and the lifebar go dark with the stage, and only the one who does the super stays bright, as in Ikemen GO v1.0.0. Before, only the stage went dark. A super that says how dark (`brightness`) is obeyed, and the darkness starts and ends on the same frame as in Ikemen GO.
- The sparks and the dust every character shares keep their size whatever the size a character is drawn for: they were four times too small with a high resolution character.
- The trail behind a fighter no longer ends a few frames early after a hit.
- The hit counter of the lifebar changes on the same frame as in Ikemen GO, with the damage of the hit it counts: it was a frame early, and showed "5 HITS" with the damage of four. The part of the life bar that shows what a hit took waits from the same frame too.

### Changed

- Engine v2.118.0.

## [0.79.1] - 2026-12-28

### Fixed

- A character that stops its voice and starts another at the same moment is heard: the new voice was cut (Blanka, Bison, Sagat, Honda, Seiya, Homer, Ice Ryu and others).
- In the slow motion of a KO the camera follows the fighters on every frame, as in Ikemen GO, instead of waiting for the next step of the fight.
- Engine v2.116.0: the moves of twenty more characters, 80 matches recorded on Ikemen GO v1.0.0, play the same on every tick. Among what changed: the damage of a projectile is that of the moment it is thrown, a super that stops the time no longer strengthens the enemy its own first moment hits, and a helper made as a player stands on the screen as one.

## [0.79.0] - 2026-12-28

### Added

- What characters say to each other before a fight is shown (Ikemen GO's `Dialogue`): their portraits, which move while they talk, their names and their words, typed letter by letter, natively and on the web. The bars are hidden meanwhile, as in Ikemen GO. The button a shows a line whole, then goes to the next one; b, c, x, y, z and the keyboard's start key go straight to the fight; a pad's Start opens the pause menu, as in any match. Before, "ROUND 1" stood alone, 17 seconds with Kung Fu Man ZSS against Kung Fu Man.
- A screenpack may draw it its own way (`screens/dialogue.json`, screenpack v0.19.0).

### Changed

- Engine v2.115.0, lifebar v0.28.0. Replays saved by an earlier version are refused (`ReplayFormat` 24).

### Fixed

- A dialogue lasts as long as in Ikemen GO v1.0.0 when it writes a character's name, and what it asks of the fighters (a state, an animation, a variable) is done.

## [0.78.0] - 2026-12-28

### Added

- The effects a character names with `GO` before their number, as the number over a fighter that a Tag change brings in, are drawn when the game folder has them: those the lifebar names (`fx1` to `fx3`), else `common/gofx/gofx.def`, where the files of Ikemen GO's `data/gofx` go. OpenKakutou ships none: without them nothing is drawn, as before.

### Changed

- Engine v2.114.0. 264 matches recorded on Ikemen GO v1.0.0 are played as there on every tick, with moves, teams and situations that no match showed before.
- Five bugs of Ikemen GO v1.0.0 are corrected, as in its development version (the engine's `docs/departures.md`, roadmap decision 058). The one a player meets: a guard holds as long as the attack says, most often longer than before. A hit that throws into a state and a plain hit both land, a reversed attack hits nobody else, a second attacker is not held back a tick, and the nearest enemy is the right one for a high-resolution character.
- Replays saved by an earlier version are refused (`ReplayFormat` 23): the fights are no longer the same.
- `-maxpowermode` keeps the power full for the whole match, in every round, as Ikemen GO does: it only filled it at the start of the first one.

### Fixed

- The combo counter shows the hits, the damage and the percentage of Ikemen GO v1.0.0: the hits a move adds (`HitAdd`), and a blow that counts for several (`numhits`), are in it.
- A character with a drawing offset of its own (`size.draw.offset`: Bowser, Donkey Kong, Megaman, Mai, Lee Rekka...) is drawn where Ikemen GO draws it, up to 5 pixels from before, with its helpers, shadow, reflection, afterimages and hit sparks. The effects bound to it are on it.
- The spark of a hit that a character's helper gives is at the helper's own place and turned as it is, no longer moved and turned as its character.
- The afterimages of a character that moves its drawing (`Offset`), and the helpers that do, follow it.
- A helper bound to a fighter that another pushed is drawn at the place Ikemen GO gives it.
- From the second round of a team match on, and for every fighter of a Turns team after the first, the common effects end when they should and those Ikemen GO does not have are not made.
- A team starts with the power it is given; it started with none.
- The second fighter of a Turns team wears its own palette from the start when its sprites are of the old format (SFF v1).
- The sound of a KO and of a super move's pause are heard.

## [0.77.0] - 2026-12-27

### Fixed

- The end of a round is Ikemen GO v1.0.0's: a KO in the very moment the time runs out counts as a KO, a blow just after it still changes who wins on life, and lives are compared as a share of each fighter's full life.
- When the time runs out, the poses and the next round come on the right picture, no longer a sixtieth of a second late.
- The fights follow the rules of Ikemen GO v1.0.0 that were still missing (engine v2.113.0), among them:
  - when two attacks touch each other and one is a throw, the throw or the attack lands, no longer both without the throw;
  - an effect that a character makes move with the player's keys walks, jumps, crouches and guards;
  - characters that give their commands other buttons (Eko, Koichi Hirose, Rohan Kishibe) answer to the right ones;
  - a fighter on the ground that a hit throws up starts from the right height;
  - damage, defence and the push between two fighters are computed with the same precision.
- The camera follows what a character asks it to follow besides the fighters, as a ghost sent across the stage.
- A projectile that looks for the wall stops where the camera can go, no longer far behind it.

### Changed

- Replays saved by an earlier version are refused (`ReplayFormat` 22): the fights are no longer the same.

## [0.76.0] - 2026-12-27

### Added

- The screen shakes on the hits that ask for it, from the picture after the hit, as in Ikemen GO.
- The messages "Clutch", "Special" and "Hyper" of the lifebar at the end of a round, when the round was won that way.

### Changed

- On a stage with music, characters that act at random no longer play the same match as before: starting the music takes one of the random numbers they share, as in Ikemen GO v1.0.0. Replays saved by an earlier version are refused (`ReplayFormat` 21).

### Fixed

- Stages are drawn as in Ikemen GO v1.0.0 where they were not:
  - layers that fade, turn or grow between two images of their animation do so (Dark Sakura Hive stayed bright red, the sky of DBCV Fantasy Ruins never darkened);
  - the thin lines of a floor in perspective are whole, no longer broken into dashes;
  - the fighters stand on a bridge or a boat that sways, no longer a few pixels off it;
  - a coloured shadow is as dark as there, and slants when the stage asks for it;
  - the animated parts of a stage no longer run 1/60 s ahead.
- The slashes and other effects a character draws stay on the screen while its hit stops the fight, instead of vanishing as they touch.
- An effect tied to its character for a moment no longer moves a sixtieth of a second late, nor starts too high.
- An effect a character turns upside down (`vfacing = -1`) is drawn upside down.
- "Counter hit" comes back on a second counter, also when the other had just begun its attack.
- The screen shake of a character drawn in high resolution has the right strength.
- A fighter whose blow lands is held on the right picture while both freeze: Kung Fu Man's strong punch showed the swing, not the arm out.
- The trail of ghosts behind a fighter has its right colours when the character asks for a half addition (`trans = add1`: Demitri's were pink and too bright), and its ghosts are as many, and as far back, as in Ikemen GO v1.0.0.
- A lifebar that brings a TrueType font shows its names and its timer in it, no longer in the game's pixel font, too large and over their plates.
- A lifebar that cuts its portraits to a window (`face.window`) shows them cut.
- The last ten seconds of the timer pulse closer to Ikemen GO: one sixtieth of a second apart, no longer two.

## [0.75.0] - 2026-12-27

Fights follow the last stable release of Ikemen GO, v1.0.0, no longer a development version of November 2026 (engine v2.111.0).

### Changed

- A fighter who has just been hit acts one tick (1/60 s) later: the earliest counter-attack comes out a tick later, so some exchanges end otherwise. The lifebar's "Reversal" message follows (`common/functions.zss` of v1.0.0).
- A throw, or another move that puts a fighter in a state of its own, misses one protected by an armour or a parry (`HitOverride`): it used to connect.
- Near the edge of the screen: who hits is pushed back the whole distance, and a fighter held in the corner lets the other out over several ticks, no longer at once.
- On the tick a fighter jumps or lands, its body keeps the width it had: the two stand a few pixels off from where they stood before.
- Replays saved by an earlier version are refused: they would play another match (`ReplayFormat` 20).

### Fixed

- After some throws given in reply to an attack, the victim fell through the floor and never came back.
- An attacker caught by a counter falls as the counter says, no longer as the last hit it had taken did.
- A fighter thrown off the screen by a move that lifts the screen's edge stays inside the stage.

## [0.74.0] - 2026-12-25

### Fixed

- The Capcom vs SNK 2 stages (Aomori and the three London ones) are clean, on the desktop and on the web: the signs read, the lanterns have their faces, the flags their crosses. Their textures were smeared, as in Ikemen GO since January 2025, which applies a texture transform of these models that it ignored before; it is left out here. No other stage changes.

## [0.73.0] - 2026-12-25

### Changed

- Engine v2.110.0: the same matches for up to 3 times less processor time, which slower machines and heavy characters gain from most. On the web, a tick of Mai (XIII) against herself takes 5.3 ms instead of 17.5, Ash 2.1 instead of 4.6, C18 0.6 instead of 1.9 (processor time in Node, without the drawing). Replays keep their format.

## [0.72.0] - 2026-12-25

### Added

- The end of a round says how it was won, on the desktop and on the web: the lifebar's "PERFECT!!", "CLOSE ONE..." (a win with little life left), and its messages for a special, a hyper, a throw, a guarded blow, the time, a suicide or a partner's blow. The win icons under the bars know the last kinds too: a partner's blow and the close win.
- The lifebar's own calls for a team's win (both names after a Simul or Tag win), for a player against the computer (`ai.win`, `ai.lose`), and for the final round after a draw. In Survival the round call goes on from fight to fight ("Round 3" in the third).
- What a stage leaves bare, the edge a screen shake uncovers among it, has the stage's own colour: its `bgclearcolor`, or magenta when it writes `debugbg = 1`, as in Ikemen GO. 116 of the 676 real stages we read write it; where their art does not fill the screen (Satan Stadium, Dr. Gero's lab) a strip that was black is now magenta, as there.
- A fighter that hides the stage during a move (`NoBG`, `NoFG`) does so: the view behind it is black. The stage stayed.
- Old stages that draw their fighters at another size do so, and the screen's edges follow (`[Scaling]` `topscale`: smaller on the bonus stages of Street Fighter II, much larger on Strange Beach). A stage with open depth bounds draws them at the depth they start at, players 3 to 8 at that of player 1 or 2: the fighters of SMStage stood below the screen. MUGEN 1.0 and 1.1 stages ignore `[Scaling]`, as in Ikemen GO.

### Changed

- Engine v2.109.0. Hits follow Ikemen GO more closely: helpers can be hit, held and thrown, a combo is limited by its juggle points and chain ids, the nearest fighter is hit first, a fighter keeps every target it holds. 58 of 60 recorded matches are the same as Ikemen GO's on every tick (38 before). Many matches play differently.
- Replays saved by an earlier version are no longer listed (format 19): this engine would play another match from them.
- Lifebar v0.26.0, which paces the calls of a round as Ikemen GO does: the "WINNER!" banner comes in with the end of the K.O., 60 ticks sooner than it did with the default lifebar.
- Stage v0.41.0: a stage's `.def` is read once, as Ikemen GO reads it. The names and authors of the 676 stages are unchanged.

### Fixed

- A long match between characters whose helpers make helpers no longer takes more and more memory (Felicia against Baiken: 7 MB a second).
- The win call shows on the tick it does in Ikemen GO: it was one tick late after a KO and two after a time over, whose own call and win icon were one tick late.
- The kind of a win is the blow that took the last life. It was read ten ticks later, when another hit could have replaced it, and a fighter that fell in its opponent's own states without being hit counted as a suicide.
- After a skipped intro the round call waits for the end of the skip's shutter, as the fight does.
- Stage layers that follow another one (`positionlink`) stand where Ikemen GO puts them: the boatman of Adon's river is on his boat, he was above the screen. A layer with a `maskwindow` is cut to it, and an animation number written twice plays its first block (XXNEZUMIXX).
- On the web, a stage of your own folder whose sprites are named from the game's folder (`spr = stages/x.sff`) is loaded instead of refused, and a file that only mentions a stage's section in a comment is not taken for a stage, on the desktop neither.

## [0.71.0] - 2026-12-25

### Changed

- Lifebar v0.25.0: a lifebar's animated sprite is scaled, turned and blended between two frames as its action's `Interpolate Scale`, `Angle` and `Blend` lines say, on the desktop and on the web, as in Ikemen GO: the "1" of VHD's round call turns in, the FIGHT! of Citrix and Infinite Dream grows and fades. Infinite Dream no longer shows a second "Round 1" in the built-in font.
- Character v0.43.0: a character's `.def` is read once, as Ikemen GO reads it. The names, authors and default palettes of the 717 `.def` files of our collection are unchanged; elsewhere, an author written `"A; B"` ends at the `;`, and a `[Palette Keymap]` number that is no palette gives palette 1. A command time followed by other text (`time = 12f`) is the number written, 12, instead of the default 15 ticks.

### Fixed

- On the web, blows are heard: the page never loaded the game's common sounds (`common/common.snd`), where a hit's `hitsound` and `guardsound` are unless the character gives its own, and played none of them. The round announcer's voice (the lifebar's sounds) and a sound that cuts another on its channel (`channel`, `lowpriority`, `StopSnd`) are heard too, as on the desktop.
- The title's menu follows the `order` and `hidden` lists of the screenpack, on the desktop and on the web: a screenpack can put modes first and hide others, Replays, Options or Quit. It showed every entry in its own order. Only the team menu read them. Screenpack v0.18.0.

## [0.70.0] - 2026-12-25

### Added

- The picture fades to black before a round ends, over the `fadeout.time` of the lifebar, as in Ikemen GO, on the desktop and on the web. A button pressed in the win poses goes straight to it.
- The side at home: characters that ask for it (`IsHomeTeam`) get Ikemen GO's answer in each mode, player 2 where a person fights the computer (Arcade, Free Battle, Survival, Time Attack, the co-op runs, the demo), player 1 in the others. Some turn their own computer play on by it, such as CvS Haohmaru. The rule is in `docs/modes.md`; a replay keeps the side it was played with.
- The mannequin has an AI of its own (states gated on `AILevel` in its `.cmd`, a walk-up state of its own in its `.cns`): it comes closer, attacks in reach, guards or steps back when attacked, waits now and then, chains after a hit, and plays harder with the level. Against a player who stands still, level 4 wins 20 rounds of 20 within a minute; a player who chains jab, cross and kick beats it in about 4 rounds of 10, and seldom at level 8.
- The mannequin has a sweep (down and a), a jump kick (a in the air), a throw (b, close, nothing guards it), a dive (quarter circle forward then x) and a chain (jab, cross, kick, each landing), with the game's own hit sparks and sounds (the web does not play those sounds yet), a move list for the pause menu (`movelist.dat`) and the moves with their keys in the page's controls, in English and French.

### Changed

- Engine v2.108.0. After a KO the win poses last as long as in Ikemen GO; characters that draw a body over another show the right one (GohanZ2 is dressed); a throw lets go of the right fighter; `docs/slow-motion.md` of the engine has the round's end.
- The next round, or the results, comes as soon as the round is over: the finished round used to stay two more seconds on the screen.
- Replays saved by an earlier version are no longer listed (format 18): this engine would play another match from them.
- A 3D stage costs a fraction of the time a frame, in the native and the web games: only the parts that move are computed and sent to the graphics card, instead of the whole model at every tick. On the web, cvs2aomori's model takes 1.0 ms a tick instead of 7.7, Permafrost's 0.4 instead of 2.7, Face the Surging Waves' 0.4 instead of 1.9 (processor time in Node). The pictures are the same.
- On the web, a match between 3D characters is drawn 1.7 to 3 times as fast in a browser without a graphics card: their bodies are drawn with the rest of the match instead of on a picture of their own copied at each frame, and only where they are.
- The mannequin's damage is higher (jab 40, cross 60, kick 80, crouching punch 40) so that a round lasts 20 to 40 seconds.
- The desktop game draws the second palette of a 3D character in a mirror match, as the web does.
- On the web, a match on a stage made of a 3D model starts without a frozen page: the model is read in short steps between which the page lives, and its loading bar moves. Measured in Chromium on a real GPU, the longest freeze after the match is asked goes from 0.5 to 1.5 s down to 0.12 to 0.27 s on three stages; the heaviest, cvs2aomori, shows its first picture 0.5 to 1.2 s later. Ten stages compared before and after: no pixel differs by more than 8 out of 255.
- On the web, a new match waits behind the loading bar until its files are read, instead of playing its first ticks behind a blank picture.
- A 3D stage's geometry is read two to three times faster, natively too (Prison Tower - Hall: 0.70 to 0.21 s).
- Lifebar v0.24.0 and character v0.42.0: a lifebar's animated sprite follows the `Interpolate Offset` lines of its action, so the default lifebar's FIGHT! flies in from the corners and out again as in Ikemen GO (`Interpolate Scale`, `Angle` and `Blend` are computed by the library but not drawn yet). A lifebar that names one of the fonts Ikemen GO keeps in its own folder (`default-3x5.def`, `default-3x5-bold.def`, `debug.def`) is no longer told its font is missing.

### Fixed

- The computer no longer plays the same match every time: the random draws of a match start from the clock, taken once when the game starts, and run on from one match to the next, as in Ikemen GO. They always started from the same value. A replay keeps its own.
- The mannequin's knocked out body lies down at once. It rose and fell again, and the round then waited 15 seconds on the KO before the win pose, on the web and the desktop.
- On the web, blows show their hit sparks: the page never loaded the game's common ones (`common/fightfx.air`, `common/fightfx.sff`), whatever the character.
- On the web, a sprite that adds its light, or a frame that darkens what is behind it, is right when a layer of the lifebar is under it: it was drawn on a black patch, or did not darken.
- The mannequin's move list shows the dive with the direction icons instead of the letters QCF, and the camera of the dojo follows a jump: the fighter's head left the screen.
- A hit that burns or freezes its victim colours it, and its reflection on the floor takes the same colours (grey, hue and inversion were left out of it, and helpers' reflections were never coloured): the victim of Sanji's kick turns yellow. Nine pictures beside Ikemen GO: 93 % of the pixels equal before, 98 % after.
- A flash that fills the screen (`EnvColor`) hides the life bars and the shadows and leaves what is drawn on top of it, as in Ikemen GO.
- An effect placed on the screen, such as Kira's meter, no longer moves when the screen shakes.
- A fighter pushed by another is drawn where it stood on the tick after, with its shadow, as in Ikemen GO: the picture ran a step ahead. With the lines above, the film of Kira against Kung Fu Man is the same picture as Ikemen GO's on 990 ticks of 990 (966 before), Dark Phoenix's on 575 of 636 (568 before).
- The edge of the picture that a screen shake uncovers is black, not dark blue.
- The mark of a round won comes with the winner's pose; it came when the round was over.
- The round and fight calls showed one tick before the real program's (Ikemen GO steps them before it counts the intro down, `system.go:3335-3341`; the game stepped them after): they, their sounds and the KO call now see the clock and the result of the tick before.

## [0.69.0] - 2026-12-25

### Fixed

- The blends a frame writes itself are drawn with their weights: `S` subtracts, `A1` adds over a halved background, `AS<source>D<destination>` mixes both, for fighters, helpers and explods, natively and on the web. Shazam's intro was a black screen without him: it shows as in Ikemen GO (7 to 45 % of the picture the same before, 93 to 99 % after, over eight ticks).
- Shadows and reflections closer to Ikemen GO's, in the native and the web games: an explod's and a projectile's own (`shadow`, `reflection`, `projshadow`, `projreflection`), a fighter's under a blended frame (the shadow is as faint as the frame lets the stage through), a fighter being hit drawn shaking with its shadow and reflection, a helper's own `size.shadowoffset`, and the colour, intensity, offset and scales of `ModifyShadow` and `ModifyReflection`.

## [0.68.0] - 2026-12-25

### Fixed

- On the web, the letters of the pause menu, of the title's "Press start" and of every text drawn after the loading indicator were unevenly spaced ("Cont inue"): the indicator left the canvas centring the text, so each glyph was drawn centred on its place instead of from its left edge. The painter now says "left" itself.

### Changed

- The game draws its screens with the screenpack library's `view` (screenpack 0.17.0), the layout the screenpack editor and the screenpack viewers draw with, instead of a copy of its own (`native/internal/ui` keeps what is the game's: the screenpacks of its folder, the state of each screen taken from the flow, its sounds and its music), natively and on the web. The screens are the same pixels as before for the same screenpack (checked on the title, the select, the stage select, the match setup, the versus, the options, the error), and a frame still allocates nothing.
- The screenpack the game ships is the library's default of 0.17.0: the red and blue look (player 1 red from the left, player 2 blue from the right, slanted shapes), with the winner's colour on the results, continue and victory screens, a grid cursor marked 1P or 2P, and a name that shrinks to fit its plate.
- The results screen is given the side that won, and the continue and victory screens the side that runs the ladder (`Flow.RunSide`: the first side a mode does not give to the CPU, player 1 in every built-in mode).
- The options screen's `tabs` part is gone from the default screenpack (the game shows options as a list of pages, a screen each); a screenpack that still has one loads, the part ignored.

## [0.67.0] - 2026-12-24

### Added

- The web game can be played at once: it ships with a character, a stage and a lifebar that are ours to give (the CC0 mannequin, a dojo at dusk drawn by a script, the test lifebar), copied and listed by the build (`scripts/prepare-demo-content.mjs`), no longer an empty list. The page used to open on "No characters found".
- On the web, "Your own characters" opens a folder of the visitor's computer: a game folder (chars, stages, lifebars), one of those folders, or one character's folder. It is read in the browser and sent nowhere; what is found is added to the roster, and what cannot be loaded is named with its reason while the rest plays.
- On the web, "Quick match" is the first entry of the menu: the fighters, the stage, then one round of a minute against the computer (a mode file the site lists in `mode-manifest.json`, mounted before the flow starts).
- The controls (two players on one keyboard, a gamepad, the menus and the pause) are shown beside the game, with a note that a keyboard or a gamepad is needed because there is no touch control yet.
- The web game keeps its settings from one visit to the next (rounds, time, difficulty, volumes, appearance): the core hands the files it writes to the page with the frames, as it does for the best times, and the page mounts them back.

### Changed

- The mannequin walks: its commands lacked `holdfwd` and `holdback`, so the walk was entered with a speed of nothing, and the computer, which walks to its opponent the same way, never reached it: no blow landed in either direction.
- A folder the visitor opens with one character definition is that character, whatever its name; with several, the one named like the folder, else the visitor is told which to choose from.
- The page is titled OpenKakutou, with the version of `package.json` (it said "Quick Versus - v0.1.0").
- A 3D character wears the palette its fighter has: the palettes of a character of a model are the material variants of its model, so in a mirror match the second mannequin wears the blue and yellow one (on the web; the desktop game still draws the first).
- A manifest entry's portrait, which nothing read, is optional.

## [0.66.0] - 2026-12-24

### Added

- The round starts dark and fades in over the lifebar's `fadein.time` (30 ticks, black, by default), as Ikemen GO does, natively and on the web (lifebar 0.23.0).
- The lifebar's red life bar shows what a hit took that a fighter can win back (engine 2.107.0, `Context.RedLife`).

### Changed

- The KO slow motion is the engine's (2.107.0: the frames of each tick, the round's clock counting frames; explods of `removetime = -2` end a tick sooner; an animation element of no time lasts no time), read from the lifebar's `slow.time`, `slow.fadetime` and `slow.speed`.
- Replays saved by the previous version are refused (their format version is now 17: engine 2.106.0 evaluates every HitDef parameter in Ikemen GO's order, so a Random in one draws as often as there).

### Fixed

- The screen shake (EnvShake) moves the picture the way Ikemen GO moves it: up by the shake's offset, not down (Kira's intro, ticks 187 to 204: the picture was drawn on the opposite side every tick; her film went from 902 to 920 of 990 pictures the same).
- The KO call of a lifebar with an `ikemenversion` (the default lifebar's 1.0) is no longer delayed by the 10 ticks only a MUGEN lifebar has (lifebar 0.22.0): its K.O. letters leave on the tick Ikemen GO's do.
- The layers of a stage written for an old MUGEN version (no `mugenversion` 1.0 or 1.1 and no `ikemenversion`, 19 of the 58 stages of the collection) scroll against the floored camera as Ikemen GO draws them, instead of a pixel or two off whenever the camera is between two whole numbers (stage 0.37.0; Dark Phoenix's film: 330 to 516 of 636 pictures the same).
- The "NICE COMBO" (and the other combo messages) of the lifebar shows after a KO that ends a combo, on the tick Ikemen GO shows it: the combo ends when the knocked out fighter lies on the ground (engine 2.105.0).
- The KO slow motion lasts as long as in Ikemen GO: its time counts simulation ticks, not frames, so the KO letters of a lifebar (SFZ3's, 30 to 40 ticks too long) leave on the tick the real program's do. A replay now plays the slow motion of its lifebar instead of the defaults.

## [0.65.0] - 2026-12-24

### Added

- On the web, a stage made of a 3D model (the `.glb` stages) shows its model, as the native game does: the file is fetched only when a match on that stage is prepared, the browser decodes its images, and everything is freed when the match ends.

### Changed

- The fight follows engine 2.106.0: the parameters of a HitDef are evaluated in Ikemen GO's order, a fighter's Width edges keep its body inside the screen, and the camera follows the edges of the fighters' bodies (their Width), not their points. A replay saved before plays another match (replay format 16).
- The start of a match is shorter, natively and on the web: a character's sounds are decoded when they are first played (and a few each tick in the first seconds of the match) instead of all at the start, and character files are read at their size. Measured natively on a heavy character, the start went from 0.5 to 1 s to 0.2 to 0.3 s, with a third of the memory allocated. A creator's broken sound is now found when it is first played, not at the match's start.
- On the web, a stage's sprites are decoded in a worker, off the page's main thread, and their textures are uploaded as they arrive: while a match loads, the page no longer freezes for the 100 to 280 ms each big sprite took (the tasks over 100 ms in the loading of Otherworldly Forest went from 11 to 16 down to 2 or 3). Where the browser has no worker the sprites are decoded in the page, as before. The sounds of a character a match has just loaded are not decoded a second time.

### Fixed

- On the web, a match whose lifebar has no font or no calls shows the game's own names, timer and calls ("Round 1", "Fight!", "KO"), as the native game does: the calls were missing and the texts in the browser's font.

## [0.64.0] - 2026-12-24

### Changed

- The first round of a one-round match shows the call the lifebar has for it (`round.single`, "GET READY" in some lifebars) instead of "ROUND 1", and the round, fight, KO and win calls are drawn with all their layers: a "FIGHT!" made of four pieces no longer shows its first piece only.
- Characters whose sprite sheet (version 1) has sprites that link to another are drawn with the right sprites and colours, as Ikemen GO draws them (74,029 sprites of 394 of the 562 characters tried), through sff 0.12.0: Hiryu's, Blanka's and Mai's intros show their own costume colours, also with their second palette. A sprite whose palette bank does not exist is drawn with the first bank instead of being left out. Bitmap fonts that name several sprite files are read.
- The lifebar follows lifebar 0.19.0: the trailing life waits while a fighter is hit as in Ikemen GO (the game tells the lifebar each tick whether a fighter is getting hit), the combo's text shows the damage in percent and shakes when the hit count changes, and the lifebar's layers are painted among the match's sprites in Ikemen GO's order (a lifebar element on layer 0 is under the fighters, layer 2 over everything), in both builds.
- On the web, a match loads faster and holds less memory: a character's sounds travel from the game core as one block of bytes instead of JSON numbers (a heavy character's load fell from 2.5 s to 0.4 s in the core's own test, and its reply from 91 MB to 20 KB), and the memory of a match is freed when the match is left instead of when the next one starts.
- On the web, a match being loaded shows a loading bar that fills as the stage's sprites are decoded, instead of the screen the match was started from.
- On the web, a stage's sprite sheet and music are looked for as the native game looks for them: beside the stage's `.def` first, then from the content root, in a subfolder as written in the `.def` (a `bgmusic = sound/theme.mp3` is found). The game core names the files to fetch.
- The lifebar of a match is composed by the lifebar library instead of a copy in the game, so the game and the lifebar viewer draw the same list. The lifebar now shows the colour effects (tints), slanted bars, blends and shifted bars its fight.def asks for, in both builds.
- The lifebar shows Ikemen GO's action messages ("First attack", "Counter hit", "Just defended", "Danger"...) in a match that is neither Tag nor Turns.
- The fight follows engine 2.103.0: in a match of several rounds each fighter starts the next round with the power it ended the last with, the tick after a KO counts on the round's clock, and the lifebar's `over.hittime` and `over.forcewintime` are the round's. Replays saved by the previous version are refused (their format version is now 15).
- The lifebar's portrait of a fighter follows the fighter's last palette remap, as Ikemen GO draws the face again with it, in both builds.
- The round's timer counts at the pace the lifebar asks for (`framespercount`), as Ikemen GO: with a lifebar that counts every 30 ticks, 99 falls twice as fast as before.

## [0.63.1] - 2026-12-23

### Fixed

- The Windows and Linux programs are published without waiting for the macOS application, which is added to the same zip when it is built. Version 0.63.0 had no download for that reason; its changes are in this one.

## [0.63.0] - 2026-12-23

### Changed

- The fight follows engine 2.97.0 to 2.100.0: the attacker is pushed back at a screen edge, `Width` and `Height` change the size boxes two fighters are pushed apart by, and a round ends as Ikemen GO ends it. Replays saved by the previous version are refused (their format version is now 12).
- A character that changes its own colours keeps them: a transformation that remaps its palette (Dark Phoenix turning red), the colours an assistant or an explosion has of its own, the colours of an afterimage and of a thrown fighter, in the desktop game and in the browser. The palette a fighter wears is also given to the character as `PalNo`, so the common state that remaps it at the start of a round no longer puts it back to palette 1.
- In the browser, a fight that is already on screen is no longer held when a moving layer of the stage shows an image for the first time: the image is decoded and the frame is shown at once, with its sounds. The frame that opens a match is held until the stage is decoded, then shown.

- In the browser a fight now looks as it does in the desktop game: the hit sparks, the explosions and gauges that characters draw, the afterimages behind a fast fighter, colour changes, transparent and blended sprites, turned and scaled sprites, the shaking of the screen, the darkening of a super move, the shadows and reflections of assistants, and the stage's layers placed in perspective, tiled and cut as the desktop game does (stages wider than the screen included). Fighters with an offset in their animation stand where the desktop game puts them. Drawing the match needs WebGL2, which the 3D fighters already needed; without it the game says so.

### Fixed

- Dark Phoenix has her two wings of fire: a character's assistant now knows who it is, who made it and who the enemy is from its first moment, which 227 characters of a real collection read.
- The gauge Kira draws on the first moment of a fight shows its white bars; they were drawn below the screen.
- A character no longer shows effects Ikemen GO does not have (blue rings around Dark Phoenix), and the dust of a fall goes when its animation ends.
- Two computers fight as in Ikemen GO; projectiles start from the right place, throws hold their victim better, and a move entered during the freeze of a super comes out when it ends.
- A thrown fighter is drawn with its own sprites, size and palette again (a throw of Kira showed a giant Kira in place of Kung Fu Man).
- An animation shows the element Ikemen GO shows on each tick, not the one after it: Kira's arm and the other animations are no longer a tick early.
- An assistant under a transparency (Dark Phoenix's fire feathers) is drawn transparent, without the dark halo around it; a fighter or assistant that is made invisible is no longer drawn.
- The lifebar shows the name Ikemen GO shows: the character's `lifebarname`, else its `displayname`, else its `name` (Dark Phoenix showed "Phoenix").
- Playing a replay with the built-in bars (no lifebar installed) no longer crashes the desktop game.

## [0.62.0] - 2026-12-23

### Changed

- The computer fights as in Ikemen GO: it now does the special moves of its character and wakes the character's own artificial intelligence, which most characters bring. In a test of 606 fights it lands 35 hits a fight instead of 21. Lower the difficulty in the options if it is too much.
- A knocked out fighter is thrown back with the speed its character sets for a K.O. Several helpers (assistants, satellites, feathers) can hit at once, and a helper appears where its owner stood when it was called.
- Replays saved by the previous version are refused: the fight's rules changed.

### Fixed

- A character no longer plays by itself in a player's hands: many characters look for a difference between two ways of reading the buttons to tell the computer from a player, and always found one.
- A hit made not to kill (`kill = 0`) no longer kills.
- Conditions badly written by their author, in 22 characters of the real collection, no longer stop the match.

## [0.61.0] - 2026-12-23

### Changed

- Effects are made, changed and removed in the order the character asks for, as in Ikemen GO. Replays saved by the previous version are refused: the fight's rules changed.
- Characters with a very large SFF v1 sprite sheet load faster.

### Added

- One file to download on the release page, for Windows, Mac and Linux: unzip it, put your characters and stages in their folders, and start the program of your system.
- On the character select, the attack key you confirm a character with chooses its palette, as in Ikemen GO: with Kung Fu Man, the keys of a, b, c, x, y and z give his palettes 4, 5, 6, 1, 2 and 3 as his definition file says; when the other fighter of the same character already wears it, you get the next free one. Enter, Space, a pad button and a tap still confirm without choosing, and take the character's usual palettes. The palettes are kept in the replay. Windows, Mac, Linux and web (keyboard); pad and touch buttons do not choose yet.

### Fixed

- In the web version, two fighters of the same character now wear their own palettes (helpers, projectiles and effects take their owner's), instead of both wearing the first one's.
- A character's colour effects (`PalFX`) now reach its effects, helpers and projectiles, with their colour, hue and inversion, in the Windows, Mac, Linux and Android games: Ash's power gauge shows its grey "0" as in Ikemen GO, not an orange one. An effect or a helper with its own palette (`ownpal`, `remappal`) is drawn with it. The web version does not draw these colour effects yet.
- Effects, helpers, projectiles and afterimages are drawn on the layer and at the priority their character asks for, as in Ikemen GO (`layerno`, `under`, `projlayerno`, `projsprpriority`, `SprPriority`): an afterimage is drawn at its fighter's priority less 2, not just under it. In the web version, helpers and projectiles follow it; effects are not drawn there yet.
- An effect drawn with `addalpha` keeps the stage behind it as much as its second alpha says, as in Ikemen GO (the frame of Ash's power gauge shows the stage dark blue through it, not black).

## [0.60.0] - 2026-12-23

### Added

- Fighters and their helpers now cast the shadow and the reflection the stage asks for, in the Windows, Mac, Linux, Android and web games, as Ikemen GO draws them: under every fighter and over the stage's backgrounds, longer or shorter as the stage says, fading as a fighter jumps, white or black as the stage's version of MUGEN decides (Church Beach), and overlapping shadows darken twice. Shadows and reflections of effects (explods, projectiles) and the settings a character's own code gives them (ModifyShadow, ModifyReflection) are not drawn yet.
- Effects are drawn over and under one another as in Ikemen GO, in the Windows, Mac, Linux and Android game: fighters, helpers, projectiles and effects follow their sprite priority and, among equals, their age (Felicia's power gauge has its red bar over its frame again). The web version now draws helpers and projectiles, in the same order.
- A projectile is drawn at the size its `projscale` asks, a helper at the size its own `size` asks and a hit spark at its `sparkscale`.
- The default lifebar (the one Ikemen GO ships) looks like Ikemen GO's in the Windows, Mac, Linux, Android and web games: the portraits fill their frames instead of showing a tiny face in a corner, the power counter shows beside each power bar, the timer has its real size, the font of the small texts loads whatever the case of its file name, a power bar fills within its level, and a bar that grows or shrinks does so by stretching its picture where the lifebar asks it. A timer under 10 seconds reads "7", not "07", and a round without a time limit reads "o".
- A character that speeds its own animations up no longer misses the hits, sounds, effects and projectiles it sets on one of their images: half of the characters of a real collection do this, and Ranko threw none of her projectiles.
- A move asked for during the freeze of a hit comes out when the freeze ends, and a special move whose file gives it no time can be made over 15 ticks instead of one, as in Ikemen GO.
- Two fighters of the same character wear two palettes, as in Ikemen GO: player 2 takes the second one (the first of the palettes the character lists that its twin does not wear), and `-p1.color` and `-p2.color` choose them on the command line. The portrait follows. A replay keeps the palettes the fighters wore. The web version still draws both fighters with the first one's palette.
- Replays saved by the previous version are refused: the fight's rules changed.
- Numbers a character computes are rounded as in Ikemen GO, so a speed or a distance no longer drifts a hair off and changes a fight after a while; a move written twice in the commands, for the press and for the release of a button, comes out once; a fighter held in a corner no longer gives way when pushed; the fighter that acts second sees the first one already stopped by the edge of the screen; effects timed on `GameTime` start on the right tick; characters written before Mugen 1.0 no longer have a whole distance cut to the one below; a helper with a size of its own hits, is hit and is pushed at that size; the `random` of Explod and ModifyExplod moves the effect as in Ikemen GO.

## [0.59.0] - 2026-12-22

### Added

- 3D stages now move in the Windows, Mac, Linux and Android game as in Ikemen GO: 29 of the 32 stages of the real collection have animated parts (objects, flags, characters, water), which play from the start of each round and stand still during a pause or a super pause.
- A character made for another screen size is drawn at its real size in the Windows, Mac, Linux and Android game and in the web version, where it was up to 2.7 times too large (Ash XIII filled the height of the screen): its body, its helpers, projectiles, effects, hit sparks and afterimages, its hit boxes in training and with `-clsn`, its face in the life bar and its portrait on the select screen. 19 characters of a real collection are concerned, most of them from King of Fighters XIII (Ash, Kula, Athena, Mai and others), and Riesz MAAB, Chun-Li by Jmorphman, Saitama by BoyBoyz and Fujiwara no Mokou HD.
- A character is drawn at the size its own file asks for (`size.xscale` and `size.yscale`) in the Windows, Mac, Linux and Android game and in the web version, as in Ikemen GO: its body, helpers, afterimages and hit boxes. 329 of the 490 characters of a real collection ask for another size than 1, and were drawn too large or too small (Akira, Saiki and Fujiwara no Mokou HD were several times too large, Rock Lee 1.4 times too tall, Felicia and Ant Man about a tenth off).
- The characters made for another screen size fight at their real size: distances, pushing, hits, guard, throws, helpers, projectiles and effects follow Ikemen GO between two fighters of different sizes, and a round starts them where the stage puts them.
- A button pressed during the intros skips them, as in Ikemen GO.
- The air jump: a character that has one jumps again in the air.
- A fighter lying down gets up sooner when its player presses a key.

### Changed

- The fighters act in Ikemen GO's order, the attacking ones first, instead of player 1 always first: a throw by player 2 holds its victim.
- When two hits land on the same tick, the one with the higher priority wins, as in Ikemen GO.
- The screen's edges move with the fighters before they are kept inside them, as in Ikemen GO.
- Characters written before Mugen 1.0 keep the rules Ikemen GO keeps for them: they recover sooner after a hit, and their commands are read as they were then.
- Replays saved by an earlier version no longer play.

### Fixed

- A character that moves during its intro starts the fight at its place.
- A fighter thrown toward the edge of the screen stops where Ikemen GO stops it.
- A fighter hit from behind plays the right reaction.
- The scale of a character counts for the boxes that hit and are hit, its projectiles' included: Felicia's, Rock Lee's and others' were too large.
- A projectile whose damage is a calculation hurts: it took no life.
- The damage of a hit is forgotten once taken: a character that reads it took it off again at every tick.
- A move asked for on the tick a fighter gets out of a hit comes out on that tick.
- A thrown fighter starts its flight from where it is held.
- A counter (`ReversalDef`) changes both fighters' states on the next tick and counts as a contact.
- A fighter turns toward an opponent that passes behind it on the tick after, as in Ikemen GO.
- A helper that holds the round's intro (`AssertSpecial intro`) is waited for.
- The boxes of an animation changed during a tick count on that tick.
- `$` directions in commands count from the last change of any direction: Kung Fu Man's blocking works as in Ikemen GO.

## [0.58.0] - 2026-12-22

### Added

- Stages made of a 3D model now show it behind the fighters, instead of a plain backdrop, in the Windows, Mac, Linux and Android game: 32 of the 58 stages of a real collection (Crimson Chapel, Permafrost, the Marvel vs Capcom 2 stages and others) are such stages. The camera follows the fighters and zooms as it does on any other stage. The models stand still for now, and the web version does not show them yet.

### Changed

- A character with a fault that Ikemen GO refuses is refused when it loads, with a message that names the state and the fault. In a real collection this refuses four more characters, as Ikemen GO does: Etna, Tifa (Tifa-original), Eri Hasumi and Yui Kutuna, for a `! =` written with a space.
- When a character's file writes the same setting twice, the first one counts, as in Ikemen GO; the last one did. Some moves of Popeye, Robin, Hancock, Shazam, Ryo (XIII) and others play differently, as they do there.
- Replays saved by an earlier version no longer play.

### Fixed

- Pictures that a character's sprite sheet uses more than once are drawn: a plain box stood in their place. 77 characters of a real collection had such pictures, 9,414 in all (Ash, Krillin, Gotenks, Piccolo, Bowser, B. Jenet and others).
- Stages made of pictures now stand where Ikemen GO draws them, in the Windows, Mac, Linux and Android game and in the web version (where a real stage only showed in the lower right quarter of the screen): JB Jungle and XX'GARAGE'XX were drawn too low and missed the herbs and cars in front of the fighters, Otherworldly Forest repeated its trees up the sky, Dengeki Subway was almost three times too large, and the walls and floors of Training, which slope toward the middle of the screen, were missing. On the 26 stages without a 3D model, 91 to 100 % of the pixels outside the fighters and the lifebars are within a rounding of Ikemen GO's picture, still, with the camera moved and zoomed in (one stage, Nezumi, 90.6 %). A stage layer that swaps its picture during the fight now takes the fade or glow of the new picture.

## [0.57.0] - 2026-12-22

### Added

- The camera zooms as in Ikemen GO: it moves back when the fighters part and closes in when they meet, as far as each stage asks. The fighters can stand further apart on a stage that zooms out. 41 of 58 stages of a real collection zoom.

### Changed

- Replays saved by an earlier version can no longer be watched: with the new rules they would show another match.

### Fixed

- Stage layers that fade, glow or darken the picture no longer hide the match: Otherworldly Forest was a plain purple screen, and JB Jungle, Church Beach and ten other stages had a colour grading or a fog drawn solid in front of the fighters. They are mixed with what is behind them as Ikemen GO does. Some layers are still out of place on JB Jungle, XX'GARAGE'XX and Otherworldly Forest, and the web still shows real stages in a part of its view only.
- The fighters start each round where the stage says, at its start zoom: 24 of 58 stages of a real collection ask for another place than the one always used so far.
- On stages that ask for a vertical tension, the camera frames a jump as Ikemen GO does.
- The camera is Ikemen GO's on every frame of five recorded matches: it no longer runs one tick ahead when the fighters push each other.
- Hit effects and super effects are placed as in Ikemen GO: one fixed to the screen stays there while the camera moves and zooms, one attached to a fighter stays on its side when the fighter turns.
- Felicia can be played: a match against her asked for a hundred times too much computing.

## [0.56.0] - 2026-12-22

### Changed

- Replays saved by an earlier version can no longer be watched: with the new rules they would show another match.

### Fixed

- The camera follows a fighter who jumps, as in Ikemen GO: the stage and the fighters move down on the screen, by the amount each stage asks for. On stages that ask for a vertical tension the amount is not Ikemen GO's yet.
- The camera keeps moving during the slow motion of a KO, and holds still while a character freezes it.
- Trunks SSJ1, ROBO-KY MK-II, Saiki, Emma Frost and Etna no longer stop the match with an error, and a character Ikemen GO refuses is refused when it loads, with the reason, instead of during the fight.
- Blocks of a character's files that Ikemen GO ignores, because their header is not closed, are ignored here too: 98 characters of a large collection had some.
- Characters that widen themselves near the edge of the screen measure their distance to it as in Ikemen GO.
- The combo counter counts as Ikemen GO's: a blocked hit no longer counts, a guard ends the combo, and in team matches partners taking turns make one combo.

## [0.55.1] - 2026-12-22

### Changed

- Replays saved by an earlier version can no longer be watched: with the new rules they would show another match.

### Fixed

- A character no longer flies away for ever after hopping back (back, back), which left the match without an end: Cloud, SolBadguy, Poison, B.Jenet, NeoChunLi and Luffy, among others.
- The victim of a throw no longer stays frozen for the rest of the match against characters that throw through an invisible helper, such as Kira, Joker and Dee Jay.
- A round always ends, even when a fighter never comes to rest: the winner's pose comes after 15 seconds at most, as in Ikemen GO.
- The winner keeps its win pose instead of walking or attacking again.

## [0.55.0] - 2026-12-22

### Changed

- Fights play much closer to Ikemen GO: in the reference match of Kung Fu Man, 878 frames out of 1015 are now the same, up from 234. In a fight:
  - holding back while an attack is in reach guards at once instead of walking back;
  - a hit fighter reacts, loses life and gains power at the same moment as in Ikemen GO, also during a super move's pause, and hits give both fighters their power;
  - a crouching punch no longer comes out by itself when down and punch are pressed together;
  - two fighters that hit each other at the same time, fighters that turn around, armour and parries behave as in Ikemen GO;
  - in team matches, a throw always plays the thrower's own animation, and the fighter hit afterwards keeps its moves.
- Replays saved by an earlier version can no longer be watched: with the new rules they would show another match.

## [0.54.0] - 2026-12-22

### Changed

- Fighters no longer move before the fight is called: the round now starts as in Ikemen GO, after the time the lifebar gives to its round and fight calls (one second more with the usual settings). The computer's fighters wait too.
- Moves that need a button or a direction held, released or tapped twice are now read as in Ikemen GO, so some come out more easily and others no longer come out by accident.
- Replays saved by an earlier version can no longer be watched: with the new rules they would show another match. They leave the folder as new replays are saved.

### Fixed

- Characters whose super move's pause or named values are written in one of Ikemen GO's looser forms no longer stop the match.
- Stages whose numbers are followed by other text, as some Guilty Gear stages write them, now load as in Ikemen GO.
- In a character's intro or ending, the background's effects start and stop on the same frames as in Ikemen GO.

## [0.53.0] - 2026-12-22

### Added

- A character's intro or ending made to hide a loading (`waitforloading`) now ends with a fade-out as soon as nothing is loading, as in Ikemen GO.

### Changed

- The sound a fade names in a character's intro or ending is no longer played: Ikemen GO takes it from the menus' sound file, not from the character's, so the game was playing another sound.

### Fixed

- A character's intro or ending made for a screen wider than 4:3 is no longer squashed: the whole picture Ikemen GO shows at 1280x720 appears with its proportions, with black bands above and below.
- In a character's intro or ending, a fade animation made for another screen size than the rest now appears where Ikemen GO puts it.

## [0.52.2] - 2026-12-21

### Fixed

- In a character's intro or ending, a turned text in a TrueType font now takes the same perspective as in Ikemen GO at its default 1280x720 resolution, whatever the storyboard's size, in both the native and web builds.

## [0.52.1] - 2026-12-18

### Fixed

- A text in a bitmap font whose banks are sprite groups no longer borrows the first group's letters when it asks for a group the font lacks: as in Ikemen GO, it draws nothing, in the lifebar and in character intros and endings.

## [0.52.0] - 2026-12-18

### Added

- In a character's intro or ending, text written in a bitmap font now turns, leans and takes perspective as in Ikemen GO, as text in a TrueType font already did.

### Fixed

- In a character's intro or ending, a text in a bitmap font with a mirrored (negative) scale now keeps its letters in reading order, each letter mirrored, as in Ikemen GO; before, the letters ran backwards.

## [0.51.2] - 2026-12-18

### Fixed

- A character's intro or ending now reacts to the button pressed, as in Ikemen GO: each button is checked against the storyboard's own skip and cancel keys, so a storyboard can skip with one button and end with another. Every player's keyboard keys, every gamepad's buttons and the touch controls count; before, any attack button ended it, a gamepad's C, X, Y and Z and the second keyboard player's keys did nothing.

## [0.51.1] - 2026-12-17

### Fixed

- The keyboard can now go through a character's intro or ending dialogue as in Ikemen GO: Enter finishes the line being written, then moves to the next line and scene, and holding it counts as one press; player 1's attack keys end the intro or ending. Before, Enter ended it at once and the attack keys did nothing.

## [0.51.0] - 2026-12-17

### Added

- Character intros and endings now show their dialogue as in Ikemen GO: the text is typed letter by letter in the storyboard's own font (TrueType fonts included), wrapped to its window, and the skip key first finishes the line, then moves to the next one. Their layers can now move, turn, shear and be cut to a window, scenes clear with their own transparency, fades play their animation and sound, music follows its loop points, start position and loop count, sounds are panned, and subtractive layers darken the picture on the web too.

## [0.50.0] - 2026-12-17

### Added

- The CPU gets stronger fight after fight, as in Ikemen GO: in Arcade, Time Attack, Team Arcade and Team Co-op its level rises from the Difficulty setting to two levels above it, and in Survival and Survival Co-op from three levels below to four levels above, never leaving 1 to 8. A fight played again after a continue keeps its level, and a mode file can turn the ramp on with a new AI ramp rule.

### Fixed

- Character commands are read as Ikemen GO reads them: a section whose name starts with "command" is a command, only the first remap and defaults sections count, and a key written twice keeps its first value (character v0.30.1).
- Stage backgrounds are drawn as in Ikemen GO: an element's type is read from its first letter, so animated elements written another way now animate; an element with no type or an unknown one is no longer drawn; and a key repeated in a background element or controller keeps its first value, so such layers sit behind or in front of the fighters and play at the times Ikemen GO uses (stage v0.21.2).

## [0.49.6] - 2026-12-11

### Fixed

- Character animations play as in Ikemen GO: an animation with no frame plays the next one in the file, a loop start written after the last frame loops where Ikemen GO loops, and when two collision-box declarations precede a frame the last one wins (character v0.29.4).

## [0.49.5] - 2026-12-11

### Fixed

- A character can no longer make the game read a file outside its own folder: a file it references that is a symbolic link, has an absolute path, leaves its folder, is not a regular file or is larger than 1 GiB is refused with a clear error (character v0.29.3).

## [0.49.4] - 2026-12-11

### Fixed

- A character whose sprite file is in the newer SFF v2 format is now drawn with its `.act` palettes as Ikemen GO draws it: the first palette (and any palette linked to it) takes the selected `.act`, in the desktop game and in the web game alike. Before, only older SFF v1 characters used their `.act` palettes, and the web game ignored them for the fighters' bodies.

## [0.49.3] - 2026-12-10

### Fixed

- A stage whose background controllers name several elements (`ctrlID = 7,8`, as in Comic Fighters' Shield Helicarrier) now loads for a match instead of stopping it with a parsing error. In storyboard backgrounds those controllers act on every element they name, and `sinx`/`siny` controllers now make elements sway as in Ikemen GO.

## [0.49.2] - 2026-12-09

### Fixed

- A power bar element written under two spellings of one number (`front5` and `front05`) is now drawn the same way at every launch, from one of them as Ikemen GO does, instead of switching between the two.

## [0.49.1] - 2026-12-09

### Fixed

- A life bar shows the element of a threshold the life is exactly on, as Ikemen GO does: 290 life out of 1000 shows a lifebar's 29 % front. The choice follows the fighter's life itself, as in Ikemen GO.

## [0.49.0] - 2026-12-09

### Added

- Matches can now feature OpenKakutou 3D characters, natively and in the browser, against sprite characters or other 3D ones. A 3D character is drawn from its model in the pose each frame asks for, stands on the stage floor, turns around by a half turn (never a mirror image), and wears the colours of its palette. Sprite frames of a 3D character, such as effects, are drawn as before, and a thrown fighter shows its thrower's poses. A 3D character needs no sprite file. A missing or unreadable model never stops the match: the fighter is shown as a placeholder. Models over the asset budget (20 000 triangles, 64 joints, 4 textures of at most 1024 pixels) are refused.
- Ctrl+C shows or hides the fighters' collision boxes in the native game, as in Ikemen GO.

## [0.48.0] - 2026-12-08

### Added

- The game now builds for Android as an APK. It plays fullscreen in landscape and draws every frame the same as the desktop game. It is driven by a gamepad or by on-screen touch controls: a directional pad, six attack buttons and Start, which appear on the first touch. Until the folder picker arrives, the game reads its content from the app's own folder, filled over USB. Each build is checked by starting a match in an Android emulator.

## [0.47.0] - 2026-12-08

### Added

- Arcade, Team Arcade and Team Co-op now play the player character's intro before the first fight and its ending after the final win, as Ikemen GO does, on native and on the web: scenes with their timing and fades, animated layers, backgrounds, music and sounds. Start skips to the next scene, an attack button or cancel ends it. A character without an intro or ending, or whose one cannot be read, goes straight on. Mode files can place these two screens in their own flow (`intro`, `ending`).

## [0.46.0] - 2026-12-06

### Added

- Side-by-side fidelity videos: one command films the same recorded match in Ikemen GO and in OpenKakutou, image by image of the simulation, and puts the two halves side by side with each engine's name, the frame counter and how many frames are identical before the two first differ. A credits file lists the characters, stage and lifebar with their authors and licences. Videos run up to 999 frames (about 16 seconds), without sound.

## [0.45.0] - 2026-12-06

### Added

- The native game now draws animation frames that the character's files turn over, horizontally, vertically or both, as Ikemen GO does: for fighters, their afterimages, effects, hit sparks and projectiles. A frame that shows nothing leaves the fighter invisible instead of drawing a coloured stand-in. On the web, a frame turned over both ways is also drawn that way, whatever order the file writes the two letters in.

## [0.44.0] - 2026-12-05

### Added

- Attract mode, as in Ikemen GO: when the title screen is left alone for 10 seconds, a fight between two random characters on a random stage, both played by the computer, starts. Any key or button, on any player's controller, brings the title back, and so does the end of the fight (after 25 seconds, or when the match is over). The screenpack's title `demo` part sets whether it runs, the delays and whether the lifebar is shown (hidden by default). A demo is not saved as a replay.

## [0.43.0] - 2026-12-05

### Added

- Replays, as in Ikemen GO: every finished match is saved on its own (the 10 most recent are kept) and the new Replays entry of the main menu plays one again, frame for frame, from a list of the saved ones, newest first. Escape stops it. A replay whose character or stage is gone shows a message instead.

## [0.42.0] - 2026-12-05

### Added

- Bonus Games, as in Ikemen GO: characters listed in the Bonus Games mode file get their own menu and leave every other mode's roster. Choosing one has you pick your fighter and fight that character, played by the computer, then brings you back to the bonus menu. The entry stays hidden while no listed character is installed.

## [0.41.0] - 2026-12-05

### Added

- Free Battle on the main menu, as in Ikemen GO: pick your fighter or team, the computer's opponent and the stage, play one match, then come back to the select screen with your choices kept for the next one. The opponent's team starts on your own team mode and size.

## [0.40.0] - 2026-12-05

### Added

- Team Co-op, Survival Co-op and Versus Co-op on the main menu, as in Ikemen GO: each fighter of a co-op team is chosen and played by a different player. Team Co-op runs the arcade ladder against CPU teams, Survival Co-op carries each fighter's life from fight to fight, and Versus Co-op puts players 1 and 3 against players 2 and 4.
- Up to four players: players 3 and 4 play with the third and fourth gamepad connected. A co-op fighter whose player has no gamepad is played by the computer, so two players on one keyboard can still play every co-op mode.

### Fixed

- In a Simul team, a fighter played by a person now loses the round when knocked out, as in Ikemen GO.

## [0.39.0] - 2026-12-05

### Added

- Team Arcade and Team Versus on the main menu, as in Ikemen GO. In Team Arcade you pick your team (Single, Simul, Turns or Tag, 2 to 4 fighters), then the opposing team's mode and size, which starts as yours; each fight of the ladder draws a new CPU team led by the next opponent, never with your own characters, and a continue fights the same team again. In Team Versus both players choose any of the four team modes.

## [0.38.0] - 2026-12-04

### Added

- Team matches as in Ikemen GO, in both the browser and the desktop game. A mode file can let each side form a team. Before picking, that side chooses Single, Simul, Turns or Tag and, for a team, 2 to 4 fighters, then picks them one by one; the select and VS screens show every member. Simul and Tag put teammates on the field under the computer's control, and Turns sends the next fighter in after a KO. The lifebar draws every fighter's bars from its team layouts, and in Turns it shows the teammates still waiting and those already out. No built-in mode offers teams yet: Team Arcade and Team Versus come next.

### Fixed

- The combo counter's damage now counts the first hit of the combo and every fall or throw damage that follows, as Ikemen GO does; it showed less before.

## [0.37.0] - 2026-12-04

### Added

- The browser version now draws the real MUGEN / Ikemen GO lifebar, the same one as the desktop game: bars, power, names, timer, faces, win icons, combo counters and round calls, plus the preview on the Appearance page. A site lists its lifebars in a lifebar manifest, like its characters and stages; without one, the browser keeps its simple bars.

## [0.36.0] - 2026-12-03

### Added

- A Time Attack mode, as in Ikemen GO: the Arcade ladder against the clock. The fight time of every round counts, lost fights before a continue included; clearing the ladder shows your clear time and your best time with that character, which the game keeps between sessions (on disk for the desktop game, in the browser's storage on the web). Mode files can time their runs too.

## [0.35.0] - 2026-12-02

### Added

- A Survival mode, as in Ikemen GO: pick a fighter and a stage, then beat one-round fights against random CPU opponents until you lose, starting each fight with the life the last one left; the results screen counts the fights won and offers to try again. Mode files can use these rules too, with endless opponents and life carried between fights.

## [0.34.0] - 2026-12-02

### Changed

- The desktop game now draws with OpenGL 3.3 (core profile) shaders, the base the 3D characters will build on; every screen looks exactly as before, sprites are drawn in fewer batches, and a machine without OpenGL 3.3 gets a message saying so instead of a broken window.
- A run with `-frames` (tests) now plays the same way every time: one tick per frame, the screens' animations following the frames, and a fixed random seed.

## [0.33.1] - 2026-12-02

### Fixed

- The CPU opponent no longer presses buttons during the round intro and the win poses, and it stays quiet while a character's own AI asks it to, as in Ikemen GO.

## [0.33.0] - 2026-12-01

### Added

- A whole match played by the game is now compared, frame by frame, with the same match recorded in Ikemen GO: both fighters, the camera, the round timer, the combos and the rounds won, on Kung Fu Man with both common state files. The tests fail when the game moves away from Ikemen GO, and the gaps found so far (the intro's timing, the camera's height, the combo count) are logged.

## [0.32.0] - 2026-12-01

### Added

- Matches now play their rounds (intro, fight start, KO, win poses, round end) through the engine's own round flow, the one compared frame by frame with Ikemen GO, and a match can start from a chosen random seed that carries on from round to round.

## [0.31.0] - 2026-11-30

### Added

- In the browser, a character now plays with every state file its definition names, as in Ikemen GO and the desktop program: extra state files, ZSS scripts, files in subfolders and the common states, which the web build now ships alongside the game. Nothing new has to be listed in the roster for it.

## [0.30.0] - 2026-11-29

### Added

- The browser and the desktop program now pick the animation frame each fighter shows in one shared place, with the same rules as Ikemen GO, so both always show the same pose; on the desktop, an animation with a held or zero-length frame before its end now plays as in Ikemen GO instead of jumping to that frame.

## [0.29.0] - 2026-11-29

### Added

- Every change is now checked to play a whole versus session the same way in the browser and in the desktop program, frame by frame, from the title screen to the results.

## [0.28.0] - 2026-11-29

### Added

- The web game now has the same screens as the desktop game, drawn from the screenpack: title screen, main menu with the Arcade, Training, Versus and Watch modes, character and stage select, match setup, VS screen, pause menu with the move list, results, continue and Options, all played with the keyboard or a gamepad. Menu sounds play, and the Audio volumes apply for the session. The web has no Quit entry and no Controls or Video page; settings are not saved between visits yet, and the in-game text is in English as on the desktop.

### Changed

- The web match is now the desktop game's own match: the same round flow, CPU difficulty and stage framing, with the stage music kept on the results screen. Player 2 is now mirrored around their own position, as on the desktop.

## [0.27.0] - 2026-11-28

### Fixed
- In the desktop game, a missing or unreadable `common/common.snd` (or lifebar sound file) is named in the audio log with its cause, instead of a bare "no such sample" for each sound.
- In the desktop game, `-capture` with a path that does not end in `.png` is refused before the file is touched; it used to empty the file first.
- In the desktop game, a round without a winner (a time over draw, a double KO) no longer puts player 1's name in a lifebar call whose text uses `%s`.
- The power bars fill against each fighter's own power, its character's `[Data] power` (3000 unset), in the desktop game and on the web: a 5000-power character's bar no longer reads full at 3000. `-maxpowermode` fills it to that power and `-p<n>.power` is capped by it, as Ikemen GO.
- On the web, the life bars fill against each fighter's own life (`[Data] life`), as the desktop game already did: a character whose life is not 1000 starts a round with a full bar.
- A thrown fighter showing its thrower's animation (kfm's throw, ChangeAnim2) is drawn with the thrower's sprites on the web too, and its afterimage in the desktop game, instead of the thrown character's own sprites with the same numbers.
- On a high-resolution stage (localcoord wider than 320, such as a 1280x720 one) the fighters stay on screen and the camera follows them: the stage's camera, screen edges and bounds are taken into the fighters' 320-wide space, as Ikemen GO scales a stage by its localcoord. Found filming kfm on the Training stage.
- A character missing a common state (walk, jump, get-hit…) or changing to a negative state behaves as in Ikemen GO instead of staying put (engine v2.76.0, v2.77.0).
- Up-forward and up-back jump diagonally instead of straight up: a "$" command step (holdfwd, holdback) holds whatever else is held, as Ikemen GO (engine v2.75.0).
- The combo counter ends once the knocked out opponent lies down (state 5150) and starts over each round, as Ikemen GO.
- In the desktop game, a jumping fighter is drawn in the air instead of sinking below the ground.
- In the desktop game's Appearance options, the sample lifebar no longer covers the page heading.
- In the desktop game, a gamepad's B attack or the Backspace key no longer opens the pause menu during a match: only Escape and the gamepad's Start do.

### Added
- The web game loads one game engine download instead of three: characters, stages, sprites and sounds now come from the same engine the desktop game uses. Stage backgrounds follow Ikemen GO where the old web build did not: a layer without a delta scrolls with the camera, an animation ending on a frame of time -1 holds that frame, and a stage without a localcoord is framed at 320x240.
- A fighter's Offset moves its drawing for the tick (engine v2.74.0).
- EnvColor fills the screen (the fighters over it with under), BGPalFX tints the stage and AllPalFX the stage and the fighters, StopSnd stops a fighter's sound or every fighter sound, as Ikemen GO (engine v2.73.0).
- Fighters and helpers running AngleDraw are drawn turned and scaled around their position, the angle mirrored facing left, as Ikemen GO (engine v2.71.0).
- Explods, and fighters running a Trans controller, are drawn with their trans: add, add1, addalpha (at its alpha), sub, none (engine v2.67.0).
- Win icons show how each round was won, as Ikemen GO tells it from the finishing hit: special, hyper, throw, cheese (guarded) or suicide KO, time over (engine v2.65.0).
- Lifebar bars switch their backgrounds and fill at the life percentages and power values the lifebar sets (`front50`, `front1000`, `frontmax`…), as Ikemen GO (lifebar v0.3.0).
- Projectiles that meet cancel each other or the stronger one flies on, and multi-hit projectiles land each of their hits, as Ikemen GO (engine v2.64.0).
- More characters play (engine v2.62.0, character v0.23.1, sff v0.10.0): ProjCancelTime, InCustomState, ReversalDefAttr, and Ikemen GO's tolerance of divisions by 0, empty ignorehitpause, odd projectile and name triggers, a VarSet without variable and truncated PCX sprites.
- ScreenBound: the camera follows only the fighters whose movecamera is on, and a fighter can leave the screen when a move asks (engine v2.60.0).
- AfterImage trails, as Ikemen GO records and tints them (length, timegap, framegap, palbright, palcontrast, paladd, palmul, palpostbright, additive trans; AfterImageTime) (engine v2.59.0).
- The lifebar's win and draw calls follow the round's end as Ikemen GO paces them (over.waittime, win.time, display time, sound; %s is the winner's name) (lifebar v0.2.0).
- The lifebar's round, fight and KO calls play their sounds from its fight.snd at their sndtime, as Ikemen GO.
- More characters play (engine v2.58.0, character v0.22.0): BindToTarget throws, ModifyExplod, `!` after a value, `!MoveType = H`, lenient AnimElem / VarSet / Clsn lines as Ikemen GO reads them.
- Explods are drawn at their scale, and ModifyExplod changes them (engine v2.55.0).
- The lifebar's combo counter: from a 2-hit combo it slides in, shows the hits and the damage for its display time, then slides out, as Ikemen GO.
- The lifebar draws each player's portrait (face.spr from the character's sprites, its backgrounds, KO layer and top) and win icons (a bg0 per round to win, a normal or time icon per round won with the perfect icon over a perfect, the counter text past useiconupto), as Ikemen GO.
- The lifebar's own round, fight, KO, double KO and time over calls play as Ikemen GO paces them (round.time, callfight.time, fight.time, ko.time, display times and animations); the KO call is not slowed by the KO slow motion. A lifebar without calls keeps the built-in text banner.
- PalFX tints the fighter (add, mul, sinadd) for its time, as a hit flash or a super glow.
- A KO slows the match down as in Ikemen GO: the lifebar's slow.time at slow.speed, easing back to full speed (60 ticks at a quarter speed by default).
- The screen shakes on EnvShake and on heavy falls (FallEnvShake), as Ikemen GO computes it; the HUD stays still.
- Super moves pause the match as in Ikemen GO (engine v2.52.0): the screen darkens behind the fighters during a SuperPause and its effect shows; counters (ReversalDef) and HitOverride work (engine v2.51.0).
- Throws work in the desktop game (engine v2.50.0): kfm grabs, lifts and throws its opponent, the thrown fighter drawn with the thrower's animation while it is held; a HitDef now only hits the stances its hitflag allows.
- The round's timings (wait before the intros, control time, KO wait, win pose and round end times) come from the lifebar's [Round] section, Ikemen GO's defaults otherwise.
- The round banner follows the round: "Round N" during the intros, "Fight!" as the fight starts, the outcome (KO, Time over...) as soon as the round is decided.
- Rounds play as in Ikemen GO (engine v2.46.0): the fighters start in their intro (kfm kicks its wood pieces) without control, the fight starts once the intros are done, and after a KO the round goes on, the inputs pause, the winner plays its win pose and the loser its lose pose before the next round. Training still fights from the first tick.
- The desktop game draws a character with its first .act palette, as Ikemen GO does by default: in an SFF v1 sheet it replaces the first palette, sprites with their own palette keep it (sff v0.9.0).
- Engine v2.44.0 and character v0.21.0: many more community characters load and play without stopping the match (a run over 373 corpus characters went from 22 to over 90 playing 900 random ticks cleanly).
- The desktop game draws explods (engine v2.42.0), the effects characters make with the Explod controller, behind or over the fighters by their sprite priority, from the character's sprites or the common fightfx.
- The desktop game draws helpers (engine v2.41.0): characters that throw their fireballs from helpers, such as Ryu (SVC), now play them; checked in the game with that Ryu's hadouken hitting kfm.
- The desktop game draws projectiles (engine v2.37.0) with their thrower's animations, flying across the stage until they hit or leave.
- The desktop game shows hit sparks where hits land and plays the hit and guard sounds, from the game's own common effects and sounds (or a character's own when it asks for them); additive animation frames now blend as in Ikemen GO.
- In the desktop game, fighters guard: holding back blocks attacks that can be blocked standing, crouching or in the air (low attacks need a crouching guard), with chip damage as in Ikemen GO; the Training dummy's Guard setting now really blocks (engine v2.35.0).
- In the desktop game, attacks that start before they reach (sweeps, long-reaching moves) now hit, knocked-down fighters fall, lie down and get up by themselves, as in Ikemen GO (engine v2.34.0).
- In the desktop game, fighters turn to face an opponent who gets behind them, hits push the opponent back and drive their falls, and characters' common states can make them unhittable, change the damage they take or block walking and jumping, as in Ikemen GO (engine v2.31.0).
- In the desktop game, each character uses its own life, gravity and ground friction from its files, as in Ikemen GO; the life bars measure its own life, and -p1.life/-p2.life are capped by it.
- Fighters can no longer walk off screen: as in Ikemen GO, the camera is part of the match and keeps them between the screen edges, with the stage's own margins.
- In the desktop game, a CPU-driven character with its own AI, such as Ikemen GO's Kung Fu Man (.zss version), now plays with that AI.
- The desktop game's CPU plays as Ikemen GO's: it presses random directions and buttons, more often at a higher level, and characters with their own AI get the level they read. The level is the new Difficulty option (1 to 8, default 4), or -ailevel and -p1.ai/-p2.ai on the command line.
- The desktop game's character select has a random cell after the last character, when the screenpack draws one: it picks a character at random.
- In the desktop game, screenpack panels and menu cursors have rounded corners, tiled backgrounds scroll, and menu music loops from its loop point, as the screenpack format describes.
- The desktop game accepts Ikemen GO's -setvolume, -nojoy, -togglelifebars, -maxpowermode, -fight (a lifebar file) and -r (a screenpack) command-line options for the current run.
- In the desktop game, a lifebar's names and timer are printed in the lifebar's own MUGEN / Ikemen GO bitmap fonts (.fnt and .def), in their colors; a font that cannot be read is reported and replaced by the built-in font.
- In the desktop game, a character's sound on a numbered channel cuts its previous sound on that channel, low-priority sounds wait for the channel to be free, and up to 32 effects play at once, as in Ikemen GO.
- The desktop game ships the common states characters rely on (Ikemen GO's, MIT-licensed) and plays the common hit and guard sounds from the game's own common sound file.
- The game ships its own common hit sparks, guard sparks and common sounds (CC0) in the common folder, covering every common effect and sound number used by the 436 characters of the test corpus; they are generated by a script kept in the repository.
- The desktop game has a Training mode: you against a dummy with no time limit and life refilled after a second without being hit, plus pause entries to reset positions and set the dummy (stand, crouch, jump, guard, CPU); guard only holds back until the engine supports blocking. Game modes can add these entries to the pause menu.
- The desktop game has an Arcade mode: pick a character and fight a ladder of random CPU opponents on random stages, with a continue countdown after a loss (Yes fights the same opponent again) and a victory screen after the last one; a mode can name a final boss with `opponents.final`.
- Game modes can choose which characters and stages their select screens show, and which characters a CPU opponent can be (for example a boss hidden from selection); a name that matches no installed folder is reported without stopping the game.
- The desktop game's pause menu has a Move List: the paused player's character's Ikemen GO move list with button icons, or its commands when it has none; left and right switch to the other character.
- The desktop game has a Watch mode: pick two characters and a stage, and watch them fight each other under CPU control.
- The desktop game lists every screenpack in the screenpacks folder and every lifebar in the lifebars folder; an Appearance page in the options picks them with a live preview, saved in the config folder, and a choice whose folder was removed falls back to the default with a message.
- The desktop game's title screen, main menu, options and controls, pause menu, character and stage select, match setup, VS and results screens are now drawn from the OpenKakutou screenpack (background, fonts, menu cursor, value colors) instead of plain text; the character select is a grid showing each character's own portraits and display name; menus play the screenpack's sounds and music and fade in.
- In the desktop game, each player can rebind their keyboard keys and gamepad buttons from Options > Controls; a key already in use is never taken silently (swap or cancel), and the bindings are saved in the game folder's config folder.
- The desktop game has an Options screen, from the main menu and the pause menu, for match rounds and time, sound volumes (master, music, effects) and display (fullscreen, vsync, window size); each kind of setting is saved in its own file in the game folder's config folder, and a broken file only resets its own settings, with a message.
- The desktop game opens on a title screen, then a main menu listing every game mode found in the modes folder, plus Quit; a broken mode file is left out with a message saying why, and leaving a mode (or its error screen) returns to the main menu.
- The desktop game reads its Versus mode from the modes folder of the game folder, so its screens and default rules can be changed by editing that file; a missing or broken file falls back to the built-in Versus with a message saying why.
- The desktop game now shows a VS screen with both chosen fighters before each match, and its screens follow the Versus mode's definition (preselected rounds and time come from it).
- In the desktop game, characters and stages dropped into their folders are listed in alphabetical order regardless of capital letters.

### Changed
- The desktop game reads lifebars through the shared `lifebar` library (v0.1.0), as Ikemen GO reads them; only the folder discovery stays in the game.
- The web game now plays matches with the same engine as the desktop game, so a match plays the same on both: the CPU opponent, the camera that follows the fighters across the stage and the round and match results come from it.

## [0.26.0] - 2026-11-19

### Added
- Pause menu in matches, native and web: Escape or a gamepad's Start freezes the match and its sound and opens PAUSE with Continue, Restart and Character Change, plus Exit in the native game, as in Ikemen GO. Escape or Start again continues.

### Changed
- In the native game, Escape during a match now opens the pause menu instead of leaving the match at once; in a quick versus match, Exit in that menu quits.

## [0.25.0] - 2026-11-19

### Added
- The native match HUD draws a MUGEN / Ikemen GO lifebar: drop one in `lifebars/<name>/` and select it with `{"lifebar": "<name>"}` in `config/appearance.json`, or it uses `lifebars/default`. The life and power bars, their trailing fill, the names and the timer are placed as Ikemen GO places them; a broken lifebar folder is skipped with a notice, and with no lifebar at all the built-in bars stay. Faces, round and win icons, combo counts and the lifebar's own fonts are not drawn yet.

## [0.24.0] - 2026-11-19

### Added
- Quick versus: the native game takes Ikemen GO's command line, so `openkakutou kfm kfm -s Training -rounds 2` starts that match straight away, with no menu, and quits when it ends, as MUGEN and Ikemen GO do. Characters and stages are found as Ikemen GO finds them; player 1 or 2 can be given to the CPU, and their life and power set for round 1. Options not supported yet are named in a notice and the match still starts. `-h` lists them; `docs/command-line.md` describes them.

### Changed
- The built-in mode is now called Versus (`versus.jsonc`); quick versus names the command-line launch only. The window title is OpenKakutou.

## [0.23.0] - 2026-11-19

### Added
- Game modes can now be described as data: a mode file lists the screens a player goes through and the match rules (sides, rounds, time limit, opponents, what follows a win or a loss). The format is documented with a published JSON Schema and a Quick Versus example, and a mode with a mistake is refused with a message naming the file, the field and the reason. The same loader runs in the native game and, built to WebAssembly, in the web game.

## [0.22.1] - 2026-11-19

### Fixed
- A `.cns` character no longer loses control once it walks: Kung Fu Man can walk, stop and still punch and kick in the native game (engine v2.22.2, character v0.17.0).

## [0.22.0] - 2026-11-19

### Added
- The native game now follows each stage's own camera settings: the camera pushes at the stage's tension and starts at its start position, background layers are drawn at their declared scale, and the fighters stand on the stage's resolved ground line.

## [0.21.0] - 2026-11-19

### Fixed
- In the native game, a stage fills the whole screen instead of only its right half (e.g. Training), and the camera follows the fighters within the stage's bounds, as in Ikemen GO.

## [0.20.0] - 2026-11-19

### Changed
- The native game uses the latest engine. Fighters have control when a round starts, Kung Fu Man walks and jumps when the player holds forward or up, and a held button counts as one press, as in Ikemen GO.

## [0.19.0] - 2026-11-19

### Changed
- The native game uses the latest engine: real characters such as Kung Fu Man now get through their first ticks (constants, animation and opponent triggers, the full expression grammar).

## [0.18.0] - 2026-11-18

### Added
- The native game loads every state file of a character as Ikemen GO does, `.cns` and `.zss`, including its common states, which are searched in the character folder and then in the game's `common/` folder. A common file found nowhere is reported instead of stopping the load.

## [0.17.0] - 2026-11-18

### Added

- The native game now finds its characters and stages in the folder that holds the program (on macOS, the folder holding the app), so the same unzipped folder plays as is on Windows, macOS and Linux. Community content works whatever the letter case of its file names or its `\` separators, a stage's sprites and music are also found from the game folder as in Ikemen GO, symbolic links and paths leaving the game folder are refused, and a missing characters or stages folder is named on the error screen instead of crashing.

## [0.16.0] - 2026-10-30

### Added

- In the native game, the stage's music now plays during a match, looping across rounds and on the result screen, and fighters' sound effects play when they trigger, like the web version. If there is no sound device or a sound file cannot be read, the game stays silent and keeps running.

## [0.15.0] - 2026-10-30
### Added

- In the native game, a match now shows the stage's background art behind and in front of the fighters, including animated elements and slower-scrolling distant layers, like the web version.

## [0.14.0] - 2026-10-30

### Added

- In the native game, a connected gamepad now drives the menus and the match: the first pad is player 1, the second player 2, and a player without a pad keeps the keyboard, also after an unplug.

## [0.13.0] - 2026-10-16

### Changed

- Moved to the redesigned shared look (web-ui-kit 0.17, "Studio": dark by default, new colour tokens, 14 px text and 34 px controls).

### Added

- Native desktop game for Linux and Windows (a Mac build is set up in CI but not yet verified): a standalone program with its own character selection, stage selection, match setup (rounds and time limit), live match with lifebars, power bars, round wins and timer, and a result screen with rematch. Two players share one keyboard with the same keys as the web version. Characters and stages are read from a folder given on the command line. No sound, gamepad support or stage background art yet.
- Native desktop game: a new "Player 2" choice on the match setup screen (Human or CPU, Human by default) lets you play against a computer opponent that walks toward you and attacks now and then, same as the web version. A rematch keeps the choice.

## [0.12.0] - 2026-09-27

### Added

- Match audio (web build): a stage's background music now plays on loop for the whole match, and each fighter's hit/voice/taunt sound effects now play the moment they're triggered during combat. A stage with no background music, or a character sound that can't be matched, plays silently instead of causing an error or interrupting the match. Switching away from the browser tab and back doesn't cause audio to glitch or pile up. The native (Windows/Mac/Linux/Android) build does not yet play audio — no native build of this app exists in this repo yet, tracked as this item staying open.

## [0.11.0] - 2026-09-25

### Added

- Web release packaging: the production build now publishes automatically to GitHub Pages on every update to the main line, after the full test suite, lint, and a build all pass. If a character, stage, or match engine module fails to load at runtime (a missing or incompatible file), the affected screen now shows a clear message instead of a blank page or a silent failure.

## [0.10.0] - 2026-09-25

### Added

- Round and match results: when a round ends, a result panel shows the round winner (or a draw) and automatically continues to the next round after a short countdown. When the match itself ends, a result panel shows the overall winner (or a draw) with two choices: "Rematch" (instantly replays the match with the same characters, stage, and settings) or "Back to select" (returns to character selection). An unexpected or ambiguous match outcome always resolves to a clear result instead of leaving the screen stuck.
- Single-player mode: the match setup screen now has a "Player 2 Control" choice (Human or CPU), defaulting to Human. Choosing CPU hands player 2 to a minimal computer-controlled opponent — a first pass, not a full AI — that moves toward its opponent and occasionally attacks, driven through the exact same input path as a real player. The Controls section reflects the choice, showing "controlled automatically" for a CPU-driven player 2 instead of keyboard bindings.

## [0.9.0] - 2026-09-24

### Added

- In-match HUD: both players now see a live lifebar and power/meter bar during a match, plus a round display showing the current round number, each player's round wins, and the configured best-of. Everything updates in sync with the match as it plays. If the combat engine ever reports match data the HUD can't understand, the HUD shows a clear "could not update" message instead of freezing or crashing the match itself.

## [0.8.0] - 2026-09-17

### Added

- Automated screenshot-comparison tests now guard the roster (character) selection screen and the stage selection screen against unintended visual regressions, run in CI on every change and failing the build if a real rendering difference is introduced.

## [0.7.0] - 2026-09-09

### Added

- Localization (i18n): the character/roster selection, stage selection, and match setup screens are now available in English and French, with a language switcher in the toolbar that changes the displayed language instantly, without a page reload. The chosen language is detected from the browser by default and remembered the next time the app loads. Switching language never loses an in-progress pick (character, stage, round count, time limit). The in-match HUD and the not-yet-built round/match result screen are not covered by this change.

## [0.6.1] - 2026-09-08

### Fixed

- Fixed the production build failing at its type-checking step because of a test file's overly loose callback typing, unrelated to any actual app behavior.

## [0.6.0] - 2026-09-07

### Added

- Player input: both players' actions during a match are now read live and actually drive it. Each player has their own default keyboard controls (Player 1: WASD + F/G/H/R/T/Y, Player 2: arrow keys + J/K/L/I/O/P), shown on the match setup screen's new Controls section. A connected gamepad is detected and used automatically for whichever player it's assigned to, without requiring one to be present; if it disconnects mid-match, that player falls back to their keyboard controls, shown live via an in-match status line. Each character's own command file is now read and used, so recognized moves actually resolve during a match.

## [0.5.0] - 2026-09-07

### Added

- Match rendering: once both players' characters, a stage, and the match setup are all confirmed, the match now actually starts and renders — both characters' live sprites (correct position and current animation frame, driven by the combat engine) composited over the chosen stage's background, kept in sync with the simulation as it runs. A sprite that can't be resolved shows a clear placeholder instead of a blank gap or a crash.

## [0.4.0] - 2026-08-29

### Added

- The match setup screen: after picking characters and a stage, players choose the round count (1, 3, or 5 rounds) and the per-round time limit (60s, 99s, or unlimited) before starting the match. Both choices are required before continuing, and switching one choice never resets the other.

## [0.3.0] - 2026-08-29

### Added

- The stage selection screen: after both players pick a character, stages configured in a deployable stage list are validated and displayed with their name and a preview; a stage that fails to load shows a clear error card instead of crashing or being silently dropped. Players pick one shared stage together and can't continue until a stage is chosen.

## [0.2.0] - 2026-08-16

### Added

- The character roster discovery/selection screen: characters configured in a deployable roster manifest are validated and displayed with their name and a portrait; a character that fails to load shows a clear error card instead of crashing or being silently dropped. Player 1 and Player 2 each pick a character independently, including picking the same character for a mirror match, and can't continue until both have picked.

[Unreleased]: https://github.com/openkakutou/game/compare/v0.106.0...HEAD
[0.106.0]: https://github.com/openkakutou/game/compare/v0.105.0...v0.106.0
[0.105.0]: https://github.com/openkakutou/game/compare/v0.104.0...v0.105.0
[0.104.0]: https://github.com/openkakutou/game/compare/v0.103.0...v0.104.0
[0.103.0]: https://github.com/openkakutou/game/compare/v0.102.0...v0.103.0
[0.102.0]: https://github.com/openkakutou/game/compare/v0.101.0...v0.102.0
[0.101.0]: https://github.com/openkakutou/game/compare/v0.100.0...v0.101.0
[0.100.0]: https://github.com/openkakutou/game/compare/v0.99.0...v0.100.0
[0.99.0]: https://github.com/openkakutou/game/compare/v0.98.0...v0.99.0
[0.98.0]: https://github.com/openkakutou/game/compare/v0.97.0...v0.98.0
[0.97.0]: https://github.com/openkakutou/game/compare/v0.96.0...v0.97.0
[0.96.0]: https://github.com/openkakutou/game/compare/v0.95.0...v0.96.0
[0.95.0]: https://github.com/openkakutou/game/compare/v0.94.0...v0.95.0
[0.94.0]: https://github.com/openkakutou/game/compare/v0.93.0...v0.94.0
[0.93.0]: https://github.com/openkakutou/game/compare/v0.92.0...v0.93.0
[0.92.0]: https://github.com/openkakutou/game/compare/v0.91.0...v0.92.0
[0.91.0]: https://github.com/openkakutou/game/compare/v0.90.0...v0.91.0
[0.90.0]: https://github.com/openkakutou/game/compare/v0.89.0...v0.90.0
[0.89.0]: https://github.com/openkakutou/game/compare/v0.88.0...v0.89.0
[0.88.0]: https://github.com/openkakutou/game/compare/v0.87.0...v0.88.0
[0.87.0]: https://github.com/openkakutou/game/compare/v0.86.0...v0.87.0
[0.86.0]: https://github.com/openkakutou/game/compare/v0.85.0...v0.86.0
[0.85.0]: https://github.com/openkakutou/game/compare/v0.84.0...v0.85.0
[0.84.0]: https://github.com/openkakutou/game/compare/v0.83.0...v0.84.0
[0.83.0]: https://github.com/openkakutou/game/compare/v0.82.0...v0.83.0
[0.82.0]: https://github.com/openkakutou/game/compare/v0.81.0...v0.82.0
[0.81.0]: https://github.com/openkakutou/game/compare/v0.80.0...v0.81.0
[0.80.0]: https://github.com/openkakutou/game/compare/v0.79.2...v0.80.0
[0.79.2]: https://github.com/openkakutou/game/compare/v0.79.1...v0.79.2
[0.79.1]: https://github.com/openkakutou/game/compare/v0.79.0...v0.79.1
[0.79.0]: https://github.com/openkakutou/game/compare/v0.78.0...v0.79.0
[0.78.0]: https://github.com/openkakutou/game/compare/v0.77.0...v0.78.0
[0.77.0]: https://github.com/openkakutou/game/compare/v0.76.0...v0.77.0
[0.76.0]: https://github.com/openkakutou/game/compare/v0.75.0...v0.76.0
[0.75.0]: https://github.com/openkakutou/game/compare/v0.74.0...v0.75.0
[0.74.0]: https://github.com/openkakutou/game/compare/v0.73.0...v0.74.0
[0.73.0]: https://github.com/openkakutou/game/compare/v0.72.0...v0.73.0
[0.72.0]: https://github.com/openkakutou/game/compare/v0.71.0...v0.72.0
[0.71.0]: https://github.com/openkakutou/game/compare/v0.70.0...v0.71.0
[0.70.0]: https://github.com/openkakutou/game/compare/v0.69.0...v0.70.0
[0.69.0]: https://github.com/openkakutou/game/compare/v0.68.0...v0.69.0
[0.68.0]: https://github.com/openkakutou/game/compare/v0.67.0...v0.68.0
[0.67.0]: https://github.com/openkakutou/game/compare/v0.66.0...v0.67.0
[0.66.0]: https://github.com/openkakutou/game/compare/v0.65.0...v0.66.0
[0.65.0]: https://github.com/openkakutou/game/compare/v0.64.0...v0.65.0
[0.64.0]: https://github.com/openkakutou/game/compare/v0.63.1...v0.64.0
[0.63.1]: https://github.com/openkakutou/game/compare/v0.63.0...v0.63.1
[0.63.0]: https://github.com/openkakutou/game/compare/v0.62.0...v0.63.0
[0.62.0]: https://github.com/openkakutou/game/compare/v0.61.0...v0.62.0
[0.61.0]: https://github.com/openkakutou/game/compare/v0.60.0...v0.61.0
[0.60.0]: https://github.com/openkakutou/game/compare/v0.59.0...v0.60.0
[0.59.0]: https://github.com/openkakutou/game/compare/v0.58.0...v0.59.0
[0.58.0]: https://github.com/openkakutou/game/compare/v0.57.0...v0.58.0
[0.57.0]: https://github.com/openkakutou/game/compare/v0.56.0...v0.57.0
[0.56.0]: https://github.com/openkakutou/game/compare/v0.55.1...v0.56.0
[0.55.1]: https://github.com/openkakutou/game/compare/v0.55.0...v0.55.1
[0.55.0]: https://github.com/openkakutou/game/compare/v0.54.0...v0.55.0
[0.54.0]: https://github.com/openkakutou/game/compare/v0.53.0...v0.54.0
[0.53.0]: https://github.com/openkakutou/game/compare/v0.52.2...v0.53.0
[0.52.2]: https://github.com/openkakutou/game/compare/v0.52.1...v0.52.2
[0.52.1]: https://github.com/openkakutou/game/compare/v0.52.0...v0.52.1
[0.52.0]: https://github.com/openkakutou/game/compare/v0.51.2...v0.52.0
[0.51.2]: https://github.com/openkakutou/game/compare/v0.51.1...v0.51.2
[0.51.1]: https://github.com/openkakutou/game/compare/v0.51.0...v0.51.1
[0.51.0]: https://github.com/openkakutou/game/compare/v0.50.0...v0.51.0
[0.50.0]: https://github.com/openkakutou/game/compare/v0.49.6...v0.50.0
[0.49.6]: https://github.com/openkakutou/game/compare/v0.49.5...v0.49.6
[0.49.5]: https://github.com/openkakutou/game/compare/v0.49.4...v0.49.5
[0.49.4]: https://github.com/openkakutou/game/compare/v0.49.3...v0.49.4
[0.49.3]: https://github.com/openkakutou/game/compare/v0.49.2...v0.49.3
[0.49.2]: https://github.com/openkakutou/game/compare/v0.49.1...v0.49.2
[0.49.1]: https://github.com/openkakutou/game/compare/v0.49.0...v0.49.1
[0.49.0]: https://github.com/openkakutou/game/compare/v0.48.0...v0.49.0
[0.48.0]: https://github.com/openkakutou/game/compare/v0.47.0...v0.48.0
[0.47.0]: https://github.com/openkakutou/game/compare/v0.46.0...v0.47.0
[0.46.0]: https://github.com/openkakutou/game/compare/v0.45.0...v0.46.0
[0.45.0]: https://github.com/openkakutou/game/compare/v0.44.0...v0.45.0
[0.44.0]: https://github.com/openkakutou/game/compare/v0.43.0...v0.44.0
[0.43.0]: https://github.com/openkakutou/game/compare/v0.42.0...v0.43.0
[0.42.0]: https://github.com/openkakutou/game/compare/v0.41.0...v0.42.0
[0.41.0]: https://github.com/openkakutou/game/compare/v0.40.0...v0.41.0
[0.40.0]: https://github.com/openkakutou/game/compare/v0.39.0...v0.40.0
[0.39.0]: https://github.com/openkakutou/game/compare/v0.38.0...v0.39.0
[0.38.0]: https://github.com/openkakutou/game/compare/v0.37.0...v0.38.0
[0.37.0]: https://github.com/openkakutou/game/compare/v0.36.0...v0.37.0
[0.36.0]: https://github.com/openkakutou/game/compare/v0.35.0...v0.36.0
[0.35.0]: https://github.com/openkakutou/game/compare/v0.34.0...v0.35.0
[0.34.0]: https://github.com/openkakutou/game/compare/v0.33.1...v0.34.0
[0.33.1]: https://github.com/openkakutou/game/compare/v0.33.0...v0.33.1
[0.33.0]: https://github.com/openkakutou/game/compare/v0.32.0...v0.33.0
[0.32.0]: https://github.com/openkakutou/game/compare/v0.31.0...v0.32.0
[0.31.0]: https://github.com/openkakutou/game/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/openkakutou/game/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/openkakutou/game/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/openkakutou/game/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/openkakutou/game/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.22.1...v0.23.0
[0.22.1]: https://github.com/openkakutou/mode-quick-versus/compare/v0.22.0...v0.22.1
[0.22.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/openkakutou/mode-quick-versus/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/openkakutou/mode-quick-versus/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/openkakutou/mode-quick-versus/releases/tag/v0.2.0
