package model3d

import (
	"fmt"
)

type pathKind int

const (
	pathTranslation pathKind = iota
	pathRotation
	pathScale
)

type channel struct {
	node   int
	path   pathKind
	step   bool
	times  []float32 // seconds, non-decreasing
	values []float32 // 3 per key (translation, scale) or 4 (rotation)
}

type clip struct {
	name     string
	channels []channel
}

// readClips reads the named animations; unnamed ones cannot be referenced
// from an .air file and are left out. Channels that do not move a node
// (weights) are ignored.
func (m *Model) readClips(doc *gltf, rd *reader) error {
	for i, spec := range doc.Animations {
		if spec.Name == "" {
			continue
		}
		c := clip{name: spec.Name}
		for j := range spec.Channels {
			ch, ok, err := m.readChannel(doc, rd, i, j)
			if err != nil {
				return fmt.Errorf("model3d: animation %q: %w", spec.Name, err)
			}
			if ok {
				c.channels = append(c.channels, ch)
			}
		}
		m.clips = append(m.clips, c)
	}
	return nil
}

func (m *Model) readChannel(doc *gltf, rd *reader, animIdx, chIdx int) (channel, bool, error) {
	anim := doc.Animations[animIdx]
	spec := anim.Channels[chIdx]
	var ch channel
	var typ string
	switch spec.Target.Path {
	case "translation":
		ch.path, typ = pathTranslation, "VEC3"
	case "rotation":
		ch.path, typ = pathRotation, "VEC4"
	case "scale":
		ch.path, typ = pathScale, "VEC3"
	default:
		return ch, false, nil
	}
	if spec.Target.Node == nil {
		return ch, false, nil
	}
	ch.node = *spec.Target.Node
	if ch.node < 0 || ch.node >= len(m.nodes) {
		return ch, false, fmt.Errorf("channel %d targets node %d out of range", chIdx, ch.node)
	}
	if spec.Sampler < 0 || spec.Sampler >= len(anim.Samplers) {
		return ch, false, fmt.Errorf("channel %d uses sampler %d out of range", chIdx, spec.Sampler)
	}
	sampler := anim.Samplers[spec.Sampler]
	switch sampler.Interpolation {
	case "", "LINEAR":
	case "STEP":
		ch.step = true
	default:
		return ch, false, fmt.Errorf("interpolation %s is not supported, bake the animation to LINEAR or STEP keys", sampler.Interpolation)
	}
	input, err := rd.accessor(sampler.Input, "SCALAR")
	if err != nil {
		return ch, false, err
	}
	output, err := rd.accessor(sampler.Output, typ)
	if err != nil {
		return ch, false, err
	}
	if input.count != output.count {
		return ch, false, fmt.Errorf("sampler has %d times for %d values", input.count, output.count)
	}
	ch.times, err = input.floats("animation input", false)
	if err != nil {
		return ch, false, err
	}
	for k := 1; k < len(ch.times); k++ {
		if ch.times[k] < ch.times[k-1] {
			return ch, false, fmt.Errorf("sampler times are not sorted")
		}
	}
	ch.values, err = output.floats("animation output", false)
	if err != nil {
		return ch, false, err
	}
	if ch.path == pathRotation {
		err = normalizeKeys(ch.values)
	}
	return ch, true, err
}

func normalizeKeys(values []float32) error {
	for k := 0; k < len(values); k += 4 {
		q, ok := normalize([4]float32{values[k], values[k+1], values[k+2], values[k+3]})
		if !ok {
			return fmt.Errorf("rotation key %d is a zero quaternion", k/4)
		}
		copy(values[k:k+4], q[:])
	}
	return nil
}

// value samples the channel at time t (seconds): the first key before it, the
// last key after it, STEP holds and LINEAR interpolates. Rotations slerp.
func (ch *channel) value(t float32) (out [4]float32) {
	comps := 3
	if ch.path == pathRotation {
		comps = 4
	}
	last := len(ch.times) - 1
	if t <= ch.times[0] {
		copy(out[:], ch.values[:comps])
		return out
	}
	if t >= ch.times[last] {
		copy(out[:], ch.values[last*comps:last*comps+comps])
		return out
	}
	// Binary search for the key i with times[i] <= t < times[i+1].
	lo, hi := 0, last
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if ch.times[mid] <= t {
			lo = mid
		} else {
			hi = mid
		}
	}
	a := ch.values[lo*comps : lo*comps+comps]
	if ch.step {
		copy(out[:], a)
		return out
	}
	b := ch.values[(lo+1)*comps : (lo+1)*comps+comps]
	f := (t - ch.times[lo]) / (ch.times[lo+1] - ch.times[lo])
	if ch.path == pathRotation {
		return slerp([4]float32{a[0], a[1], a[2], a[3]}, [4]float32{b[0], b[1], b[2], b[3]}, f)
	}
	for c := 0; c < comps; c++ {
		out[c] = a[c] + (b[c]-a[c])*f
	}
	return out
}
