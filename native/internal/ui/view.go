package ui

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/screenpack/view"
)

// The game draws its screens with the screenpack library's `view`, the same
// layout as the editors and the web build: these are its names here, and the
// game adds only what it knows of the flow (flowscreens.go) and of its
// folders (pack.go).

type (
	Asset            = view.Asset
	Color            = view.Color
	ContinueState    = view.ContinueState
	DrawList         = view.DrawList
	ErrorState       = view.ErrorState
	FontRef          = view.FontRef
	Glyph            = view.Glyph
	Layout           = view.Layout
	MatchSetupState  = view.MatchSetupState
	Members          = view.Members
	MenuMusic        = view.MenuMusic
	MoveListState    = view.MoveListState
	Op               = view.Op
	OpKind           = view.OpKind
	OptionsState     = view.OptionsState
	PauseState       = view.PauseState
	PortraitRef      = view.PortraitRef
	PortraitSizes    = view.PortraitSizes
	ResultsState     = view.ResultsState
	Row              = view.Row
	SelectState      = view.SelectState
	Side             = view.Side
	SideSelect       = view.SideSelect
	StageSelectState = view.StageSelectState
	TeamMenuState    = view.TeamMenuState
	TitlePhase       = view.TitlePhase
	TitleState       = view.TitleState
	VersusState      = view.VersusState
	VictoryState     = view.VictoryState
	View             = view.View
)

const (
	OpImage         = view.OpImage
	OpPicture       = view.OpPicture
	OpPortrait      = view.OpPortrait
	OpRect          = view.OpRect
	OpText          = view.OpText
	NoSide          = view.NoSide
	Player1         = view.Player1
	Player2         = view.Player2
	PhaseMenu       = view.PhaseMenu
	PhasePressStart = view.PhasePressStart
	// PortraitsPerFrame bounds how many portraits a host decodes in one frame.
	PortraitsPerFrame = view.PortraitsPerFrame
)

// The team size the screens draw is the engine's.
var _ = [1]struct{}{}[match.MaxTeamSize-view.MaxTeamSize]

// NewLayout returns a layout over pack.
func NewLayout(pack *Pack) *Layout { return view.NewLayout(pack.Pack) }
