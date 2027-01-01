package game

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/sff"
	"io/fs"
	"log"
	"math"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/cmd"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/model3d"
	"github.com/openkakutou/lifebar/view"
	"github.com/openkakutou/stage"
)

// Placeholder gameplay constants. The web build plays through the same
// core, so both targets simulate identically.
const (
	TickRateHz        = 60
	DefaultHealth     = 1000
	FallbackHalfWidth = 200
	UnlimitedTimer    = 999_999
	// TrainingRefillTicks is how long a training fighter must go without a
	// hit to get its life back: 1 second.
	TrainingRefillTicks = TickRateHz
)

// Fighter is a loaded character plus the file names the renderer needs.
type Fighter struct {
	Char *character.Character
	Cmd  cmd.CommandFile
	// SffPath is the name of its sprite file in the content file system.
	SffPath string
	// LifebarName is the name the fight's lifebar shows: the .def's lifebarname,
	// else displayname, else name.
	LifebarName string
	// Program is the character's state table, loaded like Ikemen GO does.
	Program engine.FighterProgram
	// Missing lists the state files (st, stN, cmd, stcommon entries) found in
	// the character folder or the search folders: loading went on without them.
	Missing []string
	// Acts are the character's .act palettes by palette number minus one
	// (pal1 to pal12 of the .def); nil for a palette not read.
	Acts [PaletteMax]*sff.Palette
	// PaletteNo is the selected palette number, 1 when unset (0): the match
	// start gives each fighter one (Flow.start). See ResolveSprite.
	PaletteNo int
	// SheetV1 tells that the sprite file is an SFF v1, which a match starts by
	// remapping the first palette to the selected one (StartRemaps).
	SheetV1 bool
	// PalDefaults are the .def's [Info] pal.defaults, as written.
	PalDefaults []int
	// PalKeymap is the .def's [Palette Keymap]: the palette each select button
	// gives, by button number minus one (a, b, c, x, y, z, then start with
	// them); 0 where the .def writes none, the button's own number (see
	// buttonPalettes).
	PalKeymap [PaletteMax]int
	// Model is the character's 3D model (.def "model"), nil for a sprite
	// character and when the model could not be loaded, which ModelErr tells.
	Model    *model3d.Model
	ModelErr error

	pose   *model3d.Pose                // scratch of Model's sampler, sized at load
	sounds map[soundKey]character.Sound // the sounds FindSound was asked for, decoded
	warmed int                          // how many of the character's sounds WarmSounds went over
}

// LoadFighter is the loader of every fighter of a match that is neither Tag
// nor Turns (LoadTagFighter and LoadTurnsFighter do not combine with the
// action files): its program also holds Ikemen GO's functions.zss, action.zss,
// score.zss, dizzy.zss, guardbreak.zss and tag.zss of the common/ folder (tag.zss: v1.0.0 loads its Statedef -4 for every
// character, and it decides when a fighter turns in any mode), so the engine reports the
// lifebar's action messages ("First attack", "Counter hit"...) as LifebarAction events, which
// Match turns into Messages, gives the points of the hits, the combos and the wins
// (Match.Scores), and plays a dizziness and a broken guard. It loads a character from its .def, a name in fsys, including its parsed .cmd
// (a missing or broken .cmd falls back to an empty command file so the match
// still starts, as on web) and its state table: every .cns/.zss state file
// named by the .def, searched in the character folder then in searchDirs
// (folders of fsys, the game's common/ folder). Files found nowhere are listed in Missing and
// logged on stderr, they do not fail the load.
func LoadFighter(fsys fs.FS, defName string, searchDirs ...string) (*Fighter, error) {
	return loadFighterWith(loadActionProgram, fsys, defName, searchDirs...)
}

// actionFiles are the files of the action loader that a content may lack: the
// fighter then shows no message and gives no points but those of its own states, which is no fault of the character.
var actionFiles = []string{"functions.zss", "action.zss", "dizzy.zss", "guardbreak.zss", "score.zss", "tag.zss", "common.cmd", "common.const"}

// loadActionProgram is the engine's action loader, its missing files without
// the optional ones (actionFiles).
func loadActionProgram(fsys fs.FS, c *character.Character, defName string, searchDirs ...string) (engine.FighterProgram, []string, error) {
	program, missing, err := engine.LoadActionFighterProgramFS(fsys, c, defName, searchDirs...)
	return program, slices.DeleteFunc(missing, func(name string) bool { return slices.Contains(actionFiles, name) }), err
}

// LoadTagFighter is LoadFighter for a member of a Tag team: its program also
// holds the engine's Tag common data (tag.zss, dizzy.zss, guardbreak.zss, common.cmd, common.const).
func LoadTagFighter(fsys fs.FS, defName string, searchDirs ...string) (*Fighter, error) {
	return loadFighterWith(engine.LoadTagFighterProgramFS, fsys, defName, searchDirs...)
}

// LoadTurnsFighter is LoadFighter for a fighter of a match with a Turns side:
// its program also holds the engine's Turns common data (system.zss, tag.zss, dizzy.zss,
// guardbreak.zss, common.const).
func LoadTurnsFighter(fsys fs.FS, defName string, searchDirs ...string) (*Fighter, error) {
	return loadFighterWith(engine.LoadTurnsFighterProgramFS, fsys, defName, searchDirs...)
}

// programLoader is one of the engine's fighter program loaders.
type programLoader func(fsys fs.FS, c *character.Character, defName string, searchDirs ...string) (engine.FighterProgram, []string, error)

func loadFighterWith(load programLoader, fsys fs.FS, defName string, searchDirs ...string) (*Fighter, error) {
	c, err := character.LoadFSLazySounds(fsys, defName)
	if err != nil {
		return nil, err
	}
	program, missing, err := load(fsys, c, defName, searchDirs...)
	if err != nil {
		return nil, fmt.Errorf("loading the states of %q: %w", defName, err)
	}
	if len(missing) > 0 {
		log.Printf("%s: state files not found: %s", defName, strings.Join(missing, ", "))
	}
	dir := path.Dir(defName)
	commands := cmd.CommandFile{Remap: map[string]string{}}
	if c.CommandFile != "" {
		if raw, err := fs.ReadFile(fsys, joinResolved(fsys, []string{dir}, c.CommandFile)); err == nil {
			if parsed, err := character.ParseCmd(raw); err == nil {
				commands = parsed
			}
		}
	}
	f := &Fighter{Char: c, Cmd: commands, SffPath: joinResolved(fsys, []string{dir}, c.SpriteFile), Program: program, Missing: missing}
	f.Acts = readActPalettes(fsys, dir, c.Palettes)
	f.SheetV1 = spriteFileIsV1(fsys, f.SffPath)
	f.Program.Sheet = &sheetReads{fighter: f, fsys: fsys}
	f.LifebarName = lifebarName(c)
	f.PalDefaults = c.PalDefaults
	f.PalKeymap = buttonPalettes(c.PalKeymap)
	if c.Model != "" {
		f.loadModel(fsys, dir, c.Model)
		if f.ModelErr != nil {
			log.Printf("%s: model not loaded: %v", defName, f.ModelErr)
		}
	}
	return f, nil
}

// loadModel reads the model the .def names, a path relative to the .def
// folder. A model that cannot be read leaves Model nil and ModelErr set: the
// match goes on with a placeholder body.
func (f *Fighter) loadModel(fsys fs.FS, dir, name string) {
	resolved := joinResolved(fsys, []string{dir}, name)
	if resolved == "" {
		f.ModelErr = fmt.Errorf("model %q is not a path under the character folder", name)
		return
	}
	raw, err := fs.ReadFile(fsys, resolved)
	if err != nil {
		f.ModelErr = fmt.Errorf("reading model: %w", err)
		return
	}
	model, err := model3d.Parse(raw)
	if err != nil {
		f.ModelErr = fmt.Errorf("parsing model %q: %w", resolved, err)
		return
	}
	f.Model, f.pose = model, model.NewPose()
}

// LoadStage parses a stage .def, a name in fsys.
func LoadStage(fsys fs.FS, defName string) (*stage.Stage, error) {
	src, err := fs.ReadFile(fsys, defName)
	if err != nil {
		return nil, fmt.Errorf("opening stage: %w", err)
	}
	s, err := stage.Parse(bytes.NewReader(src))
	if err != nil {
		return nil, fmt.Errorf("parsing stage %q: %w", defName, err)
	}
	return &s, nil
}

