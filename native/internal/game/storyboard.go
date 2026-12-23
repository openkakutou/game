package game

import (
	"io/fs"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/stage"
)

// A storyboard player plays the intro or ending storyboard of a character, a
// port of Ikemen GO's storyboard step (src/storyboard.go:832-1078 @ 54d4148a)
// for the storyboards the corpus has: scenes with layers (animation or still
// sprite), fades, a clear color, a background, music and sounds. One Tick is
// one iteration of the loop of main.f_storyboard (main.lua:1975-1994): the
// step and the draw of runStoryboard (script.go:6179-6200), then the motif's
// fade draw and step (script.go:5908-5928).
//
// A layer's palfx is read but never shown: storyboard.reset copies it into
// the layer's PalFX and clear() writes the defaults over it, time 0 included
// (storyboard.go:693-702, image.go:81-88 and 287-291 @ 54d4148a).
// Text layers type their dialogue and a skip walks it (storyboard_text.go,
// storyboard_dialogue.go).
//
// Videos and 3D scene models are not played (ADR 050): a video background
// element and a [SceneDef] model draw nothing, the storyboard plays on.

// StoryboardMusic is a music command of a storyboard: stop the music, or play
// the file at Path (a name in the content file system) with the Track's loop,
// volume and position. SampleRate is the file's own, the unit of the Track's
// LoopStart, LoopEnd and StartPosition (sound.go:236-262 @ 54d4148a); 0 when
// the Track names none of them or the file's rate cannot be read, which plays
// the music from its start to its end.
type StoryboardMusic struct {
	Stop       bool
	Path       string
	Track      storyboard.Track
	SampleRate int
}

// StoryboardSound is a sound the storyboard starts: the sample (Group,
// Sample) of its own sound file, found with FindSound, at VolumeScale percent,
// balanced by Pan (-1 all left, 1 all right: see panning) and started
// StartPosition samples in. A storyboard sound never loops, so its loopstart
// and loopend change nothing (Snd.play asks for no loop, sound.go:903-909 and
// 1076-1088, 1365-1373 @ 54d4148a).
type StoryboardSound struct {
	Group, Sample, VolumeScale int
	Pan                        float32
	StartPosition              int
}

// panningRange is the pan at the screen's edge, in percent of the full pan:
// Ikemen GO's default PanningRange (resources/defaultConfig.ini:306 @ 54d4148a).
const panningRange = 30

// StoryboardLayer is a layer to draw: the sprite (Group, Image) of the
// storyboard's sprite file, with its axis at X, Y from the screen origin (the
// layer's offset, layerall.pos, the layer's motion and the frame's own offset
// multiplied by the layer's scale, its x negated by a layer facing left:
// anim.go:1092, 2606-2609 and 2612 @ 54d4148a), mirrored by Flip, blended by
// Blend, and scaled by Facing and Scale as the layer says. Frame is the
// frame's offset as it is in X, Y.
type StoryboardLayer struct {
	// LayerNo is the pass the layer draws in, 0 to 2 (layerN.layerno,
	// storyboard.go:30 and 1080-1110 @ 54d4148a).
	LayerNo      int
	Group, Image int
	X, Y         float32
	Flip         air.Flip
	Blend        air.BlendMode
	Facing       int
	Scale        [2]float32
	Frame        [2]float32
	// Angle, XAngle, YAngle (degrees), XShear and FocalLength (in view
	// pixels, the layer's times the localcoord scale) turn and shear the
	// sprite; Projection is 0 (orthographic), 1 (perspective) or 2
	// (perspective2), the modes of Ikemen GO's Projection (char.go:162-166).
	Angle, XAngle, YAngle, XShear, FocalLength float32
	Projection                                 int
	// Window is the rectangle x1, y1, x2, y2 the layer is cut to, in order
	// (x1 <= x2, y1 <= y2); all zero for none (Anim.SetWindow, anim.go:2478).
	Window [4]float32
}

// StoryboardView is what to draw after a Tick. Ikemen GO draws the whole
// storyboard three times, for layer numbers 0, 1 and 2 (script.go:6195-6197),
// each time the clear color when its ClearLayerNo is that number, the scene's
// background elements of that number, and the layers of that number. The view
// holds, in that order: the clear color when Clear (mixed as ClearTrans and
// ClearAlpha, the scene's cleartrans and clearalpha, say), the scene's background
// Background (a stage-format section of the storyboard file, "" for none) that
// has run BackgroundTicks ticks, and the Layers by layer number (Layers hold
// their LayerNo). The fade follows: a rectangle of FadeColor with the opacity
// FadeAlpha (0 to 1; 0 draws nothing); a fade with an animation has no
// rectangle (Fade.colorFadeTime, rect.go:44-53 @ 54d4148a). Its slices are reused: they are valid
// until the next Tick.
type StoryboardView struct {
	Clear           bool
	ClearColor      [3]int
	ClearLayerNo    int
	ClearTrans      string
	ClearAlpha      [2]int
	Background      string
	BackgroundTicks int
	Layers          []StoryboardLayer
	// Texts are the text layers showing, each drawn after the Layers its After
	// says.
	Texts []StoryboardText
	// FadeAnim is the sprite of the fade's animation, drawn before the fade's
	// rectangle, when HasFadeAnim.
	FadeAnim    StoryboardLayer
	HasFadeAnim bool
	FadeColor   [3]int
	FadeAlpha   float64
}

