package game

import (
	"bytes"
	"io/fs"
	"path"
	"slices"

	"github.com/openkakutou/character/air"
)

// stockFightFx are the actions of the data/fightfx.air of the Ikemen GO build
// the traces are recorded on (engine differential/fightfx.go, read from its
// folder on 2026-12-23): the F animations an Explod can make there.
var stockFightFx = []int{0, 1, 2, 3, 10, 11, 12, 40, 60, 61, 62, 70, 71, 72, 100, 101, 102, 120, 130}

// FightFxNumbers are the animation numbers of the fightfx Ikemen GO would load
// for the match: the fightfx.air the lifebar's [Files] names when that file is
// found beside the lifebar or in the content root (LoadFile's folders, before
// data/, fightscreen.go:4967), else its stock data/fightfx.air. OpenKakutou's
// own common/fightfx.air has many more actions; it still draws the pictures of
// the numbers that exist, but an Explod asking for another is not made, as in
// Ikemen GO (commitExplod, char.go:7385-7394).
func FightFxNumbers(fsys fs.FS, hud *HUDLifebar) map[int]bool {
	set := map[int]bool{}
	if hud != nil && hud.FightFxAir != "" {
		raw, err := fs.ReadFile(fsys, hud.FightFxAir)
		if err == nil {
			anims, err := air.Parse(bytes.NewReader(raw))
			if err == nil {
				for _, a := range anims {
					set[a.Number] = true
				}
				return set
			}
		}
	}
	for _, n := range stockFightFx {
		set[n] = true
	}
	return set
}

// commonAnimLengths are the ticks each common animation of the game lasts, for
// the explods that go at its end; one that holds a frame forever has none.
func (m *Match) commonAnimLengths() map[int]int {
	lengths := map[int]int{}
	for _, a := range m.commonAnims {
		holds := func(f air.Frame) bool { return f.Time < 0 }
		if slices.ContainsFunc(a.Frames, holds) {
			continue
		}
		length := 0
		for _, f := range a.Frames {
			length += f.Time
		}
		lengths[a.Number] = length
	}
	return lengths
}

// LimitCommonAnims tells every fighter of the match which F animations exist
// and how long each lasts, now and in the rounds to come. The match has its
// common animations already (SetCommonAnimations).
func (m *Match) LimitCommonAnims(numbers map[int]bool) {
	m.fightFx = numbers
	lengths := m.commonAnimLengths()
	for i := range m.programs {
		m.programs[i].CommonAnims = numbers
		m.programs[i].CommonAnimLengths = lengths
	}
	for i := range m.runtimes {
		m.runtimes[i].Context.CommonAnims = numbers
	}
	if m.runner != nil {
		// It plays with its own copy of the programs.
		m.runner.Programs = m.programs
	}
	if m.team == nil {
		return
	}
	for i := range m.team.Match.Programs {
		m.team.Match.Programs[i].CommonAnims = numbers
		m.team.Match.Programs[i].CommonAnimLengths = lengths
	}
	for i := range m.team.Match.Runtimes {
		m.team.Match.Runtimes[i].Context.CommonAnims = numbers
	}
}

// fightFxFile is the lifebar's own fightfx.air, "" when [Files] names none or
// it is not beside the lifebar or in the content root.
func fightFxFile(fsys fs.FS, def, name string) string {
	if name == "" {
		return ""
	}
	found := joinResolved(fsys, []string{path.Dir(def), "."}, name)
	if _, err := fs.Stat(fsys, found); err != nil {
		return ""
	}
	return found
}

// CommonAnimExists tells if the common fightfx has animation n, for a hit
// spark: every number does until the match's numbers are given.
func (m *Match) CommonAnimExists(n int) bool {
	return m.fightFx == nil || m.fightFx[n]
}
