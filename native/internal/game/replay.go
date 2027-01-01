package game

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing/fstest"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
)

// ReplaysFolder is the folder of the replay files, relative to the game
// folder, as Ikemen GO keeps its own in save/replays.
const ReplaysFolder = "save/replays"

// replayExt is the extension of a replay file.
const replayExt = ".replay"

// MaxReplays is how many replays are kept: saving another removes the oldest.
const MaxReplays = 10

// ReplayFormat is the version of the replay file's format. It goes up
// when the fight's rules change, since an older file would play another
// match: 2 for engine v2.84.2 (the round flow), 3 for v2.85.0 (hits, guard),
// 4 for v2.85.2 (old triggers, helpers' targets, round end), 5 for v2.86.0, 6
// for the camera's zoom (the screen edges the fighters meet follow it), 7 for
// v2.89.0 with character v0.34.0 (the first of two same settings counts), 8
// for v2.90.0 and v2.91.0 (characters of another localcoord fight at their
// size, a button skips the intros, old characters keep their own rules, the
// fighters act in Ikemen GO's order, the camera moves before the fighters are
// clamped), 9 for v2.92.0 to v2.94.0 (numbers rounded as Ikemen GO rounds
// them, the pushes at a corner, the order the fighters read the edge in, a
// helper's own size), 10 for v2.95.0 (explods act in the order they run, which
// NumExplod and the random draws follow), 11 for v2.96.0 (helpers, KO, the
// computer's cheated commands), 12 for v2.97.0 (the attacker's corner push,
// Width and Height, the round's end: no damage after over.hittime, state 5150) and v2.99.0 (pausebuf, projectile origin, binds, Pos X from the
// camera), 13 for v2.101.0 (HitOverride changes: a file saved before would play another match), 14 for v2.102.1 (each fighter keeps its power from one round to the next, the tick after a KO counts as fight time, a round ends over.waittime + over.time after its decision, over.hittime and over.forcewintime of the lifebar), 15 for v2.103.0 (a fighter's position adds its velocity in float32, helpers are made at once, the facing of a hit is applied at the next action), 16 for v2.105.0 (hits of type none: no life, no power, an override's state; explods placed as their controller ran and removed in the tick their removetime says; NumProj at the tick's end; helpers and projectiles placed by their postype; a helper's own opponent; the combo's end after a KO; the round-start dialogue that holds the round), 17 for v2.106.0 (every HitDef parameter is evaluated in Ikemen GO's order, so a Random in one draws as often as there) and v2.106.0 (the parameters of a HitDef evaluated in Ikemen GO's order, the Width edges keeping a body inside the screen and the camera following them), with the game's fightfx numbers (an Explod of an F animation the
// stock file lacks is not made; PalNo is given to the fighters), 18 for v2.108.0
// (after a KO the clock counts ticks, and a button in the win poses goes to the
// round's fade out, so the rounds after the first start on other inputs; the
// home side is kept in the setup), 19 for v2.109.0 (helpers are hit and held as
// players are, juggle points, chain ids, the nearest hit first, the targets'
// operations done where their controller stands, the camera after the hits),
// 20 for v2.111.0 (the rules of a fight are those of Ikemen GO v1.0.0: the first
// action after a hit, the pushes, HitOverride against throws), 21 for the number the choice of the
// stage's music draws at the start of each round (drawForMusic), 22 for v2.113.0 (the
// rest of the rules of v1.0.0: who hits first, reversals, projectiles that meet, moves
// in a pause, the end of the time, the KO flag), 23 for v2.114.0 (what the matches made
// of the characters' own commands showed: GameMakeAnim's explods counted by NumExplod,
// GameTime and the kept variables from round to round, the ids of helpers, no key once
// the time is over; the power that -maxpowermode keeps full, the power a team starts with,
// and the GO effects of the content), 24 for v2.115.0 (the names in a character
// dialogue and what its tags do to the fighters, which move the start of the fight),
// 25 for v2.125.0 (two hits of one tick; the points, the matches won in a row and the match number that the fighters read) and
// Setup.Run, 26 for v2.126.0 (the draws a match allows), 27 for v2.127.0 (the texts, whose parameters may draw random
// numbers), 28 for v2.154.0 (the engine's fight rules changed: a HitDef is spent at the end of
// the tick of its contact, a projectile that touches while its owner lies down takes the stance off the
// attack the owner holds, GetHitVar reads the attack as it stands when it hits, whose state a hit gives
// (p2getp1state) and a state nobody has is entered empty, and a fighter is drawn at the size of the
// sprites it still shows), 29 for v2.155.0 (the states -4 to -1 of every file of a character, whose states a
// TargetState gives, the missing guard and get-up states, a guard that kills), 30 for v2.156.0 (a helper whose first
// state is missing or negative, and the game's camera in float32, whose edges stop the fighters).
const ReplayFormat = 30

