package model3d

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
)

const (
	glbMagic     = 0x46546C67
	chunkJSON    = 0x4E4F534A
	chunkBIN     = 0x004E4942
	glbHeaderLen = 12
)

// splitGLB returns the JSON chunk and the BIN chunk (nil when absent).
func splitGLB(data []byte) (jsonChunk, bin []byte, err error) {
	if len(data) < glbHeaderLen {
		return nil, nil, errors.New("model3d: file shorter than a glb header")
	}
	if binary.LittleEndian.Uint32(data) != glbMagic {
		return nil, nil, errors.New("model3d: not a glb file (bad magic)")
	}
	version := binary.LittleEndian.Uint32(data[4:])
	if version != 2 {
		return nil, nil, fmt.Errorf("model3d: glb version %d, want 2", version)
	}
	length := uint64(binary.LittleEndian.Uint32(data[8:]))
	if length < glbHeaderLen || length > uint64(len(data)) {
		return nil, nil, fmt.Errorf("model3d: glb header length %d outside 12..%d", length, len(data))
	}
	rest := data[glbHeaderLen:length]
	for i := 0; len(rest) > 0; i++ {
		kind, payload, next, err := nextChunk(rest)
		if err != nil {
			return nil, nil, err
		}
		rest = next
		switch {
		case i == 0 && kind != chunkJSON:
			return nil, nil, errors.New("model3d: first glb chunk is not JSON")
		case i == 0:
			jsonChunk = payload
		case i == 1 && kind == chunkBIN:
			bin = payload
		}
	}
	if jsonChunk == nil {
		return nil, nil, errors.New("model3d: glb has no JSON chunk")
	}
	return jsonChunk, bin, nil
}

func nextChunk(rest []byte) (kind uint32, payload, next []byte, err error) {
	if len(rest) < 8 {
		return 0, nil, nil, errors.New("model3d: truncated glb chunk header")
	}
	size := uint64(binary.LittleEndian.Uint32(rest))
	kind = binary.LittleEndian.Uint32(rest[4:])
	if size > uint64(len(rest)-8) {
		return 0, nil, nil, fmt.Errorf("model3d: glb chunk of %d bytes exceeds the %d bytes left", size, len(rest)-8)
	}
	end := 8 + size
	// Chunks are padded to 4 bytes; the last one may omit the padding.
	next = rest[end:]
	skip := (4 - end%4) % 4
	if skip > uint64(len(next)) {
		skip = uint64(len(next))
	}
	return kind, rest[8:end], next[skip:], nil
}

// The glTF JSON subset this package reads.
type gltf struct {
	Buffers     []gltfBuffer     `json:"buffers"`
	BufferViews []gltfBufferView `json:"bufferViews"`
	Accessors   []gltfAccessor   `json:"accessors"`
	Nodes       []gltfNode       `json:"nodes"`
	Skins       []gltfSkin       `json:"skins"`
	Meshes      []gltfMesh       `json:"meshes"`
	Materials   []gltfMaterial   `json:"materials"`
	Textures    []gltfTexture    `json:"textures"`
	Images      []gltfImage      `json:"images"`
	Animations  []gltfAnimation  `json:"animations"`
	Scenes      []gltfScene      `json:"scenes"`
	Samplers    []gltfSampler    `json:"samplers"`
	Scene       *int             `json:"scene"`
	Extensions  struct {
		Character *gltfCharacter `json:"OPENKAKUTOU_character"`
		Variants  *struct {
			Variants []struct {
				Name string `json:"name"`
			} `json:"variants"`
		} `json:"KHR_materials_variants"`
	} `json:"extensions"`
}

type gltfCharacter struct {
	Version      *int      `json:"version"`
	Scale        *float32  `json:"scale"`
	GroundOrigin []float32 `json:"groundOrigin"`
	RootBone     string    `json:"rootBone"`
	// Cartoon asks for flat tones and a black line around the body.
	Cartoon *struct {
		Outline float32 `json:"outline"`
	} `json:"cartoon"`
}

