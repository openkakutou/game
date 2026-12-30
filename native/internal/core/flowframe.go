package core

import (
	"runtime"
	"strconv"
	"unicode/utf8"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/matchview"
	"github.com/openkakutou/game/native/internal/ui"
)

// Op codes of a frame's "ops": each op is an array starting with its code.
// Colors are r,g,b,a in 0..1; positions and sizes are view pixels; source is
// 0 for the pack's own files, 1 for the built-in default's (see PackFile).
const (
	opRect     = 0 // [0,x,y,w,h,r,g,b,a,radius]
	opImage    = 1 // [1,x,y,w,h,r,g,b,a,u0,v0,u1,v1,source,"path"]; u/v beyond 1 repeat
	opText     = 2 // [2,x,y,r,g,b,a,source,"fontPath",px,first,n]: glyphs first..first+n of "glyphs"
	opPortrait = 3 // [3,x,y,w,h,r,g,b,a,u0,v0,u1,v1,character,large]: large is 0 or 1
	opPicture  = 4 // [4,x,y,w,h,r,g,b,a,u0,v0,u1,v1,number]: a portrait of a character dialogue (see DialoguePicture)
)

// appendFrame appends the frame's reply to b:
//
//	{"ok":true,"screen":"title","pack":"default","appearanceGen":0,"audio":{"master":100,"music":100,"effects":100},
//	 "ops":[[0,...],...],"glyphs":[rune,x,rune,x,...],"match":<snapshot>|null,
//	 "defs":["p1.def","p2.def","stage.def","sheet2.def",...]|null,"lifebar":<see appendLifebar>|null,
//	 "storyboard":<see appendStoryboard>|null,"cues":[["move","title"],...],
//	 "saves":[["save/records.json","{...}"],...]}
//
// audio are the volumes of the settings, from 0 to 100: the master multiplies
// the music and the effects volume, as the native player applies them.
// screen is the screenpack screen shown ("match" for a match with none over
// it, "storyboard" while a character's intro or ending plays); pack names the screenpack the files come from, appearanceGen counts
// the changes of the appearance (the rosters' order, so the portraits'
// indexes, change with it); match is the snapshot Tick replies with, plus the
// HUD values of a match start, while a match is shown (as long as it owns the
// music, see game.Flow.MatchOwnsMusic: under the pause menu, Options opened
// from it and the results too), whose files defs name (a team's other
// members after the stage, by sheet up to the last there is, "" for none, see
// game.Match.SheetOf); cues are the menu
// sounds to play, [sound, screen]; saves are the files the game wrote since
// the last frame, [name, content], for the host to keep and mount again
// before the next StartFlow.
func (s *flowSession) appendFrame(b []byte, pack *ui.Pack) []byte {
	f := s.flow
	b = append(b, `{"ok":true,"screen":`...)
	screen := f.PackScreen()
	if screen == "" && f.Screen == game.ScreenStoryboard {
		screen = "storyboard"
	}
	if screen == "" {
		screen = "match"
	}
	b = appendString(b, screen)
	b = append(b, `,"pack":`...)
	b = appendString(b, pack.Name())
	b = appendInt(b, "appearanceGen", s.appearanceGen)
	b = append(b, `,"audio":{`...)
	b = appendKey(b, "master")
	b = strconv.AppendInt(b, int64(s.settings.Audio.Master), 10)
	b = appendInt(b, "music", s.settings.Audio.Music)
	b = appendInt(b, "effects", s.settings.Audio.Effects)
	b = append(b, '}')
	b = append(b, `,"ops":[`...)
	for i := range s.list.Ops {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendOp(b, pack, &s.list.Ops[i])
	}
	b = append(b, `],"glyphs":[`...)
	for i, g := range s.list.Glyphs {
		if i > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendInt(b, int64(g.R), 10)
		b = append(b, ',')
		b = appendFloat32(b, g.X)
	}
	b = append(b, `],"match":`...)
	if f.MatchOwnsMusic() && f.Stage != nil {
		b = s.followMatch().appendSnapshot(b, 0, true)
		chars, stageDef := f.MatchDefs()
		b = append(b, `,"defs":[`...)
		b = appendString(b, chars[0])
		b = append(b, ',')
		b = appendString(b, chars[1])
		b = append(b, ',')
		b = appendString(b, stageDef)
		mates := f.MatchMates()
		used := len(mates)
		for used > 0 && mates[used-1] == "" {
			used--
		}
		for _, def := range mates[:used] {
			b = append(b, ',')
			b = appendString(b, def)
		}
		b = append(b, ']')
		b = append(b, `,"banner":`...)
		b = appendString(b, s.bannerText())
	} else {
		s.releaseMatch()
		b = append(b, `null,"defs":null,"banner":""`...)
	}
	b = append(b, `,"lifebar":`...)
	b = s.appendLifebar(b)
	b = append(b, `,"storyboard":`...)
	b = s.appendStoryboard(b)
	b = append(b, `,"cues":[`...)
	s.menuCues = f.DrainMenuCues(s.menuCues)
	for i, cue := range s.menuCues {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, '[')
		b = appendString(b, string(cue.Sound))
		b = append(b, ',')
		b = appendString(b, cue.Screen)
		b = append(b, ']')
	}
	b = append(b, `],"saves":[`...)
	for i, file := range s.saves {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, '[')
		b = appendString(b, file.name)
		b = append(b, ',')
		b = appendString(b, file.data)
		b = append(b, ']')
	}
	s.saves = s.saves[:0]
	return append(b, `]}`...)
}

