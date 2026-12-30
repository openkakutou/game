package game

import (
	"io/fs"
	"path"
	"strconv"
	"strings"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/air"
)

// goFxPrefix is what a character's code writes before the number of an animation
// of these effects (the prefix of Ikemen GO's data/gofx/gofx.def).
const goFxPrefix = "go"

// goFxDef is the effects' file in common/, which stands for Ikemen GO's data/.
// tools/common-assets makes OpenKakutou's.
const goFxDef = "gofx/gofx.def"

// GoFx are the effects of the prefix GO: those of the common states that the
// fightfx of a MUGEN game does not have, as the number over a member that a Tag
// change brings in (common/tag.zss).
type GoFx struct {
	Anims []air.Animation
	// Sprites is its sprite file, a name in the content file system.
	Sprites string
	// Scale is the size its sprites are drawn at in the common space: fx.scale at
	// the ratio of its localcoord (animSpriteSetup, v1.0.0, char.go:7397-7414).
	Scale float64
	// Sounds is its sound file.
	Sounds *CommonSounds
}

// FindSound is the decoded sound (group, sample) of the effects; a nil GoFx has none.
func (g *GoFx) FindSound(group, sample int) (character.Sound, bool) {
	if g == nil {
		return character.Sound{}, false
	}
	return g.Sounds.Find(group, sample)
}

// LoadGoFx reads the first effects of the prefix GO found: those the lifebar hud
// names (fx1 to fx3), else common/gofx/gofx.def (loadFightFx, v1.0.0,
// fightscreen.go:104-227: the first of a prefix is kept). It is nil when there are
// none, or their files cannot be read.
func LoadGoFx(fsys fs.FS, hud *HUDLifebar) *GoFx {
	var defs []string
	if hud != nil {
		defs = append(defs, hud.Resources.FightFx[:]...)
	}
	defs = append(defs, joinResolved(fsys, []string{CommonFolder(fsys)}, goFxDef))
	for _, def := range defs {
		if def == "" {
			continue
		}
		raw, err := fs.ReadFile(fsys, def)
		if err != nil {
			continue
		}
		info, files := effectsDef(string(raw))
		if !strings.EqualFold(info["prefix"], goFxPrefix) {
			continue
		}
		fx := readGoFx(fsys, def, info, files)
		if fx != nil {
			return fx
		}
	}
	return nil
}

func readGoFx(fsys fs.FS, def string, info, files map[string]string) *GoFx {
	folders := []string{path.Dir(def), ".", CommonFolder(fsys)}
	sprites := joinResolved(fsys, folders, files["sff"])
	if _, err := fs.Stat(fsys, sprites); err != nil {
		return nil
	}
	anims, err := readAnimations(fsys, joinResolved(fsys, folders, files["air"]))
	if err != nil {
		return nil
	}
	return &GoFx{Anims: anims, Sprites: sprites, Scale: effectsScale(info), Sounds: NewSoundFile(fsys, joinResolved(fsys, folders, files["snd"]))}
}

// effectsScale is the fx.scale of [Info], 1 without, at the ratio of its
// localcoord, 320 wide without.
func effectsScale(info map[string]string) float64 {
	scale, err := strconv.ParseFloat(info["fx.scale"], 64)
	if err != nil {
		scale = 1
	}
	width, _, _ := strings.Cut(info["localcoord"], ",")
	localWidth, err := strconv.ParseFloat(strings.TrimSpace(width), 64)
	if err != nil || localWidth <= 0 {
		return scale
	}
	return scale * FighterSpace / localWidth
}

// effectsDef is the first [Info] and the first [Files] of an effects' .def, keys
// in lower case.
func effectsDef(src string) (info, files map[string]string) {
	sections := map[string]map[string]string{}
	var section map[string]string
	src = strings.TrimPrefix(src, "\ufeff")
	for _, line := range strings.Split(src, "\n") {
		line, _, _ = strings.Cut(line, ";")
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			name := strings.ToLower(strings.Trim(line, "[] "))
			section = map[string]string{}
			if sections[name] == nil {
				sections[name] = section
			}
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found || section == nil {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if _, written := section[key]; !written {
			section[key] = strings.Trim(strings.TrimSpace(value), `"`)
		}
	}
	return sections["info"], sections["files"]
}
