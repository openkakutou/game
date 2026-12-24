package model3d

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	typeI8  = 5120
	typeU8  = 5121
	typeI16 = 5122
	typeU16 = 5123
	typeU32 = 5125
	typeF32 = 5126
)

var typeComponents = map[string]int{"SCALAR": 1, "VEC2": 2, "VEC3": 3, "VEC4": 4, "MAT4": 16}

func componentSize(ctype int) int {
	switch ctype {
	case typeI8, typeU8:
		return 1
	case typeI16, typeU16:
		return 2
	case typeU32, typeF32:
		return 4
	}
	return 0
}

// accessor is a bounds-checked view on the binary buffer: every element
// i < count and component c < comps is inside data.
type accessor struct {
	data       []byte
	stride     int
	count      int
	comps      int
	ctype      int
	normalized bool
}

// reader resolves accessors against the single glb buffer.
type reader struct {
	doc    *gltf
	buffer []byte
}

func newReader(doc *gltf, bin []byte) (*reader, error) {
	r := &reader{doc: doc}
	if len(doc.Buffers) == 0 {
		return r, nil
	}
	first := doc.Buffers[0]
	if first.URI != "" {
		return nil, fmt.Errorf("model3d: buffer 0 has a uri, only the glb binary chunk is supported")
	}
	if first.ByteLength < 0 || first.ByteLength > len(bin) {
		return nil, fmt.Errorf("model3d: buffer 0 declares %d bytes, the binary chunk holds %d", first.ByteLength, len(bin))
	}
	r.buffer = bin[:first.ByteLength]
	return r, nil
}

// accessor returns the accessor idx, which must have the given glTF type.
func (r *reader) accessor(idx int, typ string) (accessor, error) {
	if idx < 0 || idx >= len(r.doc.Accessors) {
		return accessor{}, fmt.Errorf("model3d: accessor %d out of range (%d accessors)", idx, len(r.doc.Accessors))
	}
	spec := r.doc.Accessors[idx]
	comps := typeComponents[typ]
	csize := componentSize(spec.ComponentType)
	switch {
	case spec.Type != typ:
		return accessor{}, fmt.Errorf("model3d: accessor %d has type %q, want %q", idx, spec.Type, typ)
	case csize == 0:
		return accessor{}, fmt.Errorf("model3d: accessor %d has unknown component type %d", idx, spec.ComponentType)
	case spec.Sparse != nil:
		return accessor{}, fmt.Errorf("model3d: accessor %d is sparse, which is not supported", idx)
	case spec.BufferView == nil:
		return accessor{}, fmt.Errorf("model3d: accessor %d has no bufferView", idx)
	case spec.Count < 1:
		return accessor{}, fmt.Errorf("model3d: accessor %d has count %d", idx, spec.Count)
	case spec.ByteOffset < 0:
		return accessor{}, fmt.Errorf("model3d: accessor %d has a negative byteOffset", idx)
	}
	view, err := r.bufferView(*spec.BufferView)
	if err != nil {
		return accessor{}, fmt.Errorf("model3d: accessor %d: %w", idx, err)
	}
	elem := comps * csize
	stride := elem
	if view.stride != 0 {
		stride = view.stride
	}
	if stride < elem {
		return accessor{}, fmt.Errorf("model3d: accessor %d: byteStride %d smaller than an element (%d bytes)", idx, stride, elem)
	}
	// Written to never overflow: count is compared with what fits, not multiplied.
	if spec.ByteOffset > len(view.data)-elem {
		return accessor{}, fmt.Errorf("model3d: accessor %d: first element past the end of its bufferView", idx)
	}
	fits := (len(view.data)-spec.ByteOffset-elem)/stride + 1
	if spec.Count > fits {
		return accessor{}, fmt.Errorf("model3d: accessor %d: %d elements do not fit its bufferView (%d fit)", idx, spec.Count, fits)
	}
	return accessor{
		data:       view.data[spec.ByteOffset:],
		stride:     stride,
		count:      spec.Count,
		comps:      comps,
		ctype:      spec.ComponentType,
		normalized: spec.Normalized,
	}, nil
}

