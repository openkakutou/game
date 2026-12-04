package lifebarview

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
)

// Match fills l with the lifebar of f's match: the bars and texts, then the
// faces (sized by faces), win icons, combo counters and calls.
func (v *View) Match(l *List, f *game.Flow, faces [2]Face) {
	m := f.Match
	var health [2]int
	var power [2]PowerLevel
	var names [2]string
	for i := range power {
		health[i] = m.State.Fighters[i].Health
		power[i] = PowerLevel{Value: float64(m.State.Fighters[i].Power), Max: float64(m.PowerMax[i])}
		names[i] = f.Fighters[i].Char.Name
	}
	v.step(m.Ticks(), health, m.LifeMax)
	v.paint(l, m.Ticks(), v.meters, power, names, TimerText(f.Setup().TimeLimitSeconds, m.State.RoundTimer))
	v.addFaces(m, faces)
	v.addWinIcons(m)
	v.addCombos(f)
	v.addCalls(f)
}

// TimerText is the match timer's text: the seconds left of a round timer of
// ticks, rounded up, "--" without a time limit.
func TimerText(limitSeconds, ticks int) string {
	if limitSeconds <= 0 {
		return "--"
	}
	return fmt.Sprintf("%02d", (ticks+game.TickRateHz-1)/game.TickRateHz)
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

// addFaces adds each player's portrait (FightScreenFace.draw,
// fs.go:1970-2022): its backgrounds, the face sprite, the KO layer once the
// player is out, then the top.
// shortcut: palfx sharing, darken sharing and portraitscale are not applied.
func (v *View) addFaces(m *game.Match, faces [2]Face) {
	s := v.screen()
	ticks := m.Ticks()
	for layer := range 3 {
		for i, fa := range v.hud.Face {
			for _, e := range []lifebar.Element{fa.Bg, fa.Bg0, fa.Bg1, fa.Bg2} {
				v.addElement(s, e, fa.Pos, layer, ticks)
			}
			if face := faces[i]; face.Size != [2]int{} && fa.FaceLayout.LayerNo == layer {
				p := s.Place(lifebar.Element{HasSprite: true, Layout: fa.FaceLayout}, air.Frame{}, lifebar.SpriteBox{Axis: face.Axis, Size: face.Size}, fa.Pos)
				v.out.Ops = append(v.out.Ops, Op{Kind: OpFace, Side: i, X: float32(p.X), Y: float32(p.Y), W: float32(p.W), H: float32(p.H), FlipX: p.FlipX})
			}
			if m.State.Fighters[i].Health <= 0 {
				v.addElement(s, fa.Ko, fa.Pos, layer, ticks)
			}
			v.addElement(s, fa.Top, fa.Pos, layer, ticks)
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
			for k := range min(wi.UseIconUpTo, m.Progress.RoundsToWin()) {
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
	for _, shown := range f.Announcer.Showing(lb) {
		if shown.Call == game.CallNone {
			continue
		}
		a := game.CallOf(lb, shown.Call, f.Match.State.Round, f.Announcer.Result())
		for layer := range 3 {
			v.addElement(s, a.Element, pos, layer, shown.Elapsed)
		}
		if a.Text.Text != "" {
			v.addText(s, a.Text, pos, callText(a.Text.Text, f.Match.State.Round, winnerName(f.Fighters, f.Announcer.Result())))
		}
	}
}

// callText is a call's text, %i standing for the round number and %s for
// the winner's name.
func callText(text string, roundNo int, winner string) string {
	text = strings.ReplaceAll(text, "%i", strconv.Itoa(roundNo))
	return strings.ReplaceAll(text, "%s", winner)
}

// winnerName is the name of the round's winner, "" when the round has none:
// Winner is only set on a KO or a time over (round.RoundResult).
func winnerName(fighters [2]*game.Fighter, r round.RoundResult) string {
	if r.Outcome != round.OutcomeKO && r.Outcome != round.OutcomeTimeout {
		return ""
	}
	w := int(r.Winner)
	if w < 0 || w >= len(fighters) || fighters[w].Char == nil {
		return ""
	}
	return fighters[w].Char.Name
}