// StoryboardButtons are the buttons of key.skip and key.cancel the game has: the
// six attack buttons and the start button.
var StoryboardButtons = []string{"a", "b", "c", "x", "y", "z", "s"}

// StoryboardPlayer plays one storyboard from its first scene to its end.
type StoryboardPlayer struct {
	// File is the storyboard played.
	File *character.StoryboardFile
	// Files are its sprite and sound files, read when it starts.
	Files character.StoryboardFiles

	fsys fs.FS
	rand func(n int) int
	// sounds are the storyboard's own sounds.
	sounds map[soundKey]character.Sound

	// backgrounds are the scenes' backgrounds by lower-case name.
	backgrounds map[string]*stage.Stage

	view      StoryboardView
	music     []StoryboardMusic
	soundCues []StoryboardSound

	// active is false once the storyboard has ended; ticks counts the Ticks.
	active bool
	ticks  int
	// scene is the index of the scene playing and counter its ticks so far,
	// endTimer the counter at which it ends (-1 until it is ending).
	scene, counter, endTimer int
	canceled                 bool
	// loadEnding is whether a waitforloading storyboard has started its
	// closing fade-out.
	loadEnding bool
	// skip and cancel are what was pressed since the last Tick.
	skip, cancel bool
	// musicFile is the music the storyboard started, musicPlaying whether it
	// started one that it stops at the end.
	musicFile    string
	musicPlaying bool
	// fadeIn and fadeOut are the motif's fades, shared by the scenes.
	fadeIn, fadeOut storyboardFade
	// bgTicks are the steps of each scene's background.
	bgTicks []int
	// layerAnim is, for each layer of each scene, the index in the
	// storyboard's Animations of its animation, -1 for a still sprite.
	layerAnim [][]int
	// animUpdates are the updates of each animation so far, animTick the Tick
	// of its last one. Layers of the same animation number share one
	// animation, updated once per tick (iniutils.go:2146-2149, anim.go:2587).
	animUpdates, animTick []int
	// motion is the motion of each layer of each scene, one Anim each.
	motion [][]layerMotion
	// width and viewHeight are the storyboard's view, in its own pixels;
	// heightScale is how many pixels a game pixel (of the 320x240 space text
	// is placed in) has on the view's own grid: the screen of text's raster
	// size (Ikemen GO's sys.heightScale) is the view, drawn at one pixel per
	// pixel.
	width, viewHeight float32
	heightScale       float64
	// fonts and texts are the storyboard's fonts and, for each layer of each
	// scene, its text (nil for a layer with none).
	fonts textFonts
	texts [][]*textLayer
	// dialogue is the current scene's text layers in the order a skip walks
	// them, dialoguePos the one it is at.
	dialogue    []int
	dialoguePos int
	// localScale is Anim.localScale of the storyboard's localcoord
	// (Anim.SetLocalcoord, anim.go:2447-2457).
	localScale float32
}

// layerMotion is what an Anim keeps of velocity, accel and friction (anim.go:
// 2509-2573), in the 320-wide units Ikemen GO divides every length into by
// localScale: speed is xvel, yvel; shift is vel, how far the layer has moved;
// accel is the layer's accel, friction its friction.
type layerMotion struct {
	speed, shift, accel, friction [2]float32
	// projection is the layer's projection mode.
	projection int
	// moves is whether the layer has a sprite to move: an Anim with none
	// is never updated (anim.go:2576-2578).
	moves bool
}

// storyboardFade is one of the motif's two fades (Ikemen GO's Fade,
// rect.go:11-190 @ 54d4148a).
type storyboardFade struct {
	active bool
	// time is the length of the color fade (0 with an animation), total of
	// the whole fade and remaining what is left of it.
	time, total, remaining int
	color                  [3]int
	in                     bool
	// anim is the index in the storyboard's Animations of the fade's
	// animation, -1 for none, which has run updates-1 ticks.
	anim, updates int
	// scale is the animation's size in the storyboard's view pixels per pixel
	// of its own localcoord: the storyboard's Anim.localScale over the fade's
	// (anim.go:2455, 2474-2475 @ 54d4148a).
	scale float32
	// shiftX is how far right the animation's own localcoord starts from the
	// storyboard's, in view pixels (Anim.SetPos, anim.go:2461-2463).
	shiftX float32
}

