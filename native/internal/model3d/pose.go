package model3d

// Pose holds the scratch space of the sampler, sized once so that Sample
// allocates nothing. A Pose belongs to one Model and is not safe for
// concurrent use.
type Pose struct {
	model *Model
	t     [][3]float32
	r     [][4]float32
	s     [][3]float32
	world [][16]float32
	skin  []float32
}

// NewPose allocates the scratch space for sampling m.
func (m *Model) NewPose() *Pose {
	return &Pose{
		model: m,
		t:     make([][3]float32, len(m.nodes)),
		r:     make([][4]float32, len(m.nodes)),
		s:     make([][3]float32, len(m.nodes)),
		world: make([][16]float32, len(m.nodes)),
		skin:  make([]float32, 12*len(m.jointNodes)),
	}
}

// Sample poses the skeleton at tick/60 s of a clip (from Model.Clip). A tick
// past the clip's end holds its last pose; an unknown clip gives the rest
// pose. The X and Z translation of the root bone is discarded: movement
// belongs to the state machine.
func (p *Pose) Sample(clip int, tick int) {
	m := p.model
	for i := range m.nodes {
		p.t[i], p.r[i], p.s[i] = m.nodes[i].t, m.nodes[i].r, m.nodes[i].s
	}
	if clip >= 0 && clip < len(m.clips) {
		p.applyClip(&m.clips[clip], float32(tick)/60)
	}
	root := m.rootBone
	p.t[root][0], p.t[root][2] = m.nodes[root].t[0], m.nodes[root].t[2]
	p.composeWorld()
	p.writeSkin()
}

func (p *Pose) applyClip(c *clip, t float32) {
	for i := range c.channels {
		ch := &c.channels[i]
		v := ch.value(t)
		switch ch.path {
		case pathTranslation:
			p.t[ch.node] = [3]float32{v[0], v[1], v[2]}
		case pathRotation:
			p.r[ch.node] = v
		case pathScale:
			p.s[ch.node] = [3]float32{v[0], v[1], v[2]}
		}
	}
}

func (p *Pose) composeWorld() {
	for _, n := range p.model.order {
		local := fromTRS(p.t[n], p.r[n], p.s[n])
		parent := p.model.nodes[n].parent
		if parent < 0 {
			p.world[n] = local
			continue
		}
		p.world[n] = mul(&p.world[parent], &local)
	}
}

func (p *Pose) writeSkin() {
	for j, n := range p.model.jointNodes {
		m := mul(&p.world[n], &p.model.inverseBind[j])
		out := p.skin[12*j : 12*j+12]
		for row := 0; row < 3; row++ {
			for col := 0; col < 4; col++ {
				out[4*row+col] = m[row+4*col]
			}
		}
	}
}

// Skin returns the skin matrices of the last Sample: 12 floats per joint, the
// first 3 rows of the 4x4 matrix world(joint) x inverseBind(joint), row by
// row. The slice is reused by the next Sample.
func (p *Pose) Skin() []float32 {
	return p.skin
}
