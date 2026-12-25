package model3d

import (
	"errors"
	"fmt"
	"math"
)

// The animations of a 3D stage, played as Ikemen GO plays them (model.go:1310-1420
// reading, 2623-2790 sampling, 2708-2765 stepping, 2815 reset @ 54d4148a):
// every enabled animation plays at once, one step being 1/60 s, each looping on
// its own length (the longest of its samplers' inputs) unless its extras say
// otherwise. The quirks are Ikemen GO's: a channel shorter than its animation
// extrapolates its first two keys, and two rotation keys with a negative dot
// product take the inverse of the first one instead of its opposite.
// stage-viewer-web's model-animation.ts plays the same, with three differences:
// the duration is the longest sampler's (as here), not the longest channel's;
// a clock at time 0 after a step is sampled here, as Ikemen GO does; and the
// arithmetic is float32 with mathgl's exact steps, not float64. This code also
// refuses keys that do not increase and an animation under a tenth of a step.

const (
	MaxStageAnimations = 16384
	MaxStageChannels   = 131072
)

// stepSeconds is Ikemen GO's `anim.time += 1.0 / 60.0` on a float32.
const stepSeconds = float32(1.0 / 60.0)

// minAnimationSeconds bounds the loops one step can make: an animation shorter
// than a tenth of a step would loop a hundred times in one.
const minAnimationSeconds = stepSeconds / 10

// ChannelPath is what a channel of an animation moves on its node.
type ChannelPath uint8

const (
	PathTranslation ChannelPath = iota
	PathRotation
	PathScale
	PathWeights
)

// Interpolation is how a channel goes from a key to the next one.
type Interpolation uint8

const (
	InterpolationLinear Interpolation = iota
	InterpolationStep
	InterpolationCubicSpline
)

// StageChannel is one sampler aimed at one property of a node. Values hold
// Size floats per key (three for a cubic spline: in-tangent, value,
// out-tangent).
type StageChannel struct {
	Node          int
	Path          ChannelPath
	Interpolation Interpolation
	Size          int
	Times         []float32
	Values        []float32
}

// StageAnimation is a glTF animation: Duration is the last key time of its
// longest sampler; Enabled and LoopCount are Ikemen GO's extras of the same
// names (LoopCount below 0 loops forever).
type StageAnimation struct {
	Channels  []StageChannel
	Duration  float32
	Enabled   bool
	LoopCount int
}

// animClock is where an animation is: its time, how many times it looped, and
// whether it plays and has stepped since the last reset.
type animClock struct {
	time    float32
	loops   int
	enabled bool
	stepped bool
}

// VertexRange is a run of vertices of Stage.Vertices.
type VertexRange struct{ First, Count int }

// stageMorph is the morph targets of one draw: the vertices of its primitive
// at weight 0, the position delta of each target, and the weights the
// vertices were last written for.
type stageMorph struct {
	node, first, count, targets int
	base                        []float32
	deltas                      [][]float32
	applied                     []float32
}

// Play brings the animations to the given number of steps since the round
// began, as the stage's own clock counts them (a step is skipped while a
// pause or a super pause freezes the stage). Going back to fewer steps starts
// again from the first one, as a new round does: the nodes keep their last
// pose until the first step rewrites them. It reports whether a node's
// transform changed, so the frame's matrices have to be written again
// (Worlds); Morphed lists the vertices rewritten. It allocates nothing.
func (s *Stage) Play(ticks int) bool {
	s.morphed = s.morphed[:0]
	if ticks < s.played {
		s.rewind()
	}
	steps := ticks - s.played
	if steps <= 0 {
		return false
	}
	for range steps {
		s.advance()
	}
	s.played = ticks
	moved := s.sample()
	s.refreshMorphs(true)
	return moved
}

// Update plays the model to the given step and writes the frame's matrices to
// dst (see Worlds) when they are not what dst holds: the first time, and when
// a step moved a node. It reports whether it wrote. dst must always be the
// same array. Morphed lists the vertices rewritten, as after Play.
func (s *Stage) Update(ticks int, dst []float32) bool {
	moved := s.Play(ticks)
	if !moved && s.written {
		return false
	}
	s.Worlds(dst)
	s.written = true
	return true
}

// Morphed is the vertex runs the last Play rewrote; valid until the next one.
func (s *Stage) Morphed() []VertexRange { return s.morphed }

func (s *Stage) rewind() {
	s.played = 0
	for i := range s.clocks {
		s.clocks[i] = animClock{enabled: s.Animations[i].Enabled}
	}
}