// NewStoryboardPlayer plays file, found in fsys, with the sprite and sound
// files it names (character.LoadStoryboardFiles). rand picks one of several
// music candidates of a scene.
func NewStoryboardPlayer(file *character.StoryboardFile, files character.StoryboardFiles, fsys fs.FS, rand func(n int) int) *StoryboardPlayer {
	sb := &file.Storyboard
	p := &StoryboardPlayer{
		File: file, Files: files, fsys: fsys, rand: rand, sounds: soundTable(files.Sounds),
		active: true, scene: sb.SceneDef.StartScene, endTimer: -1,
		bgTicks:     make([]int, len(sb.Scenes)),
		layerAnim:   make([][]int, len(sb.Scenes)),
		animUpdates: make([]int, len(sb.Animations)),
		animTick:    make([]int, len(sb.Animations)),
		motion:      make([][]layerMotion, len(sb.Scenes)),
		localScale:  localScale(sb.Info.Localcoord),
		width:       viewWidth(sb.Info.Localcoord),
		viewHeight:  viewHeight(sb.Info.Localcoord),
	}
	p.heightScale = float64(p.viewHeight) / gameHeight
	maxLayers := 0
	for i, scene := range sb.Scenes {
		p.layerAnim[i] = make([]int, len(scene.Layers))
		p.motion[i] = make([]layerMotion, len(scene.Layers))
		for j, layer := range scene.Layers {
			p.layerAnim[i][j] = animationIndex(sb.Animations, layer.Anim)
			p.motion[i][j] = newLayerMotion(&layer, p.layerAnim[i][j] >= 0, p.localScale)
		}
		maxLayers = max(maxLayers, len(scene.Layers))
	}
	// Starting the storyboard updates every animation once (storyboard.go:
	// 689-703); the first step's update comes in the same frame and is dropped.
	for i := range p.animUpdates {
		p.animUpdates[i] = 1
	}
	for _, motions := range p.motion {
		for i := range motions {
			motions[i].update()
		}
	}
	p.view.Layers = make([]StoryboardLayer, 0, maxLayers)
	p.view.Texts = make([]StoryboardText, 0, maxLayers)
	p.dialogue = make([]int, 0, maxLayers)
	p.loadBackgrounds()
	p.loadFonts()
	p.newTextLayers()
	return p
}

// FourThirdsWidth is the width of the 4:3 part of a localcoord lx x ly: lx
// itself, or ly*4/3 when lx is wider than 4:3 (wider), which Ikemen GO then fits
// to the height (Anim.SetLocalcoord, anim.go:2447-2457).
func FourThirdsWidth(lx, ly float64) (width float64, wider bool) {
	if lx*3 > ly*4 {
		return ly * 4 / 3, true
	}
	return lx, false
}

// localScale is Anim.localScale of a storyboard of this localcoord: 1 without
// a usable one, else a 4:3 view's width over 320 (anim.go:2447-2457).
func localScale(localcoord [2]int) float32 {
	lx, ly := float64(localcoord[0]), float64(localcoord[1])
	if lx <= 0 || ly <= 0 {
		return 1
	}
	width, _ := FourThirdsWidth(lx, ly)
	return float32(width / 320)
}

// viewWidth is the width of the view of a storyboard of this localcoord,
// 320 without a usable one.
func viewWidth(localcoord [2]int) float32 {
	if localcoord[0] <= 0 || localcoord[1] <= 0 {
		return 320
	}
	return float32(localcoord[0])
}

// viewHeight is the height of the view of a storyboard of this localcoord,
// 240 without a usable one.
func viewHeight(localcoord [2]int) float32 {
	if localcoord[0] <= 0 || localcoord[1] <= 0 {
		return gameHeight
	}
	return float32(localcoord[1])
}

// gameWidth is the width of the game's view, 320 whatever the storyboard's
// localcoord (sys.gameWidth, system.go:965-966 @ 54d4148a).
const gameWidth = 320

// gameHeight is the height of Ikemen GO's game space when the screen is 4:3
// or wider (system.go:654-676 @ 54d4148a).
const gameHeight = 240

// panning is the balance of a sound panned by x game pixels from the center
// of the view: 2*x/gameWidth at the pan range at the edge, held to -1..1
// (SoundEffect.updatePan, sound.go:1013-1026, soundPanPosition, 944-946 and
// soundPanner.set, 956 @ 54d4148a). StereoEffects is on by default
// (defaultConfig.ini:302), so the pan applies.
func panning(x float32) float32 {
	return min(max(2*x/gameWidth*panningRange/100, -1), 1)
}

