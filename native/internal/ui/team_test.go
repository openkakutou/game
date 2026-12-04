package ui_test

import (
	"testing"
	"testing/fstest"

	"github.com/openkakutou/game/native/internal/ui"
)

var (
	redColor    = ui.Color{R: 1, A: 1}
	blueColor   = ui.Color{B: 1, A: 1}
	yellowColor = ui.Color{R: 1, G: 1, A: 1}
)

// teamMenuPart is a character select with a team menu for both sides. At 1280x720 a unit is 7.2 px.
const teamMenuPart = `"teamMenu": {
  "p1": { "anchor": "top", "pivot": "top", "spacing": 6, "style": "left", "activeStyle": "hot",
          "cursor": { "type": "rect", "size": [20, 6], "color": "#ff0000" },
          "count": { "anchor": "topLeft", "pivot": "topLeft", "offset": [10, 50], "spacing": [4, 0],
                     "icon": { "type": "rect", "size": [3, 3], "color": "#ff0000" },
                     "emptyIcon": { "type": "rect", "size": [3, 3], "color": "#0000ff" } },
          "title": { "style": "center", "anchor": "top", "offset": [0, 5] },
          "enemyTitle": { "style": "center", "anchor": "top", "offset": [0, 10] } },
  "p2": { "anchor": "bottom", "pivot": "bottom", "spacing": 6, "style": "left", "activeStyle": "hot",
          "title": { "style": "center", "anchor": "bottom", "offset": [0, -5] } }
}`

const teamPortraitsPart = `"portrait": { "p1": { "size": [null, 45] }, "p2": { "size": [null, 45] } },
  "teamPortraits": {
    "p1": [{ "anchor": "left", "offset": [4, -14], "size": [null, 18] }, { "anchor": "left", "offset": [18, -14], "size": [null, 18] }],
    "p2": [{ "anchor": "right", "offset": [-4, -14], "size": [null, 18] }, { "anchor": "right", "offset": [-18, -14], "size": [null, 18] }]
  }`

func team(roster ...int) ui.Members {
	m := ui.Members{Count: len(roster)}
	copy(m.Roster[:], roster)
	return m
}

func baseline(t *testing.T, center float32) float32 {
	t.Helper()
	met := newMeasurer(t, 36).face.Metrics()
	return center + (float32(met.Ascent)-float32(met.Descent))/128
}

func TestTeamMenu_ListsTheModesWithTheActiveStyleAndTheCursorOnTheHighlightedOne(t *testing.T) {
	menu := ui.TeamMenuState{Open: true, Title: "Team", Rows: []ui.Row{{Label: "Single"}, {Label: "Tag"}}, Cursor: 1}
	list := drawSelect(selectLayout(t, teamMenuPart), ui.SelectState{Roster: roster(1), Cells: cells(1), TeamMenu: menu})
	// Rows are 6 units = 43.2 px apart from the top: centers 21.6 and 64.8.
	single, tag := only(t, list, "Single"), only(t, list, "Tag")
	near(t, "single baseline", single.Y, baseline(t, 21.6))
	near(t, "tag baseline", tag.Y, baseline(t, 64.8))
	if single.Color != (ui.Color{R: 1, G: 1, B: 1, A: 1}) || tag.Color != yellowColor {
		t.Errorf("colors single = %+v, tag = %+v, want white then the active yellow", single.Color, tag.Color)
	}
	cursor := rectOps(list, redColor)
	if len(cursor) != 1 {
		t.Fatalf("cursors = %+v, want one", cursor)
	}
	near(t, "cursor x", cursor[0].X, 568) // 20 units = 144 px wide, centered on 640
	near(t, "cursor y", cursor[0].Y, 43.2)
}

func TestTeamMenu_TheOwnTitleAndTheEnemyTitleHaveTheirOwnPlace(t *testing.T) {
	l := selectLayout(t, teamMenuPart)
	own := drawSelect(l, ui.SelectState{Roster: roster(1), Cells: cells(1), TeamMenu: ui.TeamMenuState{Open: true, Title: "Your team", Rows: []ui.Row{{Label: "Single"}}}})
	near(t, "own title", only(t, own, "Your team").Y, baseline(t, 54)) // top 5 units = 36 px, line 36 px
	enemy := drawSelect(l, ui.SelectState{Roster: roster(1), Cells: cells(1), TeamMenu: ui.TeamMenuState{Open: true, Enemy: true, Title: "Their team", Rows: []ui.Row{{Label: "Single"}}}})
	near(t, "enemy title", only(t, enemy, "Their team").Y, baseline(t, 90)) // 10 units = 72 px
}

