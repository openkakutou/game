package lifebarview

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
)

// Match fills l with the lifebar of f's match: the bars and texts, then the
// faces (sized by faces), win icons, combo counters and calls.
func (v *View) Match(l *List, f *game.Flow, faces *Faces) {
	m := f.Match
	v.collect(m)
	v.step(m.Ticks(), &v.fr)
	v.paint(l, m.Ticks(), &v.fr, SecondsLeft(m.Setup.TimeLimitSeconds, m.State.RoundTimer))
	v.addFaces(m.Ticks(), faces)
	v.addWinIcons(m)
	v.addCombos(f)
	v.addCalls(f)
}

// SecondsLeft is the seconds left of a round timer of ticks, rounded up;
// NoTimeLimit without a time limit.
func SecondsLeft(limitSeconds, ticks int) int {
	if limitSeconds <= 0 {
		return NoTimeLimit
	}
	return (ticks + game.TickRateHz - 1) / game.TickRateHz
}

// TimerText is the built-in timer's text: the seconds left over two digits,
// "--" without a time limit.
func TimerText(limitSeconds, ticks int) string {
	seconds := SecondsLeft(limitSeconds, ticks)
	if seconds == NoTimeLimit {
		return "--"
	}
	return fmt.Sprintf("%02d", seconds)
}

// addCombos adds each side's combo counter where it has slid to
// (FightScreenCombo.draw, fs.go:2723): its background, the counter (%i the
// hits), the text (%i the hits, %d the damage), the top.
// shortcut: autoalign, the hit-count font variants, %p and the shakes are
// not applied.
func (v *View) addCombos(f *game.Flow) {
	s := v.screen()
	ticks := f.Match.Ticks()
	for i, co := range v.hud.Combo {
		c := f.Combos[i]
		if !c.Visible(co) {
			continue
		}
		pos := co.Pos
		if co.StartX <= 0 {
			if i == 0 {
				pos[0] += int(c.X)
			} else {
				pos[0] -= int(c.X)
			}
		}
		for layer := range 3 {
			v.addElement(s, co.Bg, pos, layer, ticks)
		}
		hits := strconv.Itoa(c.Hits)
		if co.Counter.Font.No >= 0 {
			v.addText(s, co.Counter, pos, strings.Replace(co.Counter.Text, "%i", hits, 1))
		}
		if co.Text.Font.No >= 0 {
			text := strings.Replace(co.Text.Text, "%i", hits, 1)
			v.addText(s, co.Text, pos, strings.Replace(text, "%d", strconv.Itoa(c.Damage), 1))
		}
		for layer := range 3 {
			v.addElement(s, co.Top, pos, layer, ticks)
		}
	}
}

// addFaces adds each slot's portrait (FightScreenFace.draw,
// fs.go:1970-2022): its backgrounds, the face sprite, the KO layer once the
// fighter is out, then the top; a Turns side's teammates before its first.
// shortcut: palfx sharing and darken sharing are not applied.
func (v *View) addFaces(ticks int, faces *Faces) {
	s := v.screen()
	fr := &v.fr
	for layer := range 3 {
		for side := range fr.sides {
			sf := &fr.sides[side]
			first, last, step := seatOrder(sf.count, sf.layout.Face[side].LeaderOnTop)
			for k := first; k != last; k += step {
				fa := sf.layout.Face[game.SlotOf(side, k)]
				if k == 0 {
					v.addTeammateFaces(s, sf, sf.layout.Face[side].Teammate, layer, ticks, faces)
				}
				seat := sf.bars[k]
				for _, e := range []lifebar.Element{fa.Bg, fa.Bg0, fa.Bg1, fa.Bg2} {
					v.addElement(s, e, fa.Pos, layer, ticks)
				}
				v.addFace(s, faces, Portrait(seat.sheet, false), fa.FaceLayout, fa.Pos, layer)
				if seat.health <= 0 {
					v.addElement(s, fa.Ko, fa.Pos, layer, ticks)
				}
				v.addElement(s, fa.Top, fa.Pos, layer, ticks)
			}
		}
	}
}

// addFace adds portrait at pos, on layer when its layout says so, unless the
// fighter has no portrait.
func (v *View) addFace(s lifebar.Screen, faces *Faces, portrait int, lay lifebar.Layout, pos [2]int, layer int) {
	face := faces[portrait]
	if face.Size == [2]int{} || lay.LayerNo != layer {
		return
	}
	// Ikemen GO draws the face at its layout scale times the character's
	// portraitscale times the lifebar's portrait scale, not times the lifebar
	// scale that Place applies (DrawFaceSprite, common.go:1440).
	scl := float64(1)
	if face.Scl != 0 {
		scl = face.Scl
	}
	factor := float32(scl * s.PortraitScale / s.Scale)
	lay.Scale[0] *= factor
	lay.Scale[1] *= factor
	p := s.Place(lifebar.Element{HasSprite: true, Layout: lay}, air.Frame{}, lifebar.SpriteBox{Axis: face.Axis, Size: face.Size}, pos)
	v.out.Ops = append(v.out.Ops, Op{Kind: OpFace, Face: portrait, X: float32(p.X), Y: float32(p.Y), W: float32(p.W), H: float32(p.H), FlipX: p.FlipX})
}