// newLayerMotion is the motion a layer starts with (Anim.SetVelocity,
// SetAccel and the friction, iniutils.go:2189-2196, anim.go:2509-2525);
// animated says the layer has an animation.
func newLayerMotion(layer *storyboard.Layer, animated bool, scale float32) layerMotion {
	return layerMotion{
		speed:      [2]float32{layer.Velocity[0] / scale, layer.Velocity[1] / scale},
		accel:      [2]float32{layer.Accel[0] / scale, layer.Accel[1] / scale},
		friction:   layer.Friction,
		projection: projectionMode(layer.Projection),
		moves:      animated || layer.Spr[0] >= 0,
	}
}

// projectionMode is the Projection value of a layer's projection key: a name
// or a number, 0 for anything else (iniutils.go:2053-2073).
func projectionMode(name string) int {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "perspective":
		return 1
	case "perspective2":
		return 2
	}
	mode, err := strconv.Atoi(name)
	if err != nil {
		return 0
	}
	return mode
}

// update is Anim.updateVel without a maxdist, which no storyboard key sets
// (anim.go:2527-2573): the layer moves by its speed, which friction then
// scales and accel adds to; a speed under 0.1 stops when the friction is
// under 1.
func (m *layerMotion) update() {
	if !m.moves {
		return
	}
	for axis := range m.speed {
		m.shift[axis] += m.speed[axis]
		m.speed[axis] = m.speed[axis]*m.friction[axis] + m.accel[axis]
		if math.Abs(float64(m.speed[axis])) < 0.1 && math.Abs(float64(m.friction[axis])) < 1 {
			m.speed[axis] = 0
		}
	}
}

// animationIndex is the index of the animation number no in anims, -1 when
// there is none with frames (CurrentFrame finds the same one).
func animationIndex(anims []air.Animation, no int) int {
	return slices.IndexFunc(anims, func(a air.Animation) bool { return a.Number == no && len(a.Frames) > 0 })
}

// StoryboardPlayable is whether a storyboard can be played: it exists, it was
// read without error and its start scene exists. A character whose storyboard
// is not skips it.
func StoryboardPlayable(file *character.StoryboardFile) bool {
	if file == nil || file.Error != "" {
		return false
	}
	start := file.Storyboard.SceneDef.StartScene
	return start >= 0 && start < len(file.Storyboard.Scenes)
}

// Active is whether the storyboard is still playing.
func (p *StoryboardPlayer) Active() bool { return p.active }

// View is what to draw after the last Tick.
func (p *StoryboardPlayer) View() *StoryboardView { return &p.view }

// Press records a menu input of the player for the next Tick. The only one
// that is a storyboard key is NavCancel, from Escape and Backspace, which
// cancels whatever key.cancel lists (sys.esc, storyboard.go:857-861). The
// buttons of a device, keyboard keys, pads and the touch layout, arrive by name
// through PressButton.
func (p *StoryboardPlayer) Press(n Nav) {
	if n == NavCancel {
		p.mark(false, true)
	}
}

// PressButton records the press of the button name (a, b, c, x, y, z or s,
// the start button) of any player's device for the next Tick: it skips when
// key.skip lists the name and cancels when key.cancel does
// (uiRawInput(Key.Skip, -1) and Key.Cancel, storyboard.go:857-865 @ 54d4148a,
// which reads every player's buttons, system.go:1404-1515). A name the game
// has no button for (d, w, m) never matches.
func (p *StoryboardPlayer) PressButton(name string) {
	if !slices.Contains(StoryboardButtons, name) {
		return
	}
	def := &p.File.Storyboard.SceneDef
	p.mark(slices.Contains(def.SkipKeys, name), slices.Contains(def.CancelKeys, name))
}

func (p *StoryboardPlayer) mark(skip, cancel bool) {
	p.skip = p.skip || skip
	p.cancel = p.cancel || cancel
}

// DrainMusic returns dst truncated to length 0 followed by the music commands
// since the last call, in order, and empties them. It reuses dst's capacity.
func (p *StoryboardPlayer) DrainMusic(dst []StoryboardMusic) []StoryboardMusic {
	dst = append(dst[:0], p.music...)
	p.music = p.music[:0]
	return dst
}

// DrainSounds is DrainMusic for the sounds to play.
func (p *StoryboardPlayer) DrainSounds(dst []StoryboardSound) []StoryboardSound {
	dst = append(dst[:0], p.soundCues...)
	p.soundCues = p.soundCues[:0]
	return dst
}

// FindSound returns the decoded sample of the storyboard's sound file, as
// Fighter.FindSound does for a character's.
func (p *StoryboardPlayer) FindSound(group, sample int) (character.Sound, bool) {
	return playableSound(p.sounds, group, sample)
}

