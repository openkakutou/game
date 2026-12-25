package model3d

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// jsonBatchBytes is how much of the JSON one step of the stream reads, a
// little more at most: a stage with 4,000 nodes and as many animations is
// decoded in many steps instead of one task of over a second on the web.
const jsonBatchBytes = 32 << 10

// gltfStream decodes the glTF JSON into a gltf one batch of elements at a
// time, to the same result as json.Unmarshal.
type gltfStream struct {
	dec *json.Decoder
	doc *gltf
	// elements decodes one element of the array being read, nil outside one.
	elements func(*json.Decoder) error
	started  bool
	total    int
}

func newGLTFStream(jsonChunk []byte, doc *gltf) *gltfStream {
	return &gltfStream{dec: json.NewDecoder(bytes.NewReader(jsonChunk)), doc: doc, total: len(jsonChunk)}
}

// progress is how much of the JSON is read, from 0 to 1.
func (g *gltfStream) progress() float64 {
	if g.total == 0 {
		return 1
	}
	return float64(g.dec.InputOffset()) / float64(g.total)
}

func arrayOf[T any](dst *[]T) func(*json.Decoder) error {
	*dst = nil
	return func(dec *json.Decoder) error {
		var one T
		err := dec.Decode(&one)
		if err != nil {
			return err
		}
		*dst = append(*dst, one)
		return nil
	}
}

// arrayStarter gives the decoder of the elements of the top-level key's array.
func (g *gltfStream) arrayStarter(key string) func() func(*json.Decoder) error {
	d := g.doc
	switch strings.ToLower(key) {
	case "buffers":
		return func() func(*json.Decoder) error { return arrayOf(&d.Buffers) }
	case "bufferviews":
		return func() func(*json.Decoder) error { return arrayOf(&d.BufferViews) }
	case "accessors":
		return func() func(*json.Decoder) error { return arrayOf(&d.Accessors) }
	case "nodes":
		return func() func(*json.Decoder) error { return arrayOf(&d.Nodes) }
	case "skins":
		return func() func(*json.Decoder) error { return arrayOf(&d.Skins) }
	case "meshes":
		return func() func(*json.Decoder) error { return arrayOf(&d.Meshes) }
	case "materials":
		return func() func(*json.Decoder) error { return arrayOf(&d.Materials) }
	case "textures":
		return func() func(*json.Decoder) error { return arrayOf(&d.Textures) }
	case "images":
		return func() func(*json.Decoder) error { return arrayOf(&d.Images) }
	case "animations":
		return func() func(*json.Decoder) error { return arrayOf(&d.Animations) }
	case "scenes":
		return func() func(*json.Decoder) error { return arrayOf(&d.Scenes) }
	case "samplers":
		return func() func(*json.Decoder) error { return arrayOf(&d.Samplers) }
	}
	return nil
}

// step reads about jsonBatchBytes more of the JSON and says whether the whole
// document is read.
func (g *gltfStream) step() (bool, error) {
	if !g.started {
		g.started = true
		return false, g.expect(json.Delim('{'))
	}
	if g.elements != nil {
		return false, g.stepArray()
	}
	if !g.dec.More() {
		return true, g.finish()
	}
	return false, g.stepKey()
}

func (g *gltfStream) expect(want json.Delim) error {
	token, err := g.dec.Token()
	if err != nil {
		return fmt.Errorf("model3d: glTF JSON: %w", err)
	}
	if token != want {
		return fmt.Errorf("model3d: glTF JSON: %v where %v was expected", token, want)
	}
	return nil
}

func (g *gltfStream) finish() error {
	err := g.expect(json.Delim('}'))
	if err != nil {
		return err
	}
	_, err = g.dec.Token()
	if err != io.EOF {
		return fmt.Errorf("model3d: glTF JSON: data after the document")
	}
	return nil
}

func (g *gltfStream) stepArray() error {
	start := g.dec.InputOffset()
	for g.dec.More() {
		if g.dec.InputOffset()-start >= jsonBatchBytes {
			return nil
		}
		err := g.elements(g.dec)
		if err != nil {
			return fmt.Errorf("model3d: glTF JSON: %w", err)
		}
	}
	g.elements = nil
	return g.expect(json.Delim(']'))
}

func (g *gltfStream) stepKey() error {
	token, err := g.dec.Token()
	if err != nil {
		return fmt.Errorf("model3d: glTF JSON: %w", err)
	}
	key, _ := token.(string)
	start := g.arrayStarter(key)
	if start != nil {
		return g.startArray(start)
	}
	var target any = new(json.RawMessage)
	switch strings.ToLower(key) {
	case "scene":
		target = &g.doc.Scene
	case "extensions":
		target = &g.doc.Extensions
	}
	err = g.dec.Decode(target)
	if err != nil {
		return fmt.Errorf("model3d: glTF JSON: %w", err)
	}
	return nil
}

// startArray reads the key's value: null, or the opening of an array whose
// elements the next steps read.
func (g *gltfStream) startArray(start func() func(*json.Decoder) error) error {
	token, err := g.dec.Token()
	if err != nil {
		return fmt.Errorf("model3d: glTF JSON: %w", err)
	}
	if token == nil {
		return nil
	}
	if token != json.Delim('[') {
		return fmt.Errorf("model3d: glTF JSON: %v where an array was expected", token)
	}
	g.elements = start()
	return nil
}