// advance steps every enabled animation's clock (model.step).
func (s *Stage) advance() {
	for i := range s.Animations {
		a := &s.Animations[i]
		c := &s.clocks[i]
		if !c.enabled {
			continue
		}
		c.time += stepSeconds
		for c.time >= a.Duration && a.Duration > 0 && (a.LoopCount < 0 || c.loops < a.LoopCount) {
			c.time -= a.Duration
			c.loops++
		}
		ticks := 60 * float64(c.time)
		if math.Abs(ticks-math.Floor(ticks)) < 0.001 {
			c.time = float32(math.Floor(ticks) / 60)
		} else if math.Abs(ticks-math.Ceil(ticks)) < 0.001 {
			c.time = float32(math.Ceil(ticks) / 60)
		}
		if c.time >= a.Duration && a.Duration > 0 {
			c.time = a.Duration
		}
		c.stepped = true
	}
}

// sample writes every stepped animation's channels into the nodes, and
// reports whether a translation, rotation or scale changed.
func (s *Stage) sample() bool {
	moved := false
	for i := range s.Animations {
		c := &s.clocks[i]
		if !c.stepped {
			continue
		}
		for j := range s.Animations[i].Channels {
			ch := &s.Animations[i].Channels[j]
			if s.sampleChannel(ch, c.time) {
				moved = true
			}
		}
	}
	return moved
}

// previousKey is the key a sample starts from: the one before the first key
// the time is at or before (-1 before the first key), and 0 when the time is
// past the last one, which extrapolates the first two keys (model.go:2712-2719).
func previousKey(times []float32, t float32) int {
	for i, key := range times {
		if t > 0 && t <= key {
			return i - 1
		}
	}
	return 0
}

// sampleChannel writes the channel at time t to its node and reports whether
// the node's transform changed.
func (s *Stage) sampleChannel(ch *StageChannel, t float32) bool {
	node := &s.Nodes[ch.Node]
	prev := previousKey(ch.Times, t)
	switch ch.Path {
	case PathRotation:
		q := sampleRotation(ch, t, prev)
		changed := q != node.Rotation
		node.Rotation = q
		return changed
	case PathTranslation:
		var v [3]float32
		sampleVector(ch, t, prev, v[:])
		changed := v != node.Translation
		node.Translation = v
		return changed
	case PathScale:
		var v [3]float32
		sampleVector(ch, t, prev, v[:])
		changed := v != node.Scale
		node.Scale = v
		return changed
	}
	sampleVector(ch, t, prev, node.Weights)
	return false
}

// sampleVector is calculateAnimInterpolation: out holds the channel's Size
// floats at time t, prev being previousKey's answer.
func sampleVector(ch *StageChannel, t float32, prev int, out []float32) {
	size := len(out)
	cubic := ch.Interpolation == InterpolationCubicSpline
	if ch.Interpolation == InterpolationStep || prev == -1 || len(ch.Times) == 1 {
		if prev == -1 {
			prev = 0
		}
		base := prev * size
		if cubic {
			base = prev*3*size + size
		}
		copy(out, ch.Values[base:base+size])
		return
	}
	t0 := ch.Times[prev]
	delta := ch.Times[prev+1] - t0
	rate := (t - t0) / delta
	if !cubic {
		for i := range out {
			a := ch.Values[prev*size+i]
			b := ch.Values[(prev+1)*size+i]
			out[i] = float32(a*(1-rate)) + float32(b*rate)
		}
		return
	}
	square := rate * rate
	cube := square * rate
	for i := range out {
		at := func(key, part int) float32 { return ch.Values[key*3*size+part*size+i] }
		out[i] = float32((2*cube-3*square+1)*at(prev, 1)) + float32(delta*(cube-2*square+rate)*at(prev, 2)) +
			float32((-2*cube+3*square)*at(prev+1, 1)) + float32(delta*(cube-square)*at(prev+1, 0))
	}
}

// sampleRotation is calculateAnimQuatInterpolation, on mathgl's float32
// quaternions (x, y, z, w).
func sampleRotation(ch *StageChannel, t float32, prev int) [4]float32 {
	var out [4]float32
	if ch.Interpolation != InterpolationLinear || prev == -1 || len(ch.Times) == 1 {
		sampleVector(ch, t, prev, out[:])
		if ch.Interpolation == InterpolationCubicSpline && prev != -1 && len(ch.Times) != 1 {
			return quatNormalize(out)
		}
		return out
	}
	rate := (t - ch.Times[prev]) / (ch.Times[prev+1] - ch.Times[prev])
	first := [4]float32(ch.Values[prev*4 : prev*4+4])
	second := [4]float32(ch.Values[(prev+1)*4 : (prev+1)*4+4])
	if quatDot(first, second) < 0 {
		// Ikemen GO takes the inverse (the conjugate over the squared length), not the opposite.
		first = quatScale([4]float32{-first[0], -first[1], -first[2], first[3]}, 1/quatDot(first, first))
	}
	return quatSlerp(first, second, rate)
}

