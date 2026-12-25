package model3d

import "math"

// Matrices are 4x4, column-major (glTF order): element (row, col) is m[row+4*col].

var identity = [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}

func mul(a, b *[16]float32) [16]float32 {
	var out [16]float32
	for col := 0; col < 4; col++ {
		for row := 0; row < 4; row++ {
			var sum float32
			for k := 0; k < 4; k++ {
				sum += a[row+4*k] * b[k+4*col]
			}
			out[row+4*col] = sum
		}
	}
	return out
}

// mulTo writes a*b to out, which is neither of them: mul's result, written out
// because a stage multiplies thousands of matrices a tick.
func mulTo(out, a, b *[16]float32) {
	for col := 0; col < 16; col += 4 {
		x, y, z, w := b[col], b[col+1], b[col+2], b[col+3]
		out[col] = a[0]*x + a[4]*y + a[8]*z + a[12]*w
		out[col+1] = a[1]*x + a[5]*y + a[9]*z + a[13]*w
		out[col+2] = a[2]*x + a[6]*y + a[10]*z + a[14]*w
		out[col+3] = a[3]*x + a[7]*y + a[11]*z + a[15]*w
	}
}

// fromTRS builds translation * rotation * scale; q is a unit quaternion (x, y, z, w).
func fromTRS(t [3]float32, q [4]float32, s [3]float32) [16]float32 {
	x, y, z, w := q[0], q[1], q[2], q[3]
	return [16]float32{
		(1 - 2*(y*y+z*z)) * s[0], 2 * (x*y + z*w) * s[0], 2 * (x*z - y*w) * s[0], 0,
		2 * (x*y - z*w) * s[1], (1 - 2*(x*x+z*z)) * s[1], 2 * (y*z + x*w) * s[1], 0,
		2 * (x*z + y*w) * s[2], 2 * (y*z - x*w) * s[2], (1 - 2*(x*x+y*y)) * s[2], 0,
		t[0], t[1], t[2], 1,
	}
}

// toTRS splits an affine matrix. shortcut: shear and negative scale are not
// handled, upgrade when a model needs them.
func toTRS(m [16]float32) (t [3]float32, q [4]float32, s [3]float32) {
	t = [3]float32{m[12], m[13], m[14]}
	for c := 0; c < 3; c++ {
		s[c] = float32(math.Sqrt(float64(m[4*c]*m[4*c] + m[4*c+1]*m[4*c+1] + m[4*c+2]*m[4*c+2])))
	}
	if s[0] == 0 || s[1] == 0 || s[2] == 0 {
		return t, [4]float32{0, 0, 0, 1}, s
	}
	r00, r10, r20 := m[0]/s[0], m[1]/s[0], m[2]/s[0]
	r01, r11, r21 := m[4]/s[1], m[5]/s[1], m[6]/s[1]
	r02, r12, r22 := m[8]/s[2], m[9]/s[2], m[10]/s[2]
	trace := r00 + r11 + r22
	switch {
	case trace > 0:
		k := 2 * float32(math.Sqrt(float64(1+trace)))
		q = [4]float32{(r21 - r12) / k, (r02 - r20) / k, (r10 - r01) / k, k / 4}
	case r00 > r11 && r00 > r22:
		k := 2 * float32(math.Sqrt(float64(1+r00-r11-r22)))
		q = [4]float32{k / 4, (r01 + r10) / k, (r02 + r20) / k, (r21 - r12) / k}
	case r11 > r22:
		k := 2 * float32(math.Sqrt(float64(1+r11-r00-r22)))
		q = [4]float32{(r01 + r10) / k, k / 4, (r12 + r21) / k, (r02 - r20) / k}
	default:
		k := 2 * float32(math.Sqrt(float64(1+r22-r00-r11)))
		q = [4]float32{(r02 + r20) / k, (r12 + r21) / k, k / 4, (r10 - r01) / k}
	}
	return t, q, s
}

// normalize scales q to unit length; false when q is zero.
func normalize(q [4]float32) ([4]float32, bool) {
	length := float32(math.Sqrt(float64(q[0]*q[0] + q[1]*q[1] + q[2]*q[2] + q[3]*q[3])))
	if length == 0 {
		return q, false
	}
	return [4]float32{q[0] / length, q[1] / length, q[2] / length, q[3] / length}, true
}

// slerp interpolates along the shortest arc and returns a unit quaternion.
func slerp(a, b [4]float32, f float32) [4]float32 {
	dot := a[0]*b[0] + a[1]*b[1] + a[2]*b[2] + a[3]*b[3]
	if dot < 0 {
		dot = -dot
		b = [4]float32{-b[0], -b[1], -b[2], -b[3]}
	}
	wa, wb := 1-f, f
	if dot < 0.9995 {
		angle := math.Acos(float64(dot))
		sin := math.Sin(angle)
		wa = float32(math.Sin(float64(1-f)*angle) / sin)
		wb = float32(math.Sin(float64(f)*angle) / sin)
	}
	out := [4]float32{wa*a[0] + wb*b[0], wa*a[1] + wb*b[1], wa*a[2] + wb*b[2], wa*a[3] + wb*b[3]}
	unit, _ := normalize(out)
	return unit
}
