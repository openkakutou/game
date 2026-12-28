package game

import (
	"bytes"
	"io/fs"
	"path"
	"slices"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2"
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
		anims, err := readAnimations(fsys, hud.FightFxAir)
		if err == nil {
			for _, a := range anims {
				set[a.Number] = true
			}
			return set
		}
	}
	for _, n := range stockFightFx {
		set[n] = true
	}
	return set
}

// CommonEffects are the effects any fighter of a match may show, whoever drew
// them.
type CommonEffects struct {
	// Anims are the animations of the common fightfx, for the hit sparks and the F
	// animations.
	Anims []air.Animation
	// Numbers are the F animations that exist (FightFxNumbers); nil: every one.
	Numbers map[int]bool
	// GoFx are those a character names with GO; nil when the content has none.
	GoFx *GoFx
}

// LoadCommonEffects reads the common effects of a match drawn with the lifebar
// hud. Without common/fightfx.air, or with one that cannot be read, a hit shows
// no common spark.
func LoadCommonEffects(fsys fs.FS, hud *HUDLifebar) *CommonEffects {
	effects := &CommonEffects{Numbers: FightFxNumbers(fsys, hud)}
	if fsys == nil {
		return effects
	}
	anims, err := readAnimations(fsys, path.Join(CommonFolder(fsys), "fightfx.air"))
	if err == nil {
		effects.Anims = anims
	}
	effects.GoFx = LoadGoFx(fsys, hud)
	return effects
}

// readAnimations reads the .air file name of fsys.
func readAnimations(fsys fs.FS, name string) ([]air.Animation, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	return air.Parse(bytes.NewReader(raw))
}

// playedWith is program told which common effects exist and how long each
// lasts, which the engine starts every round and every member of a team from.
func (c *CommonEffects) playedWith(program engine.FighterProgram) engine.FighterProgram {
	if c == nil {
		return program
	}
	program.CommonAnims = c.Numbers
	program.CommonAnimLengths = animLengths(c.Anims)
	if c.GoFx != nil {
		program.GoFxAnimLengths = animLengths(c.GoFx.Anims)
	}
	return program
}

// animLengths are the ticks each animation lasts, for the explods that go at its
// end; 0 for one that holds a frame for ever.
func animLengths(anims []air.Animation) map[int]int {
	lengths := map[int]int{}
	for _, a := range anims {
		holds := func(f air.Frame) bool { return f.Time < 0 }
		length := 0
		if !slices.ContainsFunc(a.Frames, holds) {
			for _, f := range a.Frames {
				length += f.Time
			}
		}
		lengths[a.Number] = length
	}
	return lengths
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
	return m.effects.Numbers == nil || m.effects.Numbers[n]
}
