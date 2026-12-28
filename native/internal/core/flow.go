package core

import (
	"encoding/json"
	"fmt"
	"github.com/openkakutou/character"
	"io"
	"io/fs"
	"strings"
	"testing/fstest"
	"time"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarhud"
	"github.com/openkakutou/game/native/internal/model3d"
	"github.com/openkakutou/game/native/internal/ui"
	"github.com/openkakutou/lifebar/view"
	"github.com/openkakutou/screenpack"
)

// packView is a loaded screenpack and its layout.
type packView struct {
	pack   *ui.Pack
	layout *ui.Layout
}

// flowSession is the game's screen flow over the mounted files, and what
// draws it: the same wiring as the native program's main loop, driven by
// Frame calls instead of a window.
type flowSession struct {
	// stage is the 3D model of the stage of the match on show, once the page has given its file (LoadStageModel).
	stage *stageSession
	// stageParser reads that model's file in steps, until it is done.
	stageParser *model3d.StageParser
	// soundOwners is the Core's own map, emptied when the match is left.
	soundOwners map[string]*character.Character
	files       fs.FS
	flow        *game.Flow
	settings    *game.Settings
	view        ui.View
	// packs holds the screenpacks loaded by name: the one in use, and the
	// candidate while the appearance screen previews one.
	packs  map[string]*packView
	active string
	// drawn is the pack the last frame was drawn with, which PackFile reads.
	drawn         *ui.Pack
	appearanceGen int
	screens       ui.Screens
	list          ui.DrawList
	portraits     *portraitSizes
	// lifebar builds the match's lifebar draw list, sample the appearance
	// screen's; lbList is the list of the frame, drawn from shown (nil when the
	// frame has none), with the face sizes of lbMatch.
	lifebar, sample lifebarViewOf
	lbList          view.List
	lbState         view.State
	lbWire          []byte
	palettes        lifebarhud.PaletteCache
	dark            lifebarhud.Darkener
	lbMatch         *game.Match
	faces           view.Faces
	shown           *game.HUDLifebar
	// storyboard is the storyboard of the frame, drawn on ScreenStoryboard.
	storyboard storyboardFrame
	// acc is the tick accumulator, clock the time of the screens in ms.
	acc, clock float64
	in         frameInput
	// match reads the flow's match, to give the snapshot of its state.
	match    session
	menuCues []game.MenuCue
	// saves are the files the game wrote since the last frame, for the host
	// to keep (game.RecordsFile, the replays), each name once with its last
	// content, "" for a removed file.
	saves []savedFile
	buf   []byte
}

// savedFile is a file the game wrote: a name relative to the game folder and
// its content.
type savedFile struct{ name, data string }

// keep queues a file the game wrote for the host to keep: it goes out with
// the next frame.
func (s *flowSession) keep(name string, data []byte) {
	for i := range s.saves {
		if s.saves[i].name == name {
			s.saves[i].data = string(data)
			return
		}
	}
	s.saves = append(s.saves, savedFile{name, string(data)})
}

// flowRequest is StartFlow's request: the roster and stage lists as the web
// manifests give them (only each entry's id and files.def are read).
type flowRequest struct {
	Characters []flowEntry `json:"characters"`
	Stages     []flowEntry `json:"stages"`
	ViewWidth  int         `json:"viewWidth"`
	ViewHeight int         `json:"viewHeight"`
	// RandSeed seeds the flow's random draws (the CPUs') and its matches; 0,
	// which the web sends, seeds them from the clock. A test sets it to play
	// again as before.
	RandSeed uint64 `json:"randSeed"`
	// NowMs is the time, in Unix milliseconds, a replay is named with and a
	// RandSeed of 0 is taken from; 0,
	// which the web sends, reads the clock. A test fixes it to compare two
	// builds frame for frame.
	NowMs int64 `json:"nowMs"`
}

type flowEntry struct {
	ID    string `json:"id"`
	Files struct {
		Def string `json:"def"`
	} `json:"files"`
}

