package game

import (
	"strings"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// maxAfterImageLength is Ikemen GO's MaxAimgLength.
const maxAfterImageLength = 60

// Anim is a fighter's animation as drawn: its number, the ticks elapsed in
// it (engine Context.AnimElapsed) and the slots whose animations (Owner) and
// sprites (SpriteOwner) it is drawn from -- the fighter's own, or another
// player's (ChangeAnim, ChangeAnim2).
type Anim struct {
	No, Time int
	Owner    int
	// SpriteOwner is the slot whose sprites draw it (and whose palette, see Match.drawnRemaps): the fighter's own unless spriteplayerno names another.
	SpriteOwner int
	// Sprites are the sprites shown in place of those it names (RemapSprite), nil for none.
	Sprites *evaluator.SpriteRemaps
}

// Ghost is one recorded frame of an afterimage: the animation the fighter was
// drawn with (Match.DrawnAnim), where (in the common space) and facing which way, the size its sprite is
// drawn at, and its sprpriority, 2 under the fighter's (char.go:1525).
type Ghost struct {
	Anim     Anim
	Position match.Position
	Scale    [2]float64
	// Angle is the turn of its sprite, in degrees counter-clockwise (AngleDrawn).
	Angle float64
	// OffsetFix is what the frames' AIR offsets are multiplied by (AnimOffsetFix).
	OffsetFix [2]float64
	Facing    match.Facing
	Priority  int
	// Remaps are the palette remaps the fighter had when it was recorded: a ghost
	// keeps the colours it was drawn with (char.go:1770).
	Remaps evaluator.PalRemaps
	// Undarkened is whether the darkening of a SuperPause left the fighter out when it was recorded, which the ghost keeps.
	Undarkened bool
}

// GhostDraw is a ghost to draw, tinted as a PalFX: Add added to its colours,
// then the whole multiplied by Mul (0..1 scale). Step is how many steps back it is (0 for the
// newest).
type GhostDraw struct {
	Ghost
	Mul, Add [3]float32
	Step     int
}

// AfterImage is a fighter's afterimage trail (Ikemen GO AfterImage, v1.0.0,
// char.go:1300-1590): every timegap ticks it records the fighter's frame;
// every framegap-th record shows behind the fighter, its colours darkening
// step by step (palbright + paladd per step, palcontrast times palmul per
// step), for time ticks.
// shortcut: palcolor, palinvertall and palhueshift are not applied, and
// ignorehitpause = 0 is not read (a hit pause goes on recording, as by
// default).
type AfterImage struct {
	time, length, timeGap, frameGap int
	bright, contrast, postBright    [3]int
	add                             [3]int
	mul                             [3]float32
	// Trans and Alpha are how the ghosts mix with what is behind them, as
	// SpritePasses reads them; Trans is "" for the blend of
	// the frame recorded.
	Trans                         string
	Alpha                         [2]int
	ring                          []Ghost
	idx, recCount, restGap, count int
	// cue is the trail as the last tick draws it.
	cue afterImageCue
}

// afterImageCue is what the ghosts are read from: Ikemen GO adds the images of
// a tick to its drawing before it records the tick (recAndCue, char.go:
// 1547-1590), so the newest ghost is framegap records before the present one.
type afterImageCue struct {
	active               bool
	idx, recCount, count int
}

// Start begins the trail an AfterImage event asks for (afterImage.Run,
// bytecode.go:7280-7412): time 1, length 20, palbright 30,30,30,
// palcontrast 120,120,220, palpostbright 0, paladd 10,10,25, palmul
// .65,.65,.75, timegap 1, framegap 4, unless given.
// ikemen is whether the character that owns the state running the controller is one of Ikemen GO: only then is the alpha
// of a trans sub read, a MUGEN character's having its default alphas.
func (a *AfterImage) Start(e evaluator.ControllerEvent, ikemen bool) {
	*a = AfterImage{time: 1, length: 20, timeGap: 1, frameGap: 4,
		bright: [3]int{30, 30, 30}, contrast: [3]int{120, 120, 220},
		add: [3]int{10, 10, 25}, mul: [3]float32{0.65, 0.65, 0.75}}
	ints := []struct {
		name string
		dst  *int
	}{{"time", &a.time}, {"length", &a.length}, {"timegap", &a.timeGap}, {"framegap", &a.frameGap}}
	for _, p := range ints {
		if v := e.Param(p.name).Values; len(v) > 0 {
			*p.dst = int(v[0])
		}
	}
	// A timegap under 1 is 1 (bytecode.go:7328-7329).
	a.timeGap = max(a.timeGap, 1)
	triples := []struct {
		name string
		dst  *[3]int
	}{{"palbright", &a.bright}, {"palcontrast", &a.contrast}, {"palpostbright", &a.postBright}, {"paladd", &a.add}}
	for _, p := range triples {
		for i, v := range firstThree(e.Param(p.name).Values) {
			p.dst[i] = int(v)
		}
	}
	for i, v := range firstThree(e.Param("palmul").Values) {
		a.mul[i] = float32(v)
	}
	a.Trans, a.Alpha = ghostTrans(e, ikemen)
	a.length = min(max(a.length, 1), maxAfterImageLength)
	// One more than the length: the cue reads the oldest image it may show after
	// the tick has recorded its own.
	a.ring = make([]Ghost, a.length+1)
}

// firstThree is values cut to the three a colour has.
func firstThree(values []float64) []float64 { return values[:min(len(values), 3)] }

// transAlphas is each trans type's default source and destination alpha (paramTrans, v1.0.0, compiler.go:6422-6455).
// shortcut: the engine reads the same table for Explod and Trans (statemachine.transOf) but does not export it; upgrade
// when it does.
var transAlphas = map[string][2]int{
	"default": {255, 0}, "none": {255, 0}, "add": {255, 255}, "add1": {255, 128},
	"addalpha": {255, 0}, "sub": {255, 255}, "subadd": {255, 255},
}

// ghostTrans is the trans type and the alphas of an AfterImage event, as paramTrans reads them (compiler.go:6391-6505):
// the type's default alphas, which alpha replaces, cut to 0..255. The alpha of sub is read for a character of Ikemen GO
// only (compiler.go:6495-6500). A type that is blank or not known, or an alpha with no type, is ignored: the trail has
// no type and its frames' own blends decide.
func ghostTrans(e evaluator.ControllerEvent, ikemen bool) (string, [2]int) {
	trans := strings.ToLower(strings.TrimSpace(e.Param("trans").Raw))
	alpha, known := transAlphas[trans]
	if !known {
		return "", [2]int{255, 0}
	}
	if trans == "sub" && !ikemen {
		return trans, alpha
	}
	for i, v := range e.Param("alpha").Values {
		if i < len(alpha) {
			alpha[i] = min(max(int(v), 0), 255)
		}
	}
	return trans, alpha
}

// SetTime is AfterImageTime (bytecode.go:7414-7445): time (1 counts as 0)
// starts the trail's time over. A trail that has ended is gone: nothing brings it
// back but an AfterImage (char.go:13000-13007).
func (a *AfterImage) SetTime(e evaluator.ControllerEvent) {
	if len(a.ring) == 0 {
		return
	}
	t := 0
	if v := e.Param("time").Values; len(v) > 0 {
		t = int(v[0])
	}
	if t == 1 {
		t = 0
	}
	a.time, a.count = t, 0
}

// Active reports the trail running (isActive, char.go:1537-1545).
func (a *AfterImage) Active() bool {
	if a.time == 0 || a.timeGap < 1 || a.frameGap < 1 || len(a.ring) == 0 {
		return false
	}
	return a.time < 0 || a.count < a.timeGap*a.length+a.time-1
}

// Record ends a tick of the trail: the ghosts to draw are those of before it,
// then the fighter's frame g is recorded, unless a pause holds the fighter
// (recAndCue and recAfterImg, char.go:1487-1590).
func (a *AfterImage) Record(g Ghost, paused bool) {
	a.cue = afterImageCue{active: a.Active(), idx: a.idx, recCount: a.recCount, count: a.count}
	if !a.cue.active {
		a.ring = nil
		return
	}
	if paused {
		return
	}
	if a.restGap <= 0 {
		a.ring[a.idx] = g
		a.idx = (a.idx + 1) % len(a.ring)
		a.recCount++
		a.restGap = a.timeGap
	}
	a.restGap--
	a.count++
}

// Ghosts appends to dst the ghosts to draw, newest first (recAndCue,
// char.go:1547-1586).
func (a *AfterImage) Ghosts(dst []GhostDraw) []GhostDraw {
	dst = dst[:0]
	if !a.cue.active {
		return dst
	}
	steps := min(a.cue.recCount, a.length) / a.frameGap
	add, mul := a.bright, a.contrast
	for step := range steps {
		if step > 0 {
			for j := range 3 {
				add[j] += a.add[j]
				mul[j] = int(float32(mul[j]) * a.mul[j])
			}
			if step == 1 {
				for j := range 3 {
					add[j] += a.postBright[j]
				}
			}
		}
		back := (step + 1) * a.frameGap
		if a.time > 0 && a.cue.count/a.timeGap-back >= (a.time-2)/a.timeGap+1 {
			continue
		}
		var d GhostDraw
		d.Ghost = a.ring[(a.cue.idx-back+len(a.ring))%len(a.ring)]
		d.Step = step
		for j := range 3 {
			d.Mul[j] = float32(mul[j]) / 256
			d.Add[j] = float32(add[j]) / 255
		}
		dst = append(dst, d)
	}
	return dst
}