// Tick plays one tick (60 per second). Once Active is false the storyboard
// has ended and View holds nothing to draw.
func (p *StoryboardPlayer) Tick() {
	if !p.active {
		return
	}
	if p.ticks == 0 {
		p.begin()
	}
	p.ticks++
	p.step()
	if p.active {
		p.fillView()
	}
	p.stepFade()
	p.skip, p.cancel = false, false
}

// begin is the storyboard's reset (storyboard.go:674-678): stopmusic stops the
// music playing.
func (p *StoryboardPlayer) begin() {
	if p.File.Storyboard.SceneDef.StopMusic {
		p.stopMusic()
	}
}

func (p *StoryboardPlayer) stopMusic() {
	p.music = append(p.music, StoryboardMusic{Stop: true})
	p.musicFile = ""
}

// step is Storyboard.step (storyboard.go:832-1078) outside a match.
func (p *StoryboardPlayer) step() {
	sb := &p.File.Storyboard
	def := &sb.SceneDef
	if p.scene < 0 || p.scene >= len(sb.Scenes) {
		p.active = false
		return
	}
	scene := &sb.Scenes[p.scene]
	p.bgTicks[p.scene]++
	justStarted := p.counter == 0

	if !def.DisableCancel && p.cancel {
		p.canceled = true
	}
	// Skip walks the dialogue, and advances the scene once it is done or has
	// none (storyboard.go:882-910); waitforloading disables it (storyboard.go:
	// 876-879).
	if justStarted {
		p.buildDialogue(scene)
	}
	p.syncDialogue(scene)
	skipAdvances := p.skip && !def.WaitForLoading && p.skipDialogue(scene)

	// The fade-out starts fadeOut ticks before end.time, or on its last tick
	// without one; end.time 0 ends the scene at once (storyboard.go:
	// 912-947).
	reachedEnd := scene.EndTime <= 0
	if scene.EndTime > 0 {
		_, fadeLen, _ := p.fadeLengths(scene.FadeOut)
		startFadeAt := scene.EndTime - 1
		if fadeLen > 0 {
			startFadeAt = scene.EndTime - fadeLen
		}
		reachedEnd = p.counter >= max(startFadeAt, 0)
	}
	// A waitforloading storyboard waits for nothing here: the game loads
	// nothing while one plays, so Ikemen GO's condition (the loader idle and
	// the preloads ready, storyboard.go:930-951 @ 54d4148a) holds on the first
	// step. The fade-out starts then and ends the whole storyboard
	// (storyboard.go:1036-1048); holding the last scene until the loading ends
	// (storyboard.go:953-963) can never happen.
	if def.WaitForLoading && !p.canceled && !p.loadEnding && p.endTimer == -1 {
		p.loadEnding = true
		// false: not a user interruption, which would cut the fade-out.
		p.startFadeOut(scene.FadeOut, false)
		p.endTimer = p.counter + p.fadeOut.remaining
	}
	if p.endTimer == -1 && (reachedEnd || p.canceled || skipAdvances) {
		userInterrupt := p.canceled || skipAdvances
		p.startFadeOut(scene.FadeOut, userInterrupt)
		p.endTimer = p.counter + p.fadeOut.remaining
	}

	if justStarted {
		p.playSceneMusic(scene)
		p.startFade(&p.fadeIn, scene.FadeIn, true)
	}
	for i := range scene.Sounds {
		sound := &scene.Sounds[i]
		if p.counter != sound.StartTime {
			continue
		}
		p.cueSound(StoryboardSound{
			Group: sound.Value[0], Sample: sound.Value[1], VolumeScale: sound.VolumeScale, Pan: panning(sound.Pan),
			StartPosition: sound.StartPosition,
		})
	}
	// The update of the first step is the one the start made (see
	// NewStoryboardPlayer).
	if p.ticks > 1 {
		p.updateAnimations(scene)
	}
	p.stepTexts(scene)

	if p.endTimer != -1 && p.counter >= p.endTimer {
		p.endScene(scene)
		return
	}
	p.counter++
}

// updateAnimations advances the animation and the motion of each layer
// showing, the animation once per tick for each animation (storyboard.go:
// 1004-1010).
func (p *StoryboardPlayer) updateAnimations(scene *storyboard.Scene) {
	for i := range scene.Layers {
		if !layerShows(&scene.Layers[i], p.counter) {
			continue
		}
		p.motion[p.scene][i].update()
		index := p.layerAnim[p.scene][i]
		if index < 0 || p.animTick[index] == p.ticks {
			continue
		}
		p.animTick[index] = p.ticks
		p.animUpdates[index]++
	}
}

// layerShows is whether a layer is in its time window at counter.
func layerShows(layer *storyboard.Layer, counter int) bool {
	return counter >= layer.StartTime && (counter < layer.EndTime || layer.EndTime <= 0)
}