// StartFlow starts the game's screen flow on the title, over the mounted
// files: the roster and stages named by req
// ({"characters":[{"id","files":{"def"}}],"stages":[...],"viewWidth","viewHeight"}),
// the built-in modes, the screenpack (the default one, or a mounted one under
// screenpacks/), the lifebar, with settings kept (the host keeps the files the frames hand over), no Quit entry and
// no Controls or Video page. It replaces a flow started earlier. Frame plays it.
func (c *Core) StartFlow(req string) string {
	var r flowRequest
	dec := json.NewDecoder(strings.NewReader(req))
	if err := dec.Decode(&r); err != nil {
		return fail("invalid request: %v", err)
	}
	if dec.More() {
		return fail("invalid request: unexpected data after the object")
	}
	if r.ViewWidth <= 0 || r.ViewHeight <= 0 {
		return fail("invalid request: viewWidth and viewHeight must be positive, got %dx%d", r.ViewWidth, r.ViewHeight)
	}
	chars, err := c.entries(r.Characters, game.CharacterEntryOf)
	if err != nil {
		return fail("invalid request: character %v", err)
	}
	stages, err := c.entries(r.Stages, game.StageEntryOf)
	if err != nil {
		return fail("invalid request: stage %v", err)
	}
	c.flow = c.newFlowSession(chars, stages, ui.View{W: r.ViewWidth, H: r.ViewHeight}, r.RandSeed, r.NowMs)
	return okReply
}

// entries lists the entries of the manifest items, each .def being mounted.
func (c *Core) entries(items []flowEntry, build func(fs.FS, string, string) game.Entry) ([]game.Entry, error) {
	out := make([]game.Entry, 0, len(items))
	for _, it := range items {
		if it.ID == "" {
			return nil, fmt.Errorf("has no id")
		}
		if _, ok := c.files[it.Files.Def]; !ok {
			return nil, fmt.Errorf("%q: no file %q mounted", it.ID, it.Files.Def)
		}
		out = append(out, build(c.files, it.ID, it.Files.Def))
	}
	return out, nil
}

func (c *Core) newFlowSession(chars, stages []game.Entry, view ui.View, randSeed uint64, nowMs int64) *flowSession {
	modes, _ := game.DiscoverModes(c.files) // the built-in modes stand in for the missing files
	flow := game.NewFlow(c.files, chars, stages, matchLoader(c.files), modes)
	// A settings file the game writes replaces the mounted one and goes out to
	// the host to keep, as the records do; the defaults a first launch writes
	// are not worth keeping, so nothing goes out while the session is built.
	var session *flowSession
	writeSettings := func(name string, data []byte) error {
		c.files[name] = &fstest.MapFile{Data: data}
		if session != nil {
			session.keep(name, data)
		}
		return nil
	}
	settings := game.LoadSettings(c.files, game.SettingsPlatform("linux"), writeSettings, nil)
	pack, packNotices := ui.LoadPack(c.files, settings.Appearance.Screenpack)
	lifebars, _ := game.DiscoverLifebars(c.files)
	hud, lifebarNotices := game.SelectLifebar(c.files, lifebars, settings.Appearance.Lifebar)
	flow.Settings = settings
	flow.Packs, _ = ui.DiscoverPacks(c.files)
	flow.Lifebars, flow.Lifebar = lifebars, hud
	if nowMs != 0 {
		flow.Now = func() time.Time { return time.UnixMilli(nowMs).UTC() }
	}
	if randSeed == 0 {
		randSeed = uint64(flow.Now().UnixNano())
	}
	flow.SeedRandom(randSeed)
	flow.OmitQuit, flow.OmitControls, flow.OmitVideo = true, true, true
	settings.NoteScreenpack(packNotices)
	settings.NoteLifebar(lifebarNotices)
	pack.Arrange(flow)
	s := &flowSession{
		soundOwners: c.soundOwners,
		files:       c.files, flow: flow, settings: settings, view: view,
		packs: map[string]*packView{pack.Name(): {pack, ui.NewLayout(pack)}}, active: pack.Name(), drawn: pack,
		appearanceGen: settings.AppearanceGen, portraits: &portraitSizes{flow: flow, sizes: map[ui.PortraitRef][2]int{}},
	}
	session = s
	// A written file replaces the mounted one too, so a later StartFlow of
	// this page reads it, and goes out to the host.
	flow.Records = game.LoadRecords(c.files, func(name string, data []byte) error {
		c.files[name] = &fstest.MapFile{Data: data}
		s.keep(name, data)
		return nil
	}, nil)
	// A replay file goes out the same way, and a removed one goes out with an
	// empty content: the host keeps no empty file.
	flow.Replays = game.LoadReplays(c.files, func(name string, data []byte) error {
		c.files[name] = &fstest.MapFile{Data: data}
		s.keep(name, data)
		return nil
	}, func(name string) error {
		delete(c.files, name)
		s.keep(name, nil)
		return nil
	}, nil)
	for i := range s.in.held {
		s.in.held[i].Buttons = make(map[string]bool, len(buttonNames))
	}
	return s
}