// replayStemLayout is the UTC date-time a replay's name starts with, which
// sorts in time order whatever the time zone.
const replayStemLayout = "2006-01-02_15-04-05"

// Directions and buttons of a replay's inputs: the letters of the
// differential script (engine package differential, ParseScript), which
// lacks the buttons d and m the game's inputs also have, hence this codec.
const (
	dirLetters    = "UDLR"
	buttonLetters = "abcxyzsdwm"
)

// inputRun is count ticks of the same inputs: for each slot, the bit of each
// direction then each button held.
type inputRun struct {
	count int
	bits  [match.MaxPlayers]uint16
}

// bitsOf is the held inputs of one slot as bits.
func bitsOf(in *input.TickInput) uint16 {
	var bits uint16
	for i, held := range [4]bool{in.Up, in.Down, in.Left, in.Right} {
		if held {
			bits |= 1 << i
		}
	}
	for i := range len(buttonLetters) {
		if in.Buttons[buttonLetters[i:i+1]] {
			bits |= 1 << (len(dirLetters) + i)
		}
	}
	return bits
}

// ReplaySide is the team of one side: its team mode and the .def files of
// its characters, leader first.
type ReplaySide struct {
	Team       mode.TeamMode
	Characters []string
	// Palettes are the palette numbers the characters wore; none in a replay
	// saved before they were chosen, which plays them all in palette 1.
	Palettes []int
}

// Replay is a recorded match: what sets it up, and the inputs every slot
// received on each tick the match advanced.
type Replay struct {
	// Mode is the id of the mode it was played in, "" for a quick versus.
	Mode  string
	Sides [2]ReplaySide
	// Stage is the .def of the stage.
	Stage string
	// Setup is the match setup as the match started with it, the seed
	// included.
	Setup Setup
	runs  []inputRun
}

// replayJSON is the replay file.
type replayJSON struct {
	FormatVersion int               `json:"formatVersion"`
	Mode          string            `json:"mode"`
	Sides         [2]replaySideJSON `json:"sides"`
	Stage         string            `json:"stage"`
	Setup         Setup             `json:"setup"`
	Inputs        string            `json:"inputs"`
}

type replaySideJSON struct {
	Team       mode.TeamMode `json:"team"`
	Characters []string      `json:"characters"`
	Palettes   []int         `json:"palettes,omitempty"`
}

// EncodeReplay is the content of r's file.
func EncodeReplay(r *Replay) ([]byte, error) {
	file := replayJSON{FormatVersion: ReplayFormat, Mode: r.Mode, Stage: r.Stage, Setup: r.Setup, Inputs: inputsText(r.runs)}
	for i, s := range r.Sides {
		file.Sides[i] = replaySideJSON{Team: s.Team, Characters: s.Characters, Palettes: s.Palettes}
	}
	return json.Marshal(file)
}