func quatDot(a, b [4]float32) float32 {
	return a[3]*b[3] + a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}

func quatScale(q [4]float32, c float32) [4]float32 {
	return [4]float32{q[0] * c, q[1] * c, q[2] * c, q[3] * c}
}

// quatNormalize is mathgl's Normalize: a unit quaternion is left as it is, a
// zero one becomes the identity.
func quatNormalize(q [4]float32) [4]float32 {
	length := float32(math.Sqrt(float64(q[3]*q[3] + q[0]*q[0] + q[1]*q[1] + q[2]*q[2])))
	if length == 1 {
		return q
	}
	if length == 0 {
		return [4]float32{0, 0, 0, 1}
	}
	if math.IsInf(float64(length), 1) {
		length = math.MaxFloat32
	}
	return quatScale(q, 1/length)
}

// quatSlerp is mathgl's QuatSlerp: a rotation from a toward the part of b
// orthogonal to a, and a normalized lerp when they are nearly equal.
func quatSlerp(a, b [4]float32, amount float32) [4]float32 {
	a, b = quatNormalize(a), quatNormalize(b)
	dot := quatDot(a, b)
	if dot > 0.9995 {
		var lerp [4]float32
		for i := range lerp {
			lerp[i] = a[i] + (b[i]-a[i])*amount
		}
		return quatNormalize(lerp)
	}
	dot = min(max(dot, -1), 1)
	theta := float32(math.Acos(float64(dot))) * amount
	c, s := float32(math.Cos(float64(theta))), float32(math.Sin(float64(theta)))
	var rel [4]float32
	for i := range rel {
		rel[i] = b[i] - a[i]*dot
	}
	rel = quatNormalize(rel)
	var out [4]float32
	for i := range out {
		out[i] = a[i]*c + rel[i]*s
	}
	return out
}

// refreshMorphs rewrites the vertices of every draw whose node's weights are
// not the ones they were written for, noting their ranges when record is set.
func (s *Stage) refreshMorphs(record bool) {
	for i := range s.morphs {
		m := &s.morphs[i]
		weights := s.Nodes[m.node].Weights
		if equalFloats(weights, m.applied) {
			continue
		}
		copy(m.applied, weights)
		s.writeMorph(m)
		if record {
			s.morphed = append(s.morphed, VertexRange{First: m.first, Count: m.count})
		}
	}
}

func equalFloats(a, b []float32) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// writeMorph writes the positions of a draw for its applied weights: its base
// plus every non-zero weight times its target's delta, as Ikemen GO's vertex
// shader sums them (model.go:1576-1676), and only when the primitive has at
// least as many targets as there are non-zero weights.
// shortcut: Ikemen GO crashes beyond 8 non-zero weights, they are all applied
// here.
func (s *Stage) writeMorph(m *stageMorph) {
	active := 0
	for _, w := range m.applied {
		if w != 0 {
			active++
		}
	}
	useTargets := active > 0 && m.targets >= active
	for v := range m.count {
		out := s.Vertices[(m.first+v)*StageVertexStride+StageVertexPosition:][:3]
		copy(out, m.base[3*v:3*v+3])
		if !useTargets {
			continue
		}
		for k, w := range m.applied {
			if w == 0 || k >= len(m.deltas) || m.deltas[k] == nil {
				continue
			}
			out[0] += w * m.deltas[k][3*v]
			out[1] += w * m.deltas[k][3*v+1]
			out[2] += w * m.deltas[k][3*v+2]
		}
	}
}

// beginAnimations checks the number of animations and makes what the reading
// of each shares: the accessors already read.
func (s *stageReader) beginAnimations() error {
	if len(s.doc.Animations) > MaxStageAnimations {
		return fmt.Errorf("model3d: %d animations exceed MaxStageAnimations %d", len(s.doc.Animations), MaxStageAnimations)
	}
	s.animRead = map[int][]float32{}
	return nil
}

// floats reads an animation accessor, once however many channels share it.
func (s *stageReader) animFloats(idx int, typ string) ([]float32, error) {
	known, ok := s.animRead[idx]
	if ok {
		return known, nil
	}
	acc, err := s.rd.accessor(idx, typ)
	if err != nil {
		return nil, err
	}
	values, err := acc.floats("animation accessor", false)
	if err != nil {
		return nil, err
	}
	s.animRead[idx] = values
	return values, nil
}