// endScene leaves the scene whose end timer has run out: for the next scene,
// the one a jump names, or the end of the storyboard after a cancel or the
// closing fade-out of waitforloading (storyboard.go:1031-1075). A jump out of
// range ends the storyboard too.
func (p *StoryboardPlayer) endScene(scene *storyboard.Scene) {
	sb := &p.File.Storyboard
	p.fadeOut.reset()
	p.counter, p.endTimer = 0, -1
	switch {
	case p.canceled || p.loadEnding:
		p.scene = len(sb.Scenes)
	case scene.Jump != nil && *scene.Jump != p.scene:
		p.scene = *scene.Jump
	default:
		p.scene++
	}
	if p.scene < 0 || p.scene >= len(sb.Scenes) {
		if p.musicPlaying && sb.SceneDef.StopMusic {
			p.stopMusic()
		}
		p.active = false
		return
	}
	// The next scene's fade-in starts in this very step, so no tick shows
	// without it (storyboard.go:1065-1068).
	p.startFade(&p.fadeIn, sb.Scenes[p.scene].FadeIn, true)
}

// startFadeOut is startFadeOutFrom with the storyboard's FadeStop policy
// (rect.go:185-209): a user interruption, or a fade-in still running, cuts the
// fade-out short instead of playing it.
func (p *StoryboardPlayer) startFadeOut(template storyboard.Fade, userInterrupt bool) {
	if userInterrupt || p.fadeIn.fading() {
		p.fadeIn.reset()
		p.fadeOut.reset()
		return
	}
	p.startFade(&p.fadeOut, template, false)
}

// playSceneMusic starts one of the scene's music candidates, unless it has
// none, the file is not found or it is the one playing already (music.go:
// 362-379).
func (p *StoryboardPlayer) playSceneMusic(scene *storyboard.Scene) {
	if len(scene.Music) == 0 {
		return
	}
	pick := 0
	if len(scene.Music) > 1 {
		pick = p.rand(len(scene.Music))
	}
	track := scene.Music[pick]
	file := p.findMusic(track.File)
	if file == "" || file == p.musicFile {
		return
	}
	p.music = append(p.music, StoryboardMusic{Path: file, Track: track, SampleRate: p.musicRate(file, track)})
	p.musicFile = file
	p.musicPlaying = true
}

// musicRate is the sample rate of the music file when the track counts
// samples (a loop point or a start position), else 0.
func (p *StoryboardPlayer) musicRate(file string, track storyboard.Track) int {
	if track.LoopStart == 0 && track.LoopEnd == 0 && track.StartPosition == 0 {
		return 0
	}
	data, err := fs.ReadFile(p.fsys, file)
	if err != nil {
		return 0
	}
	rate, _ := MusicSampleRate(data)
	return rate
}

// findMusic is the name in fsys of a music file, "" when there is none: beside
// the storyboard, then from the content root, then in data/, each in the
// folder itself then in its sound/ folder (SearchFile, common.go:646-740).
func (p *StoryboardPlayer) findMusic(file string) string {
	return p.find(file, "", "sound")
}

// find is the name in fsys of file, "" when there is none: in the folder of
// the storyboard, then the content root, then data/, each looked in at the
// subfolders in order ("" for the folder itself).
func (p *StoryboardPlayer) find(file string, subfolders ...string) string {
	return p.findFrom(storyboardRoots(p.File), file, subfolders...)
}

// findFrom is find with the folders to look in given: each is searched at the
// subfolders in order.
func (p *StoryboardPlayer) findFrom(roots []string, file string, subfolders ...string) string {
	return findInRoots(p.fsys, roots, file, subfolders...)
}

// findInRoots is the name in fsys of file, looked for in each of roots at each
// of the subfolders in order, whatever the case of its name.
func findInRoots(fsys fs.FS, roots []string, file string, subfolders ...string) string {
	if file == "" {
		return ""
	}
	for _, root := range roots {
		base, err := ResolvePath(fsys, ".", root)
		if err != nil {
			continue
		}
		for _, sub := range subfolders {
			found, err := ResolvePath(fsys, base, path.Join(sub, file))
			if err == nil {
				return found
			}
		}
	}
	return ""
}

// SpritePath is the name in fsys of the storyboard's sprite file, "" when
// there is none: where character.LoadStoryboardFiles looked for it.
func (p *StoryboardPlayer) SpritePath() string {
	return p.find(p.File.Storyboard.SceneDef.SpriteFile, "")
}