// Setup is the match setup screen's result. TimeLimitSeconds 0 means no limit.
type Setup struct {
	Rounds           int
	TimeLimitSeconds int
	// Start overrides each side's life and power at the start of the match.
	Start [2]StartValues
	// MateLife overrides the life of the members after a side's first, by
	// slot, at the start of the match; 0 starts the member at full life.
	MateLife [match.MaxPlayers]int
	// Training refills a fighter's life after a second without a hit and ends
	// no round (mode rule training).
	Training bool
	// Ikemen100Bugs plays the five bugs of Ikemen GO v1.0.0 that the engine corrects (its docs/departures.md):
	// for the matches recorded on v1.0.0 only, no menu gives it.
	Ikemen100Bugs bool `json:",omitempty"`
	// MaxPowerMode starts round 1 with full power and keeps it full (-maxpowermode).
	MaxPowerMode bool
	// AILevel is each CPU side's level, 1 to 8 (Ikemen GO's sys.aiLevel),
	// given to its state machine for the AILevel trigger; 0 for a human side.
	// A side with a level is driven by the CPU opponent.
	AILevel [2]float64
	// MateAILevel is the level the members of a team after its first play at
	// (a side's first member is the one its player or AILevel drives); 0 in a
	// one-on-one match.
	MateAILevel float64
	// Persons are the slots of members after a side's first that a person
	// plays: no CPU, AI level 0 (a co-op side's members whose player has a
	// controller).
	Persons [match.MaxPlayers]bool
	// FramesPerCount is the lifebar's [Time] framespercount, the ticks a count
	// of the round timer lasts; 0 is 60.
	FramesPerCount int
	// Timings are the round's announcement times, the lifebar's [Round]
	// values; zero ones are Ikemen GO's defaults.
	Timings round.Timings
	// Slow is the KO slow motion, the lifebar's slow.time, slow.fadetime
	// and slow.speed; zero ones are Ikemen GO's defaults.
	Slow SlowMotion
	// Seed is the match's random seed, Ikemen GO's sys.randseed; the flow
	// gives each match its own (Flow.SeedRandom), a replay holds it.
	Seed int32
	// Effects are the common effects the fighters show; nil: none is known, every F
	// animation is taken to exist. They are the content's, not a choice: a replay
	// does not hold them.
	Effects *CommonEffects `json:"-"`
	// HomeSide is the side at home, 0 for player 1's and 1 for player 2's
	// (mode.Rules.HomeSide): the fighters read it with IsHomeTeam.
	HomeSide int
	// NoDraws has both sides win the first drawn round (mode.Rules.NoDraws); else the match allows
	// round.DefaultMaxDraws.
	NoDraws bool `json:",omitzero"`
	// Run is what the fights before this one leave it.
	Run RunSoFar `json:",omitzero"`
}

// RunSoFar is what a match takes from those played before it in its mode: what its lifebar goes on from, and what
// its fighters read. A replay holds it.
type RunSoFar struct {
	// Matches is how many fights of the run are won, Ticks how long the run has been fought.
	Matches, Ticks int
	// Score is the points each side has (setFightScreenScore, v1.0.0, start.lua, f_prefightHUD).
	Score [2]float32
	// ConsecutiveWins are the fights each side has won in a row without losing a round.
	ConsecutiveWins [2]int
	// WinCounts are the matches each side has won since the mode was entered, for the lifebar's [WinCount].
	WinCounts [2]int
}

// SlowMotion is the slow motion after a KO (fs.go:3303-3305): Time ticks at
// Speed, back to full speed over the last FadeTime.
type SlowMotion struct {
	Time, FadeTime int
	Speed          float64
}

// slowMotion is the setup's slow motion, Ikemen GO's defaults (60, 45,
// 0.25) for the unset values.
func (s Setup) slowMotion() SlowMotion {
	m := s.Slow
	if m.Time <= 0 {
		m.Time = 60
	}
	if m.FadeTime <= 0 {
		m.FadeTime = m.Time * 3 / 4
	}
	if m.Speed <= 0 || m.Speed > 1 {
		m.Speed = 0.25
	}
	return m
}

// defaultFadeOut is the length of a fight.def's fade out that writes none
// (newFade, rect.go:20).
const defaultFadeOut = 30

// roundTimings are the setup's timings. No timings at all (no lifebar) are
// round.DefaultTimings (the nightly's fight.def values) with its fade out;
// otherwise the five times a lifebar leaves unset take them, and CallTime and
// FadeOut stay as given: callfight.time 0 holds nothing, fadeout.time 0 is no
// fade.
func (s Setup) roundTimings() round.Timings {
	t := s.Timings
	def := round.DefaultTimings
	slow := s.slowMotion()
	t.Slow = round.Slow{Time: slow.Time, FadeTime: slow.FadeTime, Speed: slow.Speed}
	def.Slow = t.Slow
	if t == (round.Timings{Slow: t.Slow}) {
		def.FadeOut = defaultFadeOut
		return def
	}
	for _, f := range []struct{ v, d *int }{
		{&t.StartWaitTime, &def.StartWaitTime}, {&t.CtrlTime, &def.CtrlTime},
		{&t.OverWaitTime, &def.OverWaitTime}, {&t.OverWinTime, &def.OverWinTime}, {&t.OverTime, &def.OverTime},
	} {
		if *f.v <= 0 {
			*f.v = *f.d
		}
	}
	return t
}

// StartValues overrides a fighter's life and power when the match starts
// (quick versus -p<n>.life, -p<n>.power); 0 keeps the default.
type StartValues struct {
	Life, Power int
}

// Validate rejects a setup the engine cannot play (rounds must be odd, >0).
func (s Setup) Validate() error {
	if s.Rounds < 1 || s.Rounds%2 == 0 {
		return fmt.Errorf("rounds must be a positive odd number, got %d", s.Rounds)
	}
	if s.TimeLimitSeconds < 0 {
		return fmt.Errorf("time limit must not be negative, got %d", s.TimeLimitSeconds)
	}
	return nil
}

// RoundTimerTicks converts the setup's time limit to simulation ticks: the limit
// is in counts of the timer, each FramesPerCount ticks long.
func (s Setup) RoundTimerTicks() int {
	if s.TimeLimitSeconds == 0 {
		return UnlimitedTimer
	}
	return s.TimeLimitSeconds * s.TicksPerCount()
}

// TicksPerCount is how many ticks a count of the round timer lasts: the
// lifebar's [Time] framespercount, 60 when it gives none.
func (s Setup) TicksPerCount() int {
	if s.FramesPerCount <= 0 {
		return TickRateHz
	}
	return s.FramesPerCount
}

// ResolveBounds returns the stage's own boundaries when valid, else a
// symmetric fallback derived from its coordinate width.
func ResolveBounds(s *stage.Stage) stage.StageBoundaries {
	own := s.StageBoundaries
	if own.Left < own.Right {
		return own
	}
	half := FallbackHalfWidth
	if s.BGdef.LocalCoordWidth > 0 {
		half = s.BGdef.LocalCoordWidth / 2
	}
	own.Left, own.Right = -half, half
	return own
}

