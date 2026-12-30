package game

import (
	"slices"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/engine/v2/statemachine"
	"github.com/openkakutou/sff"
)

// The portrait each side shows until a line asks for another one, talking or not: the large portrait, as Ikemen GO
// does for a motif that says nothing (p1.face.spr and p1.face.active.spr, v1.0.0, defaultMotif.ini:5315-5331).
const (
	defaultFaceGroup = portraitGroup
	defaultFaceImage = portraitImageLarge
)

// Dialogue is what a character dialogue shows (Ikemen GO's MotifDialogue, v1.0.0, motif.go:3942-4990). The engine
// plays it: its times, its texts, and what its tags do to the fighters.
type Dialogue struct {
	Sides [2]DialogueSide
	// Side is the side of the line played, 0 or 1, and -1 before the first and for a line of neither.
	Side int
	// Started is false while the boxes stand alone.
	Started bool
	// Ticks are the ticks since it began.
	Ticks int

	of      *round.Dialogue
	talking int
}

// DialogueSide is what a side of the screen shows.
type DialogueSide struct {
	Name string
	// Text is the line as the character wrote it, a backslash and an n for a new line, and Typed how many of its
	// characters show.
	Text  string
	Typed int
	// Face is the portrait shown, moving since FaceTicks; Still is the one it is placed by, that of the side that listens.
	Face, Still DialogueFace
	FaceTicks   int

	talking DialogueFace
	// restart is set by a tag that gives the talking portrait again: it starts over (setFaceActive, motif.go:4597).
	restart bool
}

// DialogueFace is a portrait: an animation of the fighter in Slot, or one of its sprites. The zero value is none.
type DialogueFace struct {
	Shown bool
	Slot  int
	// Group is the animation's number when Image is -1.
	Group, Image int
}

// Dialogue is the character dialogue that plays, nil when none does.
func (m *Match) Dialogue() *Dialogue { return m.dialogue }

// BarsHidden reports the lifebars hidden by a character dialogue: while one plays, and before it when its controller
// says so (FightScreen.visible, v1.0.0, fightscreen.go:5622-5629).
func (m *Match) BarsHidden() bool {
	if m.team != nil {
		return m.team.Dialogue().Active() || m.team.DialogueHidesBars()
	}
	return m.runner != nil && (m.runner.Dialogue().Active() || m.runner.DialogueHidesBars())
}

// HidesWithBars reports that what hides with the bars is hidden: they are, or a fighter hides them (shouldHideWithBars,
// v1.0.0, system.go:6965).
func (m *Match) HidesWithBars() bool { return m.BarsHidden() || m.FighterHidesBars() }

// FighterHidesBars reports the bars a fighter hides for all (NoBarDisplay). The calls, the combo counters and the
// messages stay.
func (m *Match) FighterHidesBars() bool { return m.AssertedByAny("nobardisplay") }

// FighterHidesTime reports the clock a fighter hides (NoTimeDisplay).
func (m *Match) FighterHidesTime() bool { return m.AssertedByAny("notimedisplay") }

// stepDialogue follows the dialogue the engine has just played a tick of.
func (m *Match) stepDialogue() {
	switch {
	case m.team != nil:
		m.followDialogue(m.team.Dialogue(), m.team.DialoguePlayers(), m.team.DialogueTags())
	case m.runner != nil:
		m.followDialogue(m.runner.Dialogue(), m.runner.DialoguePlayers(), m.runner.DialogueTags())
	}
}

func (m *Match) followDialogue(playing *round.Dialogue, players engine.DialoguePlayers, tags []engine.DialogueTag) {
	if !playing.Active() {
		m.dialogue = nil
		return
	}
	if m.dialogue == nil || m.dialogue.of != playing {
		m.dialogue = m.newDialogue(playing, players)
		return
	}
	d := m.dialogue
	d.Ticks++
	for _, tag := range tags {
		m.applyDialogueTag(d, tag)
	}
	d.Started = playing.Started()
	d.Side = -1
	if side := playing.ActiveSide(); side == 1 || side == 2 {
		d.Side = side - 1
	}
	for side := range d.Sides {
		d.Sides[side].Text, d.Sides[side].Typed = playing.Text(side + 1)
	}
	d.moveFaces(playing.TalkingSide(), playing.Moved())
}

// newDialogue is a dialogue on its first tick, with the speaker on player 1's side and its enemy on player 2's
// (initDefaults, v1.0.0, motif.go:4272-4353).
func (m *Match) newDialogue(playing *round.Dialogue, players engine.DialoguePlayers) *Dialogue {
	d := &Dialogue{of: playing, Side: -1}
	for side, slot := range [2]int{players.Speaker, players.Enemy} {
		if slot < 0 {
			continue
		}
		face := DialogueFace{Shown: true, Slot: slot, Group: defaultFaceGroup, Image: defaultFaceImage}
		if m.hasFace(face) {
			d.Sides[side].Still, d.Sides[side].talking = face, face
		}
		d.Sides[side].Name = m.program(slot).ShownName()
	}
	d.moveFaces(0, false)
	return d
}

