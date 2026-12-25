package model3d

import "slices"

// The playing of a stage's animations, made at load so that a tick only does
// what changes: the animations that keep the same time share one clock, the
// channels with the same clock and keys look their key up once, a channel that
// holds one value is written once, and only the matrices of the nodes that
// moved, of the ones something is drawn with, are computed again. cvs2aomori
// has 1159 animations on 13 lists of keys, up to 3750 keys each; 2489 of its
// 4090 nodes place something.

// stagePlay is what Play and Update work on.
type stagePlay struct {
	clocks    []animClock
	timelines []timeline
	// constants are the channels that hold one value, written at the first
	// step only; channels are the others.
	constants []playedChannel
	channels  []playedChannel
	started   bool
	// movers are the nodes a channel of channels moves, themselves or by an
	// ancestor, parents first, less the ones nothing is drawn with; joints are
	// the joints of those nodes.
	movers []mover
	joints []int
	// dirty holds, by node, whether its own transform changed since its matrix
	// was written; moved whether its matrix did in the last Update.
	dirty, moved []bool
	// written is set while the matrices of the nodes that are not movers are in
	// Update's one destination: once it wrote them all, until the constants
	// move one.
	written bool
	// rowMoved is, by row of the matrix texture, whether the last Update wrote
	// in it; rows are the same as runs.
	rowMoved []bool
	rows     []RowRun
}

// RowRun is a run of rows of the matrix texture, StageMatricesPerRow matrices
// each.
type RowRun struct{ First, Count int }

// animClock is where the animations of one duration and one loop count are:
// they all start with the round and step together.
type animClock struct {
	duration  float32
	loopCount int
	time      float32
	loops     int
}

// timeline is a list of key times read on a clock.
type timeline struct {
	clock int
	times []float32
	// key is previousKey's answer for time; turned is set when it is not the
	// one of the sample before.
	time   float32
	key    int
	read   bool
	turned bool
	still  bool // the time is the one of the sample before
}

// playedChannel is a channel on its timeline.
type playedChannel struct {
	*StageChannel
	timeline int
	// flat is set while the channel holds one value until its next key.
	flat bool
}

// mover is a node whose matrix can change, with the part of it that does not
// when only its ancestors move.
type mover struct {
	node, parent int
	local        [16]float32
}

// Rows are the rows of the matrix texture the last Update wrote in; valid
// until the next one.
func (s *Stage) Rows() []RowRun { return s.play.rows }

// readyPlay builds the playing from the animations.
func (s *Stage) readyPlay() {
	p := &s.play
	drawn := s.drawnNodes()
	type target struct {
		node int
		path ChannelPath
	}
	type clockKey struct {
		duration  float32
		loopCount int
	}
	type timelineKey struct {
		clock int
		times *float32
		count int
	}
	last := map[target]*StageChannel{}
	for i := range s.Animations {
		if !s.Animations[i].Enabled {
			continue
		}
		channels := s.Animations[i].Channels
		for j := range channels {
			last[target{channels[j].Node, channels[j].Path}] = &channels[j]
		}
	}
	clocks := map[clockKey]int{}
	timelines := map[timelineKey]int{}
	moving := make([]bool, len(s.Nodes))
	for i := range s.Animations {
		a := &s.Animations[i]
		if !a.Enabled {
			continue
		}
		for j := range a.Channels {
			ch := &a.Channels[j]
			// Every animation is sampled at every step: of two channels on one
			// property, only the last one is ever seen.
			if !drawn[ch.Node] || last[target{ch.Node, ch.Path}] != ch {
				continue
			}
			clock, known := clocks[clockKey{a.Duration, a.LoopCount}]
			if !known {
				clock = len(p.clocks)
				clocks[clockKey{a.Duration, a.LoopCount}] = clock
				p.clocks = append(p.clocks, animClock{duration: a.Duration, loopCount: a.LoopCount})
			}
			key := timelineKey{clock, &ch.Times[0], len(ch.Times)}
			line, known := timelines[key]
			if !known {
				line = len(p.timelines)
				timelines[key] = line
				p.timelines = append(p.timelines, timeline{clock: clock, times: ch.Times})
			}
			played := playedChannel{StageChannel: ch, timeline: line}
			if ch.constant() {
				p.constants = append(p.constants, played)
				continue
			}
			p.channels = append(p.channels, played)
			if ch.Path != PathWeights {
				moving[ch.Node] = true
			}
		}
	}
	for _, i := range s.order {
		parent := s.Nodes[i].Parent
		if parent >= 0 && moving[parent] {
			moving[i] = true
		}
		if moving[i] && drawn[i] {
			p.movers = append(p.movers, mover{node: i, parent: parent, local: nodeLocal(&s.Nodes[i])})
		}
	}
	for j := range s.Joints {
		if moving[s.Joints[j].Node] {
			p.joints = append(p.joints, j)
		}
	}
	p.dirty = make([]bool, len(s.Nodes))
	p.moved = make([]bool, len(s.Nodes))
	p.rowMoved = make([]bool, (s.MatrixCount()+StageMatricesPerRow-1)/StageMatricesPerRow)
	p.rows = make([]RowRun, 0, len(p.rowMoved)/2+1)
}

