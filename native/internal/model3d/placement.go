package model3d

// Placement returns the column-major 4x4 matrix that maps glTF model space to
// character (view) space, where Y points down: it moves groundOrigin to the
// origin, turns the model 180 degrees about the vertical axis when facing is
// negative (a rotation, never a mirror), scales by the model's scale, flips Y and moves the model to (x, y). The
// renderer adds the orthographic projection. The Y flip reverses the triangle winding, so
// the renderer must treat clockwise triangles as front faces (or not cull).
func (m *Model) Placement(facing int, x, y float64) [16]float32 {
	return m.PlacementZoomed(facing, x, y, 1)
}

// PlacementZoomed is Placement with the model scaled by zoom as well, on all
// three axes: the camera's zoom, whose centre the caller has already moved
// (x, y) to.
func (m *Model) PlacementZoomed(facing int, x, y, zoom float64) [16]float32 {
	s := float64(m.Scale) * zoom
	turn := 1.0
	if facing < 0 {
		turn = -1
	}
	g := m.GroundOrigin
	// Rows of the matrix: x' = x + s*turn*(px-gx), y' = y - s*(py-gy), z' = s*turn*(pz-gz).
	return [16]float32{
		float32(s * turn), 0, 0, 0,
		0, float32(-s), 0, 0,
		0, 0, float32(s * turn), 0,
		float32(x - s*turn*float64(g[0])), float32(y + s*float64(g[1])), float32(-s * turn * float64(g[2])), 1,
	}
}