// addTeammateFaces adds a Turns side's waiting members (FightScreenFace.
// drawTeammates, fs.go:2024-2100): background, face, top, then the KO layer
// over a member that left.
func (v *View) addTeammateFaces(s lifebar.Screen, sf *sideFrame, t lifebar.FaceTeammate, layer, ticks int, faces *Faces) {
	mates, count := sf.teammates(t.KoHide, t.Pos, t.Spacing)
	for _, mate := range mates[:count] {
		for _, e := range []lifebar.Element{t.Bg, t.Bg0, t.Bg1, t.Bg2} {
			v.addElement(s, e, mate.pos, layer, ticks)
		}
		v.addFace(s, faces, Portrait(sf.members[mate.member].sheet, true), t.FaceLayout, mate.pos, layer)
		v.addElement(s, t.Top, mate.pos, layer, ticks)
		if mate.ko {
			v.addElement(s, t.Ko, mate.pos, layer, ticks)
		}
	}
}

// winIcon is the icon of a win type.
func winIcon(icons lifebar.WinIcons, t game.WinType) lifebar.Element {
	switch t {
	case game.WinSpecial:
		return icons.Special
	case game.WinHyper:
		return icons.Hyper
	case game.WinCheese:
		return icons.Cheese
	case game.WinTime:
		return icons.Time
	case game.WinThrow:
		return icons.Throw
	case game.WinSuicide:
		return icons.Suicide
	}
	return icons.Normal
}

// addWinIcons adds each player's win icons (FightScreenWinIcon.draw,
// fs.go:2313-2357): a bg0 per round it takes to win, then an icon per round
// won, the perfect icon over a perfect one; past useiconupto wins, the
// counter text instead.
func (v *View) addWinIcons(m *game.Match) {
	s := v.screen()
	ticks := m.Ticks()
	for i, wi := range v.hud.WinIcon {
		at := func(k int) [2]int {
			return [2]int{wi.Pos[0] + wi.IconOffset[0]*k, wi.Pos[1] + wi.IconOffset[1]*k}
		}
		wins := m.Wins[i]
		for layer := range 3 {
			for k := range min(wi.UseIconUpTo, m.WinsNeeded(i)) {
				v.addElement(s, wi.Bg0, at(k), layer, ticks)
			}
			if len(wins) > wi.UseIconUpTo {
				continue
			}
			for k, win := range wins {
				v.addElement(s, winIcon(wi.Icons, win.Type), at(k), layer, ticks)
				if win.Perfect {
					v.addElement(s, wi.Icons.Perfect, at(k), layer, ticks)
				}
			}
		}
		if len(wins) > wi.UseIconUpTo && wi.Counter.Font.No >= 0 {
			v.addText(s, wi.Counter, wi.Pos, strings.Replace(wi.Counter.Text, "%i", strconv.Itoa(len(wins)), 1))
		}
	}
}

// addCalls adds the round, fight and KO calls showing, at the [Round] pos
// (fs.go:4030-4200).
func (v *View) addCalls(f *game.Flow) {
	lb := v.hud.Lifebar
	s := v.screen()
	pos := lb.Round.Pos
	var names [match.MaxTeamSize]string
	for _, shown := range f.Announcer.Showing(lb) {
		if shown.Call == game.CallNone {
			continue
		}
		a := game.CallOf(lb, shown.Call, f.Match.State.Round, f.Announcer.Result())
		for layer := range 3 {
			v.addElement(s, a.Element, pos, layer, shown.Elapsed)
		}
		if a.Text.Text != "" {
			v.addText(s, a.Text, pos, callText(a.Text.Text, f.Match.State.Round, winnerNames(f.Match, f.Announcer.Result(), names[:0])))
		}
	}
}

// callText is a call's text, %i standing for the round number and each %s
// for the next name of the winning team, "" when it has no more.
func callText(text string, roundNo int, names []string) string {
	text = strings.ReplaceAll(text, "%i", strconv.Itoa(roundNo))
	for _, name := range names {
		text = strings.Replace(text, "%s", name, 1)
	}
	return strings.ReplaceAll(text, "%s", "")
}

// winnerNames are the names of the round's winning team, in slot order from
// its first slot as Ikemen GO builds them (fightscreen.go:4242-4250: the slots
// of the team, sys.cgi[i].displayname): the first is the character in the
// team's first slot, so a Tag side keeps its first member after a switch and a
// Turns side shows the member on the field. Nil when the round has no winner:
// Winner is only set on a KO or a time over (round.RoundResult).
func winnerNames(m *game.Match, r round.RoundResult, dst []string) []string {
	dst = dst[:0]
	if r.Outcome != round.OutcomeKO && r.Outcome != round.OutcomeTimeout {
		return dst
	}
	side := int(r.Winner)
	if side < 0 || side > 1 {
		return dst
	}
	var last *game.Fighter
	for member := range match.MaxTeamSize {
		slot := game.SlotOf(side, member)
		fighter := m.Fighter(slot)
		if !m.Present(slot) || fighter == nil || fighter.Char == nil || fighter == last {
			continue
		}
		dst = append(dst, fighter.Char.Name)
		last = fighter
	}
	return dst
}