func TestTeamMenu_SideTwoIsDrawnFromItsOwnPart(t *testing.T) {
	menu := ui.TeamMenuState{Open: true, Side: 1, Title: "Team", Rows: []ui.Row{{Label: "Single"}}}
	list := drawSelect(selectLayout(t, teamMenuPart), ui.SelectState{Roster: roster(1), Cells: cells(1), TeamMenu: menu})
	near(t, "title", only(t, list, "Team").Y, baseline(t, 720-36-18)) // bottom 5 units up: line 648..684
	near(t, "row", only(t, list, "Single").Y, baseline(t, 720-21.6))  // a row 43.2 high, bottom on the bottom
}

func TestTeamMenu_ShowsOneIconPerChosenMemberThenEmptyIconsUpToFour(t *testing.T) {
	menu := ui.TeamMenuState{Open: true, Title: "Team", Rows: []ui.Row{{Label: "Simul"}}, Counted: true, Count: 3}
	list := drawSelect(selectLayout(t, teamMenuPart), ui.SelectState{Roster: roster(1), Cells: cells(1), TeamMenu: menu})
	// The first icon's corner is on the offset (10 units = 72 px, 50 units = 360 px); each next one 4 units = 28.8 px right.
	for i, x := range []float32{72, 100.8, 129.6} {
		icon := rectOps(list, redColor)[1:][i] // the first red rectangle is the cursor
		near(t, "icon x", icon.X, x)
		near(t, "icon y", icon.Y, 360)
		near(t, "icon w", icon.W, 21.6)
	}
	empty := rectOps(list, blueColor)
	if len(rectOps(list, redColor)) != 4 || len(empty) != 1 {
		t.Fatalf("icons = %d filled, %d empty, want 3 filled (+ the cursor) and 1 empty", len(rectOps(list, redColor))-1, len(empty))
	}
	near(t, "empty icon x", empty[0].X, 158.4)
}

func TestTeamMenu_SingleShowsNoCountIcons(t *testing.T) {
	menu := ui.TeamMenuState{Open: true, Title: "Team", Rows: []ui.Row{{Label: "Single"}}}
	list := drawSelect(selectLayout(t, teamMenuPart), ui.SelectState{Roster: roster(1), Cells: cells(1), TeamMenu: menu})
	if len(rectOps(list, blueColor)) != 0 || len(rectOps(list, redColor)) != 1 {
		t.Errorf("rects = %d red, %d blue, want the cursor alone", len(rectOps(list, redColor)), len(rectOps(list, blueColor)))
	}
}

func TestTeamMenu_ClosedDrawsNoMenuNorIcons(t *testing.T) {
	menu := ui.TeamMenuState{Title: "Team", Rows: []ui.Row{{Label: "Single"}}, Counted: true, Count: 2}
	list := drawSelect(selectLayout(t, teamMenuPart), ui.SelectState{Roster: roster(1), Cells: cells(1), TeamMenu: menu})
	if len(textOps(list, "Single")) != 0 || len(textOps(list, "Team")) != 0 || len(rectOps(list, redColor)) != 0 || len(rectOps(list, blueColor)) != 0 {
		t.Errorf("texts = %v, want no team menu", onlyTexts(list))
	}
}

func TestTeamMenu_BuiltInScreenDrawsPlayerOnesCountIcons(t *testing.T) {
	pack, _ := ui.LoadPack(fstest.MapFS{}, "default")
	menu := ui.TeamMenuState{Open: true, Title: "t", Rows: []ui.Row{{Label: "Simul"}}, Counted: true, Count: 2}
	list := drawSelect(ui.NewLayout(pack), ui.SelectState{Roster: roster(1), Cells: cells(1), TeamMenu: menu, ElapsedMs: 5000})
	// Default p1 count: anchor top (640) offset -22 units = -158.4, top 42 units = 302.4, 3 unit = 21.6 px icons 4 units = 28.8 apart.
	filled, empty := rectOps(list, ui.Color{R: 0xff / 255., G: 0x5c / 255., B: 0x38 / 255., A: 1}), rectOps(list, ui.Color{R: 0x4a / 255., G: 0x48 / 255., B: 0x58 / 255., A: 1})
	if len(filled) != 2 || len(empty) != 2 {
		t.Fatalf("icons = %d filled, %d empty, want 2 and 2", len(filled), len(empty))
	}
	near(t, "first icon x", filled[0].X, 481.6)
	near(t, "second icon x", filled[1].X, 510.4)
	near(t, "first empty x", empty[0].X, 539.2)
	near(t, "last empty x", empty[1].X, 568)
	near(t, "icon y", filled[0].Y, 302.4)
}