// moveFaces steps the portrait of each side, that of a side that starts or stops talking from its beginning
// (MotifDialogue.step, v1.0.0, motif.go:4855-4925). talking is 1, 2 or 0 for nobody; without moved they stand still.
func (d *Dialogue) moveFaces(talking int, moved bool) {
	before := d.talking
	d.talking = talking
	for i := range d.Sides {
		s := &d.Sides[i]
		face := s.Still
		if talking == i+1 && s.talking.Shown {
			face = s.talking
		}
		changed := (before == i+1) != (talking == i+1)
		restarted := s.restart && face == s.talking
		s.restart = false
		if changed || restarted || face != s.Face {
			s.Face, s.FaceTicks = face, 0
			continue
		}
		if moved {
			s.FaceTicks++
		}
	}
}

// applyDialogueTag shows or plays what a tag asks for (applyToken, v1.0.0, motif.go:4524-4675).
func (m *Match) applyDialogueTag(d *Dialogue, tag engine.DialogueTag) {
	if tag.Param == "sound" {
		m.queueDialogueSound(tag)
		return
	}
	if tag.Side != 1 && tag.Side != 2 {
		return
	}
	side := &d.Sides[tag.Side-1]
	switch tag.Param {
	case "name":
		side.Name = m.dialogueName(tag, side.Name)
	case "face":
		if face, ok := m.dialogueFace(tag); ok {
			side.Still = face
		}
	case "faceactive":
		if face, ok := m.dialogueFace(tag); ok {
			side.talking, side.restart = face, true
		}
	}
}

func (m *Match) queueDialogueSound(tag engine.DialogueTag) {
	group, hasGroup := tag.NumberAt(0)
	sample, hasSample := tag.NumberAt(1)
	if tag.Slot < 0 || !hasGroup || !hasSample {
		return
	}
	percent := 100.0
	if volume, ok := tag.NumberAt(2); ok {
		percent = float64(volume)
	}
	mix := statemachine.OwnMix(&m.runtime(tag.Slot).Context, int(percent))
	m.cues = append(m.cues, m.startVoice(tag.Slot, evaluator.SoundEvent{Group: int(group), Sample: int(sample), Channel: -1, Mix: mix}))
}

// dialogueName is the display name of the player a name tag names, else the text written in it, else shown.
func (m *Match) dialogueName(tag engine.DialogueTag, shown string) string {
	if tag.Slot >= 0 {
		return m.program(tag.Slot).ShownName()
	}
	if len(tag.Values) > 0 && !tag.Values[0].IsNumber && tag.Values[0].Text != "" {
		return tag.Values[0].Text
	}
	if tag.Redirection != "" {
		return tag.Redirection
	}
	return shown
}

// dialogueFace is the portrait of a face tag, false when the character has it not: the side then keeps its own.
func (m *Match) dialogueFace(tag engine.DialogueTag) (DialogueFace, bool) {
	group, ok := tag.NumberAt(0)
	if !ok || tag.Slot < 0 {
		return DialogueFace{}, false
	}
	face := DialogueFace{Shown: true, Slot: tag.Slot, Group: int(group), Image: -1}
	if image, ok := tag.NumberAt(1); ok {
		face.Image = int(image)
	}
	return face, m.hasFace(face)
}

func (m *Match) hasFace(face DialogueFace) bool {
	frame, ok := m.FaceFrame(face, 0)
	if !ok || face.Image < 0 {
		return ok
	}
	_, ok = m.FaceSprite(face, frame)
	return ok
}

// FirstFaceFrame is the first frame of a portrait that has a sprite: a portrait may begin with a blank one.
func (m *Match) FirstFaceFrame(face DialogueFace) (air.Frame, bool) {
	first, ok := m.FaceFrame(face, 0)
	if !ok || face.Image >= 0 {
		return first, ok
	}
	for _, a := range m.Fighter(face.Slot).Char.Animations {
		if a.Number != face.Group {
			continue
		}
		for _, frame := range a.Frames {
			if _, ok := m.FaceSprite(face, frame); ok {
				return frame, true
			}
		}
	}
	return first, false
}

// FaceFrame is the frame a portrait shows after ticks: that of its animation, or its one sprite.
func (m *Match) FaceFrame(face DialogueFace, ticks int) (air.Frame, bool) {
	fighter := m.Fighter(face.Slot)
	if !face.Shown || fighter == nil || fighter.Char == nil {
		return air.Frame{}, false
	}
	if face.Image >= 0 {
		return air.Frame{Group: face.Group, Image: face.Image}, true
	}
	return CurrentFrame(fighter.Char.Animations, face.Group, ticks)
}

// FaceSprite is the sprite of a portrait's frame, with its size and its axis.
func (m *Match) FaceSprite(face DialogueFace, frame air.Frame) (sff.Sprite, bool) {
	return m.Fighter(face.Slot).sprite(frame.Group, frame.Image)
}

// sprite is a sprite of the character's sheet, false when it has none of that number.
func (f *Fighter) sprite(group, image int) (sff.Sprite, bool) {
	for _, g := range f.Char.Sprites {
		i := slices.IndexFunc(g.Sprites, func(s sff.Sprite) bool { return s.Group == group && s.Image == image })
		if i >= 0 {
			return g.Sprites[i], g.Sprites[i].Width > 0 && g.Sprites[i].Height > 0
		}
	}
	return sff.Sprite{}, false
}