// Match is one in-progress best-of-N match.
type Match struct {
	Setup Setup
	// stage is the match's stage: where its fighters start a round.
	stage *stage.Stage
	// stageInfo is what the characters read of it.
	stageInfo *evaluator.StageInfo
	// background is the stage's, which the characters may change.
	background *stage.BGPlay
	// startZ is where the round's fighters started in depth, camTopScale the topscale the camera last read, and
	// groundSet that a character has set the ground: a change of the first two shows later than others.
	startZ      stage.PlayerStartZ
	camTopScale float64
	groundSet   bool
	// byTension is whether the camera follows height by the stage's tensions: a file says so by writing tensionlow.
	byTension bool
	// depths is the depth of the stage each slot fights at.
	depths [match.MaxPlayers]StageDepth
	// casterBuf and sprites are Casts' scratch: the bodies of a slot and each
	// character's sprite index, kept so a frame allocates nothing.
	casterBuf []caster
	// runBuf and explodBuf are DrawOrder's scratch.
	runBuf    []runChar
	explodBuf []drawnExplod
	ghostBuf  [match.MaxPlayers][]GhostDraw
	sprites   map[*Fighter]*air.SpriteResolver
	Bounds    stage.StageBoundaries
	// limits are the ends of Bounds with their decimals, in fighter units.
	limits [2]float64
	State  match.MatchState
	// StartCount is the count of the rounds as the match starts, with its settings: those it is played to and the
	// draws it allows. Progress is the count now.
	StartCount round.Progress
	// Anim is each fighter's current animation, indexed by slot (see Present).
	Anim [match.MaxPlayers]Anim
	// LastRound is the outcome of the round that just ended (OutcomeNone while fighting).
	LastRound round.RoundResult
	// Wins are the rounds each side won, in order, for the win icons.
	Wins [2][]view.Win
	// ClutchThreshold is the lifebar's clutch.threshold: a round won with no
	// member over that percentage of its life is a clutch win.
	ClutchThreshold int
	// LifeMax is each fighter's life, its character's [Data] life (Ikemen GO
	// lifeMax): the life a round starts with. The bars' full length is LifeMaxOf.
	LifeMax [2]int
	// Sparks are the hit sparks being shown.
	Sparks Sparks
	// Zoom is the effect of the Zoom controller on the picture.
	Zoom Zoom
	// Around is what the characters read of the screens around the fight.
	Around Around
	// Shake is the screen shake (EnvShake, FallEnvShake, a HitDef's envshake).
	Shake Shake
	// AfterImages are each fighter's afterimage trail.
	AfterImages [match.MaxPlayers]AfterImage
	// Env is the EnvColor screen fill; BGPalFX is the effect on the stage, AllPalFX
	// the one on everything the match draws, over the effect each thing has.
	Env               EnvColor
	BGPalFX, AllPalFX evaluator.PalFX
	// Over/Winner report that the match is decided.
	Over   bool
	Winner match.Side

	// runner plays the round as Ikemen GO does (intros, fight, KO, poses),
	// nil in training, which fights from the first tick; roundOver is set
	// when the runner ends the round.
	runner *engine.RoundRunner
	// team plays a match with a team on a side, nil in a one-on-one match;
	// State then mirrors it (its round, its timer and the first member of
	// each side) and teams, members and winsNeeded describe it.
	team       *engine.TeamRunner
	teams      [2]Team
	members    [2][]*Fighter // each side's fighters, leader first
	winsNeeded [2]int        // the round wins that win the match, by side
	// knockedOut are the slots seen out of life this round, roundWin how each
	// side wins it if it does.
	knockedOut [match.MaxPlayers]bool
	roundWin   [2]view.Win
	// heldFrames are the frames of the last tick still to draw: the KO slow
	// motion takes several frames for a tick (RoundRunner.Frames).
	heldFrames int
	roundOver  bool
	// winNoted says that the round's win is in Wins, which held winsBefore
	// ones before it.
	winNoted bool
	// timings are the setup's round timings, the unset ones filled in.
	timings    round.Timings
	winsBefore [2]int
	// fightTicks is the fight time of the match's rounds so far.
	fightTicks int
	// roundFightTicks is the fight time of the current round alone.
	roundFightTicks int

	starting [match.MaxPlayers]match.FighterState
	// cam is the match's own camera, in stage units: Ikemen GO's camera is
	// part of the simulation and sets the screen edges the fighters stay
	// between (system.go:2871-2881). camState is where it stands.
	cam      StageCamera
	camState CameraState
	// camFrames are where the camera stands on the frames of the last tick still to draw: in the
	// KO slow motion the engine moves it once for each frame of a tick, as it plays the tick.
	camFrames []CameraState
	camSnap   bool
	programs  [2]engine.FighterProgram
	missing   [match.MaxPlayers][]string // state files each character could not find
	runtimes  [2]engine.FighterRuntime
	tick      int
	// stageTicks is the round's ticks the stage was not frozen in (see StageTicks).
	stageTicks int
	// trainingTicks is the training's ticks since the places were last put back, the paused ones left out.
	trainingTicks int
	// inSuperPause is that a SuperPause held the tick shown (see Brightness).
	inSuperPause bool
	// Training life tracking, per side: the life seen last tick, and the
	// ticks it has stayed the same.
	lastHealth, quiet [2]int
	cues              []Cue // PlaySnd events not yet drained
	// voices are the fighters' sounds that may still play, voiceGains how loud each is, lastVoice the ID of the last.
	voices       []voice
	voiceGains   []VoiceGain
	lastVoice    int64
	messages     [2][]view.Message // the lifebar's action messages of the round, by side
	effects      CommonEffects     // the common fightfx and the GO effects
	fighterAnims [match.MaxPlayers][]air.Animation
	dialogue     *Dialogue
}

// newMatch is a match of setup on st, its camera and screen edges taken, no
// fighter placed yet.
func newMatch(st *stage.Stage, setup Setup) (*Match, error) {
	if st == nil {
		return nil, fmt.Errorf("a match needs two fighters and a stage")
	}
	if err := setup.Validate(); err != nil {
		return nil, err
	}
	progress, err := round.NewProgress(setup.Rounds)
	if err != nil {
		return nil, err
	}
	if setup.NoDraws {
		progress.MaxDraws = 0
	}
	// The fighters move in a 320-wide space whatever the stage's localcoord
	// (Ikemen GO scales a stage's values by its localscl): the camera, the
	// screen edges and the stage bounds are taken into it.
	k := FighterScale(st)
	// The characters may change the stage: the match has its own.
	own := settledStage(*st)
	st = &own
	m := &Match{Setup: setup, timings: setup.roundTimings(), stage: st, Bounds: scaleBounds(ResolveBounds(st), k), StartCount: progress, ClutchThreshold: defaultClutchThreshold}
	m.startZ, m.camTopScale = st.PlayerStartZ, st.Scaling.TopScale
	bounds := ResolveBounds(st)
	m.limits = [2]float64{float64(bounds.Left) * k, float64(bounds.Right) * k}
	m.byTension = st.BGdef.TensionLow != nil
	m.stageInfo = stageInfoOf(st)
	m.background = stage.NewBGPlay(*st)
	st.Elements = m.background.Elements()
	m.winsNeeded = [2]int{progress.RoundsToWin(), progress.RoundsToWin()}
	m.State.RandSeed = setup.Seed
	if setup.Effects != nil {
		m.effects = *setup.Effects
	}
	m.cam = m.stageCamera()
	m.depths = StageDepths(st, m.startZ, m.cam.field)
	m.camState = m.cam.Start(CameraState{})
	return m, nil
}

// lifeOf is the life of a fighter's character, its [Data] life.
func lifeOf(f *Fighter) int {
	life := f.Program.Constants.Lookup("data.life").Int()
	if life <= 0 {
		return DefaultHealth
	}
	return life
}

// NewMatch assembles round 1 of a match.
func NewMatch(p1, p2 *Fighter, st *stage.Stage, setup Setup) (*Match, error) {
	if p1 == nil || p2 == nil || st == nil {
		return nil, fmt.Errorf("a match needs two fighters and a stage")
	}
	m, err := newMatch(st, setup)
	if err != nil {
		return nil, err
	}
	start := StartingFighters(st)
	m.starting[match.SideP1], m.starting[match.SideP2] = start[match.SideP1], start[match.SideP2]
	for i, f := range []*Fighter{p1, p2} {
		m.starting[i] = startedBy(m.starting[i], f.Program)
		m.members[i] = []*Fighter{f}
		m.programs[i] = setup.Effects.playedWith(f.Program)
		m.missing[i] = f.Missing
		m.fighterAnims[i] = animationsOf(f)
		m.LifeMax[i] = lifeOf(f)
		m.starting[i].Health = m.LifeMax[i]
	}
	if err := m.reset(1); err != nil {
		return nil, err
	}
	m.startPalRemaps()
	m.applyStart()
	m.trackLife()
	return m, nil
}

// animationsOf is the animations of a fighter's character, none without one.
func animationsOf(f *Fighter) []air.Animation {
	if f.Char == nil {
		return nil
	}
	return f.Char.Animations
}

// ResetPositions puts both fighters back at their round-start positions, life
// and state, in the round being played; the score is kept.
func (m *Match) ResetPositions() error {
	if m.team != nil {
		return fmt.Errorf("a team match has no positions to reset")
	}
	m.forgetRoundWin()
	remaps := [2]evaluator.PalRemaps{m.FighterRemaps(0), m.FighterRemaps(1)}
	err := m.reset(m.State.Round)
	if err != nil {
		return err
	}
	// The engine keeps the remaps from a round to the next only: this one starts again.
	for i := range m.runtimes {
		m.runtimes[i].Context.PalRemaps = remaps[i]
	}
	m.applyStart()
	m.trackLife()
	return nil
}

// trackLife takes the fighters' life now as the life to watch for a hit, for training.
func (m *Match) trackLife() {
	for i := range m.State.Fighters {
		m.lastHealth[i] = m.State.Fighters[i].Health
		m.quiet[i] = 0
	}
}

// refillLife is a training tick's life rule: a fighter at zero life, or short
// of life and not hit for TrainingRefillTicks (its life unchanged), gets its
// full life back, in the state and in the state machine's context. Full is the life max the fighter has now, as
// lifeSet{value: lifeMax} of v1.0.0's data/training.zss:31 gives, not the one the round started with.
func (m *Match) refillLife() {
	for i := range m.State.Fighters {
		health := m.State.Fighters[i].Health
		full := m.LifeMaxOf(i)
		if health != m.lastHealth[i] {
			m.lastHealth[i], m.quiet[i] = health, 0
		} else {
			m.quiet[i]++
		}
		if health > 0 && (health >= full || m.quiet[i] < TrainingRefillTicks) {
			continue
		}
		m.State.Fighters[i].Health = full
		m.runtimes[i].Context.Health = full
		m.lastHealth[i], m.quiet[i] = full, 0
	}
}

