package game

import (
	"io/fs"
	"math"
	"path"
	"slices"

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
// shortcut: text layers (and so the dialogue skip), palfx, layer windows,
// angle, shear, focal length, velocity, accel, friction, fade animations and
// sounds, clearalpha and cleartrans, videos, 3D models and the
// waitforloading end are not played; upgrade with the follow-up item.

// StoryboardMusic is a music command of a storyboard: stop the music, or play
// the file at Path (a name in the content file system) with the Track's loop,
// volume and position.
type StoryboardMusic struct {
	Stop  bool
	Path  string
	Track storyboard.Track
}

// StoryboardSound is a sound the storyboard starts: the sample (Group,
// Sample) of its own sound file, found with FindSound.
type StoryboardSound struct {
	Group, Sample                     int
	VolumeScale                       int
	Pan                               float32
	LoopStart, LoopEnd, StartPosition int
}

// StoryboardLayer is a layer to draw: the sprite (Group, Image) of the
// storyboard's sprite file, at X, Y from the screen origin (the layer's offset,
// layerall.pos and the frame's own offset, its x negated by a layer facing
// left: anim.go:1092 and 2606-2609 @ 54d4148a), mirrored by Flip, blended by
// Blend, and scaled by Facing and Scale as the layer says.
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
}

// StoryboardView is what to draw after a Tick. Ikemen GO draws the whole
// storyboard three times, for layer numbers 0, 1 and 2 (script.go:6195-6197),
// each time the clear color when its ClearLayerNo is that number, the scene's
// background elements of that number, and the layers of that number. The view
// holds, in that order: the clear color when Clear, the scene's background
// Background (a stage-format section of the storyboard file, "" for none) that
// has run BackgroundTicks ticks, and the Layers by layer number (Layers hold
// their LayerNo). The fade follows: a rectangle of FadeColor with the opacity
// FadeAlpha (0 to 1; 0 draws nothing). Its slices are reused: they are valid
// until the next Tick.
type StoryboardView struct {
	Clear           bool
	ClearColor      [3]int
	ClearLayerNo    int
	Background      string
	BackgroundTicks int
	Layers          []StoryboardLayer
	FadeColor       [3]int
	FadeAlpha       float64
}

// attackButtons are the buttons of key.skip and key.cancel an attack button of
// the player can stand for.
var attackButtons = []string{"a", "b", "c", "x", "y", "z"}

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
}

// storyboardFade is one of the motif's two fades (Ikemen GO's Fade without
// animation, rect.go:11-190).
type storyboardFade struct {
	active bool
	// time is the length of the color fade, total of the whole fade and
	// remaining what is left of it.
	time, total, remaining int
	color                  [3]int
	in                     bool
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
	}
	maxLayers := 0
	for i, scene := range sb.Scenes {
		p.layerAnim[i] = make([]int, len(scene.Layers))
		for j, layer := range scene.Layers {
			p.layerAnim[i][j] = animationIndex(sb.Animations, layer.Anim)
		}
		maxLayers = max(maxLayers, len(scene.Layers))
	}
	// Starting the storyboard updates every animation once (storyboard.go:
	// 689-703); the first step's update comes in the same frame and is dropped.
	for i := range p.animUpdates {
		p.animUpdates[i] = 1
	}
	p.view.Layers = make([]StoryboardLayer, 0, maxLayers)
	p.loadBackgrounds()
	return p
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

// Press records an input of the player for the next Tick. The flow only sees
// menu inputs, so each stands for the buttons Ikemen GO's key.skip and
// key.cancel (SceneDef.SkipKeys and CancelKeys) could name: NavPause is the
// start button, "s"; NavConfirm an attack button (a, b, c, x, y or z); NavCancel
// is Escape (sys.esc, storyboard.go:869-873), which cancels whatever
// key.cancel lists. Escape reaches the flow as NavCancel outside a match
// (gfx/input.go:55-60).
func (p *StoryboardPlayer) Press(n Nav) {
	def := &p.File.Storyboard.SceneDef
	switch n {
	case NavPause:
		p.mark(slices.Contains(def.SkipKeys, "s"), slices.Contains(def.CancelKeys, "s"))
	case NavConfirm:
		p.mark(hasButton(def.SkipKeys, attackButtons), hasButton(def.CancelKeys, attackButtons))
	case NavCancel:
		p.mark(false, true)
	}
}

func (p *StoryboardPlayer) mark(skip, cancel bool) {
	p.skip = p.skip || skip
	p.cancel = p.cancel || cancel
}