// fillView sets the view to what draws after the step (storyboard.go:
// 1080-1104), the counter being the one step left.
func (p *StoryboardPlayer) fillView() {
	scene := &p.File.Storyboard.Scenes[p.scene]
	v := &p.view
	v.Clear = scene.ClearColor[0] >= 0
	v.ClearColor = scene.ClearColor
	v.ClearLayerNo = scene.ClearLayerNo
	v.ClearTrans, v.ClearAlpha = scene.ClearTrans, scene.ClearAlpha
	v.Background = scene.BackgroundName
	v.BackgroundTicks = p.bgTicks[p.scene]
	v.Layers, v.Texts = v.Layers[:0], v.Texts[:0]
	for i := range scene.Layers {
		layer := &scene.Layers[i]
		if !layerShows(layer, p.counter) {
			continue
		}
		p.addLayerSprite(scene, layer, i)
		p.addText(scene, i)
	}
	v.FadeColor, v.FadeAlpha, v.HasFadeAnim = [3]int{}, 0, false
	switch {
	case p.fadeOut.isActive():
		p.fillFade(&p.fadeOut)
	case p.fadeIn.isActive():
		p.fillFade(&p.fadeIn)
	}
}

// addLayerSprite adds the sprite layer i of the scene shows, when it has one.
func (p *StoryboardPlayer) addLayerSprite(scene *storyboard.Scene, layer *storyboard.Layer, i int) {
	v := &p.view
	frame, ok := p.layerFrame(layer, p.layerAnim[p.scene][i])
	if !ok || frame.IsBlank() {
		return
	}
	motion := &p.motion[p.scene][i]
	frameX := float32(frame.X) * float32(math.Abs(float64(layer.Scale[0])))
	if layer.Facing < 0 {
		frameX = -frameX
	}
	frameY := float32(frame.Y) * layer.Scale[1]
	v.Layers = append(v.Layers, StoryboardLayer{
		LayerNo: layer.LayerNo, Group: frame.Group, Image: frame.Image,
		X:    layer.Offset[0] + scene.LayerAllPos[0] + motion.shift[0]*p.localScale + frameX,
		Y:    layer.Offset[1] + scene.LayerAllPos[1] + motion.shift[1]*p.localScale + frameY,
		Flip: frame.Flip, Blend: frame.Blend, Facing: layer.Facing, Scale: layer.Scale,
		Frame: [2]float32{frameX, frameY},
		Angle: layer.Angle, XAngle: layer.XAngle, YAngle: layer.YAngle, XShear: layer.XShear,
		FocalLength: layer.FocalLength * p.localScale, Projection: motion.projection, Window: layerWindow(layer.Window),
	})
}

// fillFade sets the view to the fade f shows: its animation's frame, then the
// color rectangle (Fade.draw, rect.go:152-175 @ 54d4148a). The animation is
// SetAnim's of a fade (iniutils.go:2166-2188): in the fade's localcoord, else
// the storyboard's, at offset 0, scale 1, facing right and layerno 1, as a
// scene has none of those keys; it draws whatever its layerno (rect.go:137-138)
// at the frame's own offset times its scale (anim.go:1092), from the left edge
// of its own localcoord (shiftX).
func (p *StoryboardPlayer) fillFade(f *storyboardFade) {
	v := &p.view
	v.FadeColor, v.FadeAlpha = f.color, f.alpha()
	if f.anim < 0 {
		return
	}
	frame, ok := CurrentFrame(p.File.Storyboard.Animations, p.File.Storyboard.Animations[f.anim].Number, f.updates-1)
	if !ok || frame.IsBlank() {
		return
	}
	v.HasFadeAnim = true
	frameX, frameY := float32(frame.X)*f.scale, float32(frame.Y)*f.scale
	v.FadeAnim = StoryboardLayer{
		Group: frame.Group, Image: frame.Image, X: frameX + f.shiftX, Y: frameY,
		Flip: frame.Flip, Blend: frame.Blend, Facing: 1, Scale: [2]float32{f.scale, f.scale}, Frame: [2]float32{frameX, frameY},
	}
}

// layerWindow is a layer's window put in order: Anim.SetWindow swaps inverted
// corners and takes four zeros for no window (anim.go:2478-2494).
func layerWindow(window [4]int) [4]float32 {
	x1, y1, x2, y2 := float32(window[0]), float32(window[1]), float32(window[2]), float32(window[3])
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	if y1 > y2 {
		y1, y2 = y2, y1
	}
	return [4]float32{x1, y1, x2, y2}
}

// layerFrame is the frame a layer shows: its animation's, which has run
// updates-1 ticks, else the still sprite spr names (iniutils.go:2146-2160).
func (p *StoryboardPlayer) layerFrame(layer *storyboard.Layer, index int) (air.Frame, bool) {
	if index < 0 {
		return air.Frame{Group: layer.Spr[0], Image: layer.Spr[1]}, true
	}
	return CurrentFrame(p.File.Storyboard.Animations, layer.Anim, p.animUpdates[index]-1)
}

// stepFade is the motif's fade step after the draw (script.go:5923-5928).
func (p *StoryboardPlayer) stepFade() {
	switch {
	case p.fadeOut.isActive():
		p.advanceFade(&p.fadeOut)
	case p.fadeIn.isActive():
		p.advanceFade(&p.fadeIn)
	}
}

