package game

import "encoding/binary"

// MusicSampleRate is the sample rate a music file's header gives, false for a
// format it does not read (Ogg Vorbis, WAV, FLAC and MP3 are) or a header cut
// short. Ikemen GO counts a track's loopstart, loopend and startposition in
// samples of the file's own rate (the decoder's format, sound.go:424-430 and
// 456-459 @ 54d4148a).
func MusicSampleRate(data []byte) (int, bool) {
	switch {
	case len(data) >= 4 && string(data[:4]) == "OggS":
		return oggRate(data)
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE":
		return wavRate(data)
	case len(data) >= 4 && string(data[:4]) == "fLaC":
		return flacRate(data)
	}
	return mp3Rate(data)
}

// oggRate reads the identification header of the first Vorbis packet: the
// packet type 1 and "vorbis", the version, the channel count, then the rate.
func oggRate(data []byte) (int, bool) {
	const pageHeader = 27
	if len(data) <= pageHeader {
		return 0, false
	}
	packet := pageHeader + int(data[26])
	if len(data) < packet+16 || string(data[packet:packet+7]) != "\x01vorbis" {
		return 0, false
	}
	return int(binary.LittleEndian.Uint32(data[packet+12:])), true
}

// wavRate reads the rate of the "fmt " chunk.
func wavRate(data []byte) (int, bool) {
	for at := 12; at+8 <= len(data); {
		size := int(binary.LittleEndian.Uint32(data[at+4:]))
		if string(data[at:at+4]) == "fmt " {
			if size < 8 || at+8+8 > len(data) {
				return 0, false
			}
			return int(binary.LittleEndian.Uint32(data[at+8+4:])), true
		}
		at += 8 + size + size%2
	}
	return 0, false
}

// flacRate reads the 20 bits of the STREAMINFO block that follow its block
// sizes and frame sizes.
func flacRate(data []byte) (int, bool) {
	const streamInfo = 8
	if len(data) < streamInfo+13 {
		return 0, false
	}
	b := data[streamInfo+10:]
	return int(b[0])<<12 | int(b[1])<<4 | int(b[2])>>4, true
}

// mp3Rates are the sample rates of an MP3 frame header by version row (MPEG
// 1, MPEG 2, MPEG 2.5) and rate index.
var mp3Rates = [3][3]int{{44100, 48000, 32000}, {22050, 24000, 16000}, {11025, 12000, 8000}}

// mp3Scan is how many bytes after the ID3v2 tag are searched for a frame.
const mp3Scan = 4096

// mp3Rate reads the first frame header after an ID3v2 tag, if any.
func mp3Rate(data []byte) (int, bool) {
	start := 0
	if len(data) >= 10 && string(data[:3]) == "ID3" {
		size := int(data[6]&0x7f)<<21 | int(data[7]&0x7f)<<14 | int(data[8]&0x7f)<<7 | int(data[9]&0x7f)
		start = 10 + size
	}
	for at := start; at+3 < len(data) && at < start+mp3Scan; at++ {
		if data[at] != 0xff || data[at+1]&0xe0 != 0xe0 {
			continue
		}
		if rate, ok := mp3FrameRate(data[at+1], data[at+2]); ok {
			return rate, true
		}
	}
	return 0, false
}

// mp3FrameRate is the rate a frame header's second and third bytes name, false
// for a reserved version, layer or rate index.
func mp3FrameRate(b1, b2 byte) (int, bool) {
	row := 0
	switch b1 >> 3 & 3 {
	case 3:
		row = 0
	case 2:
		row = 1
	case 0:
		row = 2
	default:
		return 0, false
	}
	index := b2 >> 2 & 3
	if b1>>1&3 == 0 || index == 3 {
		return 0, false
	}
	return mp3Rates[row][index], true
}
