package model3d

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

func floatAccessor(stride, comps int, values ...float32) accessor {
	data := make([]byte, 0, len(values)*4)
	for _, v := range values {
		data = binary.LittleEndian.AppendUint32(data, math.Float32bits(v))
	}
	return accessor{data: data, stride: stride, comps: comps, count: len(values) / comps, ctype: typeF32}
}

func TestAccessorFloats_ReadsPackedAndStridedFloats(t *testing.T) {
	packed := floatAccessor(8, 2, 1, 2, 3.5, -4)
	got, err := packed.floats("TEST", false)
	if err != nil || len(got) != 4 || got[0] != 1 || got[1] != 2 || got[2] != 3.5 || got[3] != -4 {
		t.Errorf("packed = %v, %v", got, err)
	}
	// Two vec2 a row of 16 bytes, the second half of each row not read.
	strided := floatAccessor(16, 2, 7, 8, 100, 101, 9, 10, 102, 103)
	strided.count = 2
	got, err = strided.floats("TEST", false)
	if err != nil || len(got) != 4 || got[0] != 7 || got[1] != 8 || got[2] != 9 || got[3] != 10 {
		t.Errorf("strided = %v, %v", got, err)
	}
}

func TestAccessorFloats_RefusesNaNAndInfinity(t *testing.T) {
	for _, bad := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		_, err := floatAccessor(4, 1, 1, bad).floats("POSITION", false)
		if err == nil || !strings.Contains(err.Error(), "POSITION holds a non-finite value") {
			t.Errorf("%v: error %v, want the non-finite one", bad, err)
		}
	}
}