// reset starts round roundNo, the random generator going on from where the
// match's last tick left it (Ikemen GO does not reseed between rounds).
func (m *Match) reset(roundNo int) error {
	m.roundFightTicks = 0
	m.messages = [2][]view.Message{}
	seed := m.State.RandSeed
	previous := m.runner
	m.runner = nil
	var err error
	switch {
	case m.team != nil:
		err = m.resetTeam()
	case m.Setup.Training:
		err = m.resetTraining(roundNo, seed)
	default:
		err = m.resetRound(roundNo, seed, previous)
	}
	if err != nil {
		return err
	}
	m.startRound()
	return nil
}

// startPalRemaps gives every fighter the remaps a match starts with; the engine
// keeps them, and those made since, from round to round.
func (m *Match) startPalRemaps() {
	for slot := range match.MaxPlayers {
		m.startPalRemapsOf(slot)
	}
}

func (m *Match) startPalRemapsOf(slot int) {
	fighter := m.Fighter(slot)
	if m.Present(slot) && fighter != nil {
		m.runtime(slot).Context.PalRemaps = m.startRemapsOf(fighter)
	}
}

// startRemapsOf is the remaps a fighter starts with: its StartRemaps, and in training, for an SFF v2 sheet, the
// RemapPal to PalNo of the common state 5900.
// shortcut: v1.0.0 sends every fighter through 5900 in every mode (system.go:2536-2554), ours does not in
// training, so a 5900 of the character's own is not run there; upgrade when training runs it.
func (m *Match) startRemapsOf(fighter *Fighter) evaluator.PalRemaps {
	remaps := fighter.StartRemaps()
	if m.Setup.Training && !fighter.SheetV1 {
		remaps = remaps.AfterRemapPal([2]int{1, 1}, [2]int{1, fighter.PalNo()})
	}
	return remaps
}

// startRound clears what the last round left on show and puts the camera at
// the start.
func (m *Match) startRound() {
	m.silence()
	m.roundOver, m.winNoted = false, false
	m.heldFrames = 0
	m.tick, m.trainingTicks = 0, 0
	if m.stageResets() {
		m.stageTicks = 0
		m.background.StartRound()
	}
	m.inSuperPause = false
	// Ikemen GO's Camera.Init puts the camera at its start; the first follow
	// snaps it (system.go:2543, camera.go:200-216).
	m.startZ, m.camTopScale = m.stage.PlayerStartZ, m.stage.Scaling.TopScale
	m.cam = m.stageCamera()
	m.depths = StageDepths(m.stage, m.startZ, m.cam.field)
	m.camState, m.camFrames = m.cam.Start(m.camState), nil
	m.camSnap = true
	m.Sparks.Live = m.Sparks.Live[:0]
	m.endScreenEffects()
	m.AfterImages = [match.MaxPlayers]AfterImage{}
	m.LastRound = round.RoundResult{}
	m.knockedOut, m.roundWin = [match.MaxPlayers]bool{}, [2]view.Win{}
	m.syncAnim()
}

// introsSkipped reports the tick a button skipped the intros in.
func (m *Match) introsSkipped() bool {
	if m.team != nil {
		return m.team.Last.IntrosSkipped
	}
	return m.runner != nil && m.runner.Last.IntrosSkipped
}

// endScreenEffects ends what the controllers do to the whole screen, as a round starts and as the intros are skipped
// (resetGblEffect, v1.0.0, system.go:2256-2264, 2722).
func (m *Match) endScreenEffects() {
	m.Shake, m.Zoom = Shake{}, Zoom{}
	m.Env, m.BGPalFX, m.AllPalFX = EnvColor{}, evaluator.PalFX{}, evaluator.PalFX{}
}

// resetTraining puts the fighters at their starts with control: a training
// session fights at once, with no round flow.
func (m *Match) resetTraining(roundNo int, seed int32) error {
	state, err := round.ResetRound(roundNo, m.Setup.RoundTimerTicks(), m.starting[match.SideP1], m.starting[match.SideP2])
	if err != nil {
		return err
	}
	state.RandSeed = seed
	for i := range m.runtimes {
		rt, err := m.programs[i].NewRuntime(m.starting[i])
		if err != nil {
			return fmt.Errorf("side %d: %w%s", i, err, m.missingNote(i))
		}
		rt.Context.AILevel = m.Setup.AILevel[i]
		rt.Context.PalNo = m.members[i][0].PalNo()
		rt.Context.PalRemaps = m.startRemapsOf(m.members[i][0])
		m.runtimes[i] = rt
		state.Fighters[i].StateNo = rt.Context.StateNo
	}
	m.State = *state
	return nil
}

// resetRound has the engine's round runner start the round: the fighters in
// state 5900 without control, as in Ikemen GO, the clock at its first intro.
// A round that follows the last one of the same runner is the runner's
// NextRound, so that each fighter keeps the power it ended the round with
// (Ikemen GO resets it in round 1 only, system.go:4425-4435); any other starts
// a runner.
func (m *Match) resetRound(roundNo int, seed int32, previous *engine.RoundRunner) error {
	runner := previous
	if runner != nil && runner.State.Round+1 == roundNo {
		// What the match wrote since the last step (the seed, the power) is the runner's.
		runner.State, runner.Runtimes = m.State, m.runtimes
		if err := runner.NextRound(); err != nil {
			return m.roundError(err)
		}
	} else {
		var err error
		runner, err = engine.NewRoundRunner(m.programs, [2]match.FighterState{m.starting[0], m.starting[1]}, m.Setup.RoundTimerTicks(), m.Setup.roundTimings(), seed)
		if err != nil {
			return m.roundError(err)
		}
		// shortcut: NewRoundRunner has no round parameter, it starts round 1; upgrade when the engine takes one.
		runner.State.Round = roundNo
		runner.Before = m.StartCount
		if previous != nil {
			// The round starts again: the rounds before it stay counted.
			runner.Before, runner.Fight.Before = previous.Before, previous.Fight.Before
		}
	}
	runner.EndsMatch = m.matchEndsWith
	for i := range runner.Runtimes {
		runner.Runtimes[i].Context.AILevel = m.Setup.AILevel[i]
		runner.Runtimes[i].Context.PalNo = m.members[i][0].PalNo()
	}
	m.runner = runner
	m.State, m.runtimes = runner.State, runner.Runtimes
	return nil
}

// roundError names the side whose files a failed round start lacked.
func (m *Match) roundError(err error) error {
	var sideErr *engine.SideError
	if errors.As(err, &sideErr) {
		return fmt.Errorf("%w%s", err, m.missingNote(int(sideErr.Side)))
	}
	return err
}

// applyStart sets the life and power the setup overrides, in round 1 only,
// as Ikemen GO does (system.go:4417-4430, commit 54d4148a).
func (m *Match) applyStart() {
	for i, start := range m.Setup.Start {
		if start.Life > 0 {
			life := min(start.Life, m.StartingLifeMaxOf(i)) // Clamp(ocd.life, 0, lifeMax), system.go:4419
			m.fighterState(i).Health = life
			m.runtime(i).Context.Health = life
		}
		if start.Power > 0 {
			m.setStartPower(i, start.Power)
		}
	}
	m.State.ScoreBefore = m.Setup.Run.Score
	if m.team != nil {
		m.team.Match.State.ScoreBefore, m.team.ConsecutiveWins = m.Setup.Run.Score, m.Setup.Run.ConsecutiveWins
	}
	if m.runner != nil {
		m.runner.ConsecutiveWins = m.Setup.Run.ConsecutiveWins
	}
	if m.Setup.MaxPowerMode {
		m.fillPower()
	}
	for slot := 2; slot < match.MaxPlayers; slot++ {
		if m.Setup.MateLife[slot] > 0 && m.Present(slot) {
			life := min(m.Setup.MateLife[slot], m.StartingLifeMaxOf(slot))
			m.fighterState(slot).Health = life
			m.runtime(slot).Context.Health = life
		}
	}
}

// setStartPower gives the fighter of slot its power at the start of the match,
// within its cap (v1.0.0, system.go:4332-4337); in a team, whose members share
// it, that of its first member is the team's.
func (m *Match) setStartPower(slot, power int) {
	ctx := &m.runtime(slot).Context
	ctx.Power = ctx.ClampPower(power)
	m.fighterState(slot).Power = ctx.Power
	if m.team != nil && MemberOfSlot(slot) == 0 {
		m.team.Match.State.TeamPower[SideOfSlot(slot)] = ctx.Power
	}
}

