package model3d

import (
	"errors"
	"time"
)

// StageParser reads a 3D stage in steps that the page runs between frames, so
// that a heavy model does not freeze the picture. The units of work, none of
// which is cut: the glTF's JSON, read 32 KB at a time, the textures' table, the nodes, then for each of the four draw calls
// the ordering of its nodes, one node's meshes at a time, and the join of its
// passes, then one animation at a time. ParseStageGeometry and ParseStage run
// them all at once.
type StageParser struct {
	reader *stageReader
	glb    []byte
	phase  parsePhase
	call   int // the draw call being read, then the animation
	stream *gltfStream
	bin    []byte
	err    error
}

type parsePhase int

const (
	phaseJSON parsePhase = iota
	phaseJSONBody
	phaseTextures
	phaseNodes
	phaseCallBegin
	phaseCallNodes
	phaseCallEnd
	phaseBuildEnd
	phaseAnimationsBegin
	phaseAnimations
	phaseDone
)

// NewStageParser starts the reading of a glb's geometry, leaving the images to
// the caller as ParseStageGeometry does.
func NewStageParser(glb []byte) *StageParser {
	return newStageParser(glb, false)
}

func newStageParser(glb []byte, decode bool) *StageParser {
	return &StageParser{glb: glb, reader: &stageReader{decode: decode, glb: glb, stage: &Stage{}, skinBase: map[int]int{}, skipped: map[string]int{}}}
}

// Step runs units of work until budget has passed, at least one, and says
// whether the stage is complete. After an error every Step returns it.
func (p *StageParser) Step(budget time.Duration) (bool, error) {
	if p.err != nil {
		return false, p.err
	}
	start := time.Now()
	for p.phase != phaseDone {
		p.err = p.unit()
		if p.err != nil {
			return false, p.err
		}
		if time.Since(start) >= budget {
			break
		}
	}
	return p.phase == phaseDone, nil
}

// Stage is the parsed stage, once Step has said it is done.
func (p *StageParser) Stage() *Stage {
	if p.phase != phaseDone {
		return nil
	}
	return p.reader.stage
}

// Progress is how far the parse is, from 0 to 1, by the units left to run.
func (p *StageParser) Progress() float64 {
	const jsonShare, nodesShare, buildShare = 0.25, 0.05, 0.60
	s := p.reader
	switch p.phase {
	case phaseJSON:
		return 0
	case phaseJSONBody:
		return jsonShare * p.stream.progress()
	case phaseTextures:
		return jsonShare
	case phaseNodes:
		return jsonShare + nodesShare/2
	case phaseCallBegin, phaseCallNodes, phaseCallEnd:
		inCall := 0.0
		if len(s.drawOrder) > 0 && p.phase != phaseCallBegin {
			inCall = float64(s.drawAt) / float64(len(s.drawOrder))
		}
		return jsonShare + nodesShare + buildShare*(float64(p.call)+inCall)/float64(len(drawCalls))
	case phaseBuildEnd, phaseAnimationsBegin:
		return jsonShare + nodesShare + buildShare
	case phaseAnimations:
		total := len(s.doc.Animations)
		return jsonShare + nodesShare + buildShare + (1-jsonShare-nodesShare-buildShare)*float64(p.call)/float64(total)
	}
	return 1
}

func (p *StageParser) unit() error {
	s := p.reader
	switch p.phase {
	case phaseJSON:
		return p.readJSON()
	case phaseJSONBody:
		return p.readJSONBody()
	case phaseTextures:
		err := s.readTextures()
		p.phase = phaseNodes
		return err
	case phaseNodes:
		err := s.readNodes()
		if err != nil {
			return err
		}
		if len(s.doc.Scenes) == 0 {
			return errors.New("model3d: the model has no scene, nothing is drawn")
		}
		p.phase = phaseCallBegin
		return nil
	case phaseCallBegin:
		err := s.beginCall(p.call)
		p.phase = phaseCallNodes
		return err
	case phaseCallNodes:
		if s.drawAt < len(s.drawOrder) {
			node := s.drawOrder[s.drawAt]
			s.drawAt++
			return s.drawNode(node)
		}
		p.phase = phaseCallEnd
		return nil
	case phaseCallEnd:
		if drawCalls[p.call].scene < len(s.doc.Scenes) {
			s.endCall()
		}
		p.call++
		p.phase = phaseCallBegin
		if p.call == len(drawCalls) {
			p.phase = phaseBuildEnd
		}
		return nil
	case phaseBuildEnd:
		p.phase = phaseAnimationsBegin
		return s.endBuild()
	case phaseAnimationsBegin:
		p.call = 0
		p.phase = phaseAnimations
		return s.beginAnimations()
	case phaseAnimations:
		if p.call < len(s.doc.Animations) {
			n := p.call
			p.call++
			return s.readAnimation(n)
		}
		s.endAnimations()
		p.phase = phaseDone
		return nil
	}
	return nil
}

// readJSON splits the glb and starts the JSON's stream.
func (p *StageParser) readJSON() error {
	jsonChunk, bin, err := splitGLB(p.glb)
	if err != nil {
		return err
	}
	p.reader.doc = &gltf{}
	p.stream = newGLTFStream(jsonChunk, p.reader.doc)
	p.bin = bin
	p.phase = phaseJSONBody
	return nil
}

// readJSONBody reads a batch of the JSON; the last one makes the reader.
func (p *StageParser) readJSONBody() error {
	done, err := p.stream.step()
	if err != nil || !done {
		return err
	}
	p.reader.rd, err = newReader(p.reader.doc, p.bin)
	if err != nil {
		return err
	}
	p.stream = nil
	p.phase = phaseTextures
	return nil
}
