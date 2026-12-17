package game

import (
	"encoding/binary"
	"testing"
)

// The headers are built byte by byte from the formats' specifications (Ogg
// page and Vorbis identification header, RIFF/WAVE fmt chunk, FLAC STREAMINFO,
// ID3v2 and MPEG audio frame headers), not by running MusicSampleRate.

func oggHeader(rate uint32) []byte {
	data := make([]byte, 27+1+30)
	copy(data, "OggS")
	data[26] = 1 // one segment
	copy(data[28:], "\x01vorbis")
	binary.LittleEndian.PutUint32(data[28+7:], 0) // version
	data[28+11] = 2                               // channels
	binary.LittleEndian.PutUint32(data[28+12:], rate)
	return data
}

func wavHeader(rate uint32, extraChunk bool) []byte {
	data := []byte("RIFF\x00\x00\x00\x00WAVE")
	if extraChunk {
		data = append(data, "LIST\x03\x00\x00\x00abc\x00"...) // odd size, padded
	}
	fmtChunk := make([]byte, 8+16)
	copy(fmtChunk, "fmt ")
	binary.LittleEndian.PutUint32(fmtChunk[4:], 16)
	binary.LittleEndian.PutUint16(fmtChunk[8:], 1)
	binary.LittleEndian.PutUint16(fmtChunk[10:], 2)
	binary.LittleEndian.PutUint32(fmtChunk[12:], rate)
	return append(data, fmtChunk...)
}

func flacHeader(rate int) []byte {
	data := make([]byte, 8+34)
	copy(data, "fLaC")
	data[8+10] = byte(rate >> 12)
	data[8+11] = byte(rate >> 4)
	data[8+12] = byte(rate&0xf) << 4
	return data
}

func TestMusicSampleRate_ReadsTheHeaderOfEachFormat(t *testing.T) {
	mp3Frame := func(b1, b2 byte) []byte { return []byte{0xff, b1, b2, 0x00} }
	id3 := append([]byte("ID3\x03\x00\x00\x00\x00\x00\x03abc"), mp3Frame(0xfb, 0x10)...) // tag of 3 bytes
	// A tag of 10 bytes (size 0x0a) holds a 48000 frame header that is not the
	// stream's: the first frame is the 44100 one after the tag.
	tag := append([]byte("ID3\x03\x00\x00\x00\x00\x00\x0a"), mp3Frame(0xfb, 0x14)...)
	tag = append(tag, make([]byte, 10-len(mp3Frame(0, 0)))...)
	bigTag := append(tag, mp3Frame(0xfb, 0x10)...)
	cases := []struct {
		name string
		data []byte
		want int
	}{
		{"mp3 after a tag whose size has bits of 10", bigTag, 44100},
		{"ogg vorbis 44100", oggHeader(44100), 44100},
		{"ogg vorbis 48000", oggHeader(48000), 48000},
		{"wav 22050", wavHeader(22050, false), 22050},
		{"wav after another chunk", wavHeader(32000, true), 32000},
		{"flac 44100", flacHeader(44100), 44100},
		{"flac 96000", flacHeader(96000), 96000},
		{"mp3 mpeg1 44100", mp3Frame(0xfb, 0x10), 44100},
		{"mp3 mpeg1 48000", mp3Frame(0xfb, 0x14), 48000},
		{"mp3 mpeg2 24000", mp3Frame(0xf3, 0x04), 24000},
		{"mp3 after an ID3 tag", id3, 44100},
	}
	for _, c := range cases {
		got, ok := MusicSampleRate(c.data)
		if !ok || got != c.want {
			t.Errorf("%s: %d, %v; want %d", c.name, got, ok, c.want)
		}
	}
}

func TestMusicSampleRate_RefusesWhatItCannotRead(t *testing.T) {
	cases := map[string][]byte{
		"empty":                  nil,
		"unknown format":         []byte("Extended Module: not read here"),
		"ogg cut short":          oggHeader(44100)[:30],
		"ogg that is not vorbis": append(append([]byte{}, oggHeader(44100)[:28]...), []byte("OpusHead\x01\x02\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")...),
		"wav without fmt":        []byte("RIFF\x00\x00\x00\x00WAVEdata\x00\x00\x00\x00"),
		"flac cut short":         []byte("fLaC\x00\x00\x00\x22"),
		"mp3 reserved rate":      {0xff, 0xfb, 0x1c, 0x00},
		"mp3 reserved layer":     {0xff, 0xf9, 0x14, 0x00},
	}
	for name, data := range cases {
		if got, ok := MusicSampleRate(data); ok {
			t.Errorf("%s: rate %d, want none", name, got)
		}
	}
}