func TestTeamPortraits_ASideWithAllTheMembersShowsOnePortraitEachFromTheTeamLayouts(t *testing.T) {
	s := ui.SelectState{Roster: roster(5), Cells: cells(5), Portraits: portraits{missing: -1}}
	s.Sides = [2]ui.SideSelect{{Shown: true, Cursor: 3, Team: team(3, 1)}, {Shown: true, Cursor: 4, Team: team(4, 2)}}
	big := portraitOps(drawSelect(selectLayout(t, teamPortraitsPart), s), true)
	if len(big) != 4 {
		t.Fatalf("large portraits = %+v, want 2 per side and no single portrait", big)
	}
	// 18 units = 129.6 px high, 60x90 image: 86.4 wide, vertical center 14 units = 100.8 above the middle: top 360-100.8-64.8 = 194.4.
	want := []struct {
		character int
		x         float32
		mirrored  bool
	}{{3, 28.8, false}, {1, 129.6, false}, {4, 1280 - 28.8 - 86.4, true}, {2, 1280 - 129.6 - 86.4, true}}
	for i, w := range want {
		if big[i].Portrait.Character != w.character {
			t.Errorf("portrait %d = character %d, want %d (leader first)", i, big[i].Portrait.Character, w.character)
		}
		near(t, "x", big[i].X, w.x)
		near(t, "y", big[i].Y, 194.4)
		near(t, "w", big[i].W, 86.4)
		if w.mirrored != (big[i].U0 == 1) {
			t.Errorf("portrait %d mirrored = %v, want %v (player 2 mirrors)", i, big[i].U0 == 1, w.mirrored)
		}
	}
}

func TestTeamPortraits_AMemberBeyondTheLayoutsIsNotDrawn(t *testing.T) {
	s := ui.SelectState{Roster: roster(5), Cells: cells(5), Portraits: portraits{missing: -1}}
	s.Sides[0] = ui.SideSelect{Shown: true, Team: team(0, 1, 2)}
	if big := portraitOps(drawSelect(selectLayout(t, teamPortraitsPart), s), true); len(big) != 2 {
		t.Errorf("large portraits = %d, want the 2 the pack places", len(big))
	}
}

func TestTeamPortraits_ASideOfOneKeepsThePortraitLayoutWhileTheOtherUsesTheTeamLayouts(t *testing.T) {
	s := ui.SelectState{Roster: roster(5), Cells: cells(5), Portraits: portraits{missing: -1}}
	s.Sides = [2]ui.SideSelect{{Shown: true, Cursor: 2, Team: team(2, 3)}, {Shown: true, Cursor: 4}}
	big := portraitOps(drawSelect(selectLayout(t, teamPortraitsPart), s), true)
	if len(big) != 3 || big[0].Portrait.Character != 2 || big[1].Portrait.Character != 3 || big[2].Portrait.Character != 4 {
		t.Fatalf("large portraits = %+v, want the team 2 3 then the single 4", big)
	}
	// The single portrait is the 45-unit tall one: 324 px, 216 wide, hanging from the right.
	near(t, "single w", big[2].W, 216)
}

func TestVersus_ATeamSideShowsOnePortraitPerMemberFromTheVersusTeamLayouts(t *testing.T) {
	parts := `"portrait": { "p1": { "size": [null, 45] }, "p2": { "size": [null, 45] } },
	  "teamPortraits": { "p1": [{ "anchor": "left", "offset": [8, -15], "size": [null, 28] }, { "anchor": "left", "offset": [31, -15], "size": [null, 28] }] }`
	l := layoutOf(t, screenGame(t, "versus", parts, nil))
	var list ui.DrawList
	l.Versus(&list, view720, ui.VersusState{P2Char: 4, Teams: [2]ui.Members{team(3, 1), {}}, Portraits: portraits{missing: -1}})
	big := portraitOps(&list, true)
	if len(big) != 3 || big[0].Portrait.Character != 3 || big[1].Portrait.Character != 1 || big[2].Portrait.Character != 4 {
		t.Fatalf("large portraits = %+v, want the team 3 1 then the single 4", big)
	}
	// 28 units = 201.6 px high, 134.4 wide; centers 15 units = 108 above the middle: top 360-108-100.8 = 151.2.
	near(t, "first x", big[0].X, 57.6)
	near(t, "second x", big[1].X, 223.2)
	near(t, "first y", big[0].Y, 151.2)
	near(t, "first w", big[0].W, 134.4)
}

