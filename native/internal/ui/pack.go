package ui

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/screenpack"
	"github.com/openkakutou/screenpack/view"
)

// packsFolder is where the game folder keeps its screenpacks, one folder each.
const packsFolder = "screenpacks"

// DefaultPack is the name of the pack every other one resolves against: the
// folder screenpacks/default when it is valid, else the built-in pack.
const DefaultPack = "default"

// Pack is a screenpack the game draws with, `view`'s pack, and what the game
// reads of it besides drawing: its name, its sounds by menu cue, its team
// menu, its demo, the order of its rosters. Not safe for concurrent use:
// layout and the renderer share it on the game's one thread.
type Pack struct {
	*view.Pack
	name string
}

// Name is the pack's folder name under screenpacks/, "default" for the
// built-in pack.
func (p *Pack) Name() string { return p.name }

// errNoFolder says screenpacks/ holds no folder of the asked name.
var errNoFolder = errors.New("no such folder")

// builtInScreenpack is the built-in default screenpack, which always loads.
func builtInScreenpack() *screenpack.Screenpack {
	builtIn, err := screenpack.Load(screenpack.DefaultFS())
	if err != nil {
		panic(err) // the built-in screenpack is checked by its own tests
	}
	return builtIn
}

// builtInPack is the pack of the built-in default screenpack.
func builtInPack() *Pack {
	builtIn := builtInScreenpack()
	pack, err := newPack(DefaultPack, builtIn, builtIn, screenpack.DefaultFS(), screenpack.DefaultFS())
	if err != nil {
		panic(err) // same
	}
	return pack
}