// ParseReplay reads a replay file.
func ParseReplay(data []byte) (*Replay, error) {
	var file replayJSON
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&file); err != nil {
		return nil, err
	}
	if file.FormatVersion != ReplayFormat {
		return nil, fmt.Errorf("formatVersion %d, want %d", file.FormatVersion, ReplayFormat)
	}
	r := &Replay{Mode: file.Mode, Stage: file.Stage, Setup: file.Setup}
	if r.Stage == "" {
		return nil, errors.New("no stage")
	}
	if err := r.Setup.Validate(); err != nil {
		return nil, err
	}
	for i, s := range file.Sides {
		if !slices.Contains(mode.TeamModes, s.Team) {
			return nil, fmt.Errorf("side %d: unknown team %q", i+1, s.Team)
		}
		if len(s.Characters) < 1 || len(s.Characters) > match.MaxTeamSize || slices.Contains(s.Characters, "") {
			return nil, fmt.Errorf("side %d: want 1 to %d characters", i+1, match.MaxTeamSize)
		}
		if len(s.Palettes) != 0 && len(s.Palettes) != len(s.Characters) || slices.ContainsFunc(s.Palettes, func(n int) bool { return n < 1 }) {
			return nil, fmt.Errorf("side %d: want a palette number of 1 or more for each of its %d characters, or none", i+1, len(s.Characters))
		}
		r.Sides[i] = ReplaySide{Team: s.Team, Characters: s.Characters, Palettes: s.Palettes}
	}
	var err error
	r.runs, err = parseInputs(file.Inputs)
	if err != nil {
		return nil, err
	}
	return r, nil
}

