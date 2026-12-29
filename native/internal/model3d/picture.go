package model3d

import "math"

// Picture is the frame a model is drawn in to be shown as a sprite is: seen from the side, facing right, it holds the
// model in every pose of its clips. Its numbers are in character-space units: its size, and where the character's axis
// is in it, from its top left corner.
type Picture struct {
	W, H         int
	AxisX, AxisY int
	// depth is how far from the axis the model goes, toward the viewer or away.
	depth float32
}

// maxReach bounds how far from its axis a model is measured: a clip may throw a bone anywhere.
const maxReach = 1 << 16

// Picture is the frame of m, the same for every pose.
func (m *Model) Picture() Picture { return m.picture }

// PictureMatrix is the column-major matrix that puts a point of the model on its picture, in clip coordinates whose
// first row (y = -1) is the picture's top, a nearer point having a smaller depth. A character facing left is seen from
// behind: its picture is that of the model turned by 180 degrees, mirrored, because a sprite is mirrored when it is
// drawn facing left. The model itself is thus turned, never mirrored.
func (m *Model) PictureMatrix(behind bool) [16]float32 {
	p := m.picture
	toward := float32(1)
	if behind {
		toward = -1
	}
	x, y, z := 2*m.Scale/float32(p.W), -2*m.Scale/float32(p.H), -toward*m.Scale/p.depth
	g := m.GroundOrigin
	left := 2*float32(p.AxisX)/float32(p.W) - 1
	top := 2*float32(p.AxisY)/float32(p.H) - 1
	return [16]float32{
		x, 0, 0, 0,
		0, y, 0, 0,
		0, 0, z, 0,
		left - x*g[0], top - y*g[1], -z * g[2], 1,
	}
}

// reach is the box of what a joint holds, in the model's rest space.
type reach struct {
	held      bool
	low, high [3]float32
}

// reaches is the reach of every joint. A vertex held by several joints is between the places they give it, so the
// boxes, moved by their joints, hold every vertex.
func (m *Model) reaches() []reach {
	out := make([]reach, len(m.jointNodes))
	for i := range m.Primitives {
		p := &m.Primitives[i]
		for v := range len(p.Positions) / 3 {
			at := p.Positions[3*v : 3*v+3]
			for k := range 4 {
				if p.Weights[4*v+k] == 0 {
					continue
				}
				out[p.Joints[4*v+k]].include(at)
			}
		}
	}
	return out
}

func (r *reach) include(at []float32) {
	if !r.held {
		r.held = true
		copy(r.low[:], at)
		copy(r.high[:], at)
		return
	}
	for axis, value := range at {
		r.low[axis] = min(r.low[axis], value)
		r.high[axis] = max(r.high[axis], value)
	}
}

// measure finds the picture that holds the model in every tick of every clip, and at rest.
func (m *Model) measure() Picture {
	reaches := m.reaches()
	var all reach
	pose := m.NewPose()
	pose.Sample(-1, 0)
	all.includePose(reaches, pose.Skin())
	for i := range m.clips {
		for tick := range int(math.Ceil(float64(min(m.clips[i].length(), maxClipSeconds))*60)) + 1 {
			pose.Sample(i, tick)
			all.includePose(reaches, pose.Skin())
		}
	}
	left, right := m.extent(all, 0)
	bottom, top := m.extent(all, 1)
	back, front := m.extent(all, 2)
	return Picture{
		W: max(left+right, 1), H: max(bottom+top, 1),
		AxisX: left, AxisY: top,
		depth: float32(max(back, front, 1)) + outlineBack*m.Outline*m.Scale,
	}
}

// maxClipSeconds is how much of a clip measure looks at.
const maxClipSeconds = 60

// extent is how far all goes before and after the ground origin along axis, in whole character-space units.
func (m *Model) extent(all reach, axis int) (before, after int) {
	side := func(distance float32) int {
		units := math.Ceil(float64((distance + m.Outline) * m.Scale))
		return int(min(max(units, 0), maxReach))
	}
	return side(m.GroundOrigin[axis] - all.low[axis]), side(all.high[axis] - m.GroundOrigin[axis])
}

// includePose adds the joints' boxes, moved by skin (Pose.Skin).
func (r *reach) includePose(reaches []reach, skin []float32) {
	for j := range reaches {
		held := &reaches[j]
		if !held.held {
			continue
		}
		var low, high [3]float32
		for row := range 3 {
			e := skin[12*j+4*row : 12*j+4*row+4]
			middle, half := e[3], float32(0)
			for column := range 3 {
				middle += e[column] * (held.low[column] + held.high[column]) / 2
				half += float32(math.Abs(float64(e[column]))) * (held.high[column] - held.low[column]) / 2
			}
			low[row], high[row] = middle-half, middle+half
		}
		r.include(low[:])
		r.include(high[:])
	}
}

// length is the time of the last key of the clip, in seconds.
func (c *clip) length() float32 {
	longest := float32(0)
	for i := range c.channels {
		times := c.channels[i].times
		if len(times) > 0 {
			longest = max(longest, times[len(times)-1])
		}
	}
	return longest
}