// packFolders are the folders of screenpacks/ (found whatever its case), as
// the file system spells them; a symbolic link is listed so that loading it
// can say it is refused. Without screenpacks/ there are none.
func packFolders(gameFS fs.FS) []string {
	dir, err := game.ResolvePath(gameFS, ".", packsFolder)
	if err != nil {
		return nil
	}
	items, err := fs.ReadDir(gameFS, dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, it := range items {
		if it.IsDir() || it.Type()&fs.ModeSymlink != 0 {
			names = append(names, it.Name())
		}
	}
	return names
}

// loadFolder loads the pack of the folder of folders named name (whatever
// the case), resolved against the built-in default; errNoFolder when none is.
func loadFolder(gameFS fs.FS, folders []string, name string) (*Pack, error) {
	// The exact spelling first: folders that differ only by case are each
	// themselves.
	i := slices.Index(folders, name)
	if i < 0 {
		i = slices.IndexFunc(folders, func(f string) bool { return strings.EqualFold(f, name) })
	}
	if i < 0 {
		return nil, errNoFolder
	}
	folder, err := game.ResolvePath(gameFS, ".", path.Join(packsFolder, folders[i]))
	if err != nil {
		return nil, err
	}
	sub, err := fs.Sub(gameFS, folder)
	if err != nil {
		return nil, err
	}
	loaded, err := screenpack.Load(sub)
	if err != nil {
		return nil, err
	}
	return newPack(folders[i], loaded, builtInScreenpack(), sub, screenpack.DefaultFS())
}

// DiscoverPacks lists the screenpacks of the game folder by folder name,
// ignoring case: every folder of screenpacks/ that loads and resolves. A
// folder that does not is left out and reported in problems. The built-in pack
// is listed as "default" when screenpacks/default is absent or invalid.
func DiscoverPacks(gameFS fs.FS) (names, problems []string) {
	folders := packFolders(gameFS)
	for _, folder := range folders {
		if _, err := loadFolder(gameFS, folders, folder); err != nil {
			problems = append(problems, fmt.Sprintf("screenpacks/%s is refused, skipped:\n%v", folder, err))
			continue
		}
		names = append(names, folder)
	}
	if !slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, DefaultPack) }) {
		names = append(names, DefaultPack)
	}
	slices.SortFunc(names, func(a, b string) int {
		if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	return names, problems
}

// LoadPack returns the pack to draw with: the folder of screenpacks/ named
// name (whatever the case), else the default pack: screenpacks/default when
// it exists and is valid, else the built-in one. A name with no folder, and
// a folder that exists but is refused, are reported in notices.
func LoadPack(gameFS fs.FS, name string) (pack *Pack, notices []string) {
	folders := packFolders(gameFS)
	if !strings.EqualFold(name, DefaultPack) {
		pack, err := loadFolder(gameFS, folders, name)
		if err == nil {
			return pack, nil
		}
		if errors.Is(err, errNoFolder) {
			notices = append(notices, fmt.Sprintf("screenpack %q not found, using %q", name, DefaultPack))
		} else {
			notices = append(notices, fmt.Sprintf("screenpacks/%s is refused, using %q:\n%v", name, DefaultPack, err))
		}
	}
	pack, err := loadFolder(gameFS, folders, DefaultPack)
	if err == nil {
		return pack, notices
	}
	if !errors.Is(err, errNoFolder) {
		notices = append(notices, fmt.Sprintf("screenpacks/%s is refused, using the built-in screenpack:\n%v", DefaultPack, err))
	}
	return builtInPack(), notices
}

// newPack resolves own against def and parses both packs' fonts; name is the
// pack's.
func newPack(name string, own, def *screenpack.Screenpack, ownFS, defFS fs.FS) (*Pack, error) {
	inner, err := view.NewPack(own, def, ownFS, defFS)
	if err != nil {
		return nil, err
	}
	return &Pack{Pack: inner, name: name}, nil
}

// MainMenu are the ids of the entries the title's menu lists first, in order,
// and of those it hides.
func (p *Pack) MainMenu() (order, hidden []string) {
	menu := p.Resolved().Screens.Title.Menu
	if menu == nil {
		return nil, nil
	}
	return menu.Order, menu.Hidden
}

// HiddenTeamModes are the team modes each side's team menu hides.
func (p *Pack) HiddenTeamModes() [2][]mode.TeamMode {
	return p.teamMenuModes(func(m *screenpack.TeamMenu) []string { return m.Hidden })
}

// TeamModeOrder are the team modes each side's team menu lists first, in order.
func (p *Pack) TeamModeOrder() [2][]mode.TeamMode {
	return p.teamMenuModes(func(m *screenpack.TeamMenu) []string { return m.Order })
}

// teamMenuModes are the team modes a list of entry ids of each side's team
// menu names.
func (p *Pack) teamMenuModes(names func(*screenpack.TeamMenu) []string) (modes [2][]mode.TeamMode) {
	menus := p.Resolved().Screens.CharacterSelect.TeamMenu
	if menus == nil {
		return modes
	}
	for side, part := range [2]*screenpack.TeamMenu{menus.P1, menus.P2} {
		if part == nil {
			continue
		}
		for _, name := range names(part) {
			modes[side] = append(modes[side], mode.TeamMode(name))
		}
	}
	return modes
}

// MoveListWindow is how many lines of the move list the screen shows at once.
func (p *Pack) MoveListWindow() int {
	list := p.Resolved().Screens.MoveList.List
	if list == nil {
		return 0
	}
	return list.VisibleLines
}

// defaultVictoryMs is the format's own default for the victory screen's
// durationMs, which the library leaves unset when the file omits it.
const defaultVictoryMs = 8000

// VictoryDurationMs is how long the victory screen shows before the game
// returns to the main menu.
func (p *Pack) VictoryDurationMs() int {
	ms := p.Resolved().Screens.Victory.DurationMs
	if ms != nil {
		return *ms
	}
	return defaultVictoryMs
}

// Demo is the title's attract mode, its times in ticks.
func (p *Pack) Demo() game.Demo {
	d := p.Resolved().Screens.Title.Demo
	return game.Demo{
		Enabled:    d.Enabled,
		IdleTicks:  d.IdleMs * game.TickRateHz / 1000,
		FightTicks: d.FightMs * game.TickRateHz / 1000,
		Lifebar:    d.Lifebar,
	}
}

// SelectColumns is how many cells a row of the character select grid has.
func (p *Pack) SelectColumns() int {
	return p.Resolved().Screens.CharacterSelect.Grid.Columns
}

// HasRandomCell reports whether the character grid draws a random cell.
func (p *Pack) HasRandomCell() bool {
	g := p.Resolved().Screens.CharacterSelect.Grid
	return g != nil && g.Random != nil
}

// Sort is the order rule of a select screen's roster ("characterSelect" or
// "stageSelect"): what to sort by (folder, displayName or author) and
// whether descending. A screen without a rule sorts by folder.
func (p *Pack) Sort(screen string) (by string, descending bool) {
	var rule *screenpack.Sort
	switch screen {
	case "characterSelect":
		rule = p.Resolved().Screens.CharacterSelect.Sort
	case "stageSelect":
		rule = p.Resolved().Screens.StageSelect.Sort
	}
	if rule == nil {
		return "folder", false
	}
	return rule.By, rule.Descending
}

// Sound is the file of a menu sound (move, confirm, cancel or error) heard on
// a cue screen: a screen of the screenpack, or one of the team menus of the
// character select (game.TeamMenuScreens), whose own part names the sound
// first. screen "" is no screen, so the root files only.
func (p *Pack) Sound(screen, name string) (a Asset, ok bool) {
	for side, menuScreen := range game.TeamMenuScreens {
		if screen != menuScreen {
			continue
		}
		if a, ok := p.TeamMenuSound(side, name); ok {
			return a, true
		}
		screen = "characterSelect"
	}
	return p.Pack.Sound(screen, name)
}
