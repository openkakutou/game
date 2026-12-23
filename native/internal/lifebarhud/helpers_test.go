package lifebarhud

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

const content = "../../testdata/content"

var (
	single = game.Team{Mode: mode.TeamSingle, Size: 1}
	turns2 = game.Team{Mode: mode.TeamTurns, Size: 2}
	tag2   = game.Team{Mode: mode.TeamTag, Size: 2}
	simul2 = game.Team{Mode: mode.TeamSimul, Size: 2}
)

func loadHUD(t *testing.T, name string) *game.HUDLifebar {
	t.Helper()
	fsys := os.DirFS(content)
	entries, _ := game.DiscoverLifebars(fsys)
	hud, notices := game.SelectLifebar(fsys, entries, name)
	if hud == nil {
		t.Fatalf("lifebar %q not loaded: %v", name, notices)
	}
	return hud
}

// fullHUD is lifebars/full of the test content: [Face], [WinIcon], [Combo] and
// [Round] elements at scale 1 in 320x240.
func fullHUD(t *testing.T) *game.HUDLifebar { return loadHUD(t, "full") }

// plainHUD is lifebars/default of the test content, which names no face.spr.
func plainHUD(t *testing.T) *game.HUDLifebar { return loadHUD(t, "default") }

// teamOfTwoMatch is a best of rounds match of a team of two (Ken, Kai) loaded
// by load against Foe, all the reference kung fu man, under the full lifebar.
func teamOfTwoMatch(t *testing.T, team game.Team, load func(fs.FS, string, ...string) (*game.Fighter, error), rounds int) *game.Flow {
	t.Helper()
	root := t.TempDir()
	for link, target := range map[string]string{"chars": "../../testdata/reference/chars", "common": "../../../common"} {
		abs, err := filepath.Abs(target)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(abs, filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}
	fsys := os.DirFS(root)
	named := func(name string) *game.Fighter {
		kfm, err := load(fsys, "chars/kfm/kfm.def", "common")
		if err != nil {
			t.Fatal(err)
		}
		c := *kfm.Char
		c.Name = name
		kfm.LifebarName = name
		kfm.Char = &character.Character{}
		*kfm.Char = c
		return kfm
	}
	sides := [2]game.TeamSide{
		{Team: team, Fighters: []*game.Fighter{named("Ken"), named("Kai")}},
		{Team: single, Fighters: []*game.Fighter{named("Foe")}},
	}
	st := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -300, Right: 300}}
	m, err := game.NewTeamMatch(sides, st, game.Setup{Rounds: rounds})
	if err != nil {
		t.Fatal(err)
	}
	return &game.Flow{Match: m, FS: fsys, Lifebar: fullHUD(t), Fighters: [2]*game.Fighter{sides[0].Fighters[0], sides[1].Fighters[0]}}
}

// actionMatch is a flow showing a one-on-one match of two reference kung fu
// men loaded as a match that is neither Tag nor Turns loads them, with the
// game's common/ folder, on the wide stage of the game's own tests.
func actionMatch(t *testing.T) *game.Flow {
	t.Helper()
	root := t.TempDir()
	for link, target := range map[string]string{"chars": "../../testdata/reference/chars", "common": "../../../common"} {
		abs, err := filepath.Abs(target)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(abs, filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}
	fsys := os.DirFS(root)
	var fighters [2]*game.Fighter
	for i := range fighters {
		f, err := game.LoadFighter(fsys, "chars/kfm/kfm.def", "common")
		if err != nil {
			t.Fatal(err)
		}
		fighters[i] = f
	}
	starts := stage.PlayerStarts{PartnerSpacing: 25}
	starts.Players[0].X, starts.Players[1].X = -70, 70
	st := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -1000, Right: 1000}, PlayerStarts: starts}
	m, err := game.NewMatch(fighters[0], fighters[1], st, game.Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	return &game.Flow{Match: m, FS: fsys, Lifebar: fullHUD(t), Fighters: fighters}
}