// fillPower is the max power mode: every fighter starts at its cap, and its power
// goes there whenever it changes (setPower, v1.0.0, char.go:8796-8807). The engine
// keeps the mode from round to round, for the members that come in too.
func (m *Match) fillPower() {
	for slot := range match.MaxPlayers {
		if m.Present(slot) {
			ctx := &m.runtime(slot).Context
			ctx.MaxPowerMode = true
			m.setStartPower(slot, ctx.PowerMax())
		}
	}
}

// missingNote names the state files side i's character could not find, to
// complete a "state not found" error with its likely cause.
func (m *Match) missingNote(i int) string {
	if len(m.missing[i]) == 0 {
		return ""
	}
	return " (state files not found: " + strings.Join(m.missing[i], ", ") + ")"
}

func (m *Match) syncAnim() {
	for slot := range match.MaxPlayers {
		if !m.Present(slot) {
			continue
		}
		ctx := &m.runtime(slot).Context
		source := ctx.AnimSource
		m.Anim[slot] = Anim{No: ctx.Anim, Time: ctx.AnimElapsed, Owner: source.AnimSlot(slot), SpriteOwner: source.SpriteSlot(slot), Sprites: ctx.SpriteRemaps}
	}
}

// Step advances a one-on-one match by one tick, the fighters' inputs by
// side; a team match's other members get no input, see StepSlots.
func (m *Match) Step(in [2]input.TickInput) error {
	return m.StepSlots([match.MaxPlayers]input.TickInput{in[0], in[1]})
}

// StepSlots advances the simulation by one tick with each slot's input. After
// a round-ending tick, LastRound is set and the caller decides when to call
// NextRound.
func (m *Match) StepSlots(in [match.MaxPlayers]input.TickInput) error {
	if m.Over {
		return fmt.Errorf("match is already over")
	}
	m.tick++
	if m.tick == 1 {
		m.drawForMusic()
	}
	if left := len(m.camFrames); left > 0 {
		m.camState = m.camFrames[left-1]
	}
	m.camFrames = m.camFrames[:0]
	stageFrozen := m.timePaused()
	held := m.heldByPause()
	inHitPause := m.inHitPause()
	m.inSuperPause = m.State.SuperTime > 0
	cfg := engine.TickConfig{Bounds: &m.Bounds, Limits: &m.limits, Screen: m.Screen(), Camera: m.EngineCamera(), FollowCamera: m.followTargets, ViewLimits: m.cam.viewLimits, Tick: m.tick, ComboWindow: engine.DefaultComboWindow, HomeSide: m.Setup.HomeSide, MatchNo: m.Setup.Run.Matches + 1, Asserted: m.assertedFlags(), Ikemen100Bugs: m.Setup.Ikemen100Bugs}
	cfg.MatchInfo = evaluator.MatchInfo{StageEdges: m.cam.stageEdges, StageTime: m.stageTicks, TimeTotal: m.Setup.Run.Ticks, Stage: m.stageInfo, Background: background{m.background}, ChangeStage: m.changeStage,
		Zoom: m.Zoom.state(), Shake: m.Shake.state(), Host: hostReads{m}}
	if !stageFrozen {
		// The stage moves before the characters (v1.0.0, system.go): they read and change the tick it shows.
		m.background.Step()
	}
	for side := range cfg.MatchInfo.DecisiveRound {
		cfg.MatchInfo.DecisiveRound[side] = m.before().Wins[side] >= m.WinsNeeded(side)-1
	}
	if m.Setup.Training {
		// No round runner counts the fight there: every tick is of the fight, but in a pause.
		if !stageFrozen {
			m.trainingTicks++
		}
		cfg.MatchInfo.TimePlayed = m.trainingTicks
		cfg.MatchInfo.TimeTotal += m.trainingTicks
	}
	sounds, err := m.advance(&in, cfg)
	if err != nil {
		return err
	}
	m.nextCameraFrame()
	if !stageFrozen {
		m.stageTicks++
	}
	m.warmSounds()
	m.stepDialogue()
	m.syncAnim()
	m.queueStops()
	m.queueCues(sounds)
	m.stepVoices()
	m.Sparks.Step(m.effects.Anims, m.fighterAnims)
	m.Env.Step()
	m.BGPalFX.Age++
	m.AllPalFX.Age++
	var sources [match.MaxPlayers]SparkSource
	var events [match.MaxPlayers][]evaluator.ControllerEvent
	for slot := range match.MaxPlayers {
		if !m.Present(slot) {
			continue
		}
		ctx := &m.runtime(slot).Context
		sources[slot] = sparkSourceOf(ctx)
		events[slot] = ctx.Events
		m.startEvents(slot, events[slot])
	}
	m.Shake.Step()
	m.Zoom.Step()
	m.startHitShakes(events)
	if m.introsSkipped() {
		m.endScreenEffects()
	}
	for slot := range m.AfterImages {
		if m.Present(slot) {
			st := m.FighterState(slot)
			ctx := m.FighterContext(slot)
			// The last tick of a hit pause is neither played nor in the pause any more as the trail is recorded: it does
			// not count (v1.0.0, char.go:12641-12642, 12935, 13004).
			leavesHitPause := inHitPause[slot] && ctx.HitPauseTime == 0
			drawn := m.DrawnAnim(slot)
			scale, angle := AngleDrawn(ctx, m.DrawnSize(ctx, drawn), st.Facing)
			m.AfterImages[slot].Record(Ghost{Anim: drawn, Position: movedBy(drawnPosition(ctx), drawingOffset(ctx)), Scale: scale, Angle: angle, OffsetFix: AnimOffsetFix(ctx), Facing: st.Facing, Priority: ctx.SprPriority - 2, Remaps: m.drawnRemaps(slot, ctx.PalRemaps, drawn.SpriteOwner, takesOwnersPalette), Undarkened: ctx.UndarkenedTime > 0}, held[slot] || leavesHitPause)
		}
	}
	m.Sparks.Add(events, sources)
	if m.Setup.Training {
		// A KO the engine reports is dropped: the life is back before anyone sees it.
		m.refillLife()
	}
	return nil
}

// startEvents starts the effects slot's controllers of this tick asked for.
func (m *Match) startEvents(slot int, events []evaluator.ControllerEvent) {
	for _, e := range events {
		switch e.Type {
		case "EnvShake":
			m.Shake.Start(e)
		case "Zoom":
			m.Zoom.Start(e)
		case "PalFX":
			// The engine keeps each fighter's own effect (Context.PalFX), a
			// helper's included: nothing to start here.
		case "AfterImage":
			// The alpha of a sub is read for the character whose file the state is in (compiler.go:6495-6500).
			m.AfterImages[slot].Start(e, m.FighterContext(slot).StatesOwnerIsIkemen())
		case "AfterImageTime":
			m.AfterImages[slot].SetTime(e)
		case "EnvColor":
			m.Env.Start(e)
		case "BGPalFX":
			m.BGPalFX = stagePalFX(e)
		case "AllPalFX":
			m.AllPalFX = stagePalFX(e)
		case "LifebarAction":
			m.addMessage(e)
		}
	}
}

// startHitShakes starts the shakes the hits of the tick asked for, once the tick's own shake is worked
// out: Ikemen GO updates the shake after the fighters act and before the hits, so a hit's moves the
// screen from the next tick on (v1.0.0, system.go:2872, 2888, char.go:11677-11690).
func (m *Match) startHitShakes(events [match.MaxPlayers][]evaluator.ControllerEvent) {
	for slot := range events {
		for _, e := range events[slot] {
			if e.Type == "HitEnvShake" {
				m.Shake.StartNextTick(e)
			}
		}
	}
}

// trainingFlags are those Ikemen GO's training asserts for everyone (data/training.zss:41-46, v1.0.0): nobody is knocked
// out, a fighter can have no life and the session goes on.
var trainingFlags = evaluator.AssertFlagSet("globalnoko", "nokofall", "nokovelocity")

// assertedFlags are the AssertSpecial flags the mode asserts for everyone at each tick.
func (m *Match) assertedFlags() evaluator.AssertFlags {
	if m.Setup.Training {
		return trainingFlags
	}
	return evaluator.AssertFlags{}
}

