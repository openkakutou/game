package framecheck

import (
	"fmt"
	"maps"
	"slices"

	"github.com/openkakutou/game/native/internal/glcount"
)

// DrawFigures are what the drawing of a match sent to the graphics card, over the frames after the first round.
type DrawFigures struct {
	// DrawsMilli is the mean of the draw calls a frame makes, in thousandths; DrawsPeak the most in one frame.
	DrawsMilli uint64 `json:"draws_milli"`
	DrawsPeak  uint64 `json:"draws_peak"`
	// BufferMilli is the mean of the bytes of vertices a frame sends, in thousandths; BufferPeak the most in one.
	BufferMilli uint64 `json:"buffer_bytes_milli"`
	BufferPeak  uint64 `json:"buffer_bytes_peak"`
	// Uploads are the whole textures sent in all those frames, Partials the parts of textures, each with its bytes.
	Uploads      uint64 `json:"uploads"`
	UploadBytes  uint64 `json:"upload_bytes"`
	Partials     uint64 `json:"partials"`
	PartialBytes uint64 `json:"partial_bytes"`
}

// DrawMeter adds up what the frames sent.
type DrawMeter struct {
	frames, draws, drawsPeak, buffer, bufferPeak uint64
	rest                                         glcount.Counts
}

// Frame counts what one frame sent.
func (m *DrawMeter) Frame(sent glcount.Counts) {
	m.frames++
	m.draws += sent.Draws
	m.drawsPeak = max(m.drawsPeak, sent.Draws)
	m.buffer += sent.BufferBytes
	m.bufferPeak = max(m.bufferPeak, sent.BufferBytes)
	m.rest.Uploads += sent.Uploads
	m.rest.UploadBytes += sent.UploadBytes
	m.rest.Partials += sent.Partials
	m.rest.PartialBytes += sent.PartialBytes
}

// Figures are the figures of the frames counted, an error when there is none.
func (m *DrawMeter) Figures(name string) (DrawFigures, error) {
	if m.frames == 0 {
		return DrawFigures{}, fmt.Errorf("%s: no frame after the first round", name)
	}
	return DrawFigures{
		DrawsMilli: m.draws * 1000 / m.frames, DrawsPeak: m.drawsPeak,
		BufferMilli: m.buffer * 1000 / m.frames, BufferPeak: m.bufferPeak,
		Uploads: m.rest.Uploads, UploadBytes: m.rest.UploadBytes,
		Partials: m.rest.Partials, PartialBytes: m.rest.PartialBytes,
	}, nil
}

// DrawUpdateCommand records the figures of the drawing, from native/ (it runs where the window can be opened).
const DrawUpdateCommand = "GOWORK=off scripts/docker.sh go test ./internal/gfx -run TestMatchDrawing_StaysWithinTheRecordedFigures -" + UpdateFlag

// DrawProblems compares the figures measured with the recorded ones, one message per problem, in the order of the
// matches' names. Every figure is counted, none has a margin; only a figure above the recorded one is a problem.
func DrawProblems(recorded, measured map[string]DrawFigures) []string {
	var found []string
	for _, name := range slices.Sorted(maps.Keys(measured)) {
		got := measured[name]
		want, ok := recorded[name]
		if !ok {
			found = append(found, fmt.Sprintf("%s: no recorded figures: run %s", name, DrawUpdateCommand))
			continue
		}
		for _, c := range []struct {
			what      string
			got, want uint64
		}{
			{"draw calls a frame, mean in thousandths", got.DrawsMilli, want.DrawsMilli},
			{"draw calls in the largest frame", got.DrawsPeak, want.DrawsPeak},
			{"bytes of vertices a frame sends, mean in thousandths", got.BufferMilli, want.BufferMilli},
			{"bytes of vertices in the largest frame", got.BufferPeak, want.BufferPeak},
			{"whole textures uploaded after the first round", got.Uploads, want.Uploads},
			{"bytes of whole textures uploaded after the first round", got.UploadBytes, want.UploadBytes},
			{"parts of textures uploaded after the first round", got.Partials, want.Partials},
			{"bytes of parts of textures uploaded after the first round", got.PartialBytes, want.PartialBytes},
		} {
			if c.got > c.want {
				found = append(found, overMessageWith(DrawUpdateCommand, name, c.what, c.got, c.want, 0))
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(recorded)) {
		if _, ok := measured[name]; !ok {
			found = append(found, fmt.Sprintf("%s: recorded figures for a match that is no more: run %s", name, DrawUpdateCommand))
		}
	}
	return found
}

// Alive is the textures and buffers the graphics card holds.
type Alive struct{ Textures, Buffers uint64 }

// AliveOf is what the counts say is alive.
func AliveOf(c glcount.Counts) Alive {
	return Alive{Textures: c.TexturesAlive(), Buffers: c.BuffersAlive()}
}

// AliveProblems says that textures or buffers alive grew from the end of round 2 to the end of the last round;
// alive is what was alive at the end of each round, three at least.
func AliveProblems(name string, alive []Alive) []string {
	if len(alive) < 3 {
		return []string{fmt.Sprintf("%s: %d rounds, the textures and buffers alive need 3", name, len(alive))}
	}
	second, last := alive[1], alive[len(alive)-1]
	var found []string
	if last.Textures != second.Textures {
		found = append(found, aliveMessage(name, "textures", second.Textures, last.Textures, len(alive)))
	}
	if last.Buffers != second.Buffers {
		found = append(found, aliveMessage(name, "buffers", second.Buffers, last.Buffers, len(alive)))
	}
	return found
}

func aliveMessage(name, what string, second, last uint64, rounds int) string {
	return fmt.Sprintf("%s: %d %s alive at the end of round %d, %d at the end of round 2: something made each round is never deleted",
		name, last, what, rounds, second)
}