// inputsText writes runs one per line, "<ticks> <p1> <p2>" (then the slots
// up to the last that holds something, the script's four players widened to
// the match's slots), each one "-" or the letters held.
func inputsText(runs []inputRun) string {
	var sb strings.Builder
	for _, run := range runs {
		sb.WriteString(strconv.Itoa(run.count))
		players := len(run.bits)
		for players > 2 && run.bits[players-1] == 0 {
			players--
		}
		for _, bits := range run.bits[:players] {
			sb.WriteByte(' ')
			if bits == 0 {
				sb.WriteByte('-')
			}
			for i := range len(dirLetters) {
				if bits&(1<<i) != 0 {
					sb.WriteByte(dirLetters[i])
				}
			}
			for i := range len(buttonLetters) {
				if bits&(1<<(len(dirLetters)+i)) != 0 {
					sb.WriteByte(buttonLetters[i])
				}
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// parseInputs reads what inputsText writes.
func parseInputs(text string) ([]inputRun, error) {
	var runs []inputRun
	for n, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) < 3 || len(fields) > 1+match.MaxPlayers {
			return nil, fmt.Errorf("inputs line %d: want <ticks> then 2 to %d slots, got %d fields", n+1, match.MaxPlayers, len(fields))
		}
		count, err := strconv.Atoi(fields[0])
		if err != nil || count <= 0 {
			return nil, fmt.Errorf("inputs line %d: %q is not a positive tick count", n+1, fields[0])
		}
		run := inputRun{count: count}
		for slot, token := range fields[1:] {
			if token == "-" {
				continue
			}
			for _, letter := range token {
				bit := strings.IndexRune(dirLetters+buttonLetters, letter)
				if bit < 0 {
					return nil, fmt.Errorf("inputs line %d: unknown input letter %q", n+1, letter)
				}
				run.bits[slot] |= 1 << bit
			}
		}
		runs = append(runs, run)
	}
	return runs, nil
}

// NewReplay is the replay of head's match with the inputs of slots 1 and 2
// on each tick; the other slots hold nothing.
func NewReplay(head Replay, ticks [][2]input.TickInput) *Replay {
	t := tape{head: head}
	for _, in := range ticks {
		slots := [match.MaxPlayers]input.TickInput{in[0], in[1]}
		t.add(&slots)
	}
	return t.replay()
}

// tape keeps the inputs of the match being played, as runs: it grows
// only when the inputs change, and never allocates on a tick that repeats the
// last.
type tape struct {
	head Replay
	runs []inputRun
}

// add records the inputs of one tick.
func (r *tape) add(slots *[match.MaxPlayers]input.TickInput) {
	var bits [match.MaxPlayers]uint16
	for i := range slots {
		bits[i] = bitsOf(&slots[i])
	}
	if n := len(r.runs); n > 0 && r.runs[n-1].bits == bits {
		r.runs[n-1].count++
		return
	}
	r.runs = append(r.runs, inputRun{count: 1, bits: bits})
}

// text is the recorded inputs as the replay file holds them.
func (r *tape) text() string { return inputsText(r.runs) }

// replay is what was recorded so far.
func (r *tape) replay() *Replay {
	out := r.head
	out.runs = slices.Clone(r.runs)
	return &out
}

// replayPlayer feeds a replay's inputs to a match, one tick at a time.
type replayPlayer struct {
	runs  []inputRun
	setup Setup
	// sides are the entries of each side's team, leader first.
	sides [2][]Entry
	// palettes are the palettes of each side's team, by member.
	palettes [2][]int
	run      int // the run being played
	done     int // ticks of it played
	// played is the ticks of the whole replay played.
	played int
	held   [match.MaxPlayers]input.TickInput
}

// palette is the palette member of side wore, 1 when the replay holds none.
func (p *replayPlayer) palette(side, member int) int {
	if member >= len(p.palettes[side]) {
		return 1
	}
	return p.palettes[side][member]
}

// next writes the inputs of the next tick into slots; false when the replay
// has no tick left. The button maps are the player's own, valid until the
// next call.
func (p *replayPlayer) next(slots *[match.MaxPlayers]input.TickInput) bool {
	if p.run >= len(p.runs) {
		return false
	}
	run := p.runs[p.run]
	for i := range slots {
		held := &p.held[i]
		bits := run.bits[i]
		if held.Buttons == nil {
			held.Buttons = make(map[string]bool, len(buttonLetters))
		}
		held.Up, held.Down, held.Left, held.Right = bits&1 != 0, bits&2 != 0, bits&4 != 0, bits&8 != 0
		for b := range len(buttonLetters) {
			held.Buttons[buttonLetters[b:b+1]] = bits&(1<<(len(dirLetters)+b)) != 0
		}
		slots[i] = *held
	}
	p.done++
	p.played++
	if p.done == run.count {
		p.run, p.done = p.run+1, 0
	}
	return true
}

// RemoveFunc removes a file, named as for a WriteFunc.
type RemoveFunc func(name string) error

// Replays are the replay files of the game folder.
type Replays struct {
	fsys   fs.FS
	write  WriteFunc
	remove RemoveFunc
	warn   func(string)
}

// NewReplays keeps the replays in memory only.
func NewReplays() *Replays {
	files := fstest.MapFS{}
	return &Replays{
		fsys:  files,
		write: func(name string, data []byte) error { files[name] = &fstest.MapFile{Data: data}; return nil },
		remove: func(name string) error {
			delete(files, name)
			return nil
		},
	}
}

// LoadReplays keeps the replays in ReplaysFolder of fsys, writing and
// removing files through the host. A file that cannot be written or removed
// is reported with a call of warn. write, remove or warn may be nil.
func LoadReplays(fsys fs.FS, write WriteFunc, remove RemoveFunc, warn func(string)) *Replays {
	return &Replays{fsys: fsys, write: write, remove: remove, warn: warn}
}

func (r *Replays) warnf(format string, args ...any) {
	if r.warn != nil {
		r.warn(fmt.Sprintf(format, args...))
	}
}

// stems are the names of the replay files without their extension, oldest
// first (the date-time sorts in time order).
func (r *Replays) stems() []string {
	entries, err := fs.ReadDir(r.fsys, ReplaysFolder)
	if err != nil {
		return nil // no folder, no replay
	}
	var stems []string
	for _, e := range entries {
		if e.Type().IsRegular() && strings.ToLower(path.Ext(e.Name())) == replayExt {
			stems = append(stems, strings.TrimSuffix(e.Name(), path.Ext(e.Name())))
		}
	}
	sort.Strings(stems)
	return stems
}

func replayFile(stem string) string { return path.Join(ReplaysFolder, stem+replayExt) }

// Save writes a replay named stem (a second one of the same name gets "-2",
// "-3"...), then removes the oldest beyond MaxReplays.
func (r *Replays) Save(stem string, data []byte) {
	if r.write == nil {
		return
	}
	stems := r.stems()
	name := stem
	for n := 2; slices.Contains(stems, name); n++ {
		name = fmt.Sprintf("%s-%d", stem, n)
	}
	if err := r.write(replayFile(name), data); err != nil {
		r.warnf("cannot write %s: %v", replayFile(name), err)
		return
	}
	// Only the replays this game wrote count and are removed, those of an
	// older format included: the folder may hold other files (Ikemen GO keeps
	// its own .replay files in save/replays).
	written := r.writtenStems()
	for i := 0; i < len(written)-MaxReplays && r.remove != nil; i++ {
		if err := r.remove(replayFile(written[i])); err != nil {
			r.warnf("cannot remove %s: %v", replayFile(written[i]), err)
		}
	}
}

// writtenStems are the stems of the replays this game wrote, in this format
// or an older one, oldest first.
func (r *Replays) writtenStems() []string {
	var written []string
	for _, stem := range r.stems() {
		data, err := fs.ReadFile(r.fsys, replayFile(stem))
		if err != nil {
			continue
		}
		var file struct {
			FormatVersion int `json:"formatVersion"`
		}
		if err := json.Unmarshal(data, &file); err != nil {
			continue
		}
		if file.FormatVersion >= 1 && file.FormatVersion <= ReplayFormat {
			written = append(written, stem)
		}
	}
	return written
}

// ReplayFile is a replay of the folder: its name without extension, and its
// content.
type ReplayFile struct {
	Name   string
	Replay *Replay
}

// List reads the replays, newest first. A file that is not a valid replay is
// left out with a notice.
func (r *Replays) List() []ReplayFile {
	var out []ReplayFile
	stems := r.stems()
	for i := len(stems) - 1; i >= 0; i-- {
		file := replayFile(stems[i])
		data, err := fs.ReadFile(r.fsys, file)
		var rep *Replay
		if err == nil {
			rep, err = ParseReplay(data)
		}
		if err != nil {
			r.warnf("%s: %v, replay left out", file, err)
			continue
		}
		out = append(out, ReplayFile{stems[i], rep})
	}
	return out
}

// ReplayItems are the entries of the replays menu: each replay's name, then
// Back.
func (f *Flow) ReplayItems() []string { return f.replayLabels }

// openReplays shows the replays menu with the files now saved.
func (f *Flow) openReplays() {
	f.replayList = f.Replays.List()
	f.replayLabels = f.replayLabels[:0]
	for _, r := range f.replayList {
		f.replayLabels = append(f.replayLabels, r.Name)
	}
	f.replayLabels = append(f.replayLabels, "Back")
	f.ReplayCursor = min(f.ReplayCursor, len(f.replayList))
	f.Match, f.Paused, f.inReplays = nil, false, true
	f.Screen = ScreenReplays
}

func (f *Flow) navReplays(n Nav) {
	switch n {
	case NavUp:
		f.ReplayCursor = wrap(f.ReplayCursor, -1, len(f.replayLabels))
	case NavDown:
		f.ReplayCursor = wrap(f.ReplayCursor, 1, len(f.replayLabels))
	case NavConfirm:
		if f.ReplayCursor == len(f.replayList) {
			f.toMainMenu()
			return
		}
		f.PlayReplay(f.replayList[f.ReplayCursor].Replay)
	case NavCancel:
		f.toMainMenu()
	}
}

// ReplayTicks is how many ticks the replay being played has advanced the
// match; 0 when the match is no replay.
func (f *Flow) ReplayTicks() int {
	if f.replay == nil {
		return 0
	}
	return f.replay.played
}

// ReplayTickEnds reports whether the frame shown is the last of its tick: the frame on which Ikemen GO's match time moves
// on (globalTick on tickNextFrame, v1.0.0, system.go:3190), hence the one its pictures of a tick show.
func (f *Flow) ReplayTickEnds() bool { return f.Match == nil || !f.Match.HoldsTick() }

// PlayReplay plays r on the match screen, or shows an error naming what is
// no longer installed.
func (f *Flow) PlayReplay(r *Replay) {
	var played mode.Mode
	if r.Mode != "" {
		i := slices.IndexFunc(f.Modes, func(m mode.Mode) bool { return m.ID == r.Mode })
		if i < 0 {
			f.fail(fmt.Sprintf("The replay's mode %q is no longer installed.", r.Mode))
			return
		}
		played = f.Modes[i]
	}
	// The match shows what its replay holds of its run, nothing of the last one played.
	f.Mode, f.ladder, f.ladderPos = played, nil, 0
	f.Teams = [2]Team{singleTeam, singleTeam}
	var sides [2][]Entry
	for side, s := range r.Sides {
		f.Teams[side] = Team{Mode: s.Team, Size: len(s.Characters)}
		for _, def := range s.Characters {
			e, ok := f.installed(f.Chars, def)
			if !ok {
				f.fail(fmt.Sprintf("The replay's character %q is no longer installed.", def))
				return
			}
			sides[side] = append(sides[side], e)
		}
	}
	se, ok := f.installed(f.Stages, r.Stage)
	if !ok {
		f.fail(fmt.Sprintf("The replay's stage %q is no longer installed.", r.Stage))
		return
	}
	f.replay = &replayPlayer{runs: r.runs, setup: r.Setup, sides: sides, palettes: [2][]int{r.Sides[0].Palettes, r.Sides[1].Palettes}}
	f.start([2]Entry{sides[0][0], sides[1][0]}, se)
}

// installed is the roster entry of the .def, or else an entry for a .def
// that exists in the content outside the roster (a quick versus plays such a
// file too).
func (f *Flow) installed(roster []Entry, def string) (Entry, bool) {
	if i := slices.IndexFunc(roster, func(e Entry) bool { return e.DefPath == def }); i >= 0 {
		return roster[i], true
	}
	if f.FS == nil {
		return Entry{}, false
	}
	if _, err := fs.Stat(f.FS, def); err != nil {
		return Entry{}, false
	}
	return Entry{Name: def, DefPath: def}, true
}

// endReplay leaves the replayed match for the replays menu.
func (f *Flow) endReplay() {
	f.replay = nil
	f.openReplays()
}

// replayHead is what a replay of the match being started holds besides its
// inputs.
func (f *Flow) replayHead(chars [2]Entry, se Entry, teams [2]Team, setup Setup) Replay {
	head := Replay{Mode: f.Mode.ID, Stage: se.DefPath, Setup: setup}
	for side := range head.Sides {
		head.Sides[side].Team = teams[side].Mode
		for _, e := range f.teamEntries(chars, side) {
			head.Sides[side].Characters = append(head.Sides[side].Characters, e.DefPath)
		}
		head.Sides[side].Palettes = slices.Clone(f.lastPalettes[side])
	}
	return head
}

// saveReplay keeps the recording of the match that just ended in a file
// named by the date-time and the fighters.
func (f *Flow) saveReplay() {
	if f.rec == nil {
		return
	}
	rep := f.rec.replay()
	f.rec = nil
	data, err := EncodeReplay(rep)
	if err != nil {
		f.Replays.warnf("cannot encode the replay: %v", err)
		return
	}
	stem := fmt.Sprintf("%s_%s_vs_%s", f.Now().UTC().Format(replayStemLayout),
		CharacterKey(rep.Sides[0].Characters[0]), CharacterKey(rep.Sides[1].Characters[0]))
	f.Replays.Save(stem, data)
}