// advance runs one tick, through the team runner, the round runner or, in
// training, straight through the engine, and returns each slot's sounds.
func (m *Match) advance(in *[match.MaxPlayers]input.TickInput, cfg engine.TickConfig) ([match.MaxPlayers][]evaluator.SoundEvent, error) {
	var sounds [match.MaxPlayers][]evaluator.SoundEvent
	if m.team != nil {
		return m.advanceTeam(in, cfg)
	}
	pair := [2]input.TickInput{in[0], in[1]}
	if m.runner == nil {
		res, err := engine.Tick(m.State, m.programs, m.runtimes, pair, cfg)
		if err != nil {
			return sounds, err
		}
		m.State, m.runtimes = res.State, res.Fighters
		copy(sounds[:], res.Sounds[:])
		return sounds, nil
	}
	// What the match wrote to the fighters since the last tick (the starting
	// life and power, ResetPositions) goes in, the tick's changes come back.
	m.runner.State, m.runner.Runtimes = m.State, m.runtimes
	m.runner.ClutchThreshold = m.ClutchThreshold
	if err := m.runner.Step(pair, cfg); err != nil {
		return sounds, err
	}
	m.countFightTick(m.runner.Last.FightTime)
	m.heldFrames = max(m.runner.Frames-1, 0)
	m.State, m.runtimes = m.runner.State, m.runner.Runtimes
	m.noteKnockOuts()
	m.settleRound(m.runner.Decided, m.runner.Over)
	copy(sounds[:], m.runner.Last.Sounds[:])
	return sounds, nil
}

// inHitPause is, by slot, whether the fighter begins a tick in a hit pause.
func (m *Match) inHitPause() (paused [match.MaxPlayers]bool) {
	for slot := range paused {
		paused[slot] = m.Present(slot) && m.FighterContext(slot).HitPauseTime > 0
	}
	return paused
}

// timePaused reports a pause or super pause running, before a tick's step.
func (m *Match) timePaused() bool {
	return m.State.PauseTime > 0 || m.State.SuperTime > 0
}

// heldByPause is, by slot, whether a pause or a super pause leaves the fighter
// no move time in the tick to come (Char.actionPrepare, v1.0.0,
// char.go:11722-11732).
func (m *Match) heldByPause() (held [match.MaxPlayers]bool) {
	if !m.timePaused() {
		return held
	}
	for slot := range held {
		if !m.Present(slot) {
			continue
		}
		rt := m.runtime(slot)
		moveTime := rt.PauseMoveTime
		if m.State.SuperTime > 0 {
			moveTime = rt.SuperMoveTime
		}
		held[slot] = moveTime <= 0
	}
	return held
}

// countFightTick counts the tick just stepped as fight time when the engine
// says the round timer ran in it (TickResult.FightTime): the clock in the
// fight, no pause or super pause, and the tick after a KO too (Ikemen GO adds
// it, system.go:3377-3391).
func (m *Match) countFightTick(fightTime bool) {
	if fightTime {
		m.fightTicks++
		m.roundFightTicks++
	}
}

// RoundTimeLeftAndElapsed are the finished round's time left and time played
// in ticks as Ikemen GO's timeRemaining and timeElapsed give them
// (system.go:3259-3273): a timed round's clock and the time it ran, an
// unlimited round's -1 and the fight time it lasted.
func (m *Match) RoundTimeLeftAndElapsed() (left, elapsed int) {
	if m.Setup.TimeLimitSeconds == 0 {
		return -1, m.roundFightTicks
	}
	left = max(m.State.RoundTimer, 0)
	return left, m.Setup.RoundTimerTicks() - left
}

// settleRound takes the runner's round result after a tick: the KO slow
// motion, and at the end of the round the wins and the match's outcome.
func (m *Match) settleRound(decided round.RoundResult, over bool) {
	m.noteLastRound(decided)
	m.noteWinKind(decided)
	m.noteRoundWin(decided, over)
	if over {
		m.roundOver = true
		m.Over, m.Winner = m.outcomeOf(m.Progress())
	}
}

// noteLastRound keeps the decision the engine holds now, which it takes again until over.hittime has passed: the last one is
// the round's, and none once the round goes back to the fight (the outro is for a decided round, v1.0.0, fightscreen.go:3498).
func (m *Match) noteLastRound(decided round.RoundResult) { m.LastRound = decided }

// Progress counts the rounds of the match played so far, as its engine runner keeps them: the game has no count of
// its own, and a training session, which has no rounds, stays at the start.
func (m *Match) Progress() round.Progress {
	switch {
	case m.team != nil:
		return m.team.Progress()
	case m.runner != nil:
		return m.runner.Progress()
	}
	return m.StartCount
}

// before is Progress without the round being played, even once it is over.
func (m *Match) before() round.Progress {
	switch {
	case m.team != nil:
		return m.team.Before
	case m.runner != nil:
		return m.runner.Before
	}
	return m.StartCount
}

// outcomeOf reports whether progress decides the match: a side has the round
// wins it needs, round.NoWinner when both have.
func (m *Match) outcomeOf(progress round.Progress) (decided bool, winner match.Side) {
	if progress.Wins[0] >= m.winsNeeded[0] && progress.Wins[1] >= m.winsNeeded[1] {
		return true, round.NoWinner
	}
	for side, wins := range progress.Wins {
		if wins >= m.winsNeeded[side] {
			return true, match.Side(side)
		}
	}
	return false, 0
}

// matchEndsWith reports whether the round result ends the match.
func (m *Match) matchEndsWith(r round.RoundResult) bool {
	over, _ := m.outcomeOf(m.before().RecordRoundResult(r))
	return over
}

// FadeOutFrames is the frames since the round's fade out started, 0 on the
// frame it starts, -1 when it has not or the match has no round clock. The
// frames the KO slow motion holds count (Fade.step runs on each,
// fightscreen.go:3573-3576).
func (m *Match) FadeOutFrames() int {
	fade, frames := -1, 0
	switch {
	case m.team != nil:
		fade, frames = m.team.FadeFrames, m.team.Frames
	case m.runner != nil:
		fade, frames = m.runner.FadeFrames, m.runner.Frames
	}
	if fade < 0 {
		return -1
	}
	shown := max(frames-1, 0) - m.heldFrames
	return fade + shown
}

// inSlowMotion reports that the last tick took several frames: the KO slow motion.
func (m *Match) inSlowMotion() bool {
	if m.team != nil {
		return m.team.Frames > 1
	}
	return m.runner != nil && m.runner.Frames > 1
}

// Advances reports whether this frame steps the simulation: a tick of the KO
// slow motion takes several frames (RoundRunner.Frames, the engine's model of
// Ikemen GO's frame loop, system.go:2651-2693), and the frames after the first
// hold the tick.
func (m *Match) Advances() bool {
	if m.heldFrames > 0 {
		m.heldFrames--
		return false
	}
	return true
}

// HoldsTick reports whether the tick shown has frames left to draw, in the KO slow motion.
func (m *Match) HoldsTick() bool { return m.heldFrames > 0 }

// CommonPosition is pos, written in a space whose ratio to the common 320-wide
// one is scl, in the common space: where it stands there (engine
// docs/localcoord.md).
func CommonPosition(pos match.Position, scl float64) match.Position {
	return match.Position{X: match.ToCommon(pos.X, scl), Y: match.ToCommon(pos.Y, scl)}
}

// standingAt is where the fighter of slot stands in the common space.
func (m *Match) standingAt(slot int) match.Position {
	return CommonPosition(m.FighterState(slot).Position, m.FighterContext(slot).Scl())
}

// drawnPosition is the place a fighter or helper is drawn from, in the common
// space: its position, or the one it held on the tick after another pushed it
// (Ikemen GO's interPos, v1.0.0, char.go:12431-12442). The engine gives a bound
// helper the place of the one that holds it.
func drawnPosition(ctx *evaluator.Context) match.Position {
	return CommonPosition(ctx.HeldPos, ctx.Scl())
}

// AnimOffsetFix is what a frame's AIR offsets are multiplied by in the body and
// in its reflection, as the drawing multiplies the sprite's scale by it: the size
// the offsets are drawn at (Context.OffsetScale) over the size the sprites are
// drawn at (Context.DrawScale), the picture still drawn and not the one asked for
// (a hit pause keeps the old one). Exactly 1 by 1 when nothing is borrowed, the
// offsets and the sprites then being at one size; a size of 0 draws nothing, so
// its fix is 0.
func AnimOffsetFix(ctx *evaluator.Context) [2]float64 {
	return offsetFixOf(ctx.OffsetScale(), ctx.DrawScale())
}

// AnimShadowOffsetFix is AnimOffsetFix for a shadow, which Ikemen GO draws with
// ShadowDraw (anim.go:1067-1068) and not Draw: its offsets are at
// Context.ShadowOffsetScale.
func AnimShadowOffsetFix(ctx *evaluator.Context) [2]float64 {
	return offsetFixOf(ctx.ShadowOffsetScale(), ctx.DrawScale())
}