// packView returns the loaded pack named name, loading it when it is not.
func (s *flowSession) packView(name string) *packView {
	v := s.packs[name]
	if v == nil {
		pack, _ := ui.LoadPack(s.files, name)
		v = &packView{pack, ui.NewLayout(pack)}
		s.packs[name] = v
	}
	return v
}

// usePack makes the screenpack the settings choose the one in use, forgets
// the others and orders the rosters as it says.
func (s *flowSession) usePack() {
	v := s.packView(s.flow.ScreenpackChoice())
	s.active = v.pack.Name()
	s.dropCandidates()
	s.portraits.clear()
	v.pack.Arrange(s.flow)
}

// step applies the frame's menu inputs, then runs the ticks its elapsed time
// is worth, in the order of the native main loop.
func (s *flowSession) step() {
	for player := range s.in.pressed {
		for i, pressed := range s.in.pressed[player] {
			if !pressed {
				continue
			}
			nav := menuInputs[i].nav
			if nav == game.NavCancel && s.flow.Screen == game.ScreenMatch {
				nav = game.NavPause // a match's other cancel inputs are fighter buttons
			}
			s.flow.NavigateBy(nav, player)
		}
	}
	onSelect := s.flow.Screen == game.ScreenSelect
	for _, name := range s.in.buttons {
		if onSelect {
			s.flow.PressPaletteButton(name, 0)
		} else {
			s.flow.PressStoryboardButton(name)
		}
	}
	s.flow.Pads[2], s.flow.Pads[3] = s.in.present[2], s.in.present[3]
	for range game.Ticks(&s.acc, s.in.elapsedMs) {
		s.flow.TickAll(&s.in.held)
	}
	s.clock += s.in.elapsedMs
	if s.settings.AppearanceGen != s.appearanceGen {
		s.appearanceGen = s.settings.AppearanceGen
		s.usePack()
	}
}

// Frame plays one frame of the flow started by StartFlow. req is
// {"menu":{"up","down","left","right","confirm","back","pause": true when
// pressed since the last frame},"p1":<input>,"p2":<input>,"elapsedMs":16.6},
// every key optional: p1 and p2 are the held match inputs, as Tick takes
// them, and "back" pauses a match. "storyboardButtons" lists the buttons ("a", "b", "c",
// "x", "y", "z" or "s" for start) pressed on any player's device since the last frame,
// which a storyboard checks against its key.skip and key.cancel, and the character
// select takes as the button that confirms a character and chooses its palette. "menu3", "menu4", "p3" and "p4" are the
// same for players 3 and 4, who have a device only on a frame whose request
// has their "p3"/"p4" (the web sends it while their gamepad is connected). It replies with the screen's draw list
// (see appendFrame) in the single string it allocates.
func (c *Core) Frame(req string) string {
	s := c.flow
	if s == nil {
		return fail("no flow started: call startFlow")
	}
	if err := parseFrame(req, &s.in); err != nil {
		return fail("invalid request: %v", err)
	}
	s.step()
	s.portraits.newFrame()
	v := s.packView(ui.PackName(s.flow, s.active))
	if s.flow.PreviewPack() == "" {
		s.dropCandidates()
	}
	s.drawn = v.pack
	s.screens.Fill(&s.list, v.layout, s.flow, s.view, s.portraits, int(s.clock))
	s.buildLifebar()
	s.buildStoryboard()
	s.buf = s.appendFrame(s.buf[:0], v.pack)
	return string(s.buf)
}

// dropCandidates forgets the previewed packs once the appearance screen is left.
func (s *flowSession) dropCandidates() {
	for name := range s.packs {
		if name != s.active {
			delete(s.packs, name)
		}
	}
}

