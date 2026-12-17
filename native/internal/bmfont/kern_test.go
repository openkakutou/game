package bmfont

import (
	"bytes"
	"encoding/binary"
	"testing"
	"testing/fstest"

	"golang.org/x/image/font/gofont/goregular"
)

// badKernFont is Go Regular with its gasp table renamed kern, moved to the end
// of the file and made a kern table whose header says two pairs in a subtable
// that has room for none: golang/freetype refuses it with "bad kern table
// length" (issue 8, which stripKernTable works around, font.go:140-173
// @ 54d4148a).
func badKernFont(t *testing.T) []byte {
	t.Helper()
	data := bytes.Clone(goregular.TTF)
	tables := int(binary.BigEndian.Uint16(data[4:6]))
	for i := 0; i < tables; i++ {
		entry := data[12+16*i : 28+16*i]
		if string(entry[:4]) != "gasp" {
			continue
		}
		copy(entry[:4], "kern")
		binary.BigEndian.PutUint32(entry[8:12], uint32(len(data)))
		binary.BigEndian.PutUint32(entry[12:16], 18)
		// version 0, one table; its version 0, length 20, coverage 1, two pairs.
		kern := []byte{0, 0, 0, 1, 0, 0, 0, 20, 0, 1, 0, 2, 0, 0, 0, 0, 0, 0}
		return append(data, kern...)
	}
	t.Fatal("no gasp table to turn into a kern table")
	return nil
}

func TestLoadTrueType_ABadKernTableIsBlankedAsIkemenGODoes(t *testing.T) {
	fsys := fstest.MapFS{
		"sb/Font.def": {Data: []byte(ttfDef)},
		"sb/Font.ttf": {Data: badKernFont(t)},
	}
	f, err := LoadTrueType(fsys, "sb/Font.def", -1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if g := f.Glyph(40, 'A'); g == nil || g.Pixels == nil {
		t.Errorf("glyph A = %+v", g)
	}
}

func TestStripKernTable_EmptiesTheKernEntryAndLeavesTheRest(t *testing.T) {
	in := badKernFont(t)
	out := stripKernTable(in)
	tables := int(binary.BigEndian.Uint16(in[4:6]))
	for i := 0; i < tables; i++ {
		inEntry, outEntry := in[12+16*i:28+16*i], out[12+16*i:28+16*i]
		if string(inEntry[:4]) == "kern" {
			if binary.BigEndian.Uint32(inEntry[12:16]) != 18 || binary.BigEndian.Uint32(outEntry[12:16]) != 0 {
				t.Errorf("kern length %d -> %d, want 18 -> 0", binary.BigEndian.Uint32(inEntry[12:16]), binary.BigEndian.Uint32(outEntry[12:16]))
			}
		} else if !bytes.Equal(inEntry, outEntry) {
			t.Errorf("entry %d (%s) changed", i, inEntry[:4])
		}
	}
	if len(out) != len(in) || bytes.Equal(in, out) {
		t.Error("the input must be copied, not changed, and differ in the kern entry")
	}
}

// A collection starts with "ttcf"; the directory of its first font is at the
// offset the header gives (font.go:145-154).
func TestStripKernTable_FindsTheDirectoryOfAFontCollection(t *testing.T) {
	font := badKernFont(t)
	header := make([]byte, 16)
	copy(header, "ttcf")
	binary.BigEndian.PutUint32(header[12:16], 16)
	out := stripKernTable(append(header, font...))
	tables := int(binary.BigEndian.Uint16(font[4:6]))
	for i := 0; i < tables; i++ {
		if string(font[12+16*i:16+16*i]) == "kern" && binary.BigEndian.Uint32(out[16+12+16*i+12:16+12+16*i+16]) != 0 {
			t.Error("the kern entry of a collection was not emptied")
		}
	}
}

func TestStripKernTable_ReturnsATruncatedFontAsItIs(t *testing.T) {
	for _, in := range [][]byte{nil, []byte("short"), append([]byte("ttcf"), make([]byte, 6)...), goregular.TTF[:20]} {
		if out := stripKernTable(in); !bytes.Equal(out, in) {
			t.Errorf("%d bytes changed", len(in))
		}
	}
}