func (f *storyboardFade) reset() { *f = storyboardFade{} }

// fadeLengths are the index of a fade's animation (-1 for none), the length
// of the fade and the length of its color fade. An animation with a length
// replaces the color fade: the fade lasts as long as it does and draws no
// rectangle (Fade.animLength, colorFadeTime and duration, rect.go:34-69).
func (p *StoryboardPlayer) fadeLengths(template storyboard.Fade) (anim, total, colorTime int) {
	anims := p.File.Storyboard.Animations
	anim = animationIndex(anims, template.Anim)
	animLen := 0
	if anim >= 0 {
		animLen = fadeAnimLength(anims[anim])
	}
	if animLen > 0 {
		return anim, animLen, 0
	}
	colorTime = max(template.Time, 0)
	return anim, colorTime, colorTime
}

// fadeAnimLength is the ticks an animation lasts once: its frames' times, an
// infinite frame (-1) counting one and a time of 0 or less none (Animation.
// GetLength, anim.go:681-699 @ 54d4148a).
func fadeAnimLength(a air.Animation) int {
	length := 0
	for _, frame := range a.Frames {
		switch {
		case frame.Time == -1:
			length++
		case frame.Time > 0:
			length += frame.Time
		}
	}
	return length
}

// startFade begins the fade the template describes in f, or clears it when it
// has no length (Fade.init, rect.go:71-110). The animation is reset and
// updated once.
func (p *StoryboardPlayer) startFade(f *storyboardFade, template storyboard.Fade, in bool) {
	anim, total, colorTime := p.fadeLengths(template)
	if total <= 0 {
		f.reset()
		return
	}
	scale, shiftX := p.fadePlacement(template.Localcoord)
	*f = storyboardFade{
		active: true, time: colorTime, total: total, remaining: total, color: template.Color, in: in,
		anim: anim, updates: 1, scale: scale, shiftX: shiftX,
	}
}

// fadePlacement is the size of a fade animation of this localcoord in the
// storyboard's view pixels per pixel, and how far right it starts from the
// storyboard's own left edge in view pixels: the difference of their offsetX,
// in game pixels, times the storyboard's pixels per game pixel (Anim.SetPos,
// anim.go:2461-2463). A fade naming no localcoord has the storyboard's
// (iniutils.go:2166-2188, 2760-2767); one with a component of 0 or less keeps
// a localScale of 1 and an offsetX of 0, as a 320x240 fade
// (Anim.SetLocalcoord returns early, anim.go:2447-2449, 2236).
func (p *StoryboardPlayer) fadePlacement(localcoord [2]int) (scale, shiftX float32) {
	if localcoord == [2]int{} {
		return 1, 0
	}
	scale = p.localScale / localScale(localcoord)
	fade := localcoordOffsetX(float64(localcoord[0]), float64(localcoord[1]))
	shiftX = float32((fade - p.textOffsetX()) * float64(p.localScale))
	return scale, shiftX
}

func (f *storyboardFade) isActive() bool { return f.active && f.remaining >= 0 && f.total > 0 }

// fading is whether the fade has ticks left (rect.go:177-179).
func (f *storyboardFade) fading() bool { return f.isActive() && f.remaining > 0 }

// advanceFade is Fade.step (rect.go:103-123 @ 54d4148a): its animation
// advances and a tick runs out. The animation's update of the first step falls
// in the frame that started the fade, and an Anim updates once per frame
// (anim.go:2579-2582), so only the later steps advance it. The fade's sound,
// which Ikemen GO plays from the motif's sound file (rect.go:107-114), is not
// played (ADR 050).
func (p *StoryboardPlayer) advanceFade(f *storyboardFade) {
	first := f.remaining == f.total
	if f.anim >= 0 && !first {
		f.updates++
	}
	f.remaining--
	if f.remaining < 0 {
		f.reset()
	}
}

// cueSound queues the sound to play if the storyboard's sound file has it.
func (p *StoryboardPlayer) cueSound(s StoryboardSound) {
	if _, ok := p.FindSound(s.Group, s.Sample); !ok {
		return
	}
	p.soundCues = append(p.soundCues, s)
}

// alpha is the opacity of the fade's rectangle, 0 to 1; a fade with no color
// time has none (Fade.draw, rect.go:152-175).
func (f *storyboardFade) alpha() float64 {
	if f.time <= 0 {
		return 0
	}
	elapsed := f.total - f.remaining
	if elapsed < 0 || elapsed > f.time {
		return 0
	}
	var alpha float64
	if f.in {
		alpha = math.Floor(255 - 255*float64(elapsed-1)/float64(f.time))
	} else {
		alpha = math.Floor(255 * float64(elapsed) / float64(f.time))
	}
	return min(max(alpha, 0), 255) / 255
}