type bufferView struct {
	data   []byte
	stride int
}

func (r *reader) bufferView(idx int) (bufferView, error) {
	if idx < 0 || idx >= len(r.doc.BufferViews) {
		return bufferView{}, fmt.Errorf("bufferView %d out of range (%d bufferViews)", idx, len(r.doc.BufferViews))
	}
	spec := r.doc.BufferViews[idx]
	switch {
	case spec.Buffer != 0:
		return bufferView{}, fmt.Errorf("bufferView %d uses buffer %d, only buffer 0 exists in a glb", idx, spec.Buffer)
	case spec.ByteOffset < 0 || spec.ByteLength < 0 || spec.ByteStride < 0 || spec.ByteStride > 252:
		return bufferView{}, fmt.Errorf("bufferView %d has an invalid offset, length or stride", idx)
	case spec.ByteOffset > len(r.buffer) || spec.ByteLength > len(r.buffer)-spec.ByteOffset:
		return bufferView{}, fmt.Errorf("bufferView %d (offset %d, length %d) exceeds the %d-byte buffer", idx, spec.ByteOffset, spec.ByteLength, len(r.buffer))
	}
	return bufferView{data: r.buffer[spec.ByteOffset : spec.ByteOffset+spec.ByteLength], stride: spec.ByteStride}, nil
}

func (a accessor) component(i, c int) []byte {
	return a.data[i*a.stride+c*componentSize(a.ctype):]
}

// float reads a component as float32; integer types are only valid when normalized.
func (a accessor) float(i, c int) float32 {
	b := a.component(i, c)
	switch a.ctype {
	case typeU8:
		return float32(b[0]) / 255
	case typeU16:
		return float32(binary.LittleEndian.Uint16(b)) / 65535
	}
	return math.Float32frombits(binary.LittleEndian.Uint32(b))
}

func (a accessor) uint(i, c int) uint32 {
	b := a.component(i, c)
	switch a.ctype {
	case typeU8:
		return uint32(b[0])
	case typeU16:
		return uint32(binary.LittleEndian.Uint16(b))
	}
	return binary.LittleEndian.Uint32(b)
}

// floats reads every component as finite float32. Integer components are
// accepted only when normalizedOK is set and the accessor is normalized
// (unsigned 8 or 16 bits).
func (a accessor) floats(name string, normalizedOK bool) ([]float32, error) {
	isFloat := a.ctype == typeF32
	isNormInt := normalizedOK && a.normalized && (a.ctype == typeU8 || a.ctype == typeU16)
	if !isFloat && !isNormInt {
		return nil, fmt.Errorf("model3d: %s has component type %d (normalized %t), unsupported", name, a.ctype, a.normalized)
	}
	out := make([]float32, a.count*a.comps)
	if isFloat {
		// The usual case, read without the per-component dispatch: a float32
		// is finite unless its exponent bits are all ones.
		for i := 0; i < a.count; i++ {
			row := a.data[i*a.stride:]
			for c := 0; c < a.comps; c++ {
				bits := binary.LittleEndian.Uint32(row[4*c:])
				if bits&0x7f800000 == 0x7f800000 {
					return nil, fmt.Errorf("model3d: %s holds a non-finite value", name)
				}
				out[i*a.comps+c] = math.Float32frombits(bits)
			}
		}
		return out, nil
	}
	for i := 0; i < a.count; i++ {
		for c := 0; c < a.comps; c++ {
			out[i*a.comps+c] = a.float(i, c)
		}
	}
	return out, nil
}

// uints reads unsigned integer components of the listed types.
func (a accessor) uints(name string, types ...int) ([]uint32, error) {
	ok := false
	for _, t := range types {
		ok = ok || t == a.ctype
	}
	if !ok {
		return nil, fmt.Errorf("model3d: %s has component type %d, unsupported", name, a.ctype)
	}
	out := make([]uint32, a.count*a.comps)
	for i := 0; i < a.count; i++ {
		for c := 0; c < a.comps; c++ {
			out[i*a.comps+c] = a.uint(i, c)
		}
	}
	return out, nil
}