// offsetFixOf is offsets over sprites along each axis; a sprite size of 0 draws nothing, so its fix is 0.
func offsetFixOf(offsets, sprites [2]float64) [2]float64 {
	var fix [2]float64
	for axis := range fix {
		if sprites[axis] != 0 {
			fix[axis] = offsets[axis] / sprites[axis]
		}
	}
	return fix
}

// sparkSourceOf is what the player whose context is ctx gives the sparks it makes.
// A spark of its own sprites is an explod of its own character, drawn at that
// character's ratio whatever sprites the player shows (v1.0.0, char.go:11516-11535,
// 2226-2230).
func sparkSourceOf(ctx *evaluator.Context) SparkSource {
	return SparkSource{Scl: ctx.Scl(), DrawScl: float64(ctx.Consts.RawLocalScl())}
}

// FighterSpot is the place the fighter of slot is drawn from, in the common
// space, how far from there its drawing goes (shakenOffset), y down, and the
// size its sprites are drawn at (Context.DrawScale).
func (m *Match) FighterSpot(slot int) (pos match.Position, off [2]float64, scale [2]float64) {
	ctx := m.FighterContext(slot)
	return drawnPosition(ctx), shakenOffset(ctx), ctx.DrawScale()
}

// drawingOffset is how far from its position a fighter or helper is drawn, in
// the common space, y down: its size.draw.offset, x toward its facing, and its
// Offset controller's (offsetX and offsetY, v1.0.0, char.go:10141-10147).
func drawingOffset(ctx *evaluator.Context) [2]float64 {
	moved := ctx.DrawnAt(match.Position{})
	scl := ctx.Scl()
	return [2]float64{match.ToCommon(moved.X, scl), match.ToCommon(-moved.Y, scl)}
}

// shakenOffset is drawingOffset with the shake of a fighter being hit: a unit of
// the common space, for the body, its shadow and its reflection, not for its
// afterimages (v1.0.0, char.go:12982-12994).
func shakenOffset(ctx *evaluator.Context) [2]float64 {
	off := drawingOffset(ctx)
	off[0] += ctx.HitShakeOffset()
	return off
}

// movedBy is pos moved by an offset whose y goes down.
func movedBy(pos match.Position, off [2]float64) match.Position {
	return match.Position{X: pos.X + off[0], Y: pos.Y - off[1]}
}

// DepthOf is the depth of the stage the fighter of slot stands at, with its
// helpers and its projectiles.
func (m *Match) DepthOf(slot int) StageDepth { return m.depths[slot] }

// FighterContext is slot's state machine context, for drawing (read only).
func (m *Match) FighterContext(slot int) *evaluator.Context {
	return &m.runtime(slot).Context
}

// Trans is how side is drawn this tick: its Trans controller's type ("" for
// its animation's blend) and alpha.
func (m *Match) Trans(slot int) (string, [2]int) {
	c := &m.runtime(slot).Context
	return c.Trans, c.TransAlpha
}

// Ghosts appends to dst side's afterimage ghosts to draw, newest first.
func (m *Match) Ghosts(slot int, dst []GhostDraw) []GhostDraw {
	return m.AfterImages[slot].Ghosts(dst)
}

// HoldFrame is a frame the KO slow motion holds: nothing steps, but Ikemen GO's
// camera acts on every displayed frame (system.go:2950, 4174), as the engine made it do when it
// played the tick.
// shortcut: the fighters are not drawn between two ticks as Ikemen GO's interPos is
// (char.go:13004-13016).
func (m *Match) HoldFrame() {
	if len(m.camFrames) == 0 {
		m.followCamera()
		return
	}
	m.nextCameraFrame()
}

// nextCameraFrame puts the camera where it stands on the next frame of the tick.
func (m *Match) nextCameraFrame() {
	if len(m.camFrames) == 0 {
		return
	}
	m.camState = m.camFrames[0]
	m.camFrames = append(m.camFrames[:0], m.camFrames[1:]...)
}

// EngineCamera is the camera the fighters see this tick, as Ikemen GO's sys.cam
// holds it after the last action: its position and zoom, the screen row of the
// ground, and aspectcorrection, which CameraPos Y adds to the height
// (bytecode.go:2539). The ground is the stage's alignment alone until the first
// step has set zoff (camera.go:276-284).
func (m *Match) EngineCamera() evaluator.Camera {
	return evaluator.Camera{
		Pos:         [2]float64{m.camState.X, m.camState.Y},
		Zoom:        m.camState.Scale * m.cam.field,
		GroundLevel: m.cam.shift + m.camState.Ground,
		YCorrection: -m.cam.shift,
	}
}

// followCamera moves the camera toward the fighters it follows, as their
// contexts say (a frame the KO slow motion holds, where no tick gives the
// targets).
func (m *Match) followCamera() { m.moveCamera(m.cameraTargets()) }

// followTargets is the engine's TickConfig.FollowCamera: the camera follows
// what the fighters give it this tick, in the common space, and the edges it
// ends at are the ones the fighters are clamped with (Ikemen GO moves its
// camera before it clamps, system.go:2958-2972).
func (m *Match) followTargets(targets [match.MaxPlayers]engine.CameraTarget) [2]float64 {
	m.moveCamera(m.targetsOf(targets))
	m.camFrames = append(m.camFrames, m.camState)
	return m.Screen()
}

// moveCamera moves the camera toward targets. The first follow after a round
// start snaps to them (camera.go:211, 485, 549, 622); a frozen camera holds,
// the snap still pending (camera.go:346-348).
func (m *Match) moveCamera(targets CameraTargets) {
	if m.cameraFrozen() {
		return
	}
	m.camState = m.cam.Step(m.camState, targets, m.camSnap)
	if !m.cam.Zooms() {
		// Ikemen GO lowers the precision of x to prevent errors (system.go:2957-2960).
		m.camState.X = math.Ceil(m.camState.X*4-0.5) / 4
	}
	m.camSnap = false
}

// cameraFrozen reports an AssertSpecial camerafreeze, a global flag any
// fighter or helper raises (camera.go:346, compiler_functions.go:284).
func (m *Match) cameraFrozen() bool {
	return m.AssertedByAny("camerafreeze")
}

// cameraTargets are what the fighters' contexts give the camera, as the
// engine gives them in TickConfig.FollowCamera: each stands in the common
// space, its own position times its ratio.
func (m *Match) cameraTargets() CameraTargets {
	var targets [match.MaxPlayers]engine.CameraTarget
	for i := range match.MaxPlayers {
		if !m.Present(i) {
			continue
		}
		runtime := m.runtime(i)
		targets[i] = cameraTargetOf(&runtime.Context)
		for h := range runtime.Helpers {
			helper := &runtime.Helpers[h].Context
			if helper.MoveCamera[0] || helper.MoveCamera[1] {
				targets[i].Helpers = append(targets[i].Helpers, cameraTargetOf(helper))
			}
		}
	}
	return m.targetsOf(targets)
}

// cameraTargetOf is what one fighter or helper gives the camera. The camera
// follows the body, not the point: the Width edges in front of and behind it
// count (char.go:12826-12835).
func cameraTargetOf(ctx *evaluator.Context) engine.CameraTarget {
	scl := ctx.Scl()
	edgeLeft, edgeRight := -ctx.Body.Edge[1], ctx.Body.Edge[0]
	if ctx.Facing == match.FacingLeft {
		edgeLeft, edgeRight = -edgeRight, -edgeLeft
	}
	return engine.CameraTarget{
		Present:    true,
		InterPos:   CommonPosition(ctx.InterPos, scl),
		Left:       match.ToCommon(ctx.InterPos.X+edgeLeft, scl),
		Right:      match.ToCommon(ctx.InterPos.X+edgeRight, scl),
		MoveCamera: ctx.MoveCamera,
		VelX:       match.ToCommon(cameraVelocity(ctx), scl),
	}
}

// cameraVelocity is the velocity along the screen (the engine's is absolute)
// that the camera's edges keep up with: 0 for one that cannot move (Ikemen GO char.go:12836-12852).
// shortcut: a fighter held by a pause or a hit pause or a PosFreeze cannot
// move; a bound one is not given its target's velocity.
func cameraVelocity(ctx *evaluator.Context) float64 {
	if ctx.PosFreeze || ctx.HitPauseTime > 0 {
		return 0
	}
	return ctx.Velocity.X
}

// targetsOf is what the fighters the camera follows give it (CameraTargets.add).
// A fighter on the bench of a Tag team does not count, its helpers do: standing
// by is each one's own (v1.0.0, char.go:12267, 12302).
func (m *Match) targetsOf(targets [match.MaxPlayers]engine.CameraTarget) CameraTargets {
	var t CameraTargets
	for i, target := range targets {
		if !m.Standby(i) {
			t.add(target)
		}
		for _, helper := range target.Helpers {
			t.add(helper)
		}
	}
	return t
}