// drawnNodes tells, by node, whether something is drawn with its matrix or one
// of its descendants'.
func (s *Stage) drawnNodes() []bool {
	drawn := make([]bool, len(s.Nodes))
	for at := StageVertexNode; at < len(s.Vertices); at += StageVertexStride {
		drawn[int(s.Vertices[at])] = true
	}
	for i := range s.Joints {
		drawn[s.Joints[i].Node] = true
	}
	for _, i := range slices.Backward(s.order) {
		if drawn[i] && s.Nodes[i].Parent >= 0 {
			drawn[s.Nodes[i].Parent] = true
		}
	}
	return drawn
}

// constant reports whether the channel holds one value at any time.
func (ch *StageChannel) constant() bool {
	if len(ch.Times) == 1 {
		return true
	}
	for key := 1; key < len(ch.Times); key++ {
		if !ch.holds(key - 1) {
			return false
		}
	}
	return true
}

// holds reports whether the channel keeps the value of key until the next
// key, and has the same one there.
func (ch *StageChannel) holds(key int) bool {
	size := ch.Size
	if ch.Interpolation != InterpolationCubicSpline {
		return equalFloats(ch.Values[key*size:(key+1)*size], ch.Values[(key+1)*size:(key+2)*size])
	}
	from, to := ch.Values[key*3*size:(key+1)*3*size], ch.Values[(key+1)*3*size:(key+2)*3*size]
	for i := range size {
		if from[2*size+i] != 0 || to[i] != 0 || from[size+i] != to[size+i] {
			return false
		}
	}
	return true
}

// rewind starts the clocks again; the nodes keep their pose.
func (p *stagePlay) rewind() {
	for i := range p.clocks {
		p.clocks[i].time = 0
		p.clocks[i].loops = 0
	}
}

// advance steps every clock.
func (p *stagePlay) advance() {
	for i := range p.clocks {
		p.clocks[i].step()
	}
}

// sample writes the channels whose value can have changed into the nodes, and
// reports whether a translation, rotation or scale did.
func (s *Stage) sample() bool {
	p := &s.play
	for i := range p.timelines {
		p.timelines[i].seek(p.clocks[p.timelines[i].clock].time)
	}
	moved := false
	if !p.started {
		p.started = true
		for i := range p.constants {
			ch := &p.constants[i]
			ch.flat = true
			if s.sampleChannel(ch) {
				moved = true
				p.written = false
			}
		}
		// Never read again.
		p.constants = nil
	}
	for i := range p.channels {
		ch := &p.channels[i]
		line := &p.timelines[ch.timeline]
		if line.still || (ch.flat && !line.turned) {
			continue
		}
		if line.turned {
			ch.flat = ch.flatAfter(line.key)
		}
		if s.sampleChannel(ch) {
			moved = true
		}
	}
	return moved
}

// flatAfter reports whether the channel holds one value while the sample
// starts from key (previousKey's answer).
func (ch *playedChannel) flatAfter(key int) bool {
	return key == -1 || len(ch.Times) == 1 || ch.Interpolation == InterpolationStep || ch.holds(key)
}

// seek moves the timeline to time t.
func (l *timeline) seek(t float32) {
	if l.read && t == l.time {
		l.still = true
		l.turned = false
		return
	}
	key := previousKey(l.times, t)
	l.still = false
	l.turned = !l.read || key != l.key
	l.read = true
	l.time = t
	l.key = key
}

// writeMoved writes to dst the matrices of the nodes that moved and of their
// joints, and notes the rows they are in.
func (s *Stage) writeMoved(dst []float32) {
	p := &s.play
	clear(p.rowMoved)
	for i := range p.movers {
		m := &p.movers[i]
		own := p.dirty[m.node]
		moved := own || (m.parent >= 0 && p.moved[m.parent])
		p.moved[m.node] = moved
		if !moved {
			continue
		}
		if own {
			p.dirty[m.node] = false
			m.local = nodeLocal(&s.Nodes[m.node])
		}
		world := (*[16]float32)(dst[16*m.node : 16*m.node+16])
		if m.parent < 0 {
			*world = m.local
		} else {
			mulTo(world, (*[16]float32)(dst[16*m.parent:16*m.parent+16]), &m.local)
		}
		p.rowMoved[m.node/StageMatricesPerRow] = true
	}
	for _, j := range p.joints {
		node := s.Joints[j].Node
		if !p.moved[node] {
			continue
		}
		at := len(s.Nodes) + j
		mulTo((*[16]float32)(dst[16*at:16*at+16]), (*[16]float32)(dst[16*node:16*node+16]), &s.Joints[j].Inverse)
		p.rowMoved[at/StageMatricesPerRow] = true
	}
	p.noteRows()
}

// writeAll writes every matrix to dst.
func (s *Stage) writeAll(dst []float32) {
	p := &s.play
	s.Worlds(dst)
	clear(p.dirty)
	for i := range p.movers {
		p.movers[i].local = nodeLocal(&s.Nodes[p.movers[i].node])
	}
	for i := range p.rowMoved {
		p.rowMoved[i] = true
	}
	p.noteRows()
}

// noteRows makes the runs of rowMoved.
func (p *stagePlay) noteRows() {
	p.rows = p.rows[:0]
	for row, moved := range p.rowMoved {
		if !moved {
			continue
		}
		end := len(p.rows) - 1
		if end >= 0 && p.rows[end].First+p.rows[end].Count == row {
			p.rows[end].Count++
			continue
		}
		p.rows = append(p.rows, RowRun{First: row, Count: 1})
	}
}