// hasButton is whether keys names one of buttons.
func hasButton(keys, buttons []string) bool {
	return slices.ContainsFunc(keys, func(k string) bool { return slices.Contains(buttons, k) })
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
	// With no text layer, skip always advances the scene (storyboard.go:
	// 905-909); waitforloading disables it (storyboard.go:876-879).
	skipAdvances := p.skip && !def.WaitForLoading

	// The fade-out starts fadeOut ticks before end.time, or on its last tick
	// without one; end.time 0 ends the scene at once (storyboard.go:
	// 912-947).
	reachedEnd := scene.EndTime <= 0
	if scene.EndTime > 0 {
		fadeLen := max(scene.FadeOut.Time, 0)
		startFadeAt := scene.EndTime - 1
		if fadeLen > 0 {
			startFadeAt = scene.EndTime - fadeLen
		}
		reachedEnd = p.counter >= max(startFadeAt, 0)
	}
	if p.endTimer == -1 && (reachedEnd || p.canceled || skipAdvances) {
		userInterrupt := p.canceled || skipAdvances
		p.startFadeOut(scene.FadeOut, userInterrupt)
		p.endTimer = p.counter + p.fadeOut.remaining
	}

	if justStarted {
		p.playSceneMusic(scene)
		p.fadeIn.start(scene.FadeIn, true)
	}
	for i := range scene.Sounds {
		sound := &scene.Sounds[i]
		if p.counter != sound.StartTime {
			continue
		}
		if _, ok := p.FindSound(sound.Value[0], sound.Value[1]); !ok {
			continue
		}
		p.soundCues = append(p.soundCues, StoryboardSound{
			Group: sound.Value[0], Sample: sound.Value[1], VolumeScale: sound.VolumeScale, Pan: sound.Pan,
			LoopStart: sound.LoopStart, LoopEnd: sound.LoopEnd, StartPosition: sound.StartPosition,
		})
	}
	// The update of the first step is the one the start made (see
	// NewStoryboardPlayer).
	if p.ticks > 1 {
		p.updateAnimations(scene)
	}

	if p.endTimer != -1 && p.counter >= p.endTimer {
		p.endScene(scene)
		return
	}
	p.counter++
}

// updateAnimations advances the animation of each layer showing, once per tick
// for each animation (storyboard.go:1004-1010).
func (p *StoryboardPlayer) updateAnimations(scene *storyboard.Scene) {
	for i := range scene.Layers {
		index := p.layerAnim[p.scene][i]
		if index < 0 || !layerShows(&scene.Layers[i], p.counter) || p.animTick[index] == p.ticks {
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
// the one a jump names, or the end of the storyboard after a cancel
// (storyboard.go:1031-1075). A jump out of range ends the storyboard too.
func (p *StoryboardPlayer) endScene(scene *storyboard.Scene) {
	sb := &p.File.Storyboard
	p.fadeOut.reset()
	p.counter, p.endTimer = 0, -1
	switch {
	case p.canceled:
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
	p.fadeIn.start(sb.Scenes[p.scene].FadeIn, true)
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
	p.fadeOut.start(template, false)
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
	p.music = append(p.music, StoryboardMusic{Path: file, Track: track})
	p.musicFile = file
	p.musicPlaying = true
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
	if file == "" {
		return ""
	}
	for _, root := range storyboardRoots(p.File) {
		base, err := ResolvePath(p.fsys, ".", root)
		if err != nil {
			continue
		}
		for _, sub := range subfolders {
			found, err := ResolvePath(p.fsys, base, path.Join(sub, file))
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
	v.Background = scene.BackgroundName
	v.BackgroundTicks = p.bgTicks[p.scene]
	v.Layers = v.Layers[:0]
	for i := range scene.Layers {
		layer := &scene.Layers[i]
		if !layerShows(layer, p.counter) {
			continue
		}
		frame, ok := p.layerFrame(layer, p.layerAnim[p.scene][i])
		if !ok || frame.IsBlank() {
			continue
		}
		frameX := float32(frame.X)
		if layer.Facing < 0 {
			frameX = -frameX
		}
		v.Layers = append(v.Layers, StoryboardLayer{
			LayerNo: layer.LayerNo, Group: frame.Group, Image: frame.Image,
			X:    layer.Offset[0] + scene.LayerAllPos[0] + frameX,
			Y:    layer.Offset[1] + scene.LayerAllPos[1] + float32(frame.Y),
			Flip: frame.Flip, Blend: frame.Blend, Facing: layer.Facing, Scale: layer.Scale,
		})
	}
	v.FadeColor, v.FadeAlpha = [3]int{}, 0
	switch {
	case p.fadeOut.isActive():
		v.FadeColor, v.FadeAlpha = p.fadeOut.color, p.fadeOut.alpha()
	case p.fadeIn.isActive():
		v.FadeColor, v.FadeAlpha = p.fadeIn.color, p.fadeIn.alpha()
	}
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
		p.fadeOut.step()
	case p.fadeIn.isActive():
		p.fadeIn.step()
	}
}

func (f *storyboardFade) reset() { *f = storyboardFade{} }

// start begins the fade the template describes, or clears it when it has no
// length (Fade.init, rect.go:71-98).
func (f *storyboardFade) start(template storyboard.Fade, in bool) {
	total := max(template.Time, 0)
	if total == 0 {
		f.reset()
		return
	}
	*f = storyboardFade{active: true, time: total, total: total, remaining: total, color: template.Color, in: in}
}

func (f *storyboardFade) isActive() bool { return f.active && f.remaining >= 0 && f.total > 0 }

// fading is whether the fade has ticks left (rect.go:177-179).
func (f *storyboardFade) fading() bool { return f.isActive() && f.remaining > 0 }

func (f *storyboardFade) step() {
	f.remaining--
	if f.remaining < 0 {
		f.reset()
	}
}

// alpha is the opacity of the fade's rectangle, 0 to 1 (Fade.draw,
// rect.go:152-175).
func (f *storyboardFade) alpha() float64 {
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