const portraitOnlyPart = `"portrait": { "p1": { "size": [null, 45] }, "p2": { "size": [null, 45] } }`

// borrowingLayout is a layout of the pack "mine", whose select and VS screens
// have a portrait but no teamPortraits: they come from the built-in default.
func borrowingLayout(t *testing.T) *ui.Layout {
	t.Helper()
	game := screenGame(t, "characterSelect", portraitOnlyPart, nil)
	for _, name := range []string{"screenpack.json", "fonts/NotoSans-Regular.ttf", "s.ogg"} {
		game["screenpacks/mine/"+name] = game["screenpacks/default/"+name]
	}
	for _, screen := range []string{"characterSelect", "versus"} {
		game["screenpacks/mine/screens/"+screen+".json"] = &fstest.MapFile{Data: []byte(`{"formatVersion": 1, ` + portraitOnlyPart + `}`)}
	}
	pack, notices := ui.LoadPack(game, "mine")
	if len(notices) > 0 {
		t.Fatalf("pack refused: %v", notices)
	}
	return ui.NewLayout(pack)
}

func TestTeamPortraits_APackWithoutTeamLayoutsTakesTheDefaultScreenpacksOnSelectAndVersus(t *testing.T) {
	l := borrowingLayout(t)
	s := ui.SelectState{Roster: roster(5), Cells: cells(5), Portraits: portraits{missing: -1}}
	s.Sides[0] = ui.SideSelect{Shown: true, Cursor: 3, Team: team(3, 1)}
	var vs ui.DrawList
	l.Versus(&vs, view720, ui.VersusState{P2Char: 4, Teams: [2]ui.Members{team(3, 1), {}}, Portraits: portraits{missing: -1}})
	// the built-in default's layouts: select 18 units = 129.6 px high, the first at x 28.8 then 129.6;
	// versus 28 units = 201.6 px high, at x 57.6 then 223.2
	cases := []struct {
		name          string
		big           []ui.Op
		first, second float32
	}{{"select", portraitOps(drawSelect(l, s), true), 28.8, 129.6}, {"versus", portraitOps(&vs, true), 57.6, 223.2}}
	for _, c := range cases {
		if len(c.big) < 2 || c.big[0].Portrait.Character != 3 || c.big[1].Portrait.Character != 1 {
			t.Fatalf("%s portraits = %+v, want the team 3 1 first", c.name, c.big)
		}
		near(t, c.name+" first x", c.big[0].X, c.first)
		near(t, c.name+" second x", c.big[1].X, c.second)
	}
}

func TestTeamPortraits_ASideWithoutTeamLayoutsShowsItsLeadersPortrait(t *testing.T) {
	// the pack places the first side's team only
	parts := portraitOnlyPart + `, "teamPortraits": { "p1": [{ "anchor": "left", "size": [null, 18] }, { "anchor": "left", "size": [null, 18] }] }`
	s := ui.SelectState{Roster: roster(5), Cells: cells(5), Portraits: portraits{missing: -1}}
	s.Sides[1] = ui.SideSelect{Shown: true, Cursor: 0, Team: team(4, 2)}
	big := portraitOps(drawSelect(selectLayout(t, parts), s), true)
	// the single portrait: 45 units = 324 px high, 216 wide, mirrored for player 2
	if len(big) != 1 || big[0].Portrait.Character != 4 || big[0].U0 != 1 {
		t.Fatalf("select portraits = %+v, want the leader 4 once, mirrored", big)
	}
	near(t, "select w", big[0].W, 216)

	vl := layoutOf(t, screenGame(t, "versus", parts, nil))
	var vs ui.DrawList
	vl.Versus(&vs, view720, ui.VersusState{P1Char: 3, P2Char: 0, Teams: [2]ui.Members{{}, team(4, 2)}, Portraits: portraits{missing: -1}})
	big = portraitOps(&vs, true)
	if len(big) != 2 || big[0].Portrait.Character != 3 || big[1].Portrait.Character != 4 {
		t.Fatalf("versus portraits = %+v, want one per side: 3 and the leader 4", big)
	}
}