// readAnimation reads animation n of the doc into the stage.
func (s *stageReader) readAnimation(n int) error {
	st := s.stage
	spec := s.doc.Animations[n]
	anim := StageAnimation{Enabled: true, LoopCount: -1}
	extras, _ := spec.Extras.(map[string]any)
	loops, isNumber := extras["loopCount"].(float64)
	if isNumber {
		anim.LoopCount = int(loops)
	}
	if extras["enabled"] == "0" || extras["enabled"] == "false" {
		anim.Enabled = false
	}
	inputs := make([][]float32, len(spec.Samplers))
	for i, sampler := range spec.Samplers {
		times, err := s.animFloats(sampler.Input, "SCALAR")
		if err != nil {
			return fmt.Errorf("animation %d sampler %d: %w", n, i, err)
		}
		err = checkTimes(times)
		if err != nil {
			return fmt.Errorf("animation %d sampler %d: %w", n, i, err)
		}
		inputs[i] = times
		anim.Duration = max(anim.Duration, times[len(times)-1])
	}
	if anim.Duration > 0 && anim.Duration < minAnimationSeconds {
		return fmt.Errorf("model3d: animation %d is %g s long, shorter than %g s", n, anim.Duration, minAnimationSeconds)
	}
	for _, c := range spec.Channels {
		if c.Target.Node == nil {
			s.withoutNode++
			continue
		}
		path, known := channelPaths[c.Target.Path]
		if !known {
			continue
		}
		s.channels++
		if s.channels > MaxStageChannels {
			return fmt.Errorf("model3d: more than MaxStageChannels %d animation channels", MaxStageChannels)
		}
		ch, err := s.readChannel(spec.Samplers, inputs, c.Sampler, *c.Target.Node, path, s.animFloats)
		if err != nil {
			return fmt.Errorf("model3d: animation %d: %w", n, err)
		}
		if ch.Size > 0 {
			anim.Channels = append(anim.Channels, ch)
		}
	}
	st.Animations = append(st.Animations, anim)
	return nil
}

// endAnimations notes the channels left out, sets every clock at its start
// and records the morphs at rest.
func (s *stageReader) endAnimations() {
	st := s.stage
	if s.withoutNode > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("%d animation channel(s) without a node (KHR_animation_pointer) are not played", s.withoutNode))
	}
	st.clocks = make([]animClock, len(st.Animations))
	st.rewind()
	st.morphed = make([]VertexRange, 0, len(st.morphs))
	st.refreshMorphs(false)
}

var channelPaths = map[string]ChannelPath{
	"translation": PathTranslation, "rotation": PathRotation, "scale": PathScale, "weights": PathWeights,
}

var pathTypes = [...]string{PathTranslation: "VEC3", PathRotation: "VEC4", PathScale: "VEC3", PathWeights: "SCALAR"}

// checkTimes requires at least one key and keys that increase, so that the
// interpolation never divides by zero.
func checkTimes(times []float32) error {
	for i, t := range times {
		if i > 0 && t <= times[i-1] {
			return errors.New("key times must increase")
		}
	}
	return nil
}

// readChannel builds the channel of sampler idx on a node. A weights channel
// on a node without weights has Size 0 and is left out.
func (s *stageReader) readChannel(samplers []gltfAnimationSampler, inputs [][]float32, idx, node int, path ChannelPath, floats func(int, string) ([]float32, error)) (StageChannel, error) {
	if idx < 0 || idx >= len(samplers) {
		return StageChannel{}, fmt.Errorf("sampler %d out of range", idx)
	}
	if node < 0 || node >= len(s.stage.Nodes) {
		return StageChannel{}, fmt.Errorf("channel on node %d out of range", node)
	}
	sampler := samplers[idx]
	ch := StageChannel{Node: node, Path: path, Times: inputs[idx]}
	switch sampler.Interpolation {
	case "STEP":
		ch.Interpolation = InterpolationStep
	case "CUBICSPLINE":
		ch.Interpolation = InterpolationCubicSpline
	}
	ch.Size = map[ChannelPath]int{PathTranslation: 3, PathRotation: 4, PathScale: 3}[path]
	if path == PathWeights {
		ch.Size = len(s.stage.Nodes[node].Weights)
		if ch.Size == 0 {
			return ch, nil
		}
	}
	values, err := floats(sampler.Output, pathTypes[path])
	if err != nil {
		return StageChannel{}, err
	}
	perKey := ch.Size
	if ch.Interpolation == InterpolationCubicSpline {
		perKey *= 3
	}
	if len(values) != perKey*len(ch.Times) {
		return StageChannel{}, fmt.Errorf("%d values for %d keys of %d floats", len(values), len(ch.Times), perKey)
	}
	ch.Values = values
	return ch, nil
}
