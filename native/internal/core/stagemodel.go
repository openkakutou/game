package core

import (
	"fmt"
	"io/fs"
	"time"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/model3d"
)

// The web draws a 3D stage with its own painter from what the core gives it:
// the model once (StageModelData), then each frame the camera's matrix, the
// node matrices when they moved and the morphed vertices (StageFrame). The
// file is fetched by the page when the match is prepared and mounted for
// LoadStageModel, which reads the geometry and leaves the images to the
// browser, and forgets the file.

// StageModelData is a 3D stage's geometry and what the painter needs once.
type StageModelData struct {
	Vertices []float32 // model3d.StageVertexStride floats each
	Indices  []uint32
	// Groups are the draws, the ones behind the fighters then the ones in
	// front (BackCount of the first kind).
	Groups    []model3d.StageGroup
	BackCount int
	Textures  []model3d.StageTexture
	// MatrixRows is the height of the matrix texture, StageMatricesPerRow
	// matrices a row.
	MatrixRows int
}

// StageSession is the stage model of the match on show, with the buffers it is
// updated into.
type stageSession struct {
	model  *model3d.Stage
	view   model3d.StageView
	worlds []float32
	rows   int
	frame  StageFrameData // what StageFrame returns, kept from frame to frame
}

// LoadStageModel reads the 3D model of the match's stage from the mounted
// file name (the page mounts it first) and gives it to the match's view, then
// takes the file out of the mounted files: the page keeps the bytes for the
// images. An error leaves the stage without a model. It reads the whole file
// at once; the web reads it in steps (BeginStageModel, StepStageModel).
func (c *Core) LoadStageModel(name string) error {
	err := c.BeginStageModel(name)
	if err != nil {
		return err
	}
	for {
		done, _, err := c.StepStageModel(time.Hour)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}

// BeginStageModel takes the mounted file name out of the mounted files and
// readies its reading in steps, which StepStageModel runs between frames.
func (c *Core) BeginStageModel(name string) error {
	s := c.flow
	if s == nil || s.match.view == nil || s.flow.Stage == nil {
		return fmt.Errorf("no match to give a stage model to")
	}
	raw, err := fs.ReadFile(c.files, name)
	if err != nil {
		return err
	}
	delete(c.files, name)
	s.stageParser = model3d.NewStageParser(raw)
	return nil
}

// StepStageModel runs the reading for about budget, and says whether it is
// done and how far it is (0 to 1). The last step gives the model to the
// match's view. An error ends the reading and leaves the stage without a
// model.
func (c *Core) StepStageModel(budget time.Duration) (bool, float64, error) {
	s := c.flow
	if s == nil || s.stageParser == nil {
		return false, 0, fmt.Errorf("no stage model being read")
	}
	done, err := s.stageParser.Step(budget)
	if err != nil {
		s.stageParser = nil
		return false, 0, err
	}
	if !done {
		return false, s.stageParser.Progress(), nil
	}
	parsed := s.stageParser.Stage()
	s.stageParser = nil
	view := game.StageView3D(s.flow.Stage)
	s.match.view.SetStageModel(parsed, view)
	rows := (parsed.MatrixCount() + model3d.StageMatricesPerRow - 1) / model3d.StageMatricesPerRow
	s.stage = &stageSession{model: parsed, view: view, rows: rows, worlds: make([]float32, 16*model3d.StageMatricesPerRow*rows)}
	return true, 1, nil
}

// StageModelData is the loaded model's geometry, nil without one.
func (c *Core) StageModelData() *StageModelData {
	if c.flow == nil || c.flow.stage == nil {
		return nil
	}
	m := c.flow.stage.model
	back := m.Between(model3d.StageLayerFirst, 0)
	front := m.Between(model3d.StageLayerLast, model3d.StageLayerLast)
	groups := append(append([]model3d.StageGroup{}, back...), front...)
	return &StageModelData{
		Vertices: m.Vertices, Indices: m.Indices, Groups: groups, BackCount: len(back),
		Textures: m.Textures, MatrixRows: c.flow.stage.rows,
	}
}

// StageFrameData is what a frame of a 3D stage changes.
type StageFrameData struct {
	ViewProj [16]float32
	// Worlds are all the node and joint matrices when some moved since the
	// last frame, nil when none did; Rows are the rows of the matrix texture
	// that have the ones that moved.
	Worlds   []float32
	Rows     []model3d.RowRun
	Morphs   []StageMorph
	Mul, Add [3]float32
}

// StageMorph is a run of vertices whose morphed values changed.
type StageMorph struct {
	First, Count int // in vertices
	Data         []float32
}

// StageFrame advances the model to the last frame's stage clock and returns
// what changed, once a frame; nil without a model. The next call writes over
// what it returns.
func (c *Core) StageFrame() *StageFrameData {
	if c.flow == nil || c.flow.stage == nil {
		return nil
	}
	st := c.flow.stage
	draw := c.flow.match.list.Stage
	out := &st.frame
	out.ViewProj = st.view.Matrix(draw.Camera)
	out.Mul, out.Add = draw.Mul, draw.Add
	out.Worlds, out.Rows = nil, nil
	if st.model.Update(draw.Ticks, st.worlds) {
		out.Worlds, out.Rows = st.worlds, st.model.Rows()
	}
	out.Morphs = out.Morphs[:0]
	for _, r := range st.model.Morphed() {
		at := r.First * model3d.StageVertexStride
		n := r.Count * model3d.StageVertexStride
		out.Morphs = append(out.Morphs, StageMorph{First: r.First, Count: r.Count, Data: st.model.Vertices[at : at+n]})
	}
	return out
}