// PackFile is the bytes of a file (an image or a font an op names) of the
// screenpack the last frame was drawn with; source is 0 for the pack's own
// files and 1 for the built-in default's.
func (c *Core) PackFile(source int, name string) ([]byte, error) {
	s := c.flow
	if s == nil {
		return nil, fmt.Errorf("no flow started")
	}
	if source != int(screenpack.FromPack) && source != int(screenpack.FromDefault) {
		return nil, fmt.Errorf("unknown source %d: want 0 or 1", source)
	}
	return s.readAsset(ui.Asset{Source: screenpack.Source(source), Path: name})
}

// PackSound is the bytes of the file of a menu sound (a frame's cue, "move",
// "confirm"...) on a screen, from the screenpack the last frame was drawn
// with, the file native plays for it (ui.Pack.Sound). found is false, with no
// error, when no file names the sound.
func (c *Core) PackSound(screen, sound string) (data []byte, found bool, err error) {
	s := c.flow
	if s == nil {
		return nil, false, fmt.Errorf("no flow started")
	}
	asset, ok := s.drawn.Sound(screen, sound)
	if !ok {
		return nil, false, nil
	}
	data, err = s.readAsset(asset)
	return data, err == nil, err
}

// readAsset reads a file of the screenpack the last frame was drawn with.
func (s *flowSession) readAsset(asset ui.Asset) ([]byte, error) {
	file, err := s.drawn.Open(asset)
	if err != nil {
		return nil, fmt.Errorf("screenpack file %q: %w", asset.Path, err)
	}
	defer file.Close()
	return io.ReadAll(file)
}

// Portrait is the straight-alpha RGBA pixels of the large or small portrait
// of the character-th entry of the roster, as the flow's frames name them.
func (c *Core) Portrait(character int, large bool) SpritePixels {
	s := c.flow
	if s == nil {
		return SpritePixels{Err: "no flow started"}
	}
	if character < 0 || character >= len(s.flow.Chars) {
		return SpritePixels{Err: fmt.Sprintf("no character %d", character)}
	}
	pixels, w, h, err := game.LoadPortrait(s.flow.FS, s.flow.Chars[character].Sprite, large)
	if err != nil {
		return SpritePixels{Err: err.Error()}
	}
	return SpritePixels{Pixels: rgbaBytes(pixels), Width: w, Height: h}
}

// DialoguePicture is the straight-alpha RGBA pixels of the picture of that number, a portrait of a character
// dialogue, as the flow's frames name it. A number always names the same picture.
func (c *Core) DialoguePicture(number int) SpritePixels {
	s := c.flow
	if s == nil {
		return SpritePixels{Err: "no flow started"}
	}
	pixels, w, h, err := s.screens.Picture(s.flow.FS, number)
	if err != nil {
		return SpritePixels{Err: err.Error()}
	}
	return SpritePixels{Pixels: rgbaBytes(pixels), Width: w, Height: h}
}

// portraitSizes tells the layout the size of the characters' portraits,
// decoding at most ui.PortraitsPerFrame a frame (the rest show up on later
// frames, a portrait not decoded yet being drawn as missing). It implements
// ui.PortraitSizes.
type portraitSizes struct {
	flow *game.Flow
	// sizes holds the size of each portrait seen, {0, 0} when it has none.
	sizes  map[ui.PortraitRef][2]int
	budget int
}

func (p *portraitSizes) newFrame() { p.budget = ui.PortraitsPerFrame }

// clear forgets every size: the roster's order changed.
func (p *portraitSizes) clear() { clear(p.sizes) }

// PortraitSize is the size the portrait is laid out at: its pixels at the
// ratio of its character's localcoord.
func (p *portraitSizes) PortraitSize(character int, large bool) (w, h float32, ok bool) {
	ref := ui.PortraitRef{Character: character, Large: large}
	size, seen := p.sizes[ref]
	if !seen {
		if p.budget <= 0 || character < 0 || character >= len(p.flow.Chars) {
			return 0, 0, false
		}
		p.budget--
		_, w, h, err := game.LoadPortrait(p.flow.FS, p.flow.Chars[character].Sprite, large)
		if err == nil {
			size = [2]int{w, h}
		}
		p.sizes[ref] = size
	}
	ratio := float32(p.flow.Chars[character].PortraitScale())
	return float32(size[0]) * ratio, float32(size[1]) * ratio, size[0] > 0 && size[1] > 0
}