// add widens t by one fighter or helper: the leftmost and rightmost of those a
// ScreenBound has not taken off the camera (Ikemen GO CSF_movecamera_x,
// char.go:12826) by the edges of their bodies (CameraTarget.Left and Right) and
// the highest and lowest of those whose movecamera y is on (char.go:12863-12866),
// where the engine says each stands for the camera: its interpolated position
// (char.go:13004-13016), the one of the tick before for a fighter that was pushed.
func (t *CameraTargets) add(target engine.CameraTarget) {
	if !target.Present {
		return
	}
	if target.MoveCamera[0] {
		if !t.HasX || target.Left < t.Leftest {
			t.Leftest, t.LeftVel = target.Left, target.VelX
		}
		if !t.HasX || target.Right > t.Rightest {
			t.Rightest, t.RightVel = target.Right, target.VelX
		}
		t.HasX = true
	}
	if target.MoveCamera[1] {
		height := -target.InterPos.Y
		if !t.HasY {
			t.Highest, t.Lowest, t.HasY = height, height, true
		}
		t.Highest, t.Lowest = min(t.Highest, height), max(t.Lowest, height)
	}
}

// Intro is the round clock's Ikemen GO sys.intro, and whether the match has
// a round clock (training has none).
func (m *Match) Intro() (int, bool) {
	clock := m.clock()
	if clock == nil {
		return 0, false
	}
	return clock.Intro(), true
}

// InFightAfterStep reports whether the coming step leaves the round in the
// fight (the clock's RoundState 2): true when the match has no round clock
// (training). It is the engine's answer, with what the fighters assert now.
func (m *Match) InFightAfterStep() bool {
	switch {
	case m.team != nil:
		return m.team.InFightAfterStep()
	case m.runner != nil:
		return m.runner.InFightAfterStep()
	}
	return true
}

// DecidedResult is the round's result so far.
func (m *Match) DecidedResult() round.RoundResult {
	if m.team != nil {
		return m.team.Decided
	}
	if m.runner == nil {
		return round.RoundResult{}
	}
	return m.runner.Decided
}

// RoundState is the round's Ikemen GO RoundState (0 to 4); 2 in training.
func (m *Match) RoundState() int {
	clock := m.clock()
	if clock == nil {
		return 2
	}
	return clock.State()
}

// clock is the round's clock, nil in training, which has none.
func (m *Match) clock() *round.Clock {
	if m.team != nil {
		return m.team.Clock
	}
	if m.runner == nil {
		return nil
	}
	return m.runner.Clock
}

// CameraX is the match camera's position, in stage units.
func (m *Match) CameraX() float64 { return m.camState.X }

// CameraY is the match camera's height, in stage units, down positive as
// Ikemen GO's cameraPosY: negative while the camera follows a fighter up. It
// is already times the zoom.
func (m *Match) CameraY() float64 { return m.camState.Y }

// CameraZoom is the match camera's scale, as Ikemen GO's cameraZoom: 1
// unless the stage zooms, below 1 zoomed out.
func (m *Match) CameraZoom() float64 { return m.camState.Scale }

// DrawnCamera is the camera the match is drawn with: the match's own, as a Zoom changes it.
func (m *Match) DrawnCamera() CameraState { return m.Zoom.drawn(m.cam, m.camState) }

// Screen is the left and right edges the fighters stay between: the
// camera's view at its zoom less the stage's margins (Ikemen GO sys.xmin,
// sys.xmax, system.go:2871-2876), as of the last tick.
func (m *Match) Screen() [2]float64 { return m.cam.Screen(m.camState) }

// FighterScale is how many fighter units a stage unit is: 320 over the
// stage's localcoord width (1 for a MUGEN 320-wide stage, 0.25 for a
// 1280-wide one).
func FighterScale(st *stage.Stage) float64 {
	return mugenLocalWidth / stageWidth(st)
}

// scaleBounds is b in fighter units.
func scaleBounds(b stage.StageBoundaries, k float64) stage.StageBoundaries {
	b.Left, b.Right = int(math.Round(float64(b.Left)*k)), int(math.Round(float64(b.Right)*k))
	return b
}

// stageWidth is the stage's localcoord width, the width of the match's view
// in stage units.
func stageWidth(st *stage.Stage) float64 {
	if st.BGdef.LocalCoordWidth > 0 {
		return float64(st.BGdef.LocalCoordWidth)
	}
	return mugenLocalWidth
}

// defaultScreenMargin is Ikemen GO's screenleft and screenright default at a
// 320-wide localcoord, scaled to the stage's (stage.go:1149, 1310-1316).
const defaultScreenMargin = 15

func screenMargins(st *stage.Stage, width float64) [2]float64 {
	def := float64(int(defaultScreenMargin * width / mugenLocalWidth))
	margins := [2]float64{def, def}
	if l := st.StageBoundaries.ScreenLeft; l != nil {
		margins[0] = float64(*l)
	}
	if r := st.StageBoundaries.ScreenRight; r != nil {
		margins[1] = float64(*r)
	}
	return margins
}

// FightTicks is the fight time of the match's rounds so far, in ticks: from
// "Fight!" to the round's decision, pauses and super pauses left out.
func (m *Match) FightTicks() int { return m.fightTicks }

// Ticks is how many ticks the current round has simulated.
func (m *Match) Ticks() int { return m.tick }

// stageResets is whether the stage starts again with the round: resetbg, true
// when absent (v1.0.0, system.go:2503-2505).
func (m *Match) stageResets() bool {
	return m.stage == nil || m.stage.BGdef.ResetBG == nil || *m.stage.BGdef.ResetBG
}

// StageTicks is how many ticks the stage's own clock has run, which its
// backgrounds and a 3D stage's animations follow: every tick but those that
// began under a pause or a super pause (Ikemen GO's Stage.action does not step
// then, v1.0.0, stage.go:1811-1865), counted from the round's start, or from
// the match's for a stage of resetbg 0.
// shortcut: the Pause and SuperPause controllers' pausebg 0, which keeps the
// stage running, is not modelled by the engine; upgrade when it is.
func (m *Match) StageTicks() int { return m.stageTicks }

// RoundEnded reports that the current round is over: decided, its poses
// played and its over.time passed (training rounds end at the KO).
func (m *Match) RoundEnded() bool { return m.roundOver }

// Scores are the points of each side, those it started the match with included.
func (m *Match) Scores() [2]float32 {
	total := m.State.ScoreBefore
	for side, points := range m.State.Score {
		total[side] += points
	}
	return total
}

// ConsecutiveWins are the matches each side has won in a row without losing a round, this one included once won.
func (m *Match) ConsecutiveWins() [2]int {
	if m.team != nil {
		return m.team.ConsecutiveWins
	}
	if m.runner == nil {
		return m.Setup.Run.ConsecutiveWins
	}
	return m.runner.ConsecutiveWins
}

// WinCounts are the matches each side has won since the mode was entered, with this one from the win poses of its last
// round on; a match that ends on a draw sets both back to 0 (v1.0.0, system.go:3426-3445).
func (m *Match) WinCounts() [2]int {
	counts, last := m.Setup.Run.WinCounts, m.LastRound
	over, winner := m.Over, m.Winner
	if !m.roundOver && m.winNoted && m.posing() {
		last = m.DecidedResult()
		over, winner = m.outcomeOf(m.before().RecordRoundResult(last))
	}
	if !over {
		return counts
	}
	if last.IsDraw() {
		return [2]int{}
	}
	counts[winner]++
	return counts
}

// NextRound resets both fighters for the following round.
func (m *Match) NextRound() error {
	if m.Over {
		return fmt.Errorf("match is already over")
	}
	return m.reset(m.State.Round + 1)
}

// CPU tells which sides the CPU opponent drives: those with an AI level.
func (s Setup) CPU() [2]bool {
	return [2]bool{s.AILevel[0] > 0, s.AILevel[1] > 0}
}

// soundWarmBudget is the time a tick spends decoding the characters' sounds
// ahead of their first cue.
const soundWarmBudget = 2 * time.Millisecond

// warmSounds decodes a few of the fighters' sounds not yet decoded (see
// Fighter.WarmSounds), the first seconds of a match.
func (m *Match) warmSounds() {
	for slot := range match.MaxPlayers {
		if m.Present(slot) {
			if m.Fighter(slot).WarmSounds(soundWarmBudget) > 0 {
				return // one fighter's turn this tick
			}
		}
	}
}

// Stage is the match's own stage, as the characters have left it. Only a character changes it, through ModifyStageVar.
func (m *Match) Stage() *stage.Stage { return m.stage }