// bannerText is the call the game draws over the match itself ("Round 2",
// "Fight!", the outcome): when the match shows bars and its lifebar draws no
// calls of its own, or it has no lifebar, as the native build does
// (gfx drawHUD).
func (s *flowSession) bannerText() string {
	f := s.flow
	if f.BarsHidden() {
		return ""
	}
	if f.Lifebar != nil && f.Lifebar.HasCalls() {
		return ""
	}
	return f.Match.BannerText()
}

// releaseMatch lets go of the match a frame no longer shows: its view (the
// stage's sheet, the fighters' decoded sprites), its draw list and the sprites
// the page never took. Then one collection frees them at once, so the next
// match is loaded into the memory this one gave back (WebAssembly memory only
// grows).
func (s *flowSession) releaseMatch() {
	if s.match.view == nil {
		return
	}
	s.match = session{gen: s.match.gen}
	clear(s.soundOwners)
	s.stage = nil
	runtime.GC()
}

// followMatch points the match view at the flow's match, composes its draw
// list for this tick and returns it.
func (s *flowSession) followMatch() *session {
	f, m := s.flow, &s.match
	if m.match != f.Match {
		m.gen++
		m.pending = nil
		m.view = matchview.New()
		m.match = f.Match
		m.view.LoadLazy(f, m.upload, m.uploadRemap)
	}
	m.view.Match(&m.list, f)
	m.paused = f.Paused
	m.demo = f.DemoMatch() != nil
	m.barsHidden = f.BarsHidden() || f.Match.HidesWithBars()
	m.roundTimerTicks = f.Match.Setup.RoundTimerTicks()
	m.roundsToWin = [2]int{f.Match.WinsNeeded(0), f.Match.WinsNeeded(1)}
	return m
}

// appendOp writes op as an array: its code, then its fields (see the op
// codes). A text whose font the pack does not have gets an empty font path.
func appendOp(b []byte, pack *ui.Pack, op *ui.Op) []byte {
	switch op.Kind {
	case ui.OpRect:
		b = append(b, "[0"...)
		b = appendBox(b, op)
		b = appendColor(b, op.Color)
		b = appendNum(b, op.Radius)
	case ui.OpImage:
		b = append(b, "[1"...)
		b = appendBox(b, op)
		b = appendColor(b, op.Color)
		b = appendRegion(b, op)
		b = appendCount(b, int(op.Asset.Source))
		b = appendText(b, op.Asset.Path)
	case ui.OpText:
		b = append(b, "[2"...)
		b = appendNum(b, op.X)
		b = appendNum(b, op.Y)
		b = appendColor(b, op.Color)
		b = appendCount(b, int(op.Font.Source))
		fontFile, _ := pack.FontFile(op.Font)
		b = appendText(b, fontFile)
		b = appendCount(b, op.Px)
		b = appendCount(b, op.First)
		b = appendCount(b, op.N)
	case ui.OpPortrait:
		b = append(b, "[3"...)
		b = appendBox(b, op)
		b = appendColor(b, op.Color)
		b = appendRegion(b, op)
		b = appendCount(b, op.Portrait.Character)
		large := 0
		if op.Portrait.Large {
			large = 1
		}
		b = appendCount(b, large)
	case ui.OpPicture:
		b = append(b, "[4"...)
		b = appendBox(b, op)
		b = appendColor(b, op.Color)
		b = appendRegion(b, op)
		b = appendCount(b, op.Picture)
	}
	return append(b, ']')
}

func appendBox(b []byte, op *ui.Op) []byte {
	b = appendNum(b, op.X)
	b = appendNum(b, op.Y)
	b = appendNum(b, op.W)
	return appendNum(b, op.H)
}

func appendColor(b []byte, c ui.Color) []byte {
	b = appendNum(b, c.R)
	b = appendNum(b, c.G)
	b = appendNum(b, c.B)
	return appendNum(b, c.A)
}

func appendRegion(b []byte, op *ui.Op) []byte {
	b = appendNum(b, op.U0)
	b = appendNum(b, op.V0)
	b = appendNum(b, op.U1)
	return appendNum(b, op.V1)
}

// appendNum writes `,v`.
func appendNum(b []byte, v float32) []byte {
	b = append(b, ',')
	return appendFloat32(b, v)
}

// appendCount writes `,n`.
func appendCount(b []byte, n int) []byte {
	b = append(b, ',')
	return strconv.AppendInt(b, int64(n), 10)
}

// appendText writes `,"s"`.
func appendText(b []byte, s string) []byte {
	b = append(b, ',')
	return appendString(b, s)
}

// appendFloat32 writes v with the digits a float32 has; a non-finite value
// is written as 0.
func appendFloat32(b []byte, v float32) []byte {
	if v != v || v > 3.4e38 || v < -3.4e38 {
		v = 0
	}
	return strconv.AppendFloat(b, float64(v), 'f', -1, 32)
}

// appendString writes s as a JSON string; invalid UTF-8 becomes U+FFFD.
func appendString(b []byte, s string) []byte {
	const hex = "0123456789abcdef"
	b = append(b, '"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b = append(b, '\\', byte(r))
		case r < 0x20:
			b = append(b, '\\', 'u', '0', '0', hex[r>>4], hex[r&15])
		case r == utf8.RuneError:
			b = append(b, "\\ufffd"...)
		default:
			b = utf8.AppendRune(b, r)
		}
	}
	return append(b, '"')
}
