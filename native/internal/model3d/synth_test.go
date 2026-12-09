package model3d

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"testing"
)

// builder assembles a glb from JSON-like maps and a binary buffer.
type builder struct {
	bin       []byte
	views     []any
	accessors []any
}

func (b *builder) add(data []byte, ctype int, typ string, count int, extra map[string]any) int {
	for len(b.bin)%4 != 0 {
		b.bin = append(b.bin, 0)
	}
	b.views = append(b.views, map[string]any{"buffer": 0, "byteOffset": len(b.bin), "byteLength": len(data)})
	b.bin = append(b.bin, data...)
	acc := map[string]any{"bufferView": len(b.views) - 1, "componentType": ctype, "count": count, "type": typ}
	for k, v := range extra {
		acc[k] = v
	}
	b.accessors = append(b.accessors, acc)
	return len(b.accessors) - 1
}

func f32s(values ...float32) []byte {
	out := make([]byte, 4*len(values))
	for i, v := range values {
		binary.LittleEndian.PutUint32(out[4*i:], math.Float32bits(v))
	}
	return out
}

func u16s(values ...uint16) []byte {
	out := make([]byte, 2*len(values))
	for i, v := range values {
		binary.LittleEndian.PutUint16(out[2*i:], v)
	}
	return out
}

const (
	sqrtHalf = 0.70710678 // sin(45 deg) = cos(45 deg)
	sin225   = 0.38268343 // sin(22.5 deg)
	cos225   = 0.92387953 // cos(22.5 deg)
)

// synthDoc returns the JSON document and binary of a two-joint model: node 0
// "root" (rootBone) with child node 1 "arm" (rest translation (0,1,0)), and a
// mesh node 2 using the skin. Scale 10, groundOrigin (1,2,3). indices is the
// triangle index list.
func synthDoc(indices []uint16) (map[string]any, []byte) {
	b := &builder{}
	pos := b.add(f32s(0, 0, 0, 1, 0, 0, 0, 1, 0), typeF32, "VEC3", 3, nil)
	nor := b.add(f32s(0, 0, 1, 0, 0, 1, 0, 0, 1), typeF32, "VEC3", 3, nil)
	jts := b.add([]byte{0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0}, typeU8, "VEC4", 3, nil)
	wts := b.add(f32s(1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0), typeF32, "VEC4", 3, nil)
	idx := b.add(u16s(indices...), typeU16, "SCALAR", len(indices), nil)
	ibm := b.add(append(f32s(identity[:]...), f32s(identity[:]...)...), typeF32, "MAT4", 2, nil)
	timesA := b.add(f32s(0, 1), typeF32, "SCALAR", 2, nil)
	moveOut := b.add(f32s(0, 0, 0, 2, 4, 6), typeF32, "VEC3", 2, nil)
	timesB := b.add(f32s(0, 0.5, 1), typeF32, "SCALAR", 3, nil)
	stepOut := b.add(f32s(0, 0, 0, 10, 0, 0, 20, 0, 0), typeF32, "VEC3", 3, nil)
	rootOut := b.add(f32s(0, 0, 0, 8, 6, 4), typeF32, "VEC3", 2, nil)
	spinOut := b.add(f32s(0, 0, 0, 1, 0, 0, sqrtHalf, sqrtHalf), typeF32, "VEC4", 2, nil)
	spinNegOut := b.add(f32s(0, 0, 0, 1, 0, 0, -sqrtHalf, -sqrtHalf), typeF32, "VEC4", 2, nil)
	timesC := b.add(f32s(1, 2), typeF32, "SCALAR", 2, nil)
	lateOut := b.add(f32s(4, 0, 0, 8, 0, 0), typeF32, "VEC3", 2, nil)

	sampler := func(in, out int, interp string) map[string]any {
		return map[string]any{"input": in, "output": out, "interpolation": interp}
	}
	anim := func(name string, node int, path string, in, out int, interp string) map[string]any {
		return map[string]any{
			"name":     name,
			"samplers": []any{sampler(in, out, interp)},
			"channels": []any{map[string]any{"sampler": 0, "target": map[string]any{"node": node, "path": path}}},
		}
	}
	doc := map[string]any{
		"asset":       map[string]any{"version": "2.0"},
		"buffers":     []any{map[string]any{"byteLength": len(b.bin)}},
		"bufferViews": b.views,
		"accessors":   b.accessors,
		"nodes": []any{
			map[string]any{"name": "root", "children": []any{1}},
			map[string]any{"name": "arm", "translation": []any{0, 1, 0}},
			map[string]any{"name": "body", "mesh": 0, "skin": 0},
		},
		"skins": []any{map[string]any{"joints": []any{0, 1}, "inverseBindMatrices": ibm}},
		"meshes": []any{map[string]any{"primitives": []any{map[string]any{
			"attributes": map[string]any{"POSITION": pos, "NORMAL": nor, "JOINTS_0": jts, "WEIGHTS_0": wts},
			"indices":    idx,
			"material":   0,
			"extensions": map[string]any{"KHR_materials_variants": map[string]any{
				"mappings": []any{map[string]any{"variants": []any{1}, "material": 1}},
			}},
		}}}},
		"materials": []any{
			map[string]any{"name": "base", "pbrMetallicRoughness": map[string]any{"baseColorFactor": []any{1, 0, 0, 1}}},
			map[string]any{"name": "blue"},
		},
		"animations": []any{
			anim("slide", 1, "translation", timesA, moveOut, "LINEAR"),
			anim("", 1, "translation", timesA, moveOut, "LINEAR"),
			anim("step", 1, "translation", timesB, stepOut, "STEP"),
			anim("rootmove", 0, "translation", timesA, rootOut, "LINEAR"),
			anim("spin", 1, "rotation", timesA, spinOut, "LINEAR"),
			anim("spinneg", 1, "rotation", timesA, spinNegOut, "LINEAR"),
			anim("late", 1, "translation", timesC, lateOut, "LINEAR"),
		},
		"extensions": map[string]any{
			"OPENKAKUTOU_character": map[string]any{
				"version": 1, "scale": 10, "groundOrigin": []any{1, 2, 3}, "rootBone": "root",
			},
			"KHR_materials_variants": map[string]any{"variants": []any{map[string]any{"name": "pal1"}, map[string]any{"name": "PAL2"}}},
		},
	}
	return doc, b.bin
}

// assemble writes a glb container around doc and bin.
func assemble(t testing.TB, doc map[string]any, bin []byte) []byte {
	t.Helper()
	js, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	for len(js)%4 != 0 {
		js = append(js, ' ')
	}
	for len(bin)%4 != 0 {
		bin = append(bin, 0)
	}
	out := make([]byte, 12)
	binary.LittleEndian.PutUint32(out, glbMagic)
	binary.LittleEndian.PutUint32(out[4:], 2)
	chunk := func(kind uint32, payload []byte) {
		head := make([]byte, 8)
		binary.LittleEndian.PutUint32(head, uint32(len(payload)))
		binary.LittleEndian.PutUint32(head[4:], kind)
		out = append(out, head...)
		out = append(out, payload...)
	}
	chunk(chunkJSON, js)
	chunk(chunkBIN, bin)
	binary.LittleEndian.PutUint32(out[8:], uint32(len(out)))
	return out
}

func synthGLB(t testing.TB) []byte {
	t.Helper()
	doc, bin := synthDoc([]uint16{0, 1, 2})
	return assemble(t, doc, bin)
}

func synthModel(t testing.TB) *Model {
	t.Helper()
	m, err := Parse(synthGLB(t))
	if err != nil {
		t.Fatal(err)
	}
	return m
}