type gltfBuffer struct {
	ByteLength int    `json:"byteLength"`
	URI        string `json:"uri"`
}

type gltfBufferView struct {
	Buffer     int `json:"buffer"`
	ByteOffset int `json:"byteOffset"`
	ByteLength int `json:"byteLength"`
	ByteStride int `json:"byteStride"`
}

type gltfAccessor struct {
	BufferView    *int             `json:"bufferView"`
	ByteOffset    int              `json:"byteOffset"`
	ComponentType int              `json:"componentType"`
	Normalized    bool             `json:"normalized"`
	Count         int              `json:"count"`
	Type          string           `json:"type"`
	Sparse        *json.RawMessage `json:"sparse"`
}

type gltfNode struct {
	Name        string    `json:"name"`
	Children    []int     `json:"children"`
	Skin        *int      `json:"skin"`
	Mesh        *int      `json:"mesh"`
	Matrix      []float32 `json:"matrix"`
	Translation []float32 `json:"translation"`
	Rotation    []float32 `json:"rotation"`
	Scale       []float32 `json:"scale"`
	Weights     []float32 `json:"weights"`
	Extras      struct {
		Trans       string   `json:"trans"`
		LayerNumber *float64 `json:"layerNumber"`
	} `json:"extras"`
}

type gltfScene struct {
	Nodes []int `json:"nodes"`
}

type gltfSampler struct {
	MagFilter int `json:"magFilter"`
	MinFilter int `json:"minFilter"`
	WrapS     int `json:"wrapS"`
	WrapT     int `json:"wrapT"`
}

type gltfSkin struct {
	InverseBindMatrices *int  `json:"inverseBindMatrices"`
	Joints              []int `json:"joints"`
}

type gltfMesh struct {
	Primitives []gltfPrimitive `json:"primitives"`
	Weights    []float32       `json:"weights"`
}

type gltfPrimitive struct {
	Attributes map[string]int   `json:"attributes"`
	Indices    *int             `json:"indices"`
	Material   *int             `json:"material"`
	Mode       *int             `json:"mode"`
	Targets    []map[string]int `json:"targets"`
	Extensions struct {
		Variants *struct {
			Mappings []struct {
				Variants []int `json:"variants"`
				Material int   `json:"material"`
			} `json:"mappings"`
		} `json:"KHR_materials_variants"`
	} `json:"extensions"`
}

type gltfMaterial struct {
	Name        string   `json:"name"`
	AlphaMode   string   `json:"alphaMode"`
	AlphaCutoff *float32 `json:"alphaCutoff"`
	DoubleSided bool     `json:"doubleSided"`
	PBR         *struct {
		BaseColorFactor  []float32 `json:"baseColorFactor"`
		BaseColorTexture *struct {
			Index      int `json:"index"`
			Extensions struct {
				Transform *struct {
					Offset   []float32 `json:"offset"`
					Rotation float32   `json:"rotation"`
					Scale    []float32 `json:"scale"`
				} `json:"KHR_texture_transform"`
			} `json:"extensions"`
		} `json:"baseColorTexture"`
	} `json:"pbrMetallicRoughness"`
}

type gltfTexture struct {
	Source  *int `json:"source"`
	Sampler *int `json:"sampler"`
}

type gltfImage struct {
	BufferView *int   `json:"bufferView"`
	URI        string `json:"uri"`
}

type gltfAnimationSampler struct {
	Input         int    `json:"input"`
	Output        int    `json:"output"`
	Interpolation string `json:"interpolation"`
}

type gltfAnimation struct {
	Name     string                 `json:"name"`
	Extras   any                    `json:"extras"`
	Samplers []gltfAnimationSampler `json:"samplers"`
	Channels []struct {
		Sampler int `json:"sampler"`
		Target  struct {
			Node *int   `json:"node"`
			Path string `json:"path"`
		} `json:"target"`
	} `json:"channels"`
}
